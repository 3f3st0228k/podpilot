package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"k8s.io/client-go/tools/clientcmd"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type config struct {
	Kubeconfigs []string          `json:"kubeconfigs"` // extra files, merged after the default ones
	Hidden      []string          `json:"hidden"`      // contexts removed from the list (kubeconfig files are never edited)
	Protect     map[string]string `json:"protect"`     // context -> "confirm" | "readonly"
	Forwards    []SavedForward    `json:"forwards"`
	Views       []CustomView      `json:"views"`
}

func cfgPath() string {
	d, _ := os.UserConfigDir()
	return filepath.Join(d, "podpilot", "config.json")
}

func loadCfg() (c config) {
	if b, err := os.ReadFile(cfgPath()); err == nil {
		_ = json.Unmarshal(b, &c)
	}
	return
}

func saveCfg(c config) error {
	if err := os.MkdirAll(filepath.Dir(cfgPath()), 0o700); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(c, "", "  ")
	return os.WriteFile(cfgPath(), b, 0o600)
}

// rules = default kubeconfig resolution (KUBECONFIG / ~/.kube/config) + the files added in the app.
func (a *App) rules() *clientcmd.ClientConfigLoadingRules {
	r := clientcmd.NewDefaultClientConfigLoadingRules()
	r.Precedence = append(r.Precedence, loadCfg().Kubeconfigs...)
	return r
}

func (a *App) Kubeconfigs() []string { return loadCfg().Kubeconfigs }

// AddKubeconfig asks for a kubeconfig file and adds its contexts to the app.
func (a *App) AddKubeconfig() ([]string, error) {
	p, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: "Scegli un kubeconfig"})
	if err != nil || p == "" {
		return nil, err
	}
	cfg, err := clientcmd.LoadFromFile(p)
	if err != nil {
		return nil, fmt.Errorf("kubeconfig non valido: %w", err)
	}
	c := loadCfg()
	for _, x := range c.Kubeconfigs {
		if x == p {
			return a.Kubeconfigs(), nil
		}
	}
	c.Kubeconfigs = append(c.Kubeconfigs, p)
	if err := saveCfg(c); err != nil {
		return nil, err
	}
	_ = cfg
	return c.Kubeconfigs, nil
}

func (a *App) RemoveKubeconfig(p string) ([]string, error) {
	c := loadCfg()
	var keep []string
	for _, x := range c.Kubeconfigs {
		if x != p {
			keep = append(keep, x)
		}
	}
	c.Kubeconfigs = keep
	return keep, saveCfg(c)
}

// SaveText asks where to save and writes content (log export, CSV...).
func (a *App) SaveText(name, content string) (string, error) {
	p, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{DefaultFilename: name})
	if err != nil || p == "" {
		return "", err
	}
	return p, os.WriteFile(p, []byte(content), 0o600)
}

func (a *App) OpenURL(u string) { runtime.BrowserOpenURL(a.ctx, u) }

func (a *App) HiddenContexts() []string { return loadCfg().Hidden }

// RemoveContext hides a context from PodPilot; the kubeconfig file itself is left untouched.
func (a *App) RemoveContext(name string) error {
	c := loadCfg()
	for _, h := range c.Hidden {
		if h == name {
			return nil
		}
	}
	c.Hidden = append(c.Hidden, name)
	a.mu.Lock()
	delete(a.clients, name)
	a.mu.Unlock()
	return saveCfg(c)
}

func (a *App) RestoreContexts() error {
	c := loadCfg()
	c.Hidden = nil
	return saveCfg(c)
}
