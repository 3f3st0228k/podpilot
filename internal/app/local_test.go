//go:build !windows

package app

import (
	"encoding/base64"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestLocalShell(t *testing.T) {
	a := NewApp()
	var mu sync.Mutex
	var out strings.Builder
	a.emit = func(ev string, data ...any) {
		if m, ok := data[0].(map[string]any); ok {
			if d, ok := m["data"].(string); ok {
				b, _ := base64.StdEncoding.DecodeString(d)
				mu.Lock()
				out.Write(b)
				mu.Unlock()
			}
		}
	}
	shells := a.LocalShells()
	if len(shells) == 0 {
		t.Skip("no shell found")
	}
	id, err := a.StartLocalShell("", shells[0].ID, 100, 30)
	if err != nil {
		t.Fatal(err)
	}
	defer a.StopLocal(id)
	a.LocalResize(id, 120, 40)
	time.Sleep(300 * time.Millisecond)
	a.LocalInput(id, "echo pp-$((6*7))\n")
	for i := 0; i < 50; i++ {
		mu.Lock()
		ok := strings.Contains(out.String(), "pp-42")
		mu.Unlock()
		if ok {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("no echo, got %q", out.String())
}
