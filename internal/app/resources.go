package app

import (
	"context"
	"encoding/json"
	"fmt"
	"k8s.io/apimachinery/pkg/api/meta"
	"sort"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	policyv1 "k8s.io/api/policy/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	utilyaml "k8s.io/apimachinery/pkg/util/yaml"
	"sigs.k8s.io/yaml"
)

type Kind struct {
	Ref        string `json:"ref"` // "apps/v1/deployments" | "v1/pods"
	Group      string `json:"group"`
	Resource   string `json:"resource"`
	Kind       string `json:"kind"`
	Namespaced bool   `json:"namespaced"`
}

type ClusterInfo struct {
	Version string `json:"version"`
	Kinds   []Kind `json:"kinds"`
}

// Connect discovers every listable resource of the cluster (built-ins and CRDs).
func (a *App) Connect(ctxName string) (*ClusterInfo, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(20 * time.Second)
	defer cancel()
	_ = ctx
	v, err := c.cs.Discovery().ServerVersion()
	if err != nil {
		return nil, err
	}
	lists, err := c.cs.Discovery().ServerPreferredResources()
	if lists == nil && err != nil {
		return nil, err // partial failures (broken APIServices) still give usable lists
	}
	info := &ClusterInfo{Version: v.GitVersion}
	for _, l := range lists {
		gv, perr := schema.ParseGroupVersion(l.GroupVersion)
		if perr != nil {
			continue
		}
		for _, r := range l.APIResources {
			if strings.Contains(r.Name, "/") || !hasVerb(r.Verbs, "list") {
				continue
			}
			ref := gv.Version + "/" + r.Name
			if gv.Group != "" {
				ref = gv.Group + "/" + ref
			}
			info.Kinds = append(info.Kinds, Kind{ref, gv.Group, r.Name, r.Kind, r.Namespaced})
		}
	}
	sort.Slice(info.Kinds, func(i, j int) bool { return info.Kinds[i].Resource < info.Kinds[j].Resource })
	a.startSampler(ctxName, c)
	a.startAlerts(ctxName, c)
	return info, nil
}

func hasVerb(vs metav1.Verbs, v string) bool {
	for _, x := range vs {
		if x == v {
			return true
		}
	}
	return false
}

func (a *App) Namespaces(ctxName string) ([]string, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(15 * time.Second)
	defer cancel()
	l, err := c.cs.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	out := make([]string, len(l.Items))
	for i, n := range l.Items {
		out[i] = n.Name
	}
	sort.Strings(out)
	return out, nil
}

// ---- generic live table -----------------------------------------------------

type Column struct {
	Name     string `json:"name"`
	Priority int32  `json:"priority"`
}
type Row struct {
	Name      string            `json:"name"`
	Namespace string            `json:"namespace"`
	UID       string            `json:"uid"`
	Cells     []string          `json:"cells"`
	Labels    map[string]string `json:"labels,omitempty"`
}
type TableData struct {
	Columns []Column `json:"columns"`
	Rows    []Row    `json:"rows"`
}

func apiPath(gvr schema.GroupVersionResource, ns string) string {
	path := "/api/" + gvr.Version
	if gvr.Group != "" {
		path = "/apis/" + gvr.Group + "/" + gvr.Version
	}
	if ns != "" {
		path += "/namespaces/" + ns
	}
	return path + "/" + gvr.Resource
}

func (c *cluster) rawTable(ctx context.Context, path string, extra ...func([]byte) string) (*TableData, error) {
	req := c.cs.Discovery().RESTClient().Get().AbsPath(path)
	if len(extra) > 0 {
		req = req.Param("includeObject", "Object") // full objects, to derive a column the Table lacks
	}
	raw, err := req.
		SetHeader("Accept", "application/json;as=Table;v=v1;g=meta.k8s.io,application/json").
		Do(ctx).Raw()
	if err != nil {
		return nil, err
	}
	var t metav1.Table
	if err := json.Unmarshal(raw, &t); err != nil {
		return nil, err
	}
	out := &TableData{Rows: make([]Row, 0, len(t.Rows))}
	for _, cd := range t.ColumnDefinitions {
		out.Columns = append(out.Columns, Column{cd.Name, cd.Priority})
	}
	for _, r := range t.Rows {
		var m struct {
			Metadata struct {
				Name, Namespace, UID string
				Labels               map[string]string
			} `json:"metadata"`
		}
		_ = json.Unmarshal(r.Object.Raw, &m)
		cells := make([]string, len(r.Cells))
		for i, v := range r.Cells {
			if v != nil {
				cells[i] = fmt.Sprint(v)
			}
		}
		for _, f := range extra {
			cells = append(cells, f(r.Object.Raw))
		}
		out.Rows = append(out.Rows, Row{m.Metadata.Name, m.Metadata.Namespace, m.Metadata.UID, cells, m.Metadata.Labels})
	}
	if len(extra) > 0 {
		out.Columns = append(out.Columns, Column{"Containers", 0})
	}
	return out, nil
}

func (c *cluster) table(ctx context.Context, gvr schema.GroupVersionResource, ns string) (*TableData, error) {
	var extra []func([]byte) string
	if gvr.Group == "" && gvr.Resource == "pods" {
		extra = append(extra, containerSummary)
	}
	out, err := c.rawTable(ctx, apiPath(gvr, ns), extra...)
	if err != nil {
		return nil, err
	}
	if gvr.Group == "" && gvr.Resource == "pods" {
		for i := range out.Columns {
			if out.Columns[i].Name == "Node" {
				out.Columns[i].Priority = 0 // which node a pod runs on is always interesting
			}
		}
	}
	if gvr.Group == "" && (gvr.Resource == "pods" || gvr.Resource == "nodes") {
		c.addMetrics(ctx, out, gvr.Resource, ns)
	}
	return out, nil
}

// addMetrics appends CPU/Memory columns from metrics.k8s.io (metrics-server), when installed.
// The metrics API does not serve Tables, so usage is read from the raw list.
func (c *cluster) addMetrics(ctx context.Context, t *TableData, kind, ns string) {
	mctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	gvr := schema.GroupVersionResource{Group: "metrics.k8s.io", Version: "v1beta1", Resource: kind}
	l, err := c.dyn.Resource(gvr).Namespace(ns).List(mctx, metav1.ListOptions{})
	if err != nil {
		return
	}
	use := map[string][2]string{}
	for _, m := range l.Items {
		cpu, mem := usageOf(m.Object)
		use[m.GetNamespace()+"/"+m.GetName()] = [2]string{fmt.Sprintf("%dm", cpu), fmt.Sprintf("%dMi", mem/(1<<20))}
	}
	t.Columns = append(t.Columns, Column{"CPU", 0}, Column{"Memory", 0})
	for i := range t.Rows {
		u := use[t.Rows[i].Namespace+"/"+t.Rows[i].Name]
		t.Rows[i].Cells = append(t.Rows[i].Cells, u[0], u[1])
	}
}

// WatchResource streams "table" events for one resource kind. A new call replaces the previous one.
// It re-fetches the server-side table when the watch reports a change (coalesced), so columns
// match kubectl for every kind, CRDs included.
func (a *App) WatchResource(ctxName, ref, ns string) error {
	c, err := a.client(ctxName)
	if err != nil {
		return err
	}
	a.mu.Lock()
	if a.cancel != nil {
		a.cancel()
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.cancel = cancel
	a.mu.Unlock()
	go a.watchLoop(ctx, c, ctxName, ref, ns)
	return nil
}

func (a *App) watchLoop(ctx context.Context, c *cluster, ctxName, ref, ns string) {
	gvr := parseRef(ref)
	emit := func(t *TableData, err error) {
		ev := map[string]any{"cluster": ctxName, "ref": ref, "ns": ns}
		if err != nil {
			ev["error"] = err.Error()
		} else {
			ev["table"] = t
		}
		a.emit("table", ev)
	}
	fetch := func() {
		fctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		t, err := c.table(fctx, gvr, ns)
		if ctx.Err() == nil {
			emit(t, err)
		}
	}
	for ctx.Err() == nil {
		fetch()
		w, err := c.dyn.Resource(gvr).Namespace(ns).Watch(ctx, metav1.ListOptions{})
		if err != nil {
			sleep(ctx, 4*time.Second) // forbidden/unsupported watch: fall back to polling
			continue
		}
		tick := time.NewTicker(time.Second)
		last, dirty := time.Now(), false
	loop:
		for {
			select {
			case <-ctx.Done():
				break loop
			case _, ok := <-w.ResultChan():
				if !ok {
					break loop
				}
				dirty = true
			case <-tick.C:
				if dirty || time.Since(last) > 15*time.Second { // periodic: refresh ages/metrics
					fetch()
					last, dirty = time.Now(), false
				}
			}
		}
		tick.Stop()
		w.Stop()
		sleep(ctx, time.Second)
	}
}

func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

// ---- single object ----------------------------------------------------------

type ObjectData struct {
	YAML string `json:"yaml"`
	JSON string `json:"json"`
}

func (a *App) GetObject(ctxName, ref, ns, name string) (*ObjectData, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(20 * time.Second)
	defer cancel()
	u, err := c.dyn.Resource(parseRef(ref)).Namespace(ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	unstructured.RemoveNestedField(u.Object, "metadata", "managedFields")
	j, err := json.Marshal(u.Object)
	if err != nil {
		return nil, err
	}
	y, err := yaml.JSONToYAML(j)
	if err != nil {
		return nil, err
	}
	return &ObjectData{string(y), string(j)}, nil
}

func (a *App) updateObject(ctxName, ref, ns, yamlText string) error {
	c, err := a.client(ctxName)
	if err != nil {
		return err
	}
	j, err := yaml.YAMLToJSON([]byte(yamlText))
	if err != nil {
		return err
	}
	u := &unstructured.Unstructured{}
	if err := u.UnmarshalJSON(j); err != nil {
		return err
	}
	ctx, cancel := a.to(20 * time.Second)
	defer cancel()
	_, err = c.dyn.Resource(parseRef(ref)).Namespace(ns).Update(ctx, u, metav1.UpdateOptions{FieldManager: "podpilot"})
	return err
}

func (a *App) deleteObject(ctxName, ref, ns, name string) error {
	c, err := a.client(ctxName)
	if err != nil {
		return err
	}
	ctx, cancel := a.to(20 * time.Second)
	defer cancel()
	return c.dyn.Resource(parseRef(ref)).Namespace(ns).Delete(ctx, name, metav1.DeleteOptions{})
}

// ApplyManifest server-side-applies a (multi-document) YAML, like `kubectl apply -f`.
func (a *App) ApplyManifest(ctxName, yamlText, defaultNs string) ([]string, error) {
	if err := a.guard(ctxName); err != nil {
		return nil, err
	}
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(60 * time.Second)
	defer cancel()
	dec := utilyaml.NewYAMLOrJSONDecoder(strings.NewReader(yamlText), 4096)
	var res []string
	for {
		u := &unstructured.Unstructured{}
		if err := dec.Decode(&u.Object); err != nil {
			if err.Error() == "EOF" {
				return res, nil
			}
			return res, err
		}
		if len(u.Object) == 0 {
			continue
		}
		gvk := u.GroupVersionKind()
		m, err := c.mapper.RESTMapping(gvk.GroupKind(), gvk.Version)
		if meta.IsNoMatchError(err) { // CRD installed after the mapper cached discovery
			if r, ok := c.mapper.(meta.ResettableRESTMapper); ok {
				r.Reset()
				m, err = c.mapper.RESTMapping(gvk.GroupKind(), gvk.Version)
			}
		}
		if err != nil {
			return res, err
		}
		ri := c.dyn.Resource(m.Resource)
		var dr interface {
			Patch(context.Context, string, types.PatchType, []byte, metav1.PatchOptions, ...string) (*unstructured.Unstructured, error)
		} = ri
		if m.Scope.Name() == "namespace" {
			ns := u.GetNamespace()
			if ns == "" {
				ns = defaultNs
			}
			if ns == "" {
				ns = "default"
			}
			dr = ri.Namespace(ns)
		}
		data, _ := u.MarshalJSON()
		force := true
		if _, err := dr.Patch(ctx, u.GetName(), types.ApplyPatchType, data, metav1.PatchOptions{FieldManager: "podpilot", Force: &force}); err != nil {
			return res, fmt.Errorf("%s/%s: %w", gvk.Kind, u.GetName(), err)
		}
		res = append(res, fmt.Sprintf("%s/%s applied", strings.ToLower(gvk.Kind), u.GetName()))
	}
}

func (a *App) patch(ctxName, ref, ns, name, sub string, body string) error {
	c, err := a.client(ctxName)
	if err != nil {
		return err
	}
	ctx, cancel := a.to(20 * time.Second)
	defer cancel()
	var subs []string
	if sub != "" {
		subs = []string{sub}
	}
	_, err = c.dyn.Resource(parseRef(ref)).Namespace(ns).Patch(ctx, name, types.MergePatchType, []byte(body), metav1.PatchOptions{FieldManager: "podpilot"}, subs...)
	return err
}

func (a *App) scale(ctxName, ref, ns, name string, replicas int) error {
	return a.patch(ctxName, ref, ns, name, "scale", fmt.Sprintf(`{"spec":{"replicas":%d}}`, replicas))
}

func (a *App) RolloutRestart(ctxName, ref, ns, name string) error {
	if err := a.guard(ctxName); err != nil {
		return err
	}
	a.record(Change{Cluster: ctxName, Action: "restart", Ref: ref, Namespace: ns, Name: name})
	return a.patch(ctxName, ref, ns, name, "", fmt.Sprintf(
		`{"spec":{"template":{"metadata":{"annotations":{"kubectl.kubernetes.io/restartedAt":%q}}}}}`, time.Now().Format(time.RFC3339)))
}

func (a *App) cordon(ctxName, node string, on bool) error {
	return a.patch(ctxName, "v1/nodes", "", node, "", fmt.Sprintf(`{"spec":{"unschedulable":%t}}`, on))
}

// ---- events -----------------------------------------------------------------

type EventInfo struct {
	Type      string `json:"type"`
	Reason    string `json:"reason"`
	Message   string `json:"message"`
	Object    string `json:"object"`
	Count     int32  `json:"count"`
	Time      int64  `json:"time"`
	Namespace string `json:"namespace"`
}

func toEvent(e corev1.Event) EventInfo {
	t := e.LastTimestamp.Time
	if t.IsZero() {
		t = e.EventTime.Time
	}
	if t.IsZero() {
		t = e.CreationTimestamp.Time
	}
	n := e.Count
	if n == 0 {
		n = 1
	}
	return EventInfo{e.Type, e.Reason, e.Message, strings.ToLower(e.InvolvedObject.Kind) + "/" + e.InvolvedObject.Name, n, t.Unix(), e.Namespace}
}

func (a *App) ObjectEvents(ctxName, ns, kind, name string) ([]EventInfo, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(15 * time.Second)
	defer cancel()
	l, err := c.cs.CoreV1().Events(ns).List(ctx, metav1.ListOptions{
		FieldSelector: "involvedObject.name=" + name + ",involvedObject.kind=" + kind})
	if err != nil {
		return nil, err
	}
	out := make([]EventInfo, 0, len(l.Items))
	for _, e := range l.Items {
		out = append(out, toEvent(e))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Time > out[j].Time })
	return out, nil
}

// StopWatch stops the live table (e.g. when leaving a resource view).
func (a *App) StopWatch() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
	}
}

// ---- pods of a workload / drain ---------------------------------------------

type PodBrief struct {
	Name     string `json:"name"`
	Status   string `json:"status"`
	Ready    string `json:"ready"`
	Restarts int32  `json:"restarts"`
	Node     string `json:"node"`
	Created  int64  `json:"created"`
}

func (a *App) PodsBySelector(ctxName, ns, selector string) ([]PodBrief, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(15 * time.Second)
	defer cancel()
	l, err := c.cs.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{LabelSelector: selector})
	if err != nil {
		return nil, err
	}
	out := make([]PodBrief, 0, len(l.Items))
	for i := range l.Items {
		p := &l.Items[i]
		ready, restarts := 0, int32(0)
		for _, cs := range p.Status.ContainerStatuses {
			if cs.Ready {
				ready++
			}
			restarts += cs.RestartCount
		}
		out = append(out, PodBrief{p.Name, podStatus(p), fmt.Sprintf("%d/%d", ready, len(p.Spec.Containers)), restarts, p.Spec.NodeName, p.CreationTimestamp.Unix()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// DrainNode cordons the node and evicts its pods (DaemonSet and static pods are skipped),
// honouring PodDisruptionBudgets. Returns how many pods were evicted.
func (a *App) DrainNode(ctxName, node string) (int, error) {
	if err := a.guard(ctxName); err != nil {
		return 0, err
	}
	if err := a.Cordon(ctxName, node, true); err != nil {
		return 0, err
	}
	c, err := a.client(ctxName)
	if err != nil {
		return 0, err
	}
	ctx, cancel := a.to(2 * time.Minute)
	defer cancel()
	pods, err := c.cs.CoreV1().Pods("").List(ctx, metav1.ListOptions{FieldSelector: "spec.nodeName=" + node})
	if err != nil {
		return 0, err
	}
	n, failed := 0, []string{}
	for _, p := range pods.Items {
		if _, mirror := p.Annotations["kubernetes.io/config.mirror"]; mirror {
			continue
		}
		if o := metav1.GetControllerOf(&p); o != nil && o.Kind == "DaemonSet" {
			continue
		}
		ev := &policyv1.Eviction{ObjectMeta: metav1.ObjectMeta{Name: p.Name, Namespace: p.Namespace}}
		if err := c.cs.PolicyV1().Evictions(p.Namespace).Evict(ctx, ev); err != nil {
			failed = append(failed, p.Namespace+"/"+p.Name+": "+err.Error())
			continue
		}
		n++
	}
	if len(failed) > 0 {
		return n, fmt.Errorf("%d pod non evacuati: %s", len(failed), strings.Join(failed, "; "))
	}
	return n, nil
}

// ---- review of an edit ------------------------------------------------------

type DiffPair struct {
	Before string `json:"before"`
	After  string `json:"after"`
}

// DiffPreview dry-runs an update on the server and returns the live and the resulting YAML
// (server-managed noise removed), so the UI can show what a save would change.
func (a *App) DiffPreview(ctxName, ref, ns, yamlText string) (*DiffPair, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	j, err := yaml.YAMLToJSON([]byte(yamlText))
	if err != nil {
		return nil, err
	}
	u := &unstructured.Unstructured{}
	if err := u.UnmarshalJSON(j); err != nil {
		return nil, err
	}
	ctx, cancel := a.to(20 * time.Second)
	defer cancel()
	ri := c.dyn.Resource(parseRef(ref)).Namespace(ns)
	live, err := ri.Get(ctx, u.GetName(), metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	after, err := ri.Update(ctx, u, metav1.UpdateOptions{DryRun: []string{metav1.DryRunAll}})
	if err != nil {
		return nil, err
	}
	clean := func(o *unstructured.Unstructured) string {
		for _, f := range []string{"managedFields", "resourceVersion", "generation"} {
			unstructured.RemoveNestedField(o.Object, "metadata", f)
		}
		b, _ := yaml.Marshal(o.Object)
		return string(b)
	}
	return &DiffPair{clean(live), clean(after)}, nil
}

// usageOf reads CPU (millicores) and memory (bytes) from a NodeMetrics or PodMetrics object.
func usageOf(obj map[string]any) (cpuMilli, memBytes int64) {
	var cpu, mem resource.Quantity
	add := func(u map[string]any) {
		if s, ok := u["cpu"].(string); ok {
			q, _ := resource.ParseQuantity(s)
			cpu.Add(q)
		}
		if s, ok := u["memory"].(string); ok {
			q, _ := resource.ParseQuantity(s)
			mem.Add(q)
		}
	}
	if u, ok := obj["usage"].(map[string]any); ok { // nodes
		add(u)
	}
	if cs, ok := obj["containers"].([]any); ok { // pods
		for _, x := range cs {
			if cm, ok := x.(map[string]any); ok {
				if u, ok := cm["usage"].(map[string]any); ok {
					add(u)
				}
			}
		}
	}
	return cpu.MilliValue(), mem.Value()
}

// containerSummary encodes every container of a pod as "kind/name/state/reason" joined by ";"
// (kind i=init c=container e=ephemeral; state r=running n=running but not ready w=waiting d=completed e=failed).
func containerSummary(raw []byte) string {
	var p corev1.Pod
	if json.Unmarshal(raw, &p) != nil {
		return ""
	}
	var parts []string
	add := func(kind string, sts []corev1.ContainerStatus, names []string) {
		by := map[string]corev1.ContainerStatus{}
		for _, s := range sts {
			by[s.Name] = s
		}
		for _, n := range names {
			s, ok := by[n]
			state, reason := "w", "Pending"
			switch {
			case !ok:
			case s.State.Running != nil:
				state, reason = "r", ""
				if !s.Ready {
					state = "n"
				}
			case s.State.Terminated != nil:
				state, reason = "e", s.State.Terminated.Reason
				if s.State.Terminated.ExitCode == 0 {
					state = "d"
				}
			case s.State.Waiting != nil:
				reason = s.State.Waiting.Reason
			}
			parts = append(parts, kind+"/"+n+"/"+state+"/"+reason)
		}
	}
	var names []string
	for _, c := range p.Spec.InitContainers {
		names = append(names, c.Name)
	}
	add("i", p.Status.InitContainerStatuses, names)
	names = nil
	for _, c := range p.Spec.Containers {
		names = append(names, c.Name)
	}
	add("c", p.Status.ContainerStatuses, names)
	names = nil
	for _, c := range p.Spec.EphemeralContainers {
		names = append(names, c.Name)
	}
	add("e", p.Status.EphemeralContainerStatuses, names)
	return strings.Join(parts, ";")
}
