//go:build windows

package app

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode/utf16"

	"github.com/UserExistsError/conpty"
)

func platformShells() []shellSpec {
	var out []shellSpec
	for _, n := range []struct{ id, name, exe string }{
		{"pwsh", "PowerShell 7", "pwsh.exe"}, {"powershell", "Windows PowerShell", "powershell.exe"}, {"cmd", "Prompt dei comandi", "cmd.exe"},
	} {
		if p, err := exec.LookPath(n.exe); err == nil {
			out = append(out, shellSpec{ID: n.id, Name: n.name, Path: p})
		}
	}
	for _, base := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")} {
		if base == "" {
			continue
		}
		if p := filepath.Join(base, "Git", "bin", "bash.exe"); fileExists(p) {
			out = append(out, shellSpec{ID: "gitbash", Name: "Git Bash", Path: p, Args: []string{"--login", "-i"}})
			break
		}
	}
	// WSL distributions: "wsl -l -q" prints UTF-16LE
	if wsl, err := exec.LookPath("wsl.exe"); err == nil {
		if raw, err := exec.Command(wsl, "-l", "-q").Output(); err == nil {
			u := make([]uint16, 0, len(raw)/2)
			for i := 0; i+1 < len(raw); i += 2 {
				u = append(u, uint16(raw[i])|uint16(raw[i+1])<<8)
			}
			for _, d := range strings.Fields(strings.ReplaceAll(string(utf16.Decode(u)), "\ufeff", "")) {
				out = append(out, shellSpec{ID: "wsl:" + d, Name: "WSL · " + d, Path: wsl, Args: []string{"-d", d}})
			}
		}
	}
	return out
}

func fileExists(p string) bool { st, err := os.Stat(p); return err == nil && !st.IsDir() }

func startPTY(s shellSpec, env []string, cols, rows int) (io.ReadWriteCloser, func(int, int), func(), error) {
	line := `"` + s.Path + `"`
	for _, a := range s.Args {
		line += ` "` + a + `"`
	}
	opts := []conpty.ConPtyOption{conpty.ConPtyDimensions(cols, rows), conpty.ConPtyEnv(env)}
	if h, err := os.UserHomeDir(); err == nil {
		opts = append(opts, conpty.ConPtyWorkDir(h))
	}
	cp, err := conpty.Start(line, opts...)
	if err != nil {
		return nil, nil, nil, err
	}
	resize := func(c, r int) { _ = cp.Resize(c, r) }
	return cp, resize, func() { _ = cp.Close() }, nil
}
