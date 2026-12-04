package main

import "testing"

func TestVersionLess(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"0.1.0", "v0.2.0", true}, {"1.0.0", "v1.0.0", false}, {"1.10.0", "1.9.9", false}, {"1.0", "1.0.1", true}} {
		if got := versionLess(c.a, c.b); got != c.want {
			t.Errorf("versionLess(%q,%q)=%v", c.a, c.b, got)
		}
	}
}

func TestNewAlerts(t *testing.T) {
	cur := map[string]Alert{"pod/a/x": {Name: "x"}, "node/n": {Name: "n"}}
	if newAlerts(nil, cur) != nil {
		t.Fatal("first pass must be silent")
	}
	got := newAlerts(map[string]Alert{"pod/a/x": {}}, cur)
	if len(got) != 1 || got[0].Name != "n" {
		t.Fatalf("got %v", got)
	}
}
