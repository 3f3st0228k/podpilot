package app

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/yaml"
)

// Read-only Helm support: releases live in Secrets (type helm.sh/release.v1), so no Helm library is needed.
// Releases stored in ConfigMaps (HELM_DRIVER=configmap) are not supported.

type HelmRelease struct {
	Name         string `json:"name"`
	Namespace    string `json:"namespace"`
	Chart        string `json:"chart"`
	ChartVersion string `json:"chartVersion"`
	AppVersion   string `json:"appVersion"`
	Status       string `json:"status"`
	Revision     int    `json:"revision"`
	Updated      int64  `json:"updated"`
}

type HelmRevision struct {
	Revision int    `json:"revision"`
	Status   string `json:"status"`
	Updated  int64  `json:"updated"`
	Chart    string `json:"chart"`
}

type HelmDetail struct {
	HelmRelease
	Values   string         `json:"values"`
	Manifest string         `json:"manifest"`
	Notes    string         `json:"notes"`
	History  []HelmRevision `json:"history"`
}

type helmPayload struct {
	Name string `json:"name"`
	Info struct {
		Status       string    `json:"status"`
		LastDeployed time.Time `json:"last_deployed"`
		Notes        string    `json:"notes"`
	} `json:"info"`
	Chart struct {
		Metadata struct {
			Name       string `json:"name"`
			Version    string `json:"version"`
			AppVersion string `json:"appVersion"`
		} `json:"metadata"`
	} `json:"chart"`
	Config    map[string]any `json:"config"`
	Manifest  string         `json:"manifest"`
	Version   int            `json:"version"`
	Namespace string         `json:"namespace"`
}

// decodeHelm: Secret data is base64(gzip(json)) (Helm base64-encodes on top of the API's own encoding).
func decodeHelm(raw []byte) (*helmPayload, error) {
	b, err := base64.StdEncoding.DecodeString(string(raw))
	if err != nil {
		return nil, err
	}
	if len(b) > 2 && b[0] == 0x1f && b[1] == 0x8b {
		zr, err := gzip.NewReader(bytes.NewReader(b))
		if err != nil {
			return nil, err
		}
		if b, err = io.ReadAll(zr); err != nil {
			return nil, err
		}
	}
	var p helmPayload
	return &p, json.Unmarshal(b, &p)
}

func (p *helmPayload) release(ns string) HelmRelease {
	return HelmRelease{p.Name, ns, p.Chart.Metadata.Name, p.Chart.Metadata.Version, p.Chart.Metadata.AppVersion,
		p.Info.Status, p.Version, p.Info.LastDeployed.Unix()}
}

// HelmReleases lists the latest revision of every release (ns "" = all namespaces).
func (a *App) HelmReleases(ctxName, ns string) ([]HelmRelease, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(30 * time.Second)
	defer cancel()
	l, err := c.cs.CoreV1().Secrets(ns).List(ctx, metav1.ListOptions{LabelSelector: "owner=helm", FieldSelector: "type=helm.sh/release.v1"})
	if err != nil {
		return nil, err
	}
	type key struct{ ns, name string }
	best := map[key]int{}
	idx := map[key]int{}
	for i, s := range l.Items {
		v, _ := strconv.Atoi(s.Labels["version"])
		k := key{s.Namespace, s.Labels["name"]}
		if cur, ok := best[k]; !ok || v > cur {
			best[k], idx[k] = v, i
		}
	}
	out := []HelmRelease{}
	for k, i := range idx {
		p, err := decodeHelm(l.Items[i].Data["release"])
		if err != nil {
			out = append(out, HelmRelease{Name: k.name, Namespace: k.ns, Status: "illeggibile", Revision: best[k]})
			continue
		}
		out = append(out, p.release(k.ns))
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Namespace != out[j].Namespace {
			return out[i].Namespace < out[j].Namespace
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// HelmRelease returns values, manifest, notes and revision history of one release.
func (a *App) HelmDetail(ctxName, ns, name string) (*HelmDetail, error) {
	c, err := a.client(ctxName)
	if err != nil {
		return nil, err
	}
	ctx, cancel := a.to(30 * time.Second)
	defer cancel()
	l, err := c.cs.CoreV1().Secrets(ns).List(ctx, metav1.ListOptions{LabelSelector: "owner=helm,name=" + name})
	if err != nil {
		return nil, err
	}
	if len(l.Items) == 0 {
		return nil, fmt.Errorf("release %s non trovata", name)
	}
	d := &HelmDetail{}
	top := -1
	for _, s := range l.Items {
		p, err := decodeHelm(s.Data["release"])
		if err != nil {
			continue
		}
		d.History = append(d.History, HelmRevision{p.Version, p.Info.Status, p.Info.LastDeployed.Unix(), p.Chart.Metadata.Name + "-" + p.Chart.Metadata.Version})
		if p.Version > top {
			top = p.Version
			d.HelmRelease = p.release(ns)
			d.Manifest, d.Notes = p.Manifest, p.Info.Notes
			y, _ := yaml.Marshal(p.Config)
			d.Values = string(y)
			if len(p.Config) == 0 {
				d.Values = "# nessun valore personalizzato (si usano i default del chart)\n"
			}
		}
	}
	sort.Slice(d.History, func(i, j int) bool { return d.History[i].Revision > d.History[j].Revision })
	return d, nil
}

// ---- actions through the helm CLI (when installed) ---------------------------------------------
// Rolling back / uninstalling means re-applying manifests and rewriting release state, which is
// Helm's job: PodPilot delegates to the `helm` binary instead of re-implementing it.

func (a *App) HelmAvailable() bool { _, err := exec.LookPath("helm"); return err == nil }

func (a *App) helmRun(ctxName, ns string, args ...string) (string, error) {
	bin, err := exec.LookPath("helm")
	if err != nil {
		return "", fmt.Errorf("il comando helm non è installato (non è nel PATH)")
	}
	ctx, cancel := a.to(2 * time.Minute)
	defer cancel()
	args = append(args, "--namespace", ns, "--kube-context", ctxName)
	cmd := exec.CommandContext(ctx, bin, args...)
	var files []string
	for _, p := range a.rules().GetLoadingPrecedence() {
		files = append(files, p)
	}
	cmd.Env = append(os.Environ(), "KUBECONFIG="+strings.Join(files, string(os.PathListSeparator)))
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("helm: %s", strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

func (a *App) HelmRollback(ctxName, ns, name string, revision int) (string, error) {
	if err := a.guard(ctxName); err != nil {
		return "", err
	}
	return a.helmRun(ctxName, ns, "rollback", name, strconv.Itoa(revision))
}

func (a *App) HelmUninstall(ctxName, ns, name string) (string, error) {
	if err := a.guard(ctxName); err != nil {
		return "", err
	}
	return a.helmRun(ctxName, ns, "uninstall", name)
}

// helmBare runs helm without cluster flags (chart inspection).
func (a *App) helmBare(args ...string) (string, error) {
	bin, err := exec.LookPath("helm")
	if err != nil {
		return "", fmt.Errorf("il comando helm non è installato (non è nel PATH)")
	}
	ctx, cancel := a.to(2 * time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, args...).CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("helm: %s", strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

func chartArgs(chart, repo, version string) []string {
	args := []string{chart}
	if repo != "" {
		args = append(args, "--repo", repo)
	}
	if version != "" {
		args = append(args, "--version", version)
	}
	return args
}

// HelmShowValues returns the default values.yaml of a chart (path, repo/name with a repo URL, or oci://).
func (a *App) HelmShowValues(chart, repo, version string) (string, error) {
	return a.helmBare(append([]string{"show", "values"}, chartArgs(chart, repo, version)...)...)
}

// HelmInstall installs a release, or upgrades it (keeping previous values unless new ones are given).
func (a *App) HelmInstall(ctxName, ns, release, chart, repo, version, values string, upgrade bool) (string, error) {
	if err := a.guard(ctxName); err != nil {
		return "", err
	}
	args := []string{"install", release}
	if upgrade {
		args = []string{"upgrade", release}
	} else {
		args = append(args, "--create-namespace")
	}
	args = append(args, chartArgs(chart, repo, version)...)
	if strings.TrimSpace(values) != "" {
		f, err := os.CreateTemp("", "podpilot-values-*.yaml")
		if err != nil {
			return "", err
		}
		defer os.Remove(f.Name())
		if _, err := f.WriteString(values); err != nil {
			return "", err
		}
		f.Close()
		args = append(args, "-f", f.Name())
	} else if upgrade {
		args = append(args, "--reuse-values")
	}
	return a.helmRun(ctxName, ns, args...)
}
