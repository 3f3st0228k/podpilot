package app

import (
	"runtime"
	"runtime/debug"
)

// Set at build time: wails build -ldflags "-X podpilot/internal/app.version=1.2.3"
var version = "0.2.0"

const (
	appAuthor = "Antonio Bifulco"
	appRepo   = "https://github.com/3f3st0228k/podpilot"
)

type AppInfo struct {
	Version string `json:"version"`
	Author  string `json:"author"`
	Repo    string `json:"repo"`
	Go      string `json:"go"`
	Client  string `json:"client"` // client-go version
	OS      string `json:"os"`
	Config  string `json:"config"` // where preferences-independent settings are stored
}

func (a *App) About() AppInfo {
	i := AppInfo{Version: version, Author: appAuthor, Repo: appRepo, Go: runtime.Version(), OS: runtime.GOOS + "/" + runtime.GOARCH, Config: cfgPath()}
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, d := range bi.Deps {
			if d.Path == "k8s.io/client-go" {
				i.Client = d.Version
			}
		}
	}
	return i
}
