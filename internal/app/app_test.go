package app

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// End-to-end test against a real cluster: PODPILOT_E2E=<kubeconfig path> go test -tags webkit2_41 -run E2E -v
// Optional PODPILOT_METRICS_YAML=<metrics-server manifest> to also check the CPU/Memory columns.
func TestE2E(t *testing.T) {
	kc := os.Getenv("PODPILOT_E2E")
	if kc == "" {
		t.Skip("set PODPILOT_E2E to a kubeconfig path")
	}
	t.Setenv("KUBECONFIG", kc)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	a := NewApp()
	a.ctx = context.Background()
	var mu sync.Mutex
	events := map[string][]any{}
	a.emit = func(ev string, data ...any) { mu.Lock(); events[ev] = append(events[ev], data...); mu.Unlock() }
	last := func(ev string) any {
		mu.Lock()
		defer mu.Unlock()
		e := events[ev]
		if len(e) == 0 {
			return nil
		}
		return e[len(e)-1]
	}
	must := func(err error, what string) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
	}
	eventually := func(what string, d time.Duration, f func() bool) {
		t.Helper()
		for end := time.Now().Add(d); time.Now().Before(end); time.Sleep(500 * time.Millisecond) {
			if f() {
				return
			}
		}
		t.Fatalf("timeout: %s", what)
	}

	ctxs, err := a.Contexts()
	must(err, "Contexts")
	cl := ctxs[0]
	info, err := a.Connect(cl)
	must(err, "Connect")
	if len(info.Kinds) < 30 {
		t.Fatalf("too few kinds discovered: %d", len(info.Kinds))
	}
	t.Logf("cluster %s %s, %d kinds", cl, info.Version, len(info.Kinds))
	nss, err := a.Namespaces(cl)
	must(err, "Namespaces")
	t.Logf("namespaces: %v", nss)

	if y := os.Getenv("PODPILOT_METRICS_YAML"); y != "" {
		b, _ := os.ReadFile(y)
		_, err := a.ApplyManifest(cl, string(b), "")
		must(err, "apply metrics-server")
	}

	manifest := `
apiVersion: v1
kind: Namespace
metadata: {name: pp-e2e}
---
apiVersion: apps/v1
kind: Deployment
metadata: {name: web, namespace: pp-e2e}
spec:
  replicas: 2
  selector: {matchLabels: {app: web}}
  template:
    metadata: {labels: {app: web}}
    spec:
      containers:
        - name: nginx
          image: nginx:alpine
          ports: [{containerPort: 80}]
---
apiVersion: v1
kind: Service
metadata: {name: web, namespace: pp-e2e}
spec:
  selector: {app: web}
  ports: [{port: 80}]
`
	eventually("previous pp-e2e namespace gone", 90*time.Second, func() bool {
		nss, _ := a.Namespaces(cl)
		for _, n := range nss {
			if n == "pp-e2e" {
				return false
			}
		}
		return true
	})
	res, err := a.ApplyManifest(cl, manifest, "")
	must(err, "ApplyManifest")
	if len(res) != 3 {
		t.Fatalf("applied %v", res)
	}
	t.Cleanup(func() { _ = a.DeleteObject(cl, "v1/namespaces", "", "pp-e2e") })

	// live table for pods
	must(a.WatchResource(cl, "v1/pods", "pp-e2e"), "WatchResource")
	var td *TableData
	eventually("2 running pods in table", 150*time.Second, func() bool {
		ev, _ := last("table").(map[string]any)
		if ev == nil {
			return false
		}
		td, _ = ev["table"].(*TableData)
		if td == nil || len(td.Rows) != 2 {
			return false
		}
		st := -1
		for i, c := range td.Columns {
			if c.Name == "Status" {
				st = i
			}
		}
		return st >= 0 && td.Rows[0].Cells[st] == "Running" && td.Rows[1].Cells[st] == "Running"
	})
	t.Logf("pod columns: %v first row: %v", td.Columns, td.Rows[0].Cells)
	pod := td.Rows[0].Name

	// generic table works for CRDs too
	if _, err := a.table2(cl, "apiextensions.k8s.io/v1/customresourcedefinitions"); err != nil {
		t.Errorf("CRD table: %v", err)
	}

	// object, update, events, related pods
	o, err := a.GetObject(cl, "apps/v1/deployments", "pp-e2e", "web")
	must(err, "GetObject")
	if !strings.Contains(o.YAML, "kind: Deployment") || strings.Contains(o.YAML, "managedFields") {
		t.Fatalf("bad yaml:\n%s", o.YAML)
	}
	must(a.UpdateObject(cl, "apps/v1/deployments", "pp-e2e", strings.Replace(o.YAML, "replicas: 2", "replicas: 3", 1)), "UpdateObject")
	must(a.Scale(cl, "apps/v1/deployments", "pp-e2e", "web", 2), "Scale")
	must(a.RolloutRestart(cl, "apps/v1/deployments", "pp-e2e", "web"), "RolloutRestart")
	eventually("rollout settled on 2 ready pods", 150*time.Second, func() bool {
		pb, err := a.PodsBySelector(cl, "pp-e2e", "app=web")
		if err != nil || len(pb) != 2 {
			return false
		}
		for _, p := range pb {
			if p.Status != "Running" || p.Ready != "1/1" {
				return false
			}
		}
		return true
	})
	eventually("events for the deployment", 30*time.Second, func() bool {
		ev, err := a.ObjectEvents(cl, "pp-e2e", "Deployment", "web")
		return err == nil && len(ev) > 0
	})
	// newest ready pod: older ones may still be shutting down after the rollout
	pb, _ := a.PodsBySelector(cl, "pp-e2e", "app=web")
	var newest int64
	for _, p := range pb {
		if p.Status == "Running" && p.Ready == "1/1" && p.Created >= newest {
			pod, newest = p.Name, p.Created
		}
	}

	// review of an edit: dry-run diff must show only the intended change
	o2, err := a.GetObject(cl, "apps/v1/deployments", "pp-e2e", "web")
	must(err, "GetObject for diff")
	dp, err := a.DiffPreview(cl, "apps/v1/deployments", "pp-e2e", strings.Replace(o2.YAML, "replicas: 2", "replicas: 4", 1))
	must(err, "DiffPreview")
	if !strings.Contains(dp.Before, "replicas: 2") || !strings.Contains(dp.After, "replicas: 4") {
		t.Fatalf("diff does not show the change")
	}
	if live, _ := a.GetObject(cl, "apps/v1/deployments", "pp-e2e", "web"); !strings.Contains(live.YAML, "replicas: 2") {
		t.Fatal("dry-run modified the live object")
	}

	// rollout history and undo: change the image, then go back
	must(a.UpdateObject(cl, "apps/v1/deployments", "pp-e2e", strings.Replace(o2.YAML, "nginx:alpine", "nginx:stable-alpine", 1)), "image change")
	eventually("2 revisions", 30*time.Second, func() bool {
		h, err := a.RolloutHistory(cl, "pp-e2e", "web")
		return err == nil && len(h) >= 2 && h[0].Current
	})
	hist, _ := a.RolloutHistory(cl, "pp-e2e", "web")
	t.Logf("revisions: %+v", hist)
	var old int64
	for _, h := range hist {
		if len(h.Images) > 0 && h.Images[0] == "nginx:alpine" {
			old = h.Revision
		}
	}
	if old == 0 {
		t.Fatal("old revision not found")
	}
	must(a.RolloutUndo(cl, "pp-e2e", "web", old), "RolloutUndo")
	eventually("undo restores the old image", 30*time.Second, func() bool {
		x, err := a.GetObject(cl, "apps/v1/deployments", "pp-e2e", "web")
		return err == nil && strings.Contains(x.YAML, "image: nginx:alpine\n")
	})
	eventually("rollout settled again", 150*time.Second, func() bool {
		pb, err := a.PodsBySelector(cl, "pp-e2e", "app=web")
		if err != nil || len(pb) != 2 {
			return false
		}
		for _, p := range pb {
			if p.Status != "Running" || p.Ready != "1/1" {
				return false
			}
		}
		return true
	})

	// Helm: fabricate a release secret in Helm's own storage format and read it back
	rel, _ := json.Marshal(map[string]any{
		"name": "demo", "version": 3, "namespace": "pp-e2e",
		"info":   map[string]any{"status": "deployed", "last_deployed": time.Now().Format(time.RFC3339), "notes": "hello notes"},
		"chart":  map[string]any{"metadata": map[string]any{"name": "podinfo", "version": "6.5.0", "appVersion": "6.5.0"}},
		"config": map[string]any{"replicaCount": 2}, "manifest": "kind: Service\n",
	})
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	zw.Write(rel)
	zw.Close()
	enc := base64.StdEncoding.EncodeToString(gz.Bytes())
	_, err = a.ApplyManifest(cl, fmt.Sprintf(`apiVersion: v1
kind: Secret
type: helm.sh/release.v1
metadata:
  name: sh.helm.release.v1.demo.v3
  namespace: pp-e2e
  labels: {owner: helm, name: demo, version: "3", status: deployed}
stringData:
  release: %s
`, enc), "")
	must(err, "create helm secret")
	rels, err := a.HelmReleases(cl, "pp-e2e")
	must(err, "HelmReleases")
	if len(rels) != 1 || rels[0].Chart != "podinfo" || rels[0].Status != "deployed" || rels[0].Revision != 3 {
		t.Fatalf("helm releases: %+v", rels)
	}
	hd, err := a.HelmDetail(cl, "pp-e2e", "demo")
	must(err, "HelmDetail")
	if !strings.Contains(hd.Values, "replicaCount: 2") || hd.Notes != "hello notes" || len(hd.History) != 1 {
		t.Fatalf("helm detail: %+v", hd)
	}

	// the rollouts above replaced the pods: pick the newest ready one again
	pb, _ = a.PodsBySelector(cl, "pp-e2e", "app=web")
	newest = 0
	for _, p := range pb {
		if p.Status == "Running" && p.Ready == "1/1" && p.Created >= newest {
			pod, newest = p.Name, p.Created
		}
	}

	// topology: ingress -> service -> pods <- deployment, pods -> node
	_, err = a.ApplyManifest(cl, `apiVersion: networking.k8s.io/v1
kind: Ingress
metadata: {name: web, namespace: pp-e2e}
spec:
  rules:
    - http:
        paths:
          - {path: /, pathType: Prefix, backend: {service: {name: web, port: {number: 80}}}}
`, "")
	must(err, "apply ingress")
	g, err := a.Topology(cl, "pp-e2e")
	must(err, "Topology")
	has := map[GEdge]bool{}
	for _, e := range g.Edges {
		has[e] = true
	}
	podID := nid("pod", "pp-e2e", pod)
	for _, e := range []GEdge{
		{nid("ingress", "pp-e2e", "web"), nid("service", "pp-e2e", "web"), "routes"},
		{nid("service", "pp-e2e", "web"), podID, "selects"},
		{nid("deployment", "pp-e2e", "web"), podID, "owns"},
	} {
		if !has[e] {
			t.Fatalf("topology misses edge %+v\nnodes=%d edges=%+v", e, len(g.Nodes), g.Edges)
		}
	}
	runsOn := false
	for _, e := range g.Edges {
		if e.From == podID && e.Type == "runs-on" {
			runsOn = true
		}
	}
	if !runsOn {
		t.Fatal("pod -> node edge missing")
	}
	t.Logf("topology: %d nodes, %d edges", len(g.Nodes), len(g.Edges))

	// details and problems: a service that selects nothing, a pod that mounts a ConfigMap that does not exist,
	// an owner the app does not know, an ingress that points to a missing service
	_, err = a.ApplyManifest(cl, `apiVersion: v1
kind: Service
metadata: {name: orphan-svc, namespace: pp-e2e}
spec: {selector: {app: nobody-has-this}, ports: [{port: 80}]}
---
apiVersion: v1
kind: Pod
metadata:
  name: topo-ghost
  namespace: pp-e2e
  ownerReferences: [{apiVersion: example.com/v1, kind: Widget, name: w1, uid: 11111111-1111-1111-1111-111111111111, controller: true}]
spec:
  containers: [{name: c, image: "busybox:1.36", command: [sleep, "60"]}]
  volumes: [{name: v, configMap: {name: ghost-cm}}]
---
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata: {name: dangling, namespace: pp-e2e}
spec:
  rules:
    - http:
        paths:
          - {path: /, pathType: Prefix, backend: {service: {name: no-such-svc, port: {number: 80}}}}
`, "")
	must(err, "apply topology fixtures")
	g, err = a.Topology(cl, "pp-e2e")
	must(err, "Topology 2")
	byID := map[string]GNode{}
	for _, n := range g.Nodes {
		byID[n.ID] = n
	}
	if n := byID[nid("service", "pp-e2e", "orphan-svc")]; n.Issue == "" || n.Status != "Warning" {
		t.Fatalf("orphan service not flagged: %+v", n)
	}
	if n := byID[nid("configmap", "pp-e2e", "ghost-cm")]; n.Status != "Missing" {
		t.Fatalf("missing configmap not flagged: %+v", n)
	}
	if n := byID[nid("owner", "pp-e2e", "Widget/w1")]; n.Detail != "Widget" {
		t.Fatalf("unknown owner not drawn: %+v", n)
	}
	if n := byID[nid("service", "pp-e2e", "no-such-svc")]; n.Status != "Missing" {
		t.Fatalf("dangling ingress backend not flagged: %+v", n)
	}
	if n := byID[nid("deployment", "pp-e2e", "web")]; n.Detail == "" {
		t.Fatalf("deployment without detail: %+v", n)
	}
	if n := byID[nid("serviceaccount", "pp-e2e", "default")]; n.ID == "" {
		t.Fatal("service account node missing")
	}
	ids := map[string]bool{}
	for _, n := range g.Nodes {
		if ids[n.ID] {
			t.Fatalf("duplicate node %s", n.ID)
		}
		ids[n.ID] = true
	}
	for _, e := range g.Edges {
		if !ids[e.From] || !ids[e.To] {
			t.Fatalf("dangling edge %+v", e)
		}
	}
	for _, f := range []struct{ ref, name string }{{"v1/pods", "topo-ghost"}, {"v1/services", "orphan-svc"}, {"networking.k8s.io/v1/ingresses", "dangling"}} {
		must(a.deleteObject(cl, f.ref, "pp-e2e", f.name), "cleanup "+f.name)
	}

	// fleet: every context checked in parallel
	fl, err := a.Fleet()
	must(err, "Fleet")
	if len(fl) != 1 || fl[0].Error != "" || fl[0].NodesReady != 2 || fl[0].Pods < 10 {
		t.Fatalf("fleet: %+v", fl)
	}
	t.Logf("fleet: %s %s nodes %d/%d pods %d bad %d warnings %d", fl[0].Name, fl[0].Version, fl[0].NodesReady, fl[0].Nodes, fl[0].Pods, fl[0].PodsBad, fl[0].Warnings)

	// row labels (used by the advanced filters)
	if td2, err := a.table2(cl, "v1/nodes"); err != nil || len(td2.Rows) == 0 || td2.Rows[0].Labels["kubernetes.io/os"] != "linux" {
		t.Fatalf("row labels missing: %v", err)
	}

	// usage history from the background sampler
	sampleEvery = 2 * time.Second
	_, err = a.Connect(cl) // restarts the sampler with the short interval
	must(err, "Connect again")
	eventually("metrics history", 150*time.Second, func() bool {
		m := a.Metrics(cl)
		if !m.Available || len(m.TopCPU) == 0 {
			return false
		}
		for _, s := range m.Nodes {
			if len(s) >= 3 {
				return true
			}
		}
		return false
	})
	m := a.Metrics(cl)
	t.Logf("metrics: nodes=%d topCPU[0]=%+v", len(m.Nodes), m.TopCPU[0])
	if len(a.PodMetrics(cl, m.TopCPU[0].Namespace, m.TopCPU[0].Name)) == 0 {
		t.Fatal("no pod history")
	}
	pt, err := a.table2(cl, "v1/pods")
	must(err, "pods table")
	ci, ni := -1, -1
	for i, c := range pt.Columns {
		if c.Name == "Containers" {
			ci = i
		}
		if c.Name == "Node" && c.Priority == 0 {
			ni = i
		}
	}
	if ci < 0 || ni < 0 || len(pt.Rows) == 0 || !strings.Contains(pt.Rows[0].Cells[ci], "/") {
		t.Fatalf("containers/node columns missing: ci=%d ni=%d", ci, ni)
	}
	ov, err := a.Overview(cl)
	must(err, "Overview")
	if len(ov.PodList) == 0 || ov.PodList[0].Node == "" {
		t.Fatal("overview pod list empty")
	}
	nr, err := a.NodeResources(cl)
	must(err, "NodeResources")
	for _, n := range nr {
		t.Logf("node %s: %+v", n.Name, n)
		if n.AllocCPU <= 0 || n.AllocMem <= 0 || n.AllocPods <= 0 || n.Pods == 0 || n.UseCPU < 0 || n.UseMem < 0 {
			t.Fatalf("incomplete node resources: %+v", n)
		}
	}
	if a.HelmAvailable() {
		t.Log("helm CLI found: HelmRollback/HelmUninstall available (not exercised here)")
	}

	// logs: single + multi-pod
	id, err := a.StreamLogs(cl, "pp-e2e", pod, "nginx", 50, false, false, true)
	must(err, "StreamLogs")
	eventually("log lines", 20*time.Second, func() bool { return len(events["log:"+id]) > 0 })
	mid, err := a.StreamLogsBySelector(cl, "pp-e2e", "app=web", 20, false, false)
	must(err, "StreamLogsBySelector")
	eventually("merged logs prefixed", 20*time.Second, func() bool {
		mu.Lock()
		defer mu.Unlock()
		for _, e := range events["log:"+mid] {
			if m, ok := e.(map[string]any); ok {
				if l, ok := m["lines"].([]string); ok && len(l) > 0 && strings.HasPrefix(l[0], "[web-") {
					return true
				}
			}
		}
		return false
	})

	// follow + selector: a pod created afterwards must join the stream
	fid, err := a.StreamLogsBySelector(cl, "pp-e2e", "app=web", 1, true, false)
	must(err, "StreamLogsBySelector follow")
	_, err = a.ApplyManifest(cl, `apiVersion: v1
kind: Pod
metadata: {name: late-web, namespace: pp-e2e, labels: {app: web}}
spec:
  containers:
  - {name: c, image: busybox:1.36, command: [sh, -c, "echo late-pod-line; sleep 3600"]}
`, "")
	must(err, "apply late pod")
	eventually("late pod joins follow stream", 90*time.Second, func() bool {
		mu.Lock()
		defer mu.Unlock()
		for _, e := range events["log:"+fid] {
			if m, ok := e.(map[string]any); ok {
				ls, _ := m["lines"].([]string)
				for _, l := range ls {
					if strings.HasPrefix(l, "[late-web] ") && strings.Contains(l, "late-pod-line") {
						return true
					}
				}
			}
		}
		return false
	})
	a.StopLogs(fid)
	must(a.DeleteObject(cl, "v1/pods", "pp-e2e", "late-web"), "delete late pod")

	// --- tools: unused, events, rbac, search, compare, cronjob, debug container, storage ---
	_, err = a.ApplyManifest(cl, `apiVersion: v1
kind: ConfigMap
metadata: {name: orphan-cm, namespace: pp-e2e}
data: {a: b}
---
apiVersion: batch/v1
kind: CronJob
metadata: {name: cj, namespace: pp-e2e}
spec:
  schedule: "0 0 1 1 *"
  suspend: true
  jobTemplate:
    spec:
      template:
        spec:
          restartPolicy: Never
          containers: [{name: c, image: busybox:1.36, command: [sh, -c, "echo cron-run-line"]}]
`, "")
	must(err, "apply orphan+cronjob")
	un, err := a.UnusedResources(cl, "pp-e2e")
	must(err, "UnusedResources")
	foundOrphan := false
	for _, u := range un {
		if u.Name == "orphan-cm" {
			foundOrphan = true
		}
	}
	if !foundOrphan {
		t.Fatalf("orphan-cm not reported: %+v", un)
	}
	if _, err := a.CronJobSelector(cl, "pp-e2e", "cj"); err == nil {
		t.Fatal("cronjob without jobs must error")
	}
	cjo, err := a.GetObject(cl, "batch/v1/cronjobs", "pp-e2e", "cj")
	must(err, "get cronjob")
	var cjm struct{ Metadata struct{ UID string } }
	must(json.Unmarshal([]byte(cjo.JSON), &cjm), "cronjob json")
	_, err = a.ApplyManifest(cl, fmt.Sprintf(`apiVersion: batch/v1
kind: Job
metadata:
  name: cj-manual
  namespace: pp-e2e
  ownerReferences: [{apiVersion: batch/v1, kind: CronJob, name: cj, uid: %q}]
spec:
  template:
    spec:
      restartPolicy: Never
      containers: [{name: c, image: busybox:1.36, command: [sh, -c, "echo cron-run-line; sleep 5"]}]
`, cjm.Metadata.UID), "")
	must(err, "apply owned job")
	sel, err := a.CronJobSelector(cl, "pp-e2e", "cj")
	must(err, "CronJobSelector")
	if !strings.Contains(sel, "cj-manual") {
		t.Fatalf("selector %q", sel)
	}
	var cronLogs string
	eventually("cronjob logs", 90*time.Second, func() bool {
		cid, err := a.StreamLogsBySelector(cl, "pp-e2e", sel, 50, false, false)
		if err != nil {
			return false
		}
		time.Sleep(2 * time.Second)
		mu.Lock()
		defer mu.Unlock()
		for _, e := range events["log:"+cid] {
			if m, ok := e.(map[string]any); ok {
				ls, _ := m["lines"].([]string)
				cronLogs += strings.Join(ls, "\n")
			}
		}
		return strings.Contains(cronLogs, "cron-run-line")
	})

	evs, err := a.ClusterEvents(cl, "pp-e2e", false)
	must(err, "ClusterEvents")
	if len(evs) == 0 || evs[0].Namespace != "pp-e2e" {
		t.Fatalf("events: %d", len(evs))
	}
	rules, err := a.MyPermissions(cl, "pp-e2e")
	must(err, "MyPermissions")
	if len(rules) == 0 {
		t.Fatal("no rules")
	}
	ok1, err := a.CanI(cl, "pp-e2e", "", "create", "apps", "deployments", "")
	must(err, "CanI self")
	ok2, err := a.CanI(cl, "pp-e2e", "system:serviceaccount:pp-e2e:default", "delete", "", "pods", "")
	must(err, "CanI sa")
	t.Logf("rbac: self create deployments=%v, default SA delete pods=%v (%s)", ok1.Allowed, ok2.Allowed, ok2.Reason)
	if !ok1.Allowed || ok2.Allowed {
		t.Fatal("unexpected RBAC answers")
	}
	hits, err := a.SearchFleet("web-")
	must(err, "SearchFleet")
	if len(hits) == 0 {
		t.Fatal("search found nothing")
	}
	cmp, err := a.ObjectForCompare(cl, "apps/v1/deployments", "pp-e2e", "web")
	must(err, "ObjectForCompare")
	if strings.Contains(cmp, "resourceVersion") || strings.Contains(cmp, "status:") || !strings.Contains(cmp, "image:") {
		t.Fatalf("compare yaml not clean:\n%.300s", cmp)
	}
	st, err := a.Storage(cl)
	must(err, "Storage")
	t.Logf("storage: %d pvc", len(st))

	dbg, err := a.AddDebugContainer(cl, "pp-e2e", pod, "nginx", "")
	must(err, "AddDebugContainer")
	cs, _ := a.PodContainers(cl, "pp-e2e", pod)
	if cs[len(cs)-1] != dbg {
		t.Fatalf("containers %v, debug %s", cs, dbg)
	}
	did, err := a.StartExec(cl, "pp-e2e", pod, dbg)
	must(err, "exec in debug container")
	time.Sleep(time.Second)
	a.ExecInput(did, "echo dbg-$((5*5))\n")
	eventually("debug shell output", 20*time.Second, func() bool {
		mu.Lock()
		defer mu.Unlock()
		var all strings.Builder
		for _, e := range events["exec:"+did] {
			if m, ok := e.(map[string]any); ok {
				if d, ok := m["data"].(string); ok {
					b, _ := base64.StdEncoding.DecodeString(d)
					all.Write(b)
				}
			}
		}
		return strings.Contains(all.String(), "dbg-25")
	})
	a.StopExec(did)

	// --- diagnose ---
	_, err = a.ApplyManifest(cl, `apiVersion: v1
kind: Pod
metadata: {name: bad-image, namespace: pp-e2e}
spec:
  containers: [{name: c, image: "busybox:no-such-tag-xyz", command: [sleep, "60"]}]
---
apiVersion: v1
kind: Pod
metadata: {name: missing-cm, namespace: pp-e2e}
spec:
  containers: [{name: c, image: "busybox:1.36", command: [sleep, "60"], envFrom: [{configMapRef: {name: ghost-cm}}]}]
---
apiVersion: v1
kind: Pod
metadata: {name: crasher, namespace: pp-e2e}
spec:
  containers: [{name: c, image: "busybox:1.36", command: [sh, -c, "echo boom-line; exit 3"]}]
`, "")
	must(err, "apply diagnose pods")
	hasFinding := func(pod, sub string) func() bool {
		return func() bool {
			d, err := a.Diagnose(cl, "pp-e2e", pod)
			if err != nil {
				return false
			}
			for _, f := range d.Findings {
				if strings.Contains(f.Title+" "+f.Detail, sub) {
					return true
				}
			}
			return false
		}
	}
	eventually("diagnose missing configmap", 30*time.Second, hasFinding("missing-cm", "ghost-cm"))
	eventually("diagnose image pull", 120*time.Second, hasFinding("bad-image", "Immagine non scaricabile"))
	eventually("diagnose exit code + logs", 120*time.Second, hasFinding("crasher", "codice 3"))
	eventually("diagnose crash logs", 60*time.Second, hasFinding("crasher", "boom-line"))
	for _, n := range []string{"bad-image", "missing-cm", "crasher"} {
		must(a.deleteObject(cl, "v1/pods", "pp-e2e", n), "cleanup "+n)
	}

	// --- history + undo, read-only protection ---
	cmYAML := a.objectYAML(cl, "v1/configmaps", "pp-e2e", "orphan-cm")
	must(a.UpdateObject(cl, "v1/configmaps", "pp-e2e", strings.Replace(cmYAML, "a: b", "a: changed", 1)), "UpdateObject cm")
	if live := a.objectYAML(cl, "v1/configmaps", "pp-e2e", "orphan-cm"); !strings.Contains(live, "a: changed") {
		t.Fatal("update not applied")
	}
	h := a.History(cl)
	if len(h) == 0 || h[0].Action != "update" || h[0].Before == "" {
		t.Fatalf("history: %+v", h)
	}
	must(a.UndoChange(h[0].ID), "undo update")
	if live := a.objectYAML(cl, "v1/configmaps", "pp-e2e", "orphan-cm"); !strings.Contains(live, "a: b") {
		t.Fatalf("undo update failed:\n%s", live)
	}
	must(a.DeleteObject(cl, "v1/configmaps", "pp-e2e", "orphan-cm"), "DeleteObject cm")
	if a.objectYAML(cl, "v1/configmaps", "pp-e2e", "orphan-cm") != "" {
		t.Fatal("not deleted")
	}
	must(a.UndoChange(a.History(cl)[0].ID), "undo delete")
	if a.objectYAML(cl, "v1/configmaps", "pp-e2e", "orphan-cm") == "" {
		t.Fatal("undo delete did not recreate")
	}
	if a.UndoChange(a.History(cl)[0].ID) == nil {
		t.Fatal("double undo accepted")
	}
	worker := nr[len(nr)-1].Name
	must(a.Cordon(cl, worker, true), "cordon")
	must(a.UndoChange(a.History(cl)[0].ID), "undo cordon")

	must(a.SetProtection(cl, "readonly"), "SetProtection")
	if err := a.Scale(cl, "apps/v1/deployments", "pp-e2e", "web", 1); err == nil || !strings.Contains(err.Error(), "sola lettura") {
		t.Fatalf("readonly did not block: %v", err)
	}
	if err := a.DeleteObject(cl, "v1/configmaps", "pp-e2e", "orphan-cm"); err == nil {
		t.Fatal("readonly allowed delete")
	}
	must(a.SetProtection(cl, ""), "clear protection")

	// --- gitops (fake Argo CD CRD), custom view columns ---
	_, err = a.ApplyManifest(cl, `apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata: {name: applications.argoproj.io}
spec:
  group: argoproj.io
  scope: Namespaced
  names: {kind: Application, plural: applications, singular: application}
  versions:
  - name: v1alpha1
    served: true
    storage: true
    schema: {openAPIV3Schema: {type: object, x-kubernetes-preserve-unknown-fields: true}}
`, "")
	must(err, "apply CRD")
	t.Cleanup(func() {
		_ = a.deleteObject(cl, "apiextensions.k8s.io/v1/customresourcedefinitions", "", "applications.argoproj.io")
	})
	eventually("argo CR accepted", 60*time.Second, func() bool {
		_, err := a.ApplyManifest(cl, `apiVersion: argoproj.io/v1alpha1
kind: Application
metadata: {name: shop, namespace: pp-e2e}
spec: {source: {repoURL: "https://example.com/shop.git", path: deploy}}
status: {sync: {status: OutOfSync, revision: abcdef1234567890}, health: {status: Degraded}}
`, "")
		if err != nil {
			t.Log("argo apply:", err)
		}
		return err == nil
	})
	var shop *GitOpsItem
	eventually("gitops lists the application", 30*time.Second, func() bool {
		items, err := a.GitOps(cl)
		for i := range items {
			if err == nil && items[i].Name == "shop" {
				shop = &items[i]
			}
		}
		return shop != nil
	})
	if shop.Sync != "OutOfSync" || shop.Health != "Degraded" || shop.Revision != "abcdef1234" || !strings.Contains(shop.Source, "shop.git") {
		t.Fatalf("gitops item %+v", shop)
	}
	must(a.GitOpsAction(cl, "argocd", shop.Ref, "pp-e2e", "shop", "refresh"), "gitops refresh")
	if y := a.objectYAML(cl, shop.Ref, "pp-e2e", "shop"); !strings.Contains(y, "argocd.argoproj.io/refresh") {
		t.Fatal("refresh annotation missing")
	}
	rows, err := a.ListWithPaths(cl, shop.Ref, "pp-e2e", []string{"status.sync.status", "spec.source.repoURL", "status.nope"})
	must(err, "ListWithPaths")
	if len(rows) != 1 || rows[0].Cells[0] != "OutOfSync" || !strings.Contains(rows[0].Cells[1], "shop.git") || rows[0].Cells[2] != "" {
		t.Fatalf("custom rows %+v", rows)
	}

	// --- right-sizing and audit ---
	sz, err := a.Rightsizing(cl, "pp-e2e")
	must(err, "Rightsizing")
	foundWeb := false
	for _, r := range sz {
		if r.Name == "web" && r.Pods > 0 && r.PeakCPU >= 0 && r.SugMem > 0 {
			foundWeb = true
		}
	}
	if !foundWeb {
		t.Fatalf("rightsizing for web missing: %+v", sz)
	}
	iss, err := a.Audit(cl, "pp-e2e")
	must(err, "Audit")
	webIssue := false
	for _, i := range iss {
		if i.Name == "web" && i.Kind == "Deployment" {
			webIssue = true
		}
	}
	if !webIssue {
		t.Fatalf("audit found nothing for web: %d issues", len(iss))
	}

	// --- saved port-forward is reopened ---
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	must(err, "free port")
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	must(a.SaveForward(cl, "pp-e2e", "services", "web", port, 80), "SaveForward")
	retry := map[string]time.Time{}
	a.reconcileForwards(retry)
	sf := a.SavedForwards()
	if len(sf) != 1 || !sf[0].Active {
		t.Fatalf("saved forward not started: %+v", sf)
	}
	for _, f := range a.ListPortForwards() {
		a.StopPortForward(f.ID)
	}
	if a.SavedForwards()[0].Active {
		t.Fatal("still active after stop")
	}
	a.reconcileForwards(retry)
	if !a.SavedForwards()[0].Active {
		t.Fatal("not reopened after drop")
	}
	must(a.RemoveSavedForward(sf[0].ID), "RemoveSavedForward")
	if len(a.ListPortForwards()) != 0 {
		t.Fatal("forward still running after removal")
	}

	// exec
	eid, err := a.StartExec(cl, "pp-e2e", pod, "nginx")
	must(err, "StartExec")
	a.ExecResize(eid, 100, 30)
	time.Sleep(time.Second)
	a.ExecInput(eid, "echo pp-$((6*7))\n")
	eventually("exec echo output", 20*time.Second, func() bool {
		mu.Lock()
		defer mu.Unlock()
		var all strings.Builder
		for _, e := range events["exec:"+eid] {
			if m, ok := e.(map[string]any); ok {
				if d, ok := m["data"].(string); ok {
					b, _ := base64.StdEncoding.DecodeString(d)
					all.Write(b)
				}
			}
		}
		t.Logf("exec so far: %q events=%v", all.String(), events["exec:"+eid])
		return strings.Contains(all.String(), "pp-42")
	})
	a.StopExec(eid)

	// port-forward through the service
	f, err := a.StartPortForward(cl, "pp-e2e", "services", "web", 0, 80)
	must(err, "StartPortForward")
	resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/", f.Local))
	must(err, "GET through forward")
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(body), "nginx") {
		t.Fatalf("unexpected body: %.80s", body)
	}
	if len(a.ListPortForwards()) != 1 {
		t.Fatal("forward not listed")
	}
	a.StopPortForward(f.ID)
	if len(a.ListPortForwards()) != 0 {
		t.Fatal("forward not stopped")
	}

	// overview, cordon, drain
	ov, err = a.Overview(cl)
	must(err, "Overview")
	t.Logf("overview: %d nodes, pods %v, %d warnings", len(ov.Nodes), ov.Pods, len(ov.Warnings))
	node := ""
	for _, n := range ov.Nodes {
		if !strings.Contains(n.Roles, "control-plane") {
			node = n.Name
		}
	}
	if node == "" {
		node = ov.Nodes[0].Name
	}
	must(a.Cordon(cl, node, true), "Cordon")
	must(a.Cordon(cl, node, false), "Uncordon")
	n, err := a.DrainNode(cl, node)
	must(err, "DrainNode")
	t.Logf("drained %s: %d pods evicted", node, n)
	must(a.Cordon(cl, node, false), "Uncordon after drain")

	// metrics columns (only if metrics-server was requested)
	if os.Getenv("PODPILOT_METRICS_YAML") != "" {
		eventually("metrics columns on nodes", 180*time.Second, func() bool {
			td, err := a.table2(cl, "v1/nodes")
			if err != nil {
				return false
			}
			for _, c := range td.Columns {
				if strings.HasPrefix(c.Name, "CPU") {
					return true
				}
			}
			return false
		})
	}

	// delete
	must(a.DeleteObject(cl, "apps/v1/deployments", "pp-e2e", "web"), "DeleteObject")
}

// table2 is a test helper: one-shot table fetch.
func (a *App) table2(ctxName, ref string) (*TableData, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(30 * time.Second)
	defer cancel()
	return c.table(ctx, parseRef(ref), "")
}
