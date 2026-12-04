package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/yaml"
)

// ---- ephemeral debug container ---------------------------------------------

// AddDebugContainer injects an ephemeral container (works on distroless pods) sharing the target's
// process namespace, waits until it runs and returns its name; open a shell on it with StartExec.
func (a *App) AddDebugContainer(ctxName, ns, pod, target, image string) (string, error) {
	if err := a.guard(ctxName); err != nil {
		return "", err
	}
	c, err := a.client(ctxName)
	if err != nil {
		return "", err
	}
	if image == "" {
		image = "busybox:1.36"
	}
	ctx, cancel := a.to(90 * time.Second)
	defer cancel()
	p, err := c.cs.CoreV1().Pods(ns).Get(ctx, pod, metav1.GetOptions{})
	if err != nil {
		return "", err
	}
	name := "dbg-" + strconv.FormatInt(time.Now().UnixNano()%1e6, 36)
	p.Spec.EphemeralContainers = append(p.Spec.EphemeralContainers, corev1.EphemeralContainer{
		EphemeralContainerCommon: corev1.EphemeralContainerCommon{
			Name: name, Image: image, Stdin: true, TTY: true, Command: []string{"sleep", "86400"},
			ImagePullPolicy: corev1.PullIfNotPresent,
		},
		TargetContainerName: target,
	})
	if _, err := c.cs.CoreV1().Pods(ns).UpdateEphemeralContainers(ctx, pod, p, metav1.UpdateOptions{}); err != nil {
		return "", fmt.Errorf("container di debug non consentito: %w", err)
	}
	for ctx.Err() == nil {
		time.Sleep(time.Second)
		p, err = c.cs.CoreV1().Pods(ns).Get(ctx, pod, metav1.GetOptions{})
		if err != nil {
			return "", err
		}
		for _, s := range p.Status.EphemeralContainerStatuses {
			if s.Name != name {
				continue
			}
			if s.State.Running != nil {
				return name, nil
			}
			if w := s.State.Waiting; w != nil && (w.Reason == "ErrImagePull" || w.Reason == "ImagePullBackOff") {
				return "", fmt.Errorf("immagine %s non scaricabile: %s", image, w.Message)
			}
		}
	}
	return "", fmt.Errorf("il container di debug non è partito entro 90 s")
}

// ---- CronJob logs -----------------------------------------------------------

// CronJobSelector returns a label selector matching the pods of the 5 latest Jobs of a CronJob.
func (a *App) CronJobSelector(ctxName, ns, name string) (string, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return "", err
	}
	ctx, cancel := a.to(15 * time.Second)
	defer cancel()
	jobs, err := c.cs.BatchV1().Jobs(ns).List(ctx, metav1.ListOptions{})
	if err != nil {
		return "", err
	}
	var mine []string
	items := jobs.Items
	sort.Slice(items, func(i, j int) bool { return items[i].CreationTimestamp.After(items[j].CreationTimestamp.Time) })
	for _, j := range items {
		for _, o := range j.OwnerReferences {
			if o.Kind == "CronJob" && o.Name == name && len(mine) < 5 {
				mine = append(mine, j.Name)
			}
		}
	}
	if len(mine) == 0 {
		return "", fmt.Errorf("il CronJob non ha ancora eseguito Job")
	}
	return "job-name in (" + strings.Join(mine, ",") + ")", nil
}

// ---- search across clusters --------------------------------------------------

type Hit struct {
	Cluster   string `json:"cluster"`
	Ref       string `json:"ref"`
	Kind      string `json:"kind"`
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Info      string `json:"info"`
}

// SearchFleet finds workloads, services and pods whose name contains q in every context (10 s each).
func (a *App) SearchFleet(q string) ([]Hit, error) {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return []Hit{}, nil
	}
	names, err := a.Contexts()
	if err != nil {
		return nil, err
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	out := []Hit{}
	for _, n := range names {
		wg.Add(1)
		go func() {
			defer wg.Done()
			hs := a.searchOne(n, q)
			mu.Lock()
			out = append(out, hs...)
			mu.Unlock()
		}()
	}
	wg.Wait()
	sort.Slice(out, func(i, j int) bool {
		if out[i].Cluster != out[j].Cluster {
			return out[i].Cluster < out[j].Cluster
		}
		return out[i].Kind+out[i].Name < out[j].Kind+out[j].Name
	})
	return out, nil
}

func (a *App) searchOne(name, q string) []Hit {
	c, err := a.client(name)
	if err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(a.ctx, 10*time.Second)
	defer cancel()
	var hs []Hit
	add := func(ref, kind, ns, n, info string) {
		if strings.Contains(strings.ToLower(n), q) && len(hs) < 100 {
			hs = append(hs, Hit{name, ref, kind, ns, n, info})
		}
	}
	if l, err := c.cs.CoreV1().Pods("").List(ctx, metav1.ListOptions{}); err == nil {
		for i := range l.Items {
			p := &l.Items[i]
			add("v1/pods", "Pod", p.Namespace, p.Name, podStatus(p)+" · "+p.Spec.NodeName)
		}
	}
	if l, err := c.cs.AppsV1().Deployments("").List(ctx, metav1.ListOptions{}); err == nil {
		for _, d := range l.Items {
			add("apps/v1/deployments", "Deployment", d.Namespace, d.Name, fmt.Sprintf("%d/%d", d.Status.ReadyReplicas, d.Status.Replicas))
		}
	}
	if l, err := c.cs.AppsV1().StatefulSets("").List(ctx, metav1.ListOptions{}); err == nil {
		for _, d := range l.Items {
			add("apps/v1/statefulsets", "StatefulSet", d.Namespace, d.Name, fmt.Sprintf("%d/%d", d.Status.ReadyReplicas, d.Status.Replicas))
		}
	}
	if l, err := c.cs.AppsV1().DaemonSets("").List(ctx, metav1.ListOptions{}); err == nil {
		for _, d := range l.Items {
			add("apps/v1/daemonsets", "DaemonSet", d.Namespace, d.Name, fmt.Sprintf("%d/%d", d.Status.NumberReady, d.Status.DesiredNumberScheduled))
		}
	}
	if l, err := c.cs.CoreV1().Services("").List(ctx, metav1.ListOptions{}); err == nil {
		for _, s := range l.Items {
			add("v1/services", "Service", s.Namespace, s.Name, string(s.Spec.Type)+" · "+s.Spec.ClusterIP)
		}
	}
	return hs
}

// ObjectForCompare returns the YAML of an object without fields that always differ between clusters.
func (a *App) ObjectForCompare(ctxName, ref, ns, name string) (string, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return "", err
	}
	ctx, cancel := a.to(20 * time.Second)
	defer cancel()
	u, err := c.dyn.Resource(parseRef(ref)).Namespace(ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return "", err
	}
	for _, f := range [][]string{{"status"}, {"metadata", "managedFields"}, {"metadata", "uid"}, {"metadata", "resourceVersion"},
		{"metadata", "creationTimestamp"}, {"metadata", "generation"}, {"metadata", "selfLink"}, {"metadata", "ownerReferences"},
		{"metadata", "annotations", "deployment.kubernetes.io/revision"}, {"metadata", "annotations", "kubectl.kubernetes.io/last-applied-configuration"}} {
		unstructured.RemoveNestedField(u.Object, f...)
	}
	j, err := json.Marshal(u.Object)
	if err != nil {
		return "", err
	}
	y, err := yaml.JSONToYAML(j)
	return string(y), err
}

// ---- extra windows ------------------------------------------------------------

// StartLink is the podpilot:// link the app was launched with (OS URL handler), or "".
func (a *App) StartLink() string {
	for _, x := range os.Args[1:] {
		if strings.HasPrefix(x, "podpilot://") {
			return x
		}
	}
	return ""
}

// StartContext is the context passed with --context (used by NewWindow), or "".
func (a *App) StartContext() string {
	for i, x := range os.Args {
		if x == "--context" && i+1 < len(os.Args) {
			return os.Args[i+1]
		}
	}
	return ""
}

// NewWindow starts another PodPilot process, so two clusters can be used side by side.
func (a *App) NewWindow(cluster string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	args := []string{}
	if cluster != "" {
		args = append(args, "--context", cluster)
	}
	cmd := exec.Command(exe, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// ---- updates and notifications ------------------------------------------------

type UpdateInfo struct {
	Latest string `json:"latest"`
	URL    string `json:"url"`
	Newer  bool   `json:"newer"`
}

// CheckUpdate asks GitHub for the latest release. It sends nothing about the user or their clusters.
func (a *App) CheckUpdate() (*UpdateInfo, error) {
	ctx, cancel := a.to(10 * time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/repos/3f3st0228k/podpilot/releases/latest", nil)
	req.Header.Set("User-Agent", "podpilot-update-check")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("nessuna release pubblicata sul repository")
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub ha risposto %s", resp.Status)
	}
	var r struct {
		Tag string `json:"tag_name"`
		URL string `json:"html_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, err
	}
	return &UpdateInfo{r.Tag, r.URL, versionLess(version, r.Tag)}, nil
}

// versionLess compares dotted numeric versions ("v1.2.3"); non-numeric parts count as 0.
func versionLess(a, b string) bool {
	pa, pb := strings.Split(strings.TrimPrefix(a, "v"), "."), strings.Split(strings.TrimPrefix(b, "v"), ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(pb[i])
		}
		if x != y {
			return x < y
		}
	}
	return false
}

// Notify shows a desktop notification (Linux: notify-send, macOS: osascript; Windows is not supported yet).
func (a *App) Notify(title, body string) {
	switch runtime.GOOS {
	case "linux":
		if bin, err := exec.LookPath("notify-send"); err == nil {
			_ = exec.Command(bin, "-a", "PodPilot", title, body).Run()
		}
	case "darwin":
		clean := strings.NewReplacer(`"`, "", `\`, "").Replace
		_ = exec.Command("osascript", "-e", fmt.Sprintf(`display notification "%s" with title "%s"`, clean(body), clean(title))).Run()
	}
}
