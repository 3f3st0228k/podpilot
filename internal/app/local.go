package app

import (
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"strings"

	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
)

// Local terminal: a real shell of the user's machine (PowerShell, cmd, WSL, bash, zsh...) in a PTY,
// with KUBECONFIG pointing to a private copy of the connected context so kubectl/helm just work.

type shellSpec struct {
	ID, Name string
	Path     string
	Args     []string
}

type ShellInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type localSession struct {
	rw      io.ReadWriteCloser
	resize  func(cols, rows int)
	stop    func()
	tmpFile string
}

func (a *App) LocalShells() []ShellInfo {
	out := []ShellInfo{}
	for _, s := range platformShells() {
		out = append(out, ShellInfo{s.ID, s.Name})
	}
	return out
}

// tempKubeconfig writes a kubeconfig holding only the given context (credentials stay in a 0600 temp file removed with the session).
func (a *App) tempKubeconfig(ctxName string) (string, error) {
	cfg, err := a.rules().Load()
	if err != nil {
		return "", err
	}
	cx := cfg.Contexts[ctxName]
	if cx == nil {
		return "", fmt.Errorf("contesto %q non trovato", ctxName)
	}
	one := clientcmdapi.NewConfig()
	one.Contexts[ctxName] = cx
	one.CurrentContext = ctxName
	if c := cfg.Clusters[cx.Cluster]; c != nil {
		one.Clusters[cx.Cluster] = c
	}
	if u := cfg.AuthInfos[cx.AuthInfo]; u != nil {
		one.AuthInfos[cx.AuthInfo] = u
	}
	f, err := os.CreateTemp("", "podpilot-kubeconfig-*")
	if err != nil {
		return "", err
	}
	f.Close()
	return f.Name(), clientcmd.WriteToFile(*one, f.Name())
}

// StartLocalShell opens the shell with the given ID; output arrives as "local:<id>" events ({data base64} / {end}).
// An empty cluster starts it without kubeconfig.
func (a *App) StartLocalShell(cluster, shellID string, cols, rows int) (string, error) {
	var spec *shellSpec
	for _, s := range platformShells() {
		if s.ID == shellID {
			s := s
			spec = &s
		}
	}
	if spec == nil {
		return "", fmt.Errorf("shell %q non disponibile", shellID)
	}
	env := os.Environ()
	tmp := ""
	if cluster != "" && !strings.HasPrefix(spec.ID, "wsl:") { // WSL cannot read a Windows path as KUBECONFIG
		p, err := a.tempKubeconfig(cluster)
		if err != nil {
			return "", err
		}
		tmp = p
		env = append(env, "KUBECONFIG="+p)
	}
	if cols < 10 || rows < 3 {
		cols, rows = 100, 30
	}
	rw, resize, stop, err := startPTY(*spec, env, cols, rows)
	if err != nil {
		if tmp != "" {
			os.Remove(tmp)
		}
		return "", err
	}
	id := a.nextID("local")
	s := &localSession{rw, resize, stop, tmp}
	a.smu.Lock()
	a.locals[id] = s
	a.smu.Unlock()
	go func() {
		buf := make([]byte, 16*1024)
		for {
			n, err := rw.Read(buf)
			if n > 0 {
				a.emit("local:"+id, map[string]any{"data": base64.StdEncoding.EncodeToString(buf[:n])})
			}
			if err != nil {
				break
			}
		}
		a.emit("local:"+id, map[string]any{"end": true})
		a.StopLocal(id)
	}()
	return id, nil
}

func (a *App) localGet(id string) *localSession {
	a.smu.Lock()
	defer a.smu.Unlock()
	return a.locals[id]
}

func (a *App) LocalInput(id, data string) {
	if s := a.localGet(id); s != nil {
		_, _ = s.rw.Write([]byte(data))
	}
}

func (a *App) LocalResize(id string, cols, rows int) {
	if s := a.localGet(id); s != nil && cols > 0 && rows > 0 {
		s.resize(cols, rows)
	}
}

func (a *App) StopLocal(id string) {
	a.smu.Lock()
	s := a.locals[id]
	delete(a.locals, id)
	a.smu.Unlock()
	if s != nil {
		s.stop()
		_ = s.rw.Close()
		if s.tmpFile != "" {
			os.Remove(s.tmpFile)
		}
	}
}
