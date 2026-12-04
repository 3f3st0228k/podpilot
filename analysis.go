package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	authv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ---- cluster-wide events ------------------------------------------------------

// ClusterEvents lists the latest events of a namespace ("" = all), newest first.
func (a *App) ClusterEvents(ctxName, ns string, warningsOnly bool) ([]EventInfo, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(15 * time.Second)
	defer cancel()
	o := metav1.ListOptions{}
	if warningsOnly {
		o.FieldSelector = "type=Warning"
	}
	l, err := c.cs.CoreV1().Events(ns).List(ctx, o)
	if err != nil {
		return nil, err
	}
	out := make([]EventInfo, 0, len(l.Items))
	for _, e := range l.Items {
		out = append(out, toEvent(e))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Time > out[j].Time })
	if len(out) > 400 {
		out = out[:400]
	}
	return out, nil
}

// ---- storage ------------------------------------------------------------------

type PVCInfo struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	Class     string `json:"class"`
	Capacity  int64  `json:"capacity"`
	Used      int64  `json:"used"` // -1 when the kubelet does not report it
	Pod       string `json:"pod"`
}

// Storage lists PVCs with the usage reported by each kubelet (nodes/proxy/stats/summary).
// Volumes that kubelet cannot measure (e.g. hostPath based local provisioners) have Used = -1.
func (a *App) Storage(ctxName string) ([]PVCInfo, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(30 * time.Second)
	defer cancel()
	pvcs, err := c.cs.CoreV1().PersistentVolumeClaims("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	used := map[string]int64{}
	pods, _ := c.cs.CoreV1().Pods("").List(ctx, metav1.ListOptions{})
	user := map[string]string{}
	if pods != nil {
		for _, p := range pods.Items {
			for _, v := range p.Spec.Volumes {
				if v.PersistentVolumeClaim != nil {
					user[p.Namespace+"/"+v.PersistentVolumeClaim.ClaimName] = p.Name
				}
			}
		}
	}
	nodes, _ := c.cs.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if nodes != nil {
		for _, n := range nodes.Items {
			raw, err := c.cs.CoreV1().RESTClient().Get().AbsPath("/api/v1/nodes/" + n.Name + "/proxy/stats/summary").DoRaw(ctx)
			if err != nil {
				continue
			}
			var sum struct {
				Pods []struct {
					Volume []struct {
						UsedBytes *int64 `json:"usedBytes"`
						PVCRef    *struct{ Name, Namespace string }
					}
				}
			}
			if json.Unmarshal(raw, &sum) != nil {
				continue
			}
			for _, p := range sum.Pods {
				for _, v := range p.Volume {
					if v.PVCRef != nil && v.UsedBytes != nil {
						used[v.PVCRef.Namespace+"/"+v.PVCRef.Name] = *v.UsedBytes
					}
				}
			}
		}
	}
	out := make([]PVCInfo, 0, len(pvcs.Items))
	for _, p := range pvcs.Items {
		k := p.Namespace + "/" + p.Name
		u, ok := used[k]
		if !ok {
			u = -1
		}
		cls := ""
		if p.Spec.StorageClassName != nil {
			cls = *p.Spec.StorageClassName
		}
		capQ := p.Status.Capacity[corev1.ResourceStorage]
		out = append(out, PVCInfo{p.Namespace, p.Name, string(p.Status.Phase), cls, capQ.Value(), u, user[k]})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Namespace+out[i].Name < out[j].Namespace+out[j].Name })
	return out, nil
}

// ---- unused resources -----------------------------------------------------------

type Unused struct {
	Kind      string `json:"kind"`
	Ref       string `json:"ref"`
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Age       int64  `json:"age"` // creation, unix seconds
	Why       string `json:"why"`
}

// UnusedResources finds ConfigMaps, Secrets and PVCs that no pod (or ingress TLS) references and workloads scaled to zero.
// References from CRDs or from outside the cluster are invisible, so treat the list as candidates.
func (a *App) UnusedResources(ctxName, ns string) ([]Unused, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(30 * time.Second)
	defer cancel()
	pods, err := c.cs.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	cm, sec, pvc := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, p := range pods.Items {
		k := func(n string) string { return p.Namespace + "/" + n }
		for _, s := range p.Spec.ImagePullSecrets {
			sec[k(s.Name)] = true
		}
		for _, v := range p.Spec.Volumes {
			if v.ConfigMap != nil {
				cm[k(v.ConfigMap.Name)] = true
			}
			if v.Secret != nil {
				sec[k(v.Secret.SecretName)] = true
			}
			if v.PersistentVolumeClaim != nil {
				pvc[k(v.PersistentVolumeClaim.ClaimName)] = true
			}
			if v.Projected != nil {
				for _, s := range v.Projected.Sources {
					if s.ConfigMap != nil {
						cm[k(s.ConfigMap.Name)] = true
					}
					if s.Secret != nil {
						sec[k(s.Secret.Name)] = true
					}
				}
			}
		}
		cs := append(append([]corev1.Container{}, p.Spec.InitContainers...), p.Spec.Containers...)
		for _, ct := range cs {
			for _, e := range ct.EnvFrom {
				if e.ConfigMapRef != nil {
					cm[k(e.ConfigMapRef.Name)] = true
				}
				if e.SecretRef != nil {
					sec[k(e.SecretRef.Name)] = true
				}
			}
			for _, e := range ct.Env {
				if f := e.ValueFrom; f != nil {
					if f.ConfigMapKeyRef != nil {
						cm[k(f.ConfigMapKeyRef.Name)] = true
					}
					if f.SecretKeyRef != nil {
						sec[k(f.SecretKeyRef.Name)] = true
					}
				}
			}
		}
	}
	if ing, err := c.cs.NetworkingV1().Ingresses(ns).List(ctx, metav1.ListOptions{}); err == nil {
		for _, i := range ing.Items {
			for _, t := range i.Spec.TLS {
				sec[i.Namespace+"/"+t.SecretName] = true
			}
		}
	}
	var out []Unused
	cms, _ := c.cs.CoreV1().ConfigMaps(ns).List(ctx, metav1.ListOptions{})
	if cms != nil {
		for _, x := range cms.Items {
			if !cm[x.Namespace+"/"+x.Name] && x.Name != "kube-root-ca.crt" {
				out = append(out, Unused{"ConfigMap", "v1/configmaps", x.Namespace, x.Name, x.CreationTimestamp.Unix(), "nessun pod lo usa"})
			}
		}
	}
	secs, _ := c.cs.CoreV1().Secrets(ns).List(ctx, metav1.ListOptions{})
	if secs != nil {
		for _, x := range secs.Items {
			if sec[x.Namespace+"/"+x.Name] || x.Type == corev1.SecretTypeServiceAccountToken || strings.HasPrefix(string(x.Type), "helm.sh/") {
				continue
			}
			out = append(out, Unused{"Secret", "v1/secrets", x.Namespace, x.Name, x.CreationTimestamp.Unix(), "nessun pod lo usa"})
		}
	}
	pvcs, _ := c.cs.CoreV1().PersistentVolumeClaims(ns).List(ctx, metav1.ListOptions{})
	if pvcs != nil {
		for _, x := range pvcs.Items {
			if !pvc[x.Namespace+"/"+x.Name] {
				out = append(out, Unused{"PersistentVolumeClaim", "v1/persistentvolumeclaims", x.Namespace, x.Name, x.CreationTimestamp.Unix(), "nessun pod lo monta"})
			}
		}
	}
	deps, _ := c.cs.AppsV1().Deployments(ns).List(ctx, metav1.ListOptions{})
	if deps != nil {
		for _, x := range deps.Items {
			if x.Spec.Replicas != nil && *x.Spec.Replicas == 0 {
				out = append(out, Unused{"Deployment", "apps/v1/deployments", x.Namespace, x.Name, x.CreationTimestamp.Unix(), "0 repliche"})
			}
		}
	}
	sts, _ := c.cs.AppsV1().StatefulSets(ns).List(ctx, metav1.ListOptions{})
	if sts != nil {
		for _, x := range sts.Items {
			if x.Spec.Replicas != nil && *x.Spec.Replicas == 0 {
				out = append(out, Unused{"StatefulSet", "apps/v1/statefulsets", x.Namespace, x.Name, x.CreationTimestamp.Unix(), "0 repliche"})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Kind+out[i].Namespace+out[i].Name < out[j].Kind+out[j].Namespace+out[j].Name
	})
	return out, nil
}

// ---- RBAC -------------------------------------------------------------------------

type RuleInfo struct {
	Verbs     []string `json:"verbs"`
	Groups    []string `json:"groups"`
	Resources []string `json:"resources"`
	Names     []string `json:"names"`
	URLs      []string `json:"urls"`
}

// MyPermissions lists what the current kubeconfig identity may do in a namespace.
func (a *App) MyPermissions(ctxName, ns string) ([]RuleInfo, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	if ns == "" {
		ns = "default"
	}
	ctx, cancel := a.to(15 * time.Second)
	defer cancel()
	r, err := c.cs.AuthorizationV1().SelfSubjectRulesReviews().Create(ctx, &authv1.SelfSubjectRulesReview{
		Spec: authv1.SelfSubjectRulesReviewSpec{Namespace: ns}}, metav1.CreateOptions{})
	if err != nil {
		return nil, err
	}
	out := []RuleInfo{}
	for _, x := range r.Status.ResourceRules {
		out = append(out, RuleInfo{x.Verbs, x.APIGroups, x.Resources, x.ResourceNames, nil})
	}
	for _, x := range r.Status.NonResourceRules {
		out = append(out, RuleInfo{Verbs: x.Verbs, URLs: x.NonResourceURLs})
	}
	return out, nil
}

type CanIResult struct {
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason"`
}

// CanI answers "can <subject> <verb> <resource>?"; an empty subject means the current identity.
// A subject like system:serviceaccount:<ns>:<name> is checked as a ServiceAccount (needs permission to create SubjectAccessReviews).
func (a *App) CanI(ctxName, ns, subject, verb, group, resource, name string) (*CanIResult, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(15 * time.Second)
	defer cancel()
	attrs := &authv1.ResourceAttributes{Namespace: ns, Verb: verb, Group: group, Resource: resource, Name: name}
	var st authv1.SubjectAccessReviewStatus
	if subject == "" {
		r, err := c.cs.AuthorizationV1().SelfSubjectAccessReviews().Create(ctx, &authv1.SelfSubjectAccessReview{
			Spec: authv1.SelfSubjectAccessReviewSpec{ResourceAttributes: attrs}}, metav1.CreateOptions{})
		if err != nil {
			return nil, err
		}
		st = r.Status
	} else {
		spec := authv1.SubjectAccessReviewSpec{ResourceAttributes: attrs, User: subject}
		if p := strings.Split(subject, ":"); len(p) == 4 && p[0] == "system" && p[1] == "serviceaccount" {
			spec.Groups = []string{"system:serviceaccounts", "system:serviceaccounts:" + p[2], "system:authenticated"}
		}
		r, err := c.cs.AuthorizationV1().SubjectAccessReviews().Create(ctx, &authv1.SubjectAccessReview{Spec: spec}, metav1.CreateOptions{})
		if err != nil {
			return nil, fmt.Errorf("%w (servono i permessi per creare SubjectAccessReview)", err)
		}
		st = r.Status
	}
	return &CanIResult{st.Allowed, st.Reason}, nil
}
