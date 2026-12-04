package main

import "testing"

func TestRemoveRestoreContext(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := NewApp()
	if err := a.RemoveContext("x"); err != nil {
		t.Fatal(err)
	}
	_ = a.RemoveContext("x") // idempotent
	if h := a.HiddenContexts(); len(h) != 1 || h[0] != "x" {
		t.Fatalf("hidden = %v", h)
	}
	if err := a.RestoreContexts(); err != nil || len(a.HiddenContexts()) != 0 {
		t.Fatal("restore failed")
	}
}
