package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/yaml"
)

// ---- per-cluster protection ---------------------------------------------------------

func (a *App) Protections() map[string]string {
	p := loadCfg().Protect
	if p == nil {
		p = map[string]string{}
	}
	return p
}

// SetProtection sets "" (normal), "confirm" (the UI asks to type the cluster name for destructive actions) or "readonly" (writes are refused).
func (a *App) SetProtection(cluster, mode string) error {
	if mode != "" && mode != "confirm" && mode != "readonly" {
		return fmt.Errorf("protezione sconosciuta: %q", mode)
	}
	c := loadCfg()
	if c.Protect == nil {
		c.Protect = map[string]string{}
	}
	if mode == "" {
		delete(c.Protect, cluster)
	} else {
		c.Protect[cluster] = mode
	}
	return saveCfg(c)
}

// guard refuses every write on a read-only cluster.
func (a *App) guard(cluster string) error {
	if loadCfg().Protect[cluster] == "readonly" {
		return fmt.Errorf("«%s» è in sola lettura: cambia la protezione in Impostazioni → Kubeconfig per modificarlo", cluster)
	}
	return nil
}

// ---- change journal -------------------------------------------------------------------

type Change struct {
	ID        string `json:"id"`
	Time      int64  `json:"time"`
	Cluster   string `json:"cluster"`
	Action    string `json:"action"` // update | delete | scale | cordon | apply | restart
	Ref       string `json:"ref"`
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Before    string `json:"before"`
	After     string `json:"after"`
	Undone    bool   `json:"undone"`
}

var jmu sync.Mutex

func journalPath() string {
	d, _ := os.UserConfigDir()
	return filepath.Join(d, "podpilot", "history.json")
}

func readJournal() (out []Change) {
	if b, err := os.ReadFile(journalPath()); err == nil {
		_ = json.Unmarshal(b, &out)
	}
	return
}

func writeJournal(l []Change) {
	_ = os.MkdirAll(filepath.Dir(journalPath()), 0o700)
	b, _ := json.Marshal(l)
	_ = os.WriteFile(journalPath(), b, 0o600) // holds object YAML (may include Secret data): owner only
}

func (a *App) record(c Change) {
	jmu.Lock()
	defer jmu.Unlock()
	c.ID = a.nextID("chg")
	c.Time = time.Now().Unix()
	l := append(readJournal(), c)
	if len(l) > 200 {
		l = l[len(l)-200:]
	}
	writeJournal(l)
}

// History lists the changes PodPilot made on a cluster, newest first.
func (a *App) History(cluster string) []Change {
	jmu.Lock()
	defer jmu.Unlock()
	out := []Change{}
	l := readJournal()
	for i := len(l) - 1; i >= 0; i-- {
		if l[i].Cluster == cluster {
			out = append(out, l[i])
		}
	}
	return out
}

func (a *App) objectYAML(ctxName, ref, ns, name string) string {
	if o, err := a.GetObject(ctxName, ref, ns, name); err == nil {
		return o.YAML
	}
	return ""
}

func (a *App) UpdateObject(ctxName, ref, ns, yamlText string) error {
	if err := a.guard(ctxName); err != nil {
		return err
	}
	var m struct{ Metadata struct{ Name string } }
	_ = yaml.Unmarshal([]byte(yamlText), &m)
	before := a.objectYAML(ctxName, ref, ns, m.Metadata.Name)
	if err := a.updateObject(ctxName, ref, ns, yamlText); err != nil {
		return err
	}
	a.record(Change{Cluster: ctxName, Action: "update", Ref: ref, Namespace: ns, Name: m.Metadata.Name, Before: before, After: yamlText})
	return nil
}

func (a *App) DeleteObject(ctxName, ref, ns, name string) error {
	if err := a.guard(ctxName); err != nil {
		return err
	}
	before := a.objectYAML(ctxName, ref, ns, name)
	if err := a.deleteObject(ctxName, ref, ns, name); err != nil {
		return err
	}
	a.record(Change{Cluster: ctxName, Action: "delete", Ref: ref, Namespace: ns, Name: name, Before: before})
	return nil
}

func (a *App) replicasOf(ctxName, ref, ns, name string) string {
	o, err := a.GetObject(ctxName, ref, ns, name)
	if err != nil {
		return ""
	}
	var m struct{ Spec struct{ Replicas *int } }
	_ = json.Unmarshal([]byte(o.JSON), &m)
	if m.Spec.Replicas == nil {
		return ""
	}
	return fmt.Sprint(*m.Spec.Replicas)
}

func (a *App) Scale(ctxName, ref, ns, name string, replicas int) error {
	if err := a.guard(ctxName); err != nil {
		return err
	}
	before := a.replicasOf(ctxName, ref, ns, name)
	if err := a.scale(ctxName, ref, ns, name, replicas); err != nil {
		return err
	}
	a.record(Change{Cluster: ctxName, Action: "scale", Ref: ref, Namespace: ns, Name: name, Before: before, After: fmt.Sprint(replicas)})
	return nil
}

func (a *App) Cordon(ctxName, node string, on bool) error {
	if err := a.guard(ctxName); err != nil {
		return err
	}
	if err := a.cordon(ctxName, node, on); err != nil {
		return err
	}
	a.record(Change{Cluster: ctxName, Action: "cordon", Ref: "v1/nodes", Name: node, Before: fmt.Sprint(!on), After: fmt.Sprint(on)})
	return nil
}

// UndoChange reverts a journal entry: update → previous YAML, delete → recreated, scale → previous replicas, cordon → previous state.
func (a *App) UndoChange(id string) error {
	jmu.Lock()
	l := readJournal()
	jmu.Unlock()
	var ch *Change
	for i := range l {
		if l[i].ID == id {
			ch = &l[i]
		}
	}
	if ch == nil {
		return fmt.Errorf("modifica non trovata")
	}
	if ch.Undone {
		return fmt.Errorf("già annullata")
	}
	if err := a.guard(ch.Cluster); err != nil {
		return err
	}
	var err error
	switch ch.Action {
	case "update":
		if ch.Before == "" {
			return fmt.Errorf("lo stato precedente non è stato registrato")
		}
		err = a.restoreYAML(ch)
	case "delete":
		if ch.Before == "" {
			return fmt.Errorf("lo stato precedente non è stato registrato")
		}
		err = a.recreate(ch)
	case "scale":
		var n int
		if _, e := fmt.Sscan(ch.Before, &n); e != nil {
			return fmt.Errorf("repliche precedenti sconosciute")
		}
		err = a.scale(ch.Cluster, ch.Ref, ch.Namespace, ch.Name, n)
	case "cordon":
		err = a.cordon(ch.Cluster, ch.Name, ch.Before == "true")
	default:
		return fmt.Errorf("questa azione non si può annullare")
	}
	if err != nil {
		return err
	}
	jmu.Lock()
	defer jmu.Unlock()
	l = readJournal()
	for i := range l {
		if l[i].ID == id {
			l[i].Undone = true
		}
	}
	writeJournal(l)
	return nil
}

// restoreYAML writes the previous YAML back using the live resourceVersion, so the update is not rejected as a conflict.
func (a *App) restoreYAML(ch *Change) error {
	cur, err := a.GetObject(ch.Cluster, ch.Ref, ch.Namespace, ch.Name)
	if err != nil {
		return err
	}
	var live, old map[string]any
	if err := json.Unmarshal([]byte(cur.JSON), &live); err != nil {
		return err
	}
	j, err := yaml.YAMLToJSON([]byte(ch.Before))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(j, &old); err != nil {
		return err
	}
	if rv, ok, _ := unstructured.NestedString(live, "metadata", "resourceVersion"); ok {
		_ = unstructured.SetNestedField(old, rv, "metadata", "resourceVersion")
	}
	b, _ := yaml.Marshal(old)
	return a.updateObject(ch.Cluster, ch.Ref, ch.Namespace, string(b))
}

// recreate creates a deleted object again from its saved YAML, dropping server-assigned fields.
func (a *App) recreate(ch *Change) error {
	c, err := a.client(ch.Cluster)
	if err != nil {
		return err
	}
	j, err := yaml.YAMLToJSON([]byte(ch.Before))
	if err != nil {
		return err
	}
	u := &unstructured.Unstructured{}
	if err := u.UnmarshalJSON(j); err != nil {
		return err
	}
	for _, f := range [][]string{{"status"}, {"metadata", "resourceVersion"}, {"metadata", "uid"}, {"metadata", "creationTimestamp"},
		{"metadata", "generation"}, {"metadata", "selfLink"}, {"metadata", "deletionTimestamp"}, {"metadata", "ownerReferences"}} {
		unstructured.RemoveNestedField(u.Object, f...)
	}
	ctx, cancel := a.to(20 * time.Second)
	defer cancel()
	_, err = c.dyn.Resource(parseRef(ch.Ref)).Namespace(ch.Namespace).Create(ctx, u, metav1.CreateOptions{FieldManager: "podpilot"})
	return err
}
