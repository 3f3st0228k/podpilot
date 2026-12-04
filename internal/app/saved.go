package app

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// ---- persistent port-forwards -----------------------------------------------------------

type SavedForward struct {
	ID        string `json:"id"`
	Cluster   string `json:"cluster"`
	Namespace string `json:"namespace"`
	Kind      string `json:"kind"` // pods | services
	Name      string `json:"name"`
	Local     int    `json:"local"`
	Remote    int    `json:"remote"`
}

type SavedForwardState struct {
	SavedForward
	Active bool `json:"active"`
}

func (a *App) isActive(s SavedForward) bool {
	a.smu.Lock()
	defer a.smu.Unlock()
	target := s.Name
	if s.Kind == "services" {
		target = "svc/" + s.Name
	}
	for _, f := range a.forwards {
		if f.info.Cluster == s.Cluster && f.info.Namespace == s.Namespace && f.info.Target == target && f.info.Local == s.Local && f.info.Remote == s.Remote {
			return true
		}
	}
	return false
}

func (a *App) SavedForwards() []SavedForwardState {
	out := []SavedForwardState{}
	for _, s := range loadCfg().Forwards {
		out = append(out, SavedForwardState{s, a.isActive(s)})
	}
	return out
}

// SaveForward remembers a forward (with a fixed local port) so PodPilot reopens it at start and after drops.
func (a *App) SaveForward(cluster, ns, kind, name string, local, remote int) error {
	if local <= 0 || remote <= 0 {
		return fmt.Errorf("servono una porta locale e una remota fisse")
	}
	c := loadCfg()
	for _, s := range c.Forwards {
		if s.Cluster == cluster && s.Namespace == ns && s.Kind == kind && s.Name == name && s.Local == local && s.Remote == remote {
			return nil
		}
	}
	c.Forwards = append(c.Forwards, SavedForward{a.nextID("sf"), cluster, ns, kind, name, local, remote})
	return saveCfg(c)
}

func (a *App) RemoveSavedForward(id string) error {
	c := loadCfg()
	keep := c.Forwards[:0]
	for _, s := range c.Forwards {
		if s.ID != id {
			keep = append(keep, s)
		} else {
			a.stopMatching(s)
		}
	}
	c.Forwards = keep
	return saveCfg(c)
}

func (a *App) stopMatching(s SavedForward) {
	a.smu.Lock()
	var ids []string
	target := s.Name
	if s.Kind == "services" {
		target = "svc/" + s.Name
	}
	for id, f := range a.forwards {
		if f.info.Cluster == s.Cluster && f.info.Namespace == s.Namespace && f.info.Target == target && f.info.Local == s.Local {
			ids = append(ids, id)
		}
	}
	a.smu.Unlock()
	for _, id := range ids {
		a.StopPortForward(id)
	}
}

// reconcileForwards starts every saved forward that is not running; failures wait 60 s before the next try.
func (a *App) reconcileForwards(retryAfter map[string]time.Time) {
	for _, s := range loadCfg().Forwards {
		if a.isActive(s) || time.Now().Before(retryAfter[s.ID]) {
			continue
		}
		if _, err := a.StartPortForward(s.Cluster, s.Namespace, s.Kind, s.Name, s.Local, s.Remote); err != nil {
			retryAfter[s.ID] = time.Now().Add(60 * time.Second)
		}
	}
}

func (a *App) superviseForwards(ctx context.Context) {
	retry := map[string]time.Time{}
	t := time.NewTicker(10 * time.Second)
	defer t.Stop()
	for {
		a.reconcileForwards(retry)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// ---- custom views (declarative "extensions") --------------------------------------------------

type ViewColumn struct {
	Title string `json:"title"`
	Path  string `json:"path"` // dotted field path, e.g. status.sync.status
}

type CustomView struct {
	Name    string       `json:"name"`
	Ref     string       `json:"ref"` // group/version/resource, as in the sidebar
	Columns []ViewColumn `json:"columns"`
}

func (a *App) CustomViews() []CustomView {
	v := loadCfg().Views
	if v == nil {
		v = []CustomView{}
	}
	return v
}

func (a *App) SaveCustomViews(vs []CustomView) error {
	for _, v := range vs {
		if strings.TrimSpace(v.Name) == "" || strings.Count(v.Ref, "/") < 1 {
			return fmt.Errorf("ogni vista ha bisogno di un nome e di un ref (es. argoproj.io/v1alpha1/applications)")
		}
	}
	c := loadCfg()
	c.Views = vs
	return saveCfg(c)
}

type CustomRow struct {
	Namespace string   `json:"namespace"`
	Name      string   `json:"name"`
	Cells     []string `json:"cells"`
}

// ListWithPaths lists a resource and extracts the given dotted field paths as strings.
func (a *App) ListWithPaths(cluster, ref, ns string, paths []string) ([]CustomRow, error) {
	c, err := a.client(cluster)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(20 * time.Second)
	defer cancel()
	l, err := c.dyn.Resource(parseRef(ref)).Namespace(ns).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	out := make([]CustomRow, 0, len(l.Items))
	for _, it := range l.Items {
		row := CustomRow{it.GetNamespace(), it.GetName(), make([]string, len(paths))}
		for i, p := range paths {
			v, ok, _ := unstructured.NestedFieldNoCopy(it.Object, strings.Split(p, ".")...)
			switch x := v.(type) {
			case nil:
			case string:
				row.Cells[i] = x
			case map[string]any, []any:
				b, _ := json.Marshal(x)
				row.Cells[i] = string(b)
			default:
				if ok {
					row.Cells[i] = fmt.Sprint(x)
				}
			}
		}
		out = append(out, row)
	}
	return out, nil
}

// ---- export / import ----------------------------------------------------------------------

type bundle struct {
	Version  int               `json:"version"`
	Hidden   []string          `json:"hidden"`
	Protect  map[string]string `json:"protect"`
	Forwards []SavedForward    `json:"forwards"`
	Views    []CustomView      `json:"views"`
	Client   string            `json:"client"` // browser-side preferences, favourites, saved filters (opaque JSON)
}

// exportBundle holds settings only: kubeconfig paths and credentials are machine specific and never exported.
func exportBundle(client string) ([]byte, error) {
	c := loadCfg()
	return json.MarshalIndent(bundle{1, c.Hidden, c.Protect, c.Forwards, c.Views, client}, "", "  ")
}

func importBundle(b []byte) (string, error) {
	var x bundle
	if err := json.Unmarshal(b, &x); err != nil || x.Version != 1 {
		return "", fmt.Errorf("file di configurazione non valido")
	}
	c := loadCfg()
	c.Hidden, c.Protect, c.Forwards, c.Views = x.Hidden, x.Protect, x.Forwards, x.Views
	return x.Client, saveCfg(c)
}

func (a *App) ExportBundle(client string) (string, error) {
	p, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{DefaultFilename: "podpilot-config.json"})
	if err != nil || p == "" {
		return "", err
	}
	b, err := exportBundle(client)
	if err != nil {
		return "", err
	}
	return p, os.WriteFile(p, b, 0o600)
}

// ImportBundle asks for a file, applies its backend settings and returns the browser-side part to restore.
func (a *App) ImportBundle() (string, error) {
	p, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: "Scegli un file di configurazione PodPilot"})
	if err != nil || p == "" {
		return "", err
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	return importBundle(b)
}
