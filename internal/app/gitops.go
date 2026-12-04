package app

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// GitOps shows Argo CD Applications and Flux Kustomizations/HelmReleases/GitRepositories, if their CRDs exist.

type GitOpsItem struct {
	System    string `json:"system"` // argocd | flux
	Kind      string `json:"kind"`
	Ref       string `json:"ref"`
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Sync      string `json:"sync"`   // Synced | OutOfSync | Ready | Failed | Reconciling ...
	Health    string `json:"health"` // Healthy | Degraded | Progressing ... (Flux: same as Sync)
	Revision  string `json:"revision"`
	Source    string `json:"source"`
	Message   string `json:"message"`
	Suspended bool   `json:"suspended"`
}

type gitopsKind struct {
	system, kind string
	gvrs         []schema.GroupVersionResource // candidates, newest first
}

func gv(g, r string, vs ...string) (out []schema.GroupVersionResource) {
	for _, v := range vs {
		out = append(out, schema.GroupVersionResource{Group: g, Version: v, Resource: r})
	}
	return
}

var gitopsKinds = []gitopsKind{
	{"argocd", "Application", gv("argoproj.io", "applications", "v1alpha1")},
	{"flux", "Kustomization", gv("kustomize.toolkit.fluxcd.io", "kustomizations", "v1", "v1beta2")},
	{"flux", "HelmRelease", gv("helm.toolkit.fluxcd.io", "helmreleases", "v2", "v2beta2", "v2beta1")},
	{"flux", "GitRepository", gv("source.toolkit.fluxcd.io", "gitrepositories", "v1", "v1beta2")},
}

func str(o map[string]any, path ...string) string {
	s, _, _ := unstructured.NestedString(o, path...)
	return s
}

func readyCondition(o map[string]any) (state, msg string) {
	conds, _, _ := unstructured.NestedSlice(o, "status", "conditions")
	for _, c := range conds {
		if m, ok := c.(map[string]any); ok && m["type"] == "Ready" {
			msg, _ = m["message"].(string)
			switch m["status"] {
			case "True":
				return "Ready", msg
			case "False":
				return "Failed", msg
			}
		}
	}
	return "Reconciling", msg
}

func short(rev string) string {
	if i := strings.LastIndex(rev, ":"); i >= 0 { // flux "main@sha1:abcdef..."
		rev = rev[i+1:]
	}
	if len(rev) > 10 {
		return rev[:10]
	}
	return rev
}

func (a *App) GitOps(ctxName string) ([]GitOpsItem, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
	defer cancel()
	out := []GitOpsItem{}
	for _, k := range gitopsKinds {
		for _, g := range k.gvrs {
			l, err := c.dyn.Resource(g).List(ctx, metav1.ListOptions{})
			if err != nil {
				continue // CRD not installed (or other version)
			}
			ref := g.Group + "/" + g.Version + "/" + g.Resource
			for _, it := range l.Items {
				o := it.Object
				x := GitOpsItem{System: k.system, Kind: k.kind, Ref: ref, Namespace: it.GetNamespace(), Name: it.GetName()}
				if k.system == "argocd" {
					x.Sync, x.Health = str(o, "status", "sync", "status"), str(o, "status", "health", "status")
					x.Revision = short(str(o, "status", "sync", "revision"))
					x.Source = str(o, "spec", "source", "repoURL")
					if p := str(o, "spec", "source", "path"); p != "" {
						x.Source += " · " + p
					}
					x.Message = str(o, "status", "operationState", "message")
				} else {
					x.Sync, x.Message = readyCondition(o)
					x.Health = x.Sync
					x.Revision = short(str(o, "status", "lastAppliedRevision"))
					if x.Revision == "" {
						x.Revision = short(str(o, "status", "artifact", "revision"))
					}
					x.Source = str(o, "spec", "url")
					if x.Source == "" {
						x.Source = str(o, "spec", "sourceRef", "kind") + "/" + str(o, "spec", "sourceRef", "name")
					}
					x.Suspended, _, _ = unstructured.NestedBool(o, "spec", "suspend")
				}
				out = append(out, x)
			}
			break
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].System+out[i].Kind+out[i].Namespace+out[i].Name < out[j].System+out[j].Kind+out[j].Namespace+out[j].Name
	})
	return out, nil
}

// GitOpsAction: refresh (re-read Git), sync (Argo: apply now), reconcile (Flux), suspend / resume (Flux).
func (a *App) GitOpsAction(ctxName, system, ref, ns, name, action string) error {
	if err := a.guard(ctxName); err != nil {
		return err
	}
	now := time.Now().Format(time.RFC3339Nano)
	var body string
	switch {
	case system == "argocd" && action == "refresh":
		body = `{"metadata":{"annotations":{"argocd.argoproj.io/refresh":"normal"}}}`
	case system == "argocd" && action == "sync":
		body = `{"operation":{"initiatedBy":{"username":"podpilot"},"sync":{"prune":false}}}`
	case system == "flux" && (action == "reconcile" || action == "refresh" || action == "sync"):
		body = fmt.Sprintf(`{"metadata":{"annotations":{"reconcile.fluxcd.io/requestedAt":%q}}}`, now)
	case system == "flux" && action == "suspend":
		body = `{"spec":{"suspend":true}}`
	case system == "flux" && action == "resume":
		body = `{"spec":{"suspend":false}}`
	default:
		return fmt.Errorf("azione %q non disponibile per %s", action, system)
	}
	return a.patch(ctxName, ref, ns, name, "", body)
}
