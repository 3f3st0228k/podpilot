//go:build !windows

package app

import (
	"bufio"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/creack/pty"
)

func platformShells() []shellSpec {
	var out []shellSpec
	seen := map[string]bool{}
	add := func(p string) {
		if p == "" || seen[p] {
			return
		}
		if st, err := os.Stat(p); err != nil || st.IsDir() {
			return
		}
		seen[p] = true
		out = append(out, shellSpec{ID: p, Name: filepath.Base(p), Path: p, Args: []string{"-l"}})
	}
	add(os.Getenv("SHELL")) // the user's own shell first
	if f, err := os.Open("/etc/shells"); err == nil {
		defer f.Close()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			if l := sc.Text(); len(l) > 0 && l[0] == '/' {
				add(l)
			}
		}
	}
	return out
}

func startPTY(s shellSpec, env []string, cols, rows int) (io.ReadWriteCloser, func(int, int), func(), error) {
	cmd := exec.Command(s.Path, s.Args...)
	cmd.Env = append(env, "TERM=xterm-256color")
	if h, err := os.UserHomeDir(); err == nil {
		cmd.Dir = h
	}
	f, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
	if err != nil {
		return nil, nil, nil, err
	}
	resize := func(c, r int) { _ = pty.Setsize(f, &pty.Winsize{Cols: uint16(c), Rows: uint16(r)}) }
	stop := func() {
		_ = cmd.Process.Kill()
		go func() { _ = cmd.Wait() }()
	}
	return f, resize, stop, nil
}
