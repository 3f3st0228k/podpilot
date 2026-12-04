package main

import (
	"context"
	"sort"
	"sync"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// A background sampler keeps ~1h of node and pod usage (metrics-server) for the connected cluster,
// so charts have history without any external monitoring stack.

var sampleEvery = 15 * time.Second

const maxPoints = 240

type Point struct {
	T   int64 `json:"t"`
	CPU int64 `json:"cpu"` // millicores
	Mem int64 `json:"mem"` // bytes
}

type TopPod struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	CPU       int64  `json:"cpu"`
	Mem       int64  `json:"mem"`
}

type MetricsSnapshot struct {
	Available bool               `json:"available"`
	Nodes     map[string][]Point `json:"nodes"`
	TopCPU    []TopPod           `json:"topCpu"`
	TopMem    []TopPod           `json:"topMem"`
}

type sampler struct {
	cluster string
	cancel  context.CancelFunc
	mu      sync.RWMutex
	ok      bool
	nodes   map[string][]Point
	pods    map[string][]Point // "ns/name"
}

var (
	nodeMetricsGVR = schema.GroupVersionResource{Group: "metrics.k8s.io", Version: "v1beta1", Resource: "nodes"}
	podMetricsGVR  = schema.GroupVersionResource{Group: "metrics.k8s.io", Version: "v1beta1", Resource: "pods"}
)

func push(m map[string][]Point, k string, p Point) {
	s := append(m[k], p)
	if len(s) > maxPoints {
		s = s[len(s)-maxPoints:]
	}
	m[k] = s
}

// startSampler replaces the running sampler (one cluster is sampled at a time).
func (a *App) startSampler(name string, c *cluster) {
	a.mu.Lock()
	if a.samp != nil {
		a.samp.cancel()
	}
	ctx, cancel := context.WithCancel(a.ctx)
	s := &sampler{cluster: name, cancel: cancel, nodes: map[string][]Point{}, pods: map[string][]Point{}}
	a.samp = s
	a.mu.Unlock()

	go func() {
		tick := func() {
			sctx, done := context.WithTimeout(ctx, 20*time.Second)
			defer done()
			nl, err := c.dyn.Resource(nodeMetricsGVR).List(sctx, metav1.ListOptions{})
			if err != nil {
				s.mu.Lock()
				s.ok = false // metrics-server missing or not ready yet
				s.mu.Unlock()
				return
			}
			pl, _ := c.dyn.Resource(podMetricsGVR).List(sctx, metav1.ListOptions{})
			now := time.Now().Unix()
			s.mu.Lock()
			defer s.mu.Unlock()
			s.ok = true
			for _, m := range nl.Items {
				cpu, mem := usageOf(m.Object)
				push(s.nodes, m.GetName(), Point{now, cpu, mem})
			}
			if pl != nil {
				seen := map[string]bool{}
				for _, m := range pl.Items {
					k := m.GetNamespace() + "/" + m.GetName()
					seen[k] = true
					cpu, mem := usageOf(m.Object)
					push(s.pods, k, Point{now, cpu, mem})
				}
				for k := range s.pods { // forget deleted pods
					if !seen[k] {
						delete(s.pods, k)
					}
				}
			}
		}
		tick()
		t := time.NewTicker(sampleEvery)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				tick()
			}
		}
	}()
}

func (a *App) sampler(cluster string) *sampler {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.samp != nil && a.samp.cluster == cluster {
		return a.samp
	}
	return nil
}

// Metrics returns node history and the top pods by CPU and memory.
func (a *App) Metrics(cluster string) *MetricsSnapshot {
	out := &MetricsSnapshot{Nodes: map[string][]Point{}}
	s := a.sampler(cluster)
	if s == nil {
		return out
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out.Available = s.ok
	for k, v := range s.nodes {
		out.Nodes[k] = append([]Point(nil), v...)
	}
	var all []TopPod
	for k, v := range s.pods {
		ns, name := splitKey(k)
		last := v[len(v)-1]
		all = append(all, TopPod{ns, name, last.CPU, last.Mem})
	}
	top := func(less func(x, y TopPod) bool) []TopPod {
		sort.Slice(all, func(i, j int) bool { return less(all[i], all[j]) })
		if len(all) > 10 {
			return append([]TopPod(nil), all[:10]...)
		}
		return append([]TopPod(nil), all...)
	}
	out.TopCPU = top(func(x, y TopPod) bool { return x.CPU > y.CPU })
	out.TopMem = top(func(x, y TopPod) bool { return x.Mem > y.Mem })
	return out
}

// PodMetrics returns the usage history of one pod (empty when unknown).
func (a *App) PodMetrics(cluster, ns, name string) []Point {
	s := a.sampler(cluster)
	if s == nil {
		return []Point{}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]Point{}, s.pods[ns+"/"+name]...)
}

func splitKey(k string) (string, string) {
	for i := 0; i < len(k); i++ {
		if k[i] == '/' {
			return k[:i], k[i+1:]
		}
	}
	return "", k
}

// NodeRes is the live resource picture of one node: capacity, allocatable, what pods request/limit and the measured usage.
// CPU is in millicores, memory in bytes; Use* is -1 when metrics-server has no sample.
type NodeRes struct {
	Name      string `json:"name"`
	CapCPU    int64  `json:"capCpu"`
	CapMem    int64  `json:"capMem"`
	CapPods   int64  `json:"capPods"`
	AllocCPU  int64  `json:"allocCpu"`
	AllocMem  int64  `json:"allocMem"`
	AllocPods int64  `json:"allocPods"`
	ReqCPU    int64  `json:"reqCpu"`
	ReqMem    int64  `json:"reqMem"`
	LimCPU    int64  `json:"limCpu"`
	LimMem    int64  `json:"limMem"`
	Pods      int64  `json:"pods"`
	UseCPU    int64  `json:"useCpu"`
	UseMem    int64  `json:"useMem"`
}

func (a *App) NodeResources(cluster string) ([]NodeRes, error) {
	c, err := a.client(cluster)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(20 * time.Second)
	defer cancel()
	nodes, err := c.cs.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	pods, err := c.cs.CoreV1().Pods("").List(ctx, metav1.ListOptions{FieldSelector: "status.phase!=Succeeded,status.phase!=Failed"})
	if err != nil {
		return nil, err
	}
	idx := map[string]*NodeRes{}
	out := make([]NodeRes, len(nodes.Items))
	for i, n := range nodes.Items {
		out[i] = NodeRes{Name: n.Name, UseCPU: -1, UseMem: -1,
			CapCPU: n.Status.Capacity.Cpu().MilliValue(), CapMem: n.Status.Capacity.Memory().Value(), CapPods: n.Status.Capacity.Pods().Value(),
			AllocCPU: n.Status.Allocatable.Cpu().MilliValue(), AllocMem: n.Status.Allocatable.Memory().Value(), AllocPods: n.Status.Allocatable.Pods().Value()}
		idx[n.Name] = &out[i]
	}
	for _, p := range pods.Items {
		n := idx[p.Spec.NodeName]
		if n == nil {
			continue
		}
		n.Pods++
		for _, ct := range p.Spec.Containers {
			n.ReqCPU += ct.Resources.Requests.Cpu().MilliValue()
			n.ReqMem += ct.Resources.Requests.Memory().Value()
			n.LimCPU += ct.Resources.Limits.Cpu().MilliValue()
			n.LimMem += ct.Resources.Limits.Memory().Value()
		}
	}
	if s := a.sampler(cluster); s != nil {
		s.mu.RLock()
		for name, pts := range s.nodes {
			if n := idx[name]; n != nil && len(pts) > 0 {
				n.UseCPU, n.UseMem = pts[len(pts)-1].CPU, pts[len(pts)-1].Mem
			}
		}
		s.mu.RUnlock()
	}
	return out, nil
}
