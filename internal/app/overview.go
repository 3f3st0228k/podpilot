package app

import (
	"sort"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

type NodeInfo struct {
	Name     string `json:"name"`
	Ready    bool   `json:"ready"`
	Roles    string `json:"roles"`
	Version  string `json:"version"`
	CPUAlloc int64  `json:"cpuAlloc"` // millicores
	MemAlloc int64  `json:"memAlloc"` // bytes
	CPUUse   int64  `json:"cpuUse"`   // -1 when metrics-server is missing
	MemUse   int64  `json:"memUse"`
}

// OvPod is one pod as the dashboard needs it, so the client can filter every counter.
type OvPod struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	Node      string `json:"node"`
}

type Overview struct {
	Nodes      []NodeInfo     `json:"nodes"`
	Pods       map[string]int `json:"pods"`
	PodList    []OvPod        `json:"podList"`
	Namespaces int            `json:"namespaces"`
	Warnings   []EventInfo    `json:"warnings"`
	Deploys    int            `json:"deployments"`
	Services   int            `json:"services"`
}

func (a *App) Overview(ctxName string) (*Overview, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(30 * time.Second)
	defer cancel()
	core := c.cs.CoreV1()
	o := &Overview{Pods: map[string]int{}}

	nodes, err := core.Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	use := map[string][2]int64{}
	if ml, err := c.dyn.Resource(schema.GroupVersionResource{Group: "metrics.k8s.io", Version: "v1beta1", Resource: "nodes"}).List(ctx, metav1.ListOptions{}); err == nil {
		for _, m := range ml.Items {
			cpu, mem := usageOf(m.Object)
			use[m.GetName()] = [2]int64{cpu, mem}
		}
	}
	for _, n := range nodes.Items {
		ni := NodeInfo{Name: n.Name, Version: n.Status.NodeInfo.KubeletVersion, CPUUse: -1, MemUse: -1,
			CPUAlloc: n.Status.Allocatable.Cpu().MilliValue(), MemAlloc: n.Status.Allocatable.Memory().Value()}
		for _, cd := range n.Status.Conditions {
			if cd.Type == corev1.NodeReady {
				ni.Ready = cd.Status == corev1.ConditionTrue
			}
		}
		var roles []string
		for k := range n.Labels {
			if r, ok := strings.CutPrefix(k, "node-role.kubernetes.io/"); ok {
				roles = append(roles, r)
			}
		}
		sort.Strings(roles)
		ni.Roles = strings.Join(roles, ",")
		if u, ok := use[n.Name]; ok {
			ni.CPUUse, ni.MemUse = u[0], u[1]
		}
		o.Nodes = append(o.Nodes, ni)
	}

	pods, err := core.Pods("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	for i := range pods.Items {
		st := podStatus(&pods.Items[i])
		o.Pods[st]++
		o.PodList = append(o.PodList, OvPod{pods.Items[i].Namespace, pods.Items[i].Name, st, pods.Items[i].Spec.NodeName})
	}
	if ns, err := core.Namespaces().List(ctx, metav1.ListOptions{}); err == nil {
		o.Namespaces = len(ns.Items)
	}
	if l, err := c.cs.AppsV1().Deployments("").List(ctx, metav1.ListOptions{}); err == nil {
		o.Deploys = len(l.Items)
	}
	if l, err := core.Services("").List(ctx, metav1.ListOptions{}); err == nil {
		o.Services = len(l.Items)
	}
	if evs, err := core.Events("").List(ctx, metav1.ListOptions{FieldSelector: "type=Warning"}); err == nil {
		for _, e := range evs.Items {
			o.Warnings = append(o.Warnings, toEvent(e))
		}
		sort.Slice(o.Warnings, func(i, j int) bool { return o.Warnings[i].Time > o.Warnings[j].Time })
		if len(o.Warnings) > 300 {
			o.Warnings = o.Warnings[:300]
		}
	}
	return o, nil
}

// podStatus mirrors kubectl's STATUS column (simplified).
func podStatus(p *corev1.Pod) string {
	if p.DeletionTimestamp != nil {
		return "Terminating"
	}
	all := append(append([]corev1.ContainerStatus{}, p.Status.InitContainerStatuses...), p.Status.ContainerStatuses...)
	for _, c := range all {
		if w := c.State.Waiting; w != nil && w.Reason != "" && w.Reason != "PodInitializing" {
			return w.Reason
		}
		if t := c.State.Terminated; t != nil && t.ExitCode != 0 && t.Reason != "" {
			return t.Reason
		}
	}
	if p.Status.Reason != "" {
		return p.Status.Reason
	}
	return string(p.Status.Phase)
}
