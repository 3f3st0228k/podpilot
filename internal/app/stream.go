package app

import (
	"bufio"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/portforward"
	"k8s.io/client-go/tools/remotecommand"
	"k8s.io/client-go/transport/spdy"
)

// ---- logs -------------------------------------------------------------------

func (a *App) PodContainers(ctxName, ns, pod string) ([]string, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(15 * time.Second)
	defer cancel()
	p, err := c.cs.CoreV1().Pods(ns).Get(ctx, pod, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	var out []string
	for _, x := range p.Spec.InitContainers {
		out = append(out, x.Name)
	}
	for _, x := range p.Spec.Containers {
		out = append(out, x.Name)
	}
	for _, x := range p.Spec.EphemeralContainers {
		out = append(out, x.Name)
	}
	return out, nil
}

// StreamLogs starts streaming one container; chunks arrive as "log:<id>" events ({lines} / {end,error}).
// With follow, a dropped stream (network, container restart) is reopened until the pod is gone or finished.
func (a *App) StreamLogs(ctxName, ns, pod, container string, tail int64, follow, previous, timestamps bool) (string, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return "", err
	}
	return a.startLogs(c, ns, []logTarget{{pod, container, ""}}, "", tail, follow, previous, timestamps)
}

// StreamLogsBySelector merges the logs of every pod matching a label selector (like stern).
// With follow, pods created later are picked up automatically.
func (a *App) StreamLogsBySelector(ctxName, ns, selector string, tail int64, follow, timestamps bool) (string, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return "", err
	}
	ts, err := selectorTargets(a, c, ns, selector)
	if err != nil {
		return "", err
	}
	if len(ts) == 0 && !follow {
		return "", fmt.Errorf("nessun pod per il selector %q", selector)
	}
	return a.startLogs(c, ns, ts, selector, tail, follow, false, timestamps)
}

func selectorTargets(a *App, c *cluster, ns, selector string) ([]logTarget, error) {
	ctx, cancel := a.to(15 * time.Second)
	defer cancel()
	pods, err := c.cs.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{LabelSelector: selector})
	if err != nil {
		return nil, err
	}
	var ts []logTarget
	for _, p := range pods.Items {
		if p.DeletionTimestamp != nil {
			continue
		}
		for _, ct := range p.Spec.Containers {
			prefix := "[" + p.Name + "] "
			if len(p.Spec.Containers) > 1 {
				prefix = "[" + p.Name + "/" + ct.Name + "] "
			}
			ts = append(ts, logTarget{p.Name, ct.Name, prefix})
		}
	}
	return ts, nil
}

type logTarget struct{ pod, container, prefix string }

func (a *App) startLogs(c *cluster, ns string, targets []logTarget, selector string, tail int64, follow, previous, timestamps bool) (string, error) {
	ctx, cancel := context.WithCancel(a.ctx)
	lines := make(chan string, 512)
	var wg sync.WaitGroup
	open := func(t logTarget, since time.Time) (io.ReadCloser, error) {
		opts := &corev1.PodLogOptions{Container: t.container, Follow: follow, Previous: previous, Timestamps: timestamps}
		if !since.IsZero() {
			st := metav1.NewTime(since)
			opts.SinceTime = &st
		} else if tail > 0 {
			opts.TailLines = &tail
		}
		return c.cs.CoreV1().Pods(ns).GetLogs(t.pod, opts).Stream(ctx)
	}
	// run reads rc (may be nil: not started yet) and, when following, reopens it after a drop.
	run := func(t logTarget, rc io.ReadCloser) {
		defer wg.Done()
		var last time.Time
		for {
			if rc != nil {
				last = time.Now()
				r := bufio.NewReaderSize(rc, 64*1024)
				for {
					s, err := r.ReadString('\n') // Scanner would choke on very long lines
					if s != "" {
						last = time.Now()
						select {
						case lines <- t.prefix + strings.TrimRight(s, "\r\n"):
						case <-ctx.Done():
							rc.Close()
							return
						}
					}
					if err != nil {
						break
					}
				}
				rc.Close()
				rc = nil
			}
			if !follow || previous {
				return
			}
			for rc == nil { // polls every 2s for as long as the pod exists and has not finished
				select {
				case <-ctx.Done():
					return
				case <-time.After(2 * time.Second):
				}
				gctx, gc := a.to(10 * time.Second)
				p, err := c.cs.CoreV1().Pods(ns).Get(gctx, t.pod, metav1.GetOptions{})
				gc()
				if apierrors.IsNotFound(err) || (err == nil && (p.Status.Phase == corev1.PodSucceeded || p.Status.Phase == corev1.PodFailed)) {
					return
				}
				if err == nil {
					rc, _ = open(t, last)
				}
			}
		}
	}

	seen := map[string]bool{}
	var firstErr error
	for _, t := range targets {
		rc, err := open(t, time.Time{})
		if err != nil {
			firstErr = err
			continue // selector mode: the watcher below retries it
		}
		seen[t.pod+"/"+t.container] = true
		wg.Add(1)
		go run(t, rc)
	}
	if firstErr != nil && len(targets) == 1 {
		cancel()
		return "", firstErr
	}
	if follow && selector != "" {
		wg.Add(1) // keeps the stream open while we wait for new pods
		go func() {
			defer wg.Done()
			tk := time.NewTicker(3 * time.Second)
			defer tk.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-tk.C:
				}
				ts, err := selectorTargets(a, c, ns, selector)
				if err != nil {
					continue
				}
				for _, t := range ts {
					k := t.pod + "/" + t.container
					if seen[k] {
						continue
					}
					if rc, err := open(t, time.Time{}); err == nil {
						seen[k] = true
						wg.Add(1)
						go run(t, rc)
					}
				}
			}
		}()
	}
	id := a.nextID("log")
	a.smu.Lock()
	a.logs[id] = cancel
	a.smu.Unlock()
	go func() { wg.Wait(); close(lines) }()

	go func() {
		defer a.StopLogs(id)
		ev := "log:" + id
		tick := time.NewTicker(100 * time.Millisecond)
		defer tick.Stop()
		var buf []string
		flush := func() {
			if len(buf) > 0 {
				a.emit(ev, map[string]any{"lines": buf})
				buf = nil
			}
		}
		for {
			select {
			case l, ok := <-lines:
				if !ok {
					flush()
					a.emit(ev, map[string]any{"end": true})
					return
				}
				buf = append(buf, l)
				if len(buf) >= 500 {
					flush()
				}
			case <-tick.C:
				flush()
			case <-ctx.Done():
				return
			}
		}
	}()
	return id, nil
}

func (a *App) StopLogs(id string) {
	a.smu.Lock()
	defer a.smu.Unlock()
	if cancel, ok := a.logs[id]; ok {
		cancel()
		delete(a.logs, id)
	}
}

// ---- exec -------------------------------------------------------------------

type execSession struct {
	in     *io.PipeWriter
	size   chan remotecommand.TerminalSize
	cancel context.CancelFunc
}

type evWriter struct {
	a  *App
	ev string
}

func (w evWriter) Write(p []byte) (int, error) {
	w.a.emit(w.ev, map[string]any{"data": base64.StdEncoding.EncodeToString(p)})
	return len(p), nil
}

type sizeQ struct {
	ch  chan remotecommand.TerminalSize
	ctx context.Context
}

func (q sizeQ) Next() *remotecommand.TerminalSize {
	select {
	case s := <-q.ch:
		return &s
	case <-q.ctx.Done():
		return nil
	}
}

// StartExec opens an interactive shell; output arrives as "exec:<id>" events ({data base64} / {end}).
func (a *App) StartExec(ctxName, ns, pod, container string) (string, error) {
	if err := a.guard(ctxName); err != nil {
		return "", err
	}
	c, err := a.client(ctxName)
	if err != nil {
		return "", err
	}
	req := c.cs.CoreV1().RESTClient().Post().Resource("pods").Namespace(ns).Name(pod).SubResource("exec").
		VersionedParams(&corev1.PodExecOptions{
			Container: container, Stdin: true, Stdout: true, TTY: true,
			Command: []string{"/bin/sh", "-c", "command -v bash >/dev/null 2>&1 && exec bash || exec sh"},
		}, scheme.ParameterCodec)
	ex, err := remotecommand.NewSPDYExecutor(c.cfg, "POST", req.URL())
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithCancel(a.ctx)
	pr, pw := io.Pipe()
	s := &execSession{pw, make(chan remotecommand.TerminalSize, 4), cancel}
	id := a.nextID("exec")
	a.smu.Lock()
	a.execs[id] = s
	a.smu.Unlock()

	go func() {
		err := ex.StreamWithContext(ctx, remotecommand.StreamOptions{
			Stdin: pr, Stdout: evWriter{a, "exec:" + id}, Tty: true, TerminalSizeQueue: sizeQ{s.size, ctx},
		})
		end := map[string]any{"end": true}
		if err != nil && ctx.Err() == nil {
			end["error"] = err.Error()
		}
		a.emit("exec:"+id, end)
		a.StopExec(id)
	}()
	return id, nil
}

func (a *App) execGet(id string) *execSession {
	a.smu.Lock()
	defer a.smu.Unlock()
	return a.execs[id]
}

func (a *App) ExecInput(id, data string) {
	if s := a.execGet(id); s != nil {
		_, _ = s.in.Write([]byte(data))
	}
}

func (a *App) ExecResize(id string, cols, rows int) {
	if s := a.execGet(id); s != nil {
		select {
		case s.size <- remotecommand.TerminalSize{Width: uint16(cols), Height: uint16(rows)}:
		default:
		}
	}
}

func (a *App) StopExec(id string) {
	a.smu.Lock()
	s := a.execs[id]
	delete(a.execs, id)
	a.smu.Unlock()
	if s != nil {
		s.cancel()
		_ = s.in.Close()
	}
}

// ---- port-forward -----------------------------------------------------------

type forward struct {
	info ForwardInfo
	stop chan struct{}
}

type ForwardInfo struct {
	ID        string `json:"id"`
	Cluster   string `json:"cluster"`
	Namespace string `json:"namespace"`
	Target    string `json:"target"` // pod name, or "svc/<name>"
	Pod       string `json:"pod"`
	Local     int    `json:"local"`
	Remote    int    `json:"remote"`
}

// StartPortForward forwards localPort (0 = random free port) to remotePort of a pod or a service's pod.
func (a *App) StartPortForward(ctxName, ns, kind, name string, localPort, remotePort int) (*ForwardInfo, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(20 * time.Second)
	defer cancel()
	pod, target := name, name
	if kind == "services" {
		target = "svc/" + name
		svc, err := c.cs.CoreV1().Services(ns).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return nil, err
		}
		if len(svc.Spec.Selector) == 0 {
			return nil, fmt.Errorf("service %s has no selector", name)
		}
		pods, err := c.cs.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{LabelSelector: metav1.FormatLabelSelector(&metav1.LabelSelector{MatchLabels: svc.Spec.Selector})})
		if err != nil {
			return nil, err
		}
		pod = ""
		for _, p := range pods.Items {
			if p.Status.Phase == corev1.PodRunning && p.DeletionTimestamp == nil {
				pod = p.Name
				break
			}
		}
		if pod == "" {
			return nil, fmt.Errorf("no running pod behind service %s", name)
		}
	}
	req := c.cs.CoreV1().RESTClient().Post().Resource("pods").Namespace(ns).Name(pod).SubResource("portforward")
	rt, up, err := spdy.RoundTripperFor(c.cfg)
	if err != nil {
		return nil, err
	}
	dialer := spdy.NewDialer(up, &http.Client{Transport: rt}, "POST", req.URL())
	stop, ready := make(chan struct{}), make(chan struct{})
	fw, err := portforward.New(dialer, []string{fmt.Sprintf("%d:%d", localPort, remotePort)}, stop, ready, io.Discard, io.Discard)
	if err != nil {
		return nil, err
	}
	failed := make(chan error, 1)
	go func() { failed <- fw.ForwardPorts() }()
	select {
	case <-ready:
	case err := <-failed:
		return nil, err
	case <-time.After(15 * time.Second):
		close(stop)
		return nil, fmt.Errorf("timeout opening port-forward")
	}
	ports, err := fw.GetPorts()
	if err != nil || len(ports) == 0 {
		close(stop)
		return nil, fmt.Errorf("cannot read forwarded port: %v", err)
	}
	f := &forward{ForwardInfo{a.nextID("pf"), ctxName, ns, target, pod, int(ports[0].Local), remotePort}, stop}
	a.smu.Lock()
	a.forwards[f.info.ID] = f
	a.smu.Unlock()
	go func() { // connection dropped (pod deleted, network): drop the entry
		<-failed
		a.StopPortForward(f.info.ID)
	}()
	a.emitForwards()
	return &f.info, nil
}

func (a *App) StopPortForward(id string) {
	a.smu.Lock()
	f := a.forwards[id]
	delete(a.forwards, id)
	a.smu.Unlock()
	if f != nil {
		select {
		case <-f.stop:
		default:
			close(f.stop)
		}
		a.emitForwards()
	}
}

func (a *App) ListPortForwards() []ForwardInfo {
	a.smu.Lock()
	defer a.smu.Unlock()
	out := []ForwardInfo{}
	for _, f := range a.forwards {
		out = append(out, f.info)
	}
	return out
}

func (a *App) emitForwards() { a.emit("forwards", a.ListPortForwards()) }
