package app

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ---- security audit -------------------------------------------------------------------------

type Issue struct {
	Severity  string `json:"severity"` // high | medium | low
	Rule      string `json:"rule"`
	Kind      string `json:"kind"`
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Container string `json:"container"`
	Detail    string `json:"detail"`
}

var secretName = regexp.MustCompile(`(?i)(password|passwd|secret|token|api[_-]?key|private[_-]?key)`)

func auditSpec(kind, ns, name string, s *corev1.PodSpec) []Issue {
	var out []Issue
	add := func(sev, rule, container, detail string) {
		out = append(out, Issue{sev, rule, kind, ns, name, container, detail})
	}
	if s.HostNetwork {
		add("high", "hostNetwork", "", "Il pod usa la rete dell'host.")
	}
	if s.HostPID {
		add("high", "hostPID", "", "Il pod vede i processi dell'host.")
	}
	for _, v := range s.Volumes {
		if v.HostPath != nil {
			add("medium", "hostPath", "", "Monta "+v.HostPath.Path+" dal nodo.")
		}
	}
	cs := append(append([]corev1.Container{}, s.InitContainers...), s.Containers...)
	for _, c := range cs {
		sc := c.SecurityContext
		if sc != nil && sc.Privileged != nil && *sc.Privileged {
			add("high", "privileged", c.Name, "Container privilegiato: accesso quasi completo al nodo.")
		}
		if sc != nil && sc.Capabilities != nil {
			for _, cp := range sc.Capabilities.Add {
				if cp == "ALL" || cp == "SYS_ADMIN" || cp == "NET_ADMIN" {
					add("high", "capabilities", c.Name, "Aggiunge la capability "+string(cp)+".")
				}
			}
		}
		if sc == nil || sc.AllowPrivilegeEscalation == nil || *sc.AllowPrivilegeEscalation {
			add("low", "allowPrivilegeEscalation", c.Name, "Non è impostato allowPrivilegeEscalation: false.")
		}
		nonRoot := (sc != nil && sc.RunAsNonRoot != nil && *sc.RunAsNonRoot) || (sc != nil && sc.RunAsUser != nil && *sc.RunAsUser != 0) ||
			(s.SecurityContext != nil && ((s.SecurityContext.RunAsNonRoot != nil && *s.SecurityContext.RunAsNonRoot) || (s.SecurityContext.RunAsUser != nil && *s.SecurityContext.RunAsUser != 0)))
		if !nonRoot {
			add("medium", "runAsRoot", c.Name, "Può girare come root (manca runAsNonRoot o runAsUser ≠ 0).")
		}
		if i := strings.LastIndex(c.Image, ":"); i < 0 || strings.HasSuffix(c.Image, ":latest") {
			if !strings.Contains(c.Image, "@sha256:") {
				add("medium", "imageTag", c.Name, "L'immagine "+c.Image+" non ha un tag fisso: i rollout non sono ripetibili.")
			}
		}
		if _, ok := c.Resources.Limits[corev1.ResourceMemory]; !ok {
			add("low", "noLimits", c.Name, "Nessun limite di memoria: può consumare tutto il nodo.")
		}
		for _, e := range c.Env {
			if e.ValueFrom == nil && e.Value != "" && secretName.MatchString(e.Name) {
				add("high", "secretInEnv", c.Name, "La variabile "+e.Name+" contiene un valore in chiaro nel manifest: usa un Secret.")
			}
		}
	}
	return out
}

// Audit checks workload templates (and pods without a controller) against common hardening rules.
func (a *App) Audit(ctxName, ns string) ([]Issue, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(30 * time.Second)
	defer cancel()
	out := []Issue{}
	if l, err := c.cs.AppsV1().Deployments(ns).List(ctx, metav1.ListOptions{}); err == nil {
		for _, x := range l.Items {
			out = append(out, auditSpec("Deployment", x.Namespace, x.Name, &x.Spec.Template.Spec)...)
		}
	}
	if l, err := c.cs.AppsV1().StatefulSets(ns).List(ctx, metav1.ListOptions{}); err == nil {
		for _, x := range l.Items {
			out = append(out, auditSpec("StatefulSet", x.Namespace, x.Name, &x.Spec.Template.Spec)...)
		}
	}
	if l, err := c.cs.AppsV1().DaemonSets(ns).List(ctx, metav1.ListOptions{}); err == nil {
		for _, x := range l.Items {
			out = append(out, auditSpec("DaemonSet", x.Namespace, x.Name, &x.Spec.Template.Spec)...)
		}
	}
	if l, err := c.cs.BatchV1().CronJobs(ns).List(ctx, metav1.ListOptions{}); err == nil {
		for _, x := range l.Items {
			out = append(out, auditSpec("CronJob", x.Namespace, x.Name, &x.Spec.JobTemplate.Spec.Template.Spec)...)
		}
	}
	if l, err := c.cs.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{}); err == nil {
		for i := range l.Items {
			if len(l.Items[i].OwnerReferences) == 0 { // pods with a controller are covered by their template
				out = append(out, auditSpec("Pod", l.Items[i].Namespace, l.Items[i].Name, &l.Items[i].Spec)...)
			}
		}
	}
	rank := map[string]int{"high": 0, "medium": 1, "low": 2}
	sort.SliceStable(out, func(i, j int) bool { return rank[out[i].Severity] < rank[out[j].Severity] })
	return out, nil
}

type Vuln struct {
	ID, Pkg, Installed, Fixed, Severity, Title string
}

type ScanResult struct {
	Image    string `json:"image"`
	Critical int    `json:"critical"`
	High     int    `json:"high"`
	Top      []Vuln `json:"top"`
}

// ScanImage runs trivy (if installed) on an image and summarises HIGH and CRITICAL findings.
func (a *App) ScanImage(image string) (*ScanResult, error) {
	bin, err := exec.LookPath("trivy")
	if err != nil {
		return nil, fmt.Errorf("trivy non è installato (trivy.dev): serve nel PATH per scansionare le immagini")
	}
	ctx, cancel := context.WithTimeout(a.ctx, 5*time.Minute)
	defer cancel()
	raw, err := exec.CommandContext(ctx, bin, "image", "--quiet", "--format", "json", "--severity", "HIGH,CRITICAL", image).Output()
	if err != nil {
		return nil, fmt.Errorf("trivy: %w", err)
	}
	var r struct {
		Results []struct {
			Vulnerabilities []struct {
				VulnerabilityID, PkgName, InstalledVersion, FixedVersion, Severity, Title string
			}
		}
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, err
	}
	out := &ScanResult{Image: image}
	for _, res := range r.Results {
		for _, v := range res.Vulnerabilities {
			if v.Severity == "CRITICAL" {
				out.Critical++
			} else {
				out.High++
			}
			if len(out.Top) < 25 {
				out.Top = append(out.Top, Vuln{v.VulnerabilityID, v.PkgName, v.InstalledVersion, v.FixedVersion, v.Severity, v.Title})
			}
		}
	}
	return out, nil
}

// ---- right-sizing -----------------------------------------------------------------------------

type Sizing struct {
	Kind      string `json:"kind"`
	Ref       string `json:"ref"`
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Pods      int    `json:"pods"`
	ReqCPU    int64  `json:"reqCpu"` // totals over the workload's pods: millicores / bytes
	ReqMem    int64  `json:"reqMem"`
	PeakCPU   int64  `json:"peakCpu"` // -1 without samples
	PeakMem   int64  `json:"peakMem"`
	SugCPU    int64  `json:"sugCpu"`
	SugMem    int64  `json:"sugMem"`
	NoReq     bool   `json:"noRequests"`
}

// Rightsizing compares what workloads request with the peak they used in the samples PodPilot collected (about 1 h),
// and suggests peak + 30 %. It is a hint: it cannot know about daily or weekly peaks.
func (a *App) Rightsizing(ctxName, ns string) ([]Sizing, error) {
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
	rsOwner := map[string]string{} // "ns/replicaset" -> deployment
	if l, err := c.cs.AppsV1().ReplicaSets(ns).List(ctx, metav1.ListOptions{}); err == nil {
		for _, rs := range l.Items {
			for _, o := range rs.OwnerReferences {
				if o.Kind == "Deployment" {
					rsOwner[rs.Namespace+"/"+rs.Name] = o.Name
				}
			}
		}
	}
	refs := map[string]string{"Deployment": "apps/v1/deployments", "StatefulSet": "apps/v1/statefulsets", "DaemonSet": "apps/v1/daemonsets"}
	rows := map[string]*Sizing{}
	s := a.sampler(ctxName)
	for i := range pods.Items {
		p := &pods.Items[i]
		kind, name := "", ""
		for _, o := range p.OwnerReferences {
			switch o.Kind {
			case "ReplicaSet":
				if d, ok := rsOwner[p.Namespace+"/"+o.Name]; ok {
					kind, name = "Deployment", d
				}
			case "StatefulSet", "DaemonSet":
				kind, name = o.Kind, o.Name
			}
		}
		if kind == "" || p.Status.Phase != corev1.PodRunning {
			continue
		}
		k := kind + "/" + p.Namespace + "/" + name
		r := rows[k]
		if r == nil {
			r = &Sizing{Kind: kind, Ref: refs[kind], Namespace: p.Namespace, Name: name, PeakCPU: -1, PeakMem: -1}
			rows[k] = r
		}
		r.Pods++
		for _, ct := range p.Spec.Containers {
			r.ReqCPU += ct.Resources.Requests.Cpu().MilliValue()
			r.ReqMem += ct.Resources.Requests.Memory().Value()
		}
		if s != nil {
			s.mu.RLock()
			var cpu, mem int64
			hist := s.pods[p.Namespace+"/"+p.Name]
			for _, pt := range hist {
				cpu, mem = max(cpu, pt.CPU), max(mem, pt.Mem)
			}
			s.mu.RUnlock()
			if len(hist) > 0 {
				r.PeakCPU, r.PeakMem = max(r.PeakCPU, 0)+cpu, max(r.PeakMem, 0)+mem
			}
		}
	}
	out := make([]Sizing, 0, len(rows))
	for _, r := range rows {
		r.NoReq = r.ReqCPU == 0 && r.ReqMem == 0
		if r.PeakCPU >= 0 {
			r.SugCPU = int64(math.Max(10, math.Ceil(float64(r.PeakCPU)*1.3/10)*10)) * 1
			r.SugMem = int64(math.Max(32<<20, math.Ceil(float64(r.PeakMem)*1.3/(16<<20))*(16<<20)))
		}
		out = append(out, *r)
	}
	waste := func(x Sizing) int64 { return max(0, x.ReqCPU-x.SugCPU) + max(0, x.ReqMem-x.SugMem)/(1<<20) }
	sort.Slice(out, func(i, j int) bool { return waste(out[i]) > waste(out[j]) })
	return out, nil
}
