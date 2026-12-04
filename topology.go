package main

import (
	"sort"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
)

type GNode struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"` // ingress service deployment statefulset daemonset replicaset cronjob job pod configmap secret pvc node
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Status    string `json:"status"`
}

type GEdge struct {
	From string `json:"from"`
	To   string `json:"to"`
	Type string `json:"type"` // owns selects routes mounts runs-on external
}

type Graph struct {
	Nodes     []GNode `json:"nodes"`
	Edges     []GEdge `json:"edges"`
	Truncated bool    `json:"truncated"`
}

const maxTopologyPods = 1500

func nid(kind, ns, name string) string { return kind + "/" + ns + "/" + name }

// Topology builds the relationship graph of a namespace (or of the whole cluster when ns is ""):
// ingress -> service -> pods <- workloads, pods -> config/secrets/volumes and -> nodes.
// ReplicaSets are folded into their Deployment. ExternalName services link namespaces together.
func (a *App) Topology(ctxName, ns string) (*Graph, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(40 * time.Second)
	defer cancel()
	all := metav1.ListOptions{}
	g := &Graph{}
	have := map[string]bool{}
	add := func(n GNode) {
		if !have[n.ID] {
			have[n.ID] = true
			g.Nodes = append(g.Nodes, n)
		}
	}
	edges := map[GEdge]bool{}

	pods, err := c.cs.CoreV1().Pods(ns).List(ctx, all)
	if err != nil {
		return nil, err
	}
	items := pods.Items
	if len(items) > maxTopologyPods {
		items, g.Truncated = items[:maxTopologyPods], true
	}
	rsOwner := map[string]string{} // "ns/rs" -> deployment name
	if l, err := c.cs.AppsV1().ReplicaSets(ns).List(ctx, all); err == nil {
		for _, rs := range l.Items {
			if o := metav1.GetControllerOf(&rs); o != nil && o.Kind == "Deployment" {
				rsOwner[rs.Namespace+"/"+rs.Name] = o.Name
			}
		}
	}
	if l, err := c.cs.AppsV1().Deployments(ns).List(ctx, all); err == nil {
		for _, d := range l.Items {
			st := "ok"
			if d.Status.ReadyReplicas < d.Status.Replicas || (d.Spec.Replicas != nil && d.Status.ReadyReplicas < *d.Spec.Replicas) {
				st = "warn"
			}
			add(GNode{nid("deployment", d.Namespace, d.Name), "deployment", d.Name, d.Namespace, st})
		}
	}
	if l, err := c.cs.AppsV1().StatefulSets(ns).List(ctx, all); err == nil {
		for _, d := range l.Items {
			st := "ok"
			if d.Spec.Replicas != nil && d.Status.ReadyReplicas < *d.Spec.Replicas {
				st = "warn"
			}
			add(GNode{nid("statefulset", d.Namespace, d.Name), "statefulset", d.Name, d.Namespace, st})
		}
	}
	if l, err := c.cs.AppsV1().DaemonSets(ns).List(ctx, all); err == nil {
		for _, d := range l.Items {
			st := "ok"
			if d.Status.NumberReady < d.Status.DesiredNumberScheduled {
				st = "warn"
			}
			add(GNode{nid("daemonset", d.Namespace, d.Name), "daemonset", d.Name, d.Namespace, st})
		}
	}
	if l, err := c.cs.BatchV1().CronJobs(ns).List(ctx, all); err == nil {
		for _, d := range l.Items {
			add(GNode{nid("cronjob", d.Namespace, d.Name), "cronjob", d.Name, d.Namespace, ""})
		}
	}
	if l, err := c.cs.BatchV1().Jobs(ns).List(ctx, all); err == nil {
		for _, j := range l.Items {
			st := "ok"
			if j.Status.Failed > 0 {
				st = "bad"
			}
			add(GNode{nid("job", j.Namespace, j.Name), "job", j.Name, j.Namespace, st})
			if o := metav1.GetControllerOf(&j); o != nil && o.Kind == "CronJob" {
				edges[GEdge{nid("cronjob", j.Namespace, o.Name), nid("job", j.Namespace, j.Name), "owns"}] = true
			}
		}
	}

	nodeUsed := map[string]bool{}
	for i := range items {
		p := &items[i]
		id := nid("pod", p.Namespace, p.Name)
		add(GNode{id, "pod", p.Name, p.Namespace, podStatus(p)})
		if o := metav1.GetControllerOf(p); o != nil {
			kind, name := strings.ToLower(o.Kind), o.Name
			if o.Kind == "ReplicaSet" {
				if d, ok := rsOwner[p.Namespace+"/"+o.Name]; ok {
					kind, name = "deployment", d
				} else {
					add(GNode{nid("replicaset", p.Namespace, o.Name), "replicaset", o.Name, p.Namespace, ""})
				}
			}
			edges[GEdge{nid(kind, p.Namespace, name), id, "owns"}] = true
		}
		if p.Spec.NodeName != "" {
			nodeUsed[p.Spec.NodeName] = true
			edges[GEdge{id, nid("node", "", p.Spec.NodeName), "runs-on"}] = true
		}
		mount := func(kind, name string) {
			if name != "" {
				add(GNode{nid(kind, p.Namespace, name), kind, name, p.Namespace, ""})
				edges[GEdge{id, nid(kind, p.Namespace, name), "mounts"}] = true
			}
		}
		for _, v := range p.Spec.Volumes {
			switch {
			case v.ConfigMap != nil:
				mount("configmap", v.ConfigMap.Name)
			case v.Secret != nil:
				mount("secret", v.Secret.SecretName)
			case v.PersistentVolumeClaim != nil:
				mount("pvc", v.PersistentVolumeClaim.ClaimName)
			}
		}
		for _, ct := range append(append([]corev1.Container{}, p.Spec.InitContainers...), p.Spec.Containers...) {
			for _, ef := range ct.EnvFrom {
				if ef.ConfigMapRef != nil {
					mount("configmap", ef.ConfigMapRef.Name)
				}
				if ef.SecretRef != nil {
					mount("secret", ef.SecretRef.Name)
				}
			}
			for _, e := range ct.Env {
				if e.ValueFrom == nil {
					continue
				}
				if r := e.ValueFrom.ConfigMapKeyRef; r != nil {
					mount("configmap", r.Name)
				}
				if r := e.ValueFrom.SecretKeyRef; r != nil {
					mount("secret", r.Name)
				}
			}
		}
	}
	if l, err := c.cs.CoreV1().PersistentVolumeClaims(ns).List(ctx, all); err == nil {
		for _, v := range l.Items {
			if have[nid("pvc", v.Namespace, v.Name)] {
				g.Nodes[indexOf(g.Nodes, nid("pvc", v.Namespace, v.Name))].Status = string(v.Status.Phase)
			}
		}
	}
	if l, err := c.cs.CoreV1().Nodes().List(ctx, all); err == nil {
		for _, n := range l.Items {
			if !nodeUsed[n.Name] {
				continue
			}
			st := "NotReady"
			for _, cd := range n.Status.Conditions {
				if cd.Type == corev1.NodeReady && cd.Status == corev1.ConditionTrue {
					st = "Ready"
				}
			}
			add(GNode{nid("node", "", n.Name), "node", n.Name, "", st})
		}
	}

	svcs, err := c.cs.CoreV1().Services(ns).List(ctx, all)
	if err == nil {
		for _, s := range svcs.Items {
			add(GNode{nid("service", s.Namespace, s.Name), "service", s.Name, s.Namespace, string(s.Spec.Type)})
		}
		for _, s := range svcs.Items {
			sid := nid("service", s.Namespace, s.Name)
			if len(s.Spec.Selector) > 0 {
				sel := labels.SelectorFromSet(s.Spec.Selector)
				for i := range items {
					if items[i].Namespace == s.Namespace && sel.Matches(labels.Set(items[i].Labels)) {
						edges[GEdge{sid, nid("pod", s.Namespace, items[i].Name), "selects"}] = true
					}
				}
			}
			if s.Spec.Type == corev1.ServiceTypeExternalName { // <svc>.<ns>.svc[.cluster.local]
				parts := strings.Split(s.Spec.ExternalName, ".")
				if len(parts) >= 3 && parts[2] == "svc" {
					edges[GEdge{sid, nid("service", parts[1], parts[0]), "external"}] = true
				}
			}
		}
	}
	if l, err := c.cs.NetworkingV1().Ingresses(ns).List(ctx, all); err == nil {
		for _, ing := range l.Items {
			iid := nid("ingress", ing.Namespace, ing.Name)
			add(GNode{iid, "ingress", ing.Name, ing.Namespace, ""})
			if b := ing.Spec.DefaultBackend; b != nil && b.Service != nil {
				edges[GEdge{iid, nid("service", ing.Namespace, b.Service.Name), "routes"}] = true
			}
			for _, r := range ing.Spec.Rules {
				if r.HTTP == nil {
					continue
				}
				for _, p := range r.HTTP.Paths {
					if p.Backend.Service != nil {
						edges[GEdge{iid, nid("service", ing.Namespace, p.Backend.Service.Name), "routes"}] = true
					}
				}
			}
		}
	}

	for e := range edges {
		if have[e.From] && have[e.To] {
			g.Edges = append(g.Edges, e)
		}
	}
	sort.Slice(g.Edges, func(i, j int) bool {
		if g.Edges[i].From != g.Edges[j].From {
			return g.Edges[i].From < g.Edges[j].From
		}
		return g.Edges[i].To < g.Edges[j].To
	})
	sort.Slice(g.Nodes, func(i, j int) bool { return g.Nodes[i].ID < g.Nodes[j].ID })
	return g, nil
}

func indexOf(ns []GNode, id string) int {
	for i := range ns {
		if ns[i].ID == id {
			return i
		}
	}
	return 0
}
