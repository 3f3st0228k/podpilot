package main

import (
	"context"
	"regexp"
	"sort"
	"sync"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type FleetPod struct {
	Cluster   string `json:"cluster"`
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Status    string `json:"status"`
}

type FleetCluster struct {
	Name       string     `json:"name"`
	Version    string     `json:"version"`
	Error      string     `json:"error"`
	Nodes      int        `json:"nodes"`
	NodesReady int        `json:"nodesReady"`
	Pods       int        `json:"pods"`
	PodsBad    int        `json:"podsBad"`
	Warnings   int        `json:"warnings"`
	Problems   []FleetPod `json:"problems"`
}

var problemRe = regexp.MustCompile(`(?i)(error|backoff|fail|oom|evict|unknown|invalid|crash|imageinspect)`)

// Fleet checks every kubeconfig context in parallel (10 s each) and lists the pods in trouble.
// It contacts all clusters, so it only runs when the user opens the page.
func (a *App) Fleet() ([]FleetCluster, error) {
	names, err := a.Contexts()
	if err != nil {
		return nil, err
	}
	out := make([]FleetCluster, len(names))
	var wg sync.WaitGroup
	for i, n := range names {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i] = a.fleetOne(n)
		}()
	}
	wg.Wait()
	sort.SliceStable(out, func(i, j int) bool { return (out[i].Error != "") != (out[j].Error != "") && out[i].Error == "" })
	return out, nil
}

func (a *App) fleetOne(name string) FleetCluster {
	fc := FleetCluster{Name: name, Problems: []FleetPod{}}
	c, err := a.client(name)
	if err != nil {
		fc.Error = err.Error()
		return fc
	}
	ctx, cancel := context.WithTimeout(a.ctx, 10*time.Second)
	defer cancel()
	nodes, err := c.cs.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		fc.Error = err.Error()
		return fc
	}
	if v, err := c.cs.Discovery().ServerVersion(); err == nil {
		fc.Version = v.GitVersion
	}
	fc.Nodes = len(nodes.Items)
	for _, n := range nodes.Items {
		for _, cd := range n.Status.Conditions {
			if cd.Type == "Ready" && cd.Status == "True" {
				fc.NodesReady++
			}
		}
	}
	if pods, err := c.cs.CoreV1().Pods("").List(ctx, metav1.ListOptions{}); err == nil {
		fc.Pods = len(pods.Items)
		for i := range pods.Items {
			if st := podStatus(&pods.Items[i]); problemRe.MatchString(st) {
				fc.PodsBad++
				if len(fc.Problems) < 40 {
					fc.Problems = append(fc.Problems, FleetPod{name, pods.Items[i].Namespace, pods.Items[i].Name, st})
				}
			}
		}
	}
	if ev, err := c.cs.CoreV1().Events("").List(ctx, metav1.ListOptions{FieldSelector: "type=Warning", Limit: 500}); err == nil {
		fc.Warnings = len(ev.Items)
	}
	return fc
}
