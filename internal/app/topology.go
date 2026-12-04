package app

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
)

type GNode struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"` // ingress service deployment statefulset daemonset replicaset cronjob job pod hpa netpol owner configmap secret serviceaccount pvc pv node
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Status    string `json:"status"`
	Detail    string `json:"detail"` // one-line summary shown in the side panel
	Issue     string `json:"issue"`  // what is wrong, when something is
}

type GEdge struct {
	From string `json:"from"`
	To   string `json:"to"`
	Type string `json:"type"` // owns selects routes mounts runs-on external scales policy binds uses
}

type Graph struct {
	Nodes     []GNode `json:"nodes"`
	Edges     []GEdge `json:"edges"`
	Truncated bool    `json:"truncated"`
}

const maxTopologyPods = 1500

func nid(kind, ns, name string) string { return kind + "/" + ns + "/" + name }

// metaNames lists only the names of a core resource (no data: Secrets stay on the server).
// ok is false when the list is not allowed, so callers do not flag everything as missing.
func metaNames(ctx context.Context, c *cluster, resource, ns string) (names map[string]bool, ok bool) {
	path := "/api/v1/" + resource
	if ns != "" {
		path = "/api/v1/namespaces/" + ns + "/" + resource
	}
	raw, err := c.cs.CoreV1().RESTClient().Get().AbsPath(path).
		SetHeader("Accept", "application/json;as=PartialObjectMetadataList;g=meta.k8s.io;v=v1").DoRaw(ctx)
	if err != nil {
		return nil, false
	}
	var l metav1.PartialObjectMetadataList
	if json.Unmarshal(raw, &l) != nil {
		return nil, false
	}
	names = map[string]bool{}
	for _, it := range l.Items {
		names[it.Namespace+"/"+it.Name] = true
	}
	return names, true
}

func podReady(p *corev1.Pod) (ready, total int) {
	for _, s := range p.Status.ContainerStatuses {
		total++
		if s.Ready {
			ready++
		}
	}
	return
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

// Topology builds the relationship graph of a namespace (or of the whole cluster when ns is ""):
// ingress -> service -> pods <- workloads (<- HPA), pods -> config/secrets/volumes/service accounts and -> nodes.
// ReplicaSets are folded into their Deployment, unknown controllers (Argo Rollouts, operators…) get an "owner" node,
// references to objects that do not exist are drawn as "Missing" nodes.
func (a *App) Topology(ctxName, ns string) (*Graph, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(40 * time.Second)
	defer cancel()
	all := metav1.ListOptions{}
	g := &Graph{}
	idx := map[string]int{}
	add := func(n GNode) *GNode {
		if i, ok := idx[n.ID]; ok {
			return &g.Nodes[i]
		}
		idx[n.ID] = len(g.Nodes)
		g.Nodes = append(g.Nodes, n)
		return &g.Nodes[len(g.Nodes)-1]
	}
	edges := map[GEdge]bool{}
	edge := func(from, to, typ string) { edges[GEdge{from, to, typ}] = true }

	pods, err := c.cs.CoreV1().Pods(ns).List(ctx, all)
	if err != nil {
		return nil, err
	}
	items := pods.Items
	if len(items) > maxTopologyPods {
		items, g.Truncated = items[:maxTopologyPods], true
	}

	rsCtl := map[string]*metav1.OwnerReference{} // "ns/rs" -> its controller
	if l, err := c.cs.AppsV1().ReplicaSets(ns).List(ctx, all); err == nil {
		for i := range l.Items {
			if o := metav1.GetControllerOf(&l.Items[i]); o != nil {
				rsCtl[l.Items[i].Namespace+"/"+l.Items[i].Name] = o
			}
		}
	}
	workload := func(kind, ns, name string, want, ready int32, detail string) {
		st, issue := "ok", ""
		if want == 0 {
			st, detail = "", "fermo (0 repliche)"
		} else if ready < want {
			st, issue = "warn", fmt.Sprintf("%d/%d repliche pronte", ready, want)
		}
		add(GNode{nid(kind, ns, name), kind, name, ns, st, detail, issue})
	}
	if l, err := c.cs.AppsV1().Deployments(ns).List(ctx, all); err == nil {
		for _, d := range l.Items {
			want := int32(1)
			if d.Spec.Replicas != nil {
				want = *d.Spec.Replicas
			}
			det := fmt.Sprintf("%d/%d pronti · %s", d.Status.ReadyReplicas, want, d.Spec.Strategy.Type)
			if len(d.Spec.Template.Spec.Containers) > 0 {
				det += " · " + d.Spec.Template.Spec.Containers[0].Image
			}
			workload("deployment", d.Namespace, d.Name, want, d.Status.ReadyReplicas, det)
		}
	}
	if l, err := c.cs.AppsV1().StatefulSets(ns).List(ctx, all); err == nil {
		for _, d := range l.Items {
			want := int32(1)
			if d.Spec.Replicas != nil {
				want = *d.Spec.Replicas
			}
			workload("statefulset", d.Namespace, d.Name, want, d.Status.ReadyReplicas, fmt.Sprintf("%d/%d pronti · servizio %s", d.Status.ReadyReplicas, want, d.Spec.ServiceName))
		}
	}
	if l, err := c.cs.AppsV1().DaemonSets(ns).List(ctx, all); err == nil {
		for _, d := range l.Items {
			workload("daemonset", d.Namespace, d.Name, d.Status.DesiredNumberScheduled, d.Status.NumberReady, fmt.Sprintf("%d/%d pronti su %d nodi", d.Status.NumberReady, d.Status.DesiredNumberScheduled, d.Status.CurrentNumberScheduled))
		}
	}
	if l, err := c.cs.BatchV1().CronJobs(ns).List(ctx, all); err == nil {
		for _, d := range l.Items {
			det, st := d.Spec.Schedule, ""
			if d.Spec.Suspend != nil && *d.Spec.Suspend {
				det, st = det+" · sospeso", "Suspended"
			}
			if d.Status.LastScheduleTime != nil {
				det += " · ultimo " + d.Status.LastScheduleTime.Format("02/01 15:04")
			}
			add(GNode{nid("cronjob", d.Namespace, d.Name), "cronjob", d.Name, d.Namespace, st, det, ""})
		}
	}
	if l, err := c.cs.BatchV1().Jobs(ns).List(ctx, all); err == nil {
		for _, j := range l.Items {
			st, issue := "ok", ""
			det := fmt.Sprintf("%d completati · %d attivi", j.Status.Succeeded, j.Status.Active)
			if j.Status.Failed > 0 {
				st, issue = "bad", plural(int(j.Status.Failed), "pod fallito", "pod falliti")
			} else if j.Status.Active > 0 {
				st = "Progressing"
			}
			add(GNode{nid("job", j.Namespace, j.Name), "job", j.Name, j.Namespace, st, det, issue})
			if o := metav1.GetControllerOf(&j); o != nil && o.Kind == "CronJob" {
				edge(nid("cronjob", j.Namespace, o.Name), nid("job", j.Namespace, j.Name), "owns")
			}
		}
	}

	cmNames, cmOK := metaNames(ctx, c, "configmaps", ns)
	secNames, secOK := metaNames(ctx, c, "secrets", ns)
	pvcs := map[string]*corev1.PersistentVolumeClaim{}
	if l, err := c.cs.CoreV1().PersistentVolumeClaims(ns).List(ctx, all); err == nil {
		for i := range l.Items {
			pvcs[l.Items[i].Namespace+"/"+l.Items[i].Name] = &l.Items[i]
		}
	}

	// the referenced object, or a "Missing" placeholder when it is gone
	ref := func(kind, ns, name string) string {
		id := nid(kind, ns, name)
		if _, ok := idx[id]; ok {
			return id
		}
		key := ns + "/" + name
		n := GNode{ID: id, Kind: kind, Name: name, Namespace: ns}
		missing := false
		switch kind {
		case "configmap":
			missing = cmOK && !cmNames[key]
		case "secret":
			missing = secOK && !secNames[key]
		case "pvc":
			if v, ok := pvcs[key]; ok {
				n.Status = string(v.Status.Phase)
				n.Detail = v.Spec.Resources.Requests.Storage().String()
				if v.Spec.StorageClassName != nil {
					n.Detail += " · " + *v.Spec.StorageClassName
				}
				if v.Status.Phase == corev1.ClaimPending {
					n.Issue = "ancora in attesa di un volume"
				}
			} else {
				missing = len(pvcs) > 0 || ns != ""
			}
		}
		if missing {
			n.Status, n.Issue = "Missing", "non esiste nel namespace"
		}
		add(n)
		return id
	}

	nodeUsed := map[string]int{}
	for i := range items {
		p := &items[i]
		id := nid("pod", p.Namespace, p.Name)
		r, tot := podReady(p)
		st := podStatus(p)
		restarts := 0
		for _, s := range p.Status.ContainerStatuses {
			restarts += int(s.RestartCount)
		}
		det := fmt.Sprintf("%d/%d pronti · %s", r, tot, p.Status.PodIP)
		if restarts > 0 {
			det += " · " + plural(restarts, "riavvio", "riavvii")
		}
		issue := ""
		switch {
		case p.Spec.NodeName == "" && p.Status.Phase == corev1.PodPending:
			issue = "non ancora assegnato a un nodo"
		case restarts >= 5:
			issue = plural(restarts, "riavvio", "riavvii")
		}
		add(GNode{id, "pod", p.Name, p.Namespace, st, det, issue})

		if o := metav1.GetControllerOf(p); o != nil {
			kind, name := strings.ToLower(o.Kind), o.Name
			switch o.Kind {
			case "Deployment", "StatefulSet", "DaemonSet", "Job", "CronJob":
			case "ReplicaSet":
				if ro, ok := rsCtl[p.Namespace+"/"+o.Name]; ok && ro.Kind == "Deployment" {
					kind, name = "deployment", ro.Name
				} else {
					rid := nid("replicaset", p.Namespace, o.Name)
					add(GNode{ID: rid, Kind: "replicaset", Name: o.Name, Namespace: p.Namespace})
					if ok { // a ReplicaSet driven by something else (Argo Rollouts, …)
						oid := nid("owner", p.Namespace, ro.Kind+"/"+ro.Name)
						add(GNode{ID: oid, Kind: "owner", Name: ro.Name, Namespace: p.Namespace, Detail: ro.Kind})
						edge(oid, rid, "owns")
					}
				}
			default:
				oid := nid("owner", p.Namespace, o.Kind+"/"+o.Name)
				add(GNode{ID: oid, Kind: "owner", Name: o.Name, Namespace: p.Namespace, Detail: o.Kind})
				kind, name = "owner", o.Kind+"/"+o.Name
			}
			from := nid(kind, p.Namespace, name)
			if _, ok := idx[from]; !ok { // controller object not listed (permissions, other API group)
				add(GNode{ID: from, Kind: "owner", Name: o.Name, Namespace: p.Namespace, Detail: o.Kind})
			}
			edge(from, id, "owns")
		}
		if p.Spec.NodeName != "" {
			nodeUsed[p.Spec.NodeName]++
			edge(id, nid("node", "", p.Spec.NodeName), "runs-on")
		}
		sa := p.Spec.ServiceAccountName
		if sa == "" {
			sa = "default"
		}
		said := nid("serviceaccount", p.Namespace, sa)
		add(GNode{ID: said, Kind: "serviceaccount", Name: sa, Namespace: p.Namespace})
		edge(id, said, "uses")

		mount := func(kind, name string, optional *bool) {
			if name == "" {
				return
			}
			if optional != nil && *optional {
				if _, ok := idx[nid(kind, p.Namespace, name)]; !ok && ((kind == "configmap" && cmOK && !cmNames[p.Namespace+"/"+name]) || (kind == "secret" && secOK && !secNames[p.Namespace+"/"+name])) {
					return // optional and absent: nothing to draw
				}
			}
			edge(id, ref(kind, p.Namespace, name), "mounts")
		}
		for _, v := range p.Spec.Volumes {
			switch {
			case v.ConfigMap != nil:
				mount("configmap", v.ConfigMap.Name, v.ConfigMap.Optional)
			case v.Secret != nil:
				mount("secret", v.Secret.SecretName, v.Secret.Optional)
			case v.PersistentVolumeClaim != nil:
				mount("pvc", v.PersistentVolumeClaim.ClaimName, nil)
			case v.Projected != nil:
				for _, s := range v.Projected.Sources {
					if s.ConfigMap != nil {
						mount("configmap", s.ConfigMap.Name, s.ConfigMap.Optional)
					}
					if s.Secret != nil {
						mount("secret", s.Secret.Name, s.Secret.Optional)
					}
				}
			}
		}
		for _, ct := range append(append([]corev1.Container{}, p.Spec.InitContainers...), p.Spec.Containers...) {
			for _, ef := range ct.EnvFrom {
				if ef.ConfigMapRef != nil {
					mount("configmap", ef.ConfigMapRef.Name, ef.ConfigMapRef.Optional)
				}
				if ef.SecretRef != nil {
					mount("secret", ef.SecretRef.Name, ef.SecretRef.Optional)
				}
			}
			for _, e := range ct.Env {
				if e.ValueFrom == nil {
					continue
				}
				if r := e.ValueFrom.ConfigMapKeyRef; r != nil {
					mount("configmap", r.Name, r.Optional)
				}
				if r := e.ValueFrom.SecretKeyRef; r != nil {
					mount("secret", r.Name, r.Optional)
				}
			}
		}
	}

	// bound volumes
	pvDone := map[string]bool{}
	for _, n := range append([]GNode{}, g.Nodes...) {
		if n.Kind != "pvc" || n.Status == "Missing" {
			continue
		}
		if v := pvcs[n.Namespace+"/"+n.Name]; v != nil && v.Spec.VolumeName != "" {
			pid := nid("pv", "", v.Spec.VolumeName)
			if !pvDone[pid] {
				pvDone[pid] = true
				pv, err := c.cs.CoreV1().PersistentVolumes().Get(ctx, v.Spec.VolumeName, metav1.GetOptions{})
				node := GNode{ID: pid, Kind: "pv", Name: v.Spec.VolumeName}
				if err == nil {
					node.Status = string(pv.Status.Phase)
					node.Detail = pv.Spec.Capacity.Storage().String() + " · " + pv.Spec.StorageClassName + " · " + string(pv.Spec.PersistentVolumeReclaimPolicy)
				}
				add(node)
			}
			edge(nid("pvc", n.Namespace, n.Name), pid, "binds")
		}
	}

	if l, err := c.cs.CoreV1().Nodes().List(ctx, all); err == nil {
		for _, n := range l.Items {
			if nodeUsed[n.Name] == 0 {
				continue
			}
			st := "NotReady"
			for _, cd := range n.Status.Conditions {
				if cd.Type == corev1.NodeReady && cd.Status == corev1.ConditionTrue {
					st = "Ready"
				}
			}
			det := n.Status.NodeInfo.KubeletVersion + " · " + plural(nodeUsed[n.Name], "pod", "pod")
			issue := ""
			if st != "Ready" {
				issue = "il nodo non è pronto"
			} else if n.Spec.Unschedulable {
				st, issue = "Unschedulable", "cordon attivo: non riceve nuovi pod"
			}
			add(GNode{nid("node", "", n.Name), "node", n.Name, "", st, det, issue})
		}
	}

	svcs, err := c.cs.CoreV1().Services(ns).List(ctx, all)
	if err == nil {
		for _, s := range svcs.Items {
			sid := nid("service", s.Namespace, s.Name)
			ports := make([]string, 0, len(s.Spec.Ports))
			for _, p := range s.Spec.Ports {
				ports = append(ports, fmt.Sprintf("%d/%s", p.Port, p.Protocol))
			}
			det := string(s.Spec.Type) + " " + s.Spec.ClusterIP
			if len(ports) > 0 {
				det += " · " + strings.Join(ports, ", ")
			}
			for _, lb := range s.Status.LoadBalancer.Ingress {
				det += " · " + lb.IP + lb.Hostname
			}
			n := GNode{ID: sid, Kind: "service", Name: s.Name, Namespace: s.Namespace, Status: string(s.Spec.Type), Detail: det}
			if len(s.Spec.Selector) > 0 {
				sel := labels.SelectorFromSet(s.Spec.Selector)
				match, ready := 0, 0
				for i := range items {
					if items[i].Namespace == s.Namespace && sel.Matches(labels.Set(items[i].Labels)) {
						match++
						if r, t := podReady(&items[i]); t > 0 && r == t {
							ready++
						}
						edge(sid, nid("pod", s.Namespace, items[i].Name), "selects")
					}
				}
				n.Detail += fmt.Sprintf(" · %d/%d pod pronti", ready, match)
				switch {
				case match == 0 && !g.Truncated:
					n.Status, n.Issue = "Warning", "nessun pod corrisponde al selector"
				case match > 0 && ready == 0:
					n.Status, n.Issue = "Warning", "nessun pod pronto: il servizio non riceve traffico"
				}
			}
			add(n)
			if s.Spec.Type == corev1.ServiceTypeExternalName { // <svc>.<ns>.svc[.cluster.local]
				parts := strings.Split(s.Spec.ExternalName, ".")
				if len(parts) >= 3 && parts[2] == "svc" {
					tid := nid("service", parts[1], parts[0])
					if _, ok := idx[tid]; ok || ns == "" || ns == parts[1] {
						edge(sid, tid, "external")
					}
				}
			}
		}
	}
	if l, err := c.cs.NetworkingV1().Ingresses(ns).List(ctx, all); err == nil {
		for _, ing := range l.Items {
			iid := nid("ingress", ing.Namespace, ing.Name)
			var hosts []string
			backend := func(name string) {
				sid := nid("service", ing.Namespace, name)
				if _, ok := idx[sid]; !ok {
					add(GNode{ID: sid, Kind: "service", Name: name, Namespace: ing.Namespace, Status: "Missing", Issue: "il servizio non esiste"})
				}
				edge(iid, sid, "routes")
			}
			if b := ing.Spec.DefaultBackend; b != nil && b.Service != nil {
				backend(b.Service.Name)
			}
			for _, r := range ing.Spec.Rules {
				if r.Host != "" {
					hosts = append(hosts, r.Host)
				}
				if r.HTTP == nil {
					continue
				}
				for _, p := range r.HTTP.Paths {
					if p.Backend.Service != nil {
						backend(p.Backend.Service.Name)
					}
				}
			}
			det := strings.Join(hosts, ", ")
			if ing.Spec.IngressClassName != nil {
				det += " · classe " + *ing.Spec.IngressClassName
			}
			add(GNode{iid, "ingress", ing.Name, ing.Namespace, "", strings.TrimPrefix(det, " · "), ""})
			for _, tl := range ing.Spec.TLS {
				if tl.SecretName != "" {
					edge(iid, ref("secret", ing.Namespace, tl.SecretName), "mounts")
				}
			}
		}
	}
	if l, err := c.cs.AutoscalingV2().HorizontalPodAutoscalers(ns).List(ctx, all); err == nil {
		for _, h := range l.Items {
			hid := nid("hpa", h.Namespace, h.Name)
			min := int32(1)
			if h.Spec.MinReplicas != nil {
				min = *h.Spec.MinReplicas
			}
			st, issue := "ok", ""
			if h.Status.CurrentReplicas >= h.Spec.MaxReplicas {
				st, issue = "warn", "al massimo delle repliche"
			}
			add(GNode{hid, "hpa", h.Name, h.Namespace, st, fmt.Sprintf("%d–%d repliche · ora %d", min, h.Spec.MaxReplicas, h.Status.CurrentReplicas), issue})
			tgt := nid(strings.ToLower(h.Spec.ScaleTargetRef.Kind), h.Namespace, h.Spec.ScaleTargetRef.Name)
			if _, ok := idx[tgt]; !ok {
				tgt = nid("owner", h.Namespace, h.Spec.ScaleTargetRef.Kind+"/"+h.Spec.ScaleTargetRef.Name)
				add(GNode{ID: tgt, Kind: "owner", Name: h.Spec.ScaleTargetRef.Name, Namespace: h.Namespace, Detail: h.Spec.ScaleTargetRef.Kind})
			}
			edge(hid, tgt, "scales")
		}
	}
	if l, err := c.cs.NetworkingV1().NetworkPolicies(ns).List(ctx, all); err == nil {
		for _, np := range l.Items {
			npid := nid("netpol", np.Namespace, np.Name)
			var types []string
			for _, t := range np.Spec.PolicyTypes {
				types = append(types, string(t))
			}
			add(GNode{npid, "netpol", np.Name, np.Namespace, "", strings.Join(types, " + "), ""})
			sel, err := metav1.LabelSelectorAsSelector(&np.Spec.PodSelector)
			if err != nil {
				continue
			}
			for i := range items {
				if items[i].Namespace == np.Namespace && sel.Matches(labels.Set(items[i].Labels)) {
					edge(npid, nid("pod", np.Namespace, items[i].Name), "policy")
				}
			}
		}
	}

	for e := range edges {
		if _, ok := idx[e.From]; !ok {
			continue
		}
		if _, ok := idx[e.To]; ok {
			g.Edges = append(g.Edges, e)
		}
	}
	sort.Slice(g.Edges, func(i, j int) bool {
		a, b := g.Edges[i], g.Edges[j]
		if a.From != b.From {
			return a.From < b.From
		}
		if a.To != b.To {
			return a.To < b.To
		}
		return a.Type < b.Type
	})
	sort.Slice(g.Nodes, func(i, j int) bool { return g.Nodes[i].ID < g.Nodes[j].ID })
	return g, nil
}
