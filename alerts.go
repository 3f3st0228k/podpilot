package main

import (
	"context"
	"strings"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// The alert watcher polls the connected cluster and emits an "alert" event whenever a pod enters a
// failing state or a node stops being Ready. The first pass only records the current problems.

var alertEvery = 20 * time.Second

type Alert struct {
	Cluster   string `json:"cluster"`
	Kind      string `json:"kind"` // Pod | Node
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Message   string `json:"message"`
	Time      int64  `json:"time"`
}

func (a *App) startAlerts(name string, c *cluster) {
	a.mu.Lock()
	if a.stopAlerts != nil {
		a.stopAlerts()
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.stopAlerts = cancel
	a.mu.Unlock()
	go func() {
		var prev map[string]Alert
		t := time.NewTicker(alertEvery)
		defer t.Stop()
		for {
			cur, err := a.problems(ctx, name, c)
			if err == nil {
				for _, al := range newAlerts(prev, cur) {
					a.emit("alert", al)
				}
				prev = cur
			}
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()
}

// newAlerts returns the entries of cur that were not in prev. A nil prev (first pass) yields nothing.
func newAlerts(prev, cur map[string]Alert) []Alert {
	if prev == nil {
		return nil
	}
	var out []Alert
	for k, al := range cur {
		if _, ok := prev[k]; !ok {
			out = append(out, al)
		}
	}
	return out
}

func (a *App) problems(ctx context.Context, name string, c *cluster) (map[string]Alert, error) {
	cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	out := map[string]Alert{}
	now := time.Now().Unix()
	pods, err := c.cs.CoreV1().Pods("").List(cctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	for i := range pods.Items {
		p := &pods.Items[i]
		if st := podStatus(p); problemRe.MatchString(st) && !strings.EqualFold(st, "Terminating") {
			out["pod/"+p.Namespace+"/"+p.Name] = Alert{name, "Pod", p.Namespace, p.Name, st, now}
		}
	}
	nodes, err := c.cs.CoreV1().Nodes().List(cctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	for _, n := range nodes.Items {
		for _, cd := range n.Status.Conditions {
			if cd.Type == "Ready" && cd.Status != "True" {
				out["node/"+n.Name] = Alert{name, "Node", "", n.Name, "NotReady", now}
			}
		}
	}
	return out, nil
}
