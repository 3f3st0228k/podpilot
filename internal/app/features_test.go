package app

import (
	corev1 "k8s.io/api/core/v1"
	"strings"
	"testing"
)

func TestProtectionGuard(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := NewApp()
	if a.guard("prod") != nil {
		t.Fatal("unprotected cluster must pass")
	}
	if err := a.SetProtection("prod", "readonly"); err != nil {
		t.Fatal(err)
	}
	if a.guard("prod") == nil || a.guard("dev") != nil {
		t.Fatal("readonly must block prod only")
	}
	if a.SetProtection("prod", "bogus") == nil {
		t.Fatal("unknown mode accepted")
	}
	_ = a.SetProtection("prod", "")
	if a.guard("prod") != nil || len(a.Protections()) != 0 {
		t.Fatal("protection not cleared")
	}
}

func TestBundleRoundTrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := NewApp()
	_ = a.SetProtection("prod", "confirm")
	_ = a.SaveCustomViews([]CustomView{{"Argo", "argoproj.io/v1alpha1/applications", []ViewColumn{{"Sync", "status.sync.status"}}}})
	b, err := exportBundle(`{"pp.prefs":"x"}`)
	if err != nil || strings.Contains(string(b), "kubeconfigs") {
		t.Fatalf("bundle %v %s", err, b)
	}
	_ = a.SetProtection("prod", "")
	_ = a.SaveCustomViews(nil)
	client, err := importBundle(b)
	if err != nil || client != `{"pp.prefs":"x"}` || a.Protections()["prod"] != "confirm" || len(a.CustomViews()) != 1 {
		t.Fatalf("import: %v %q %v", err, client, a.Protections())
	}
	if _, err := importBundle([]byte(`{"version":9}`)); err == nil {
		t.Fatal("bad version accepted")
	}
}

func TestSavedForwardsValidation(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := NewApp()
	if a.SaveForward("c", "ns", "services", "web", 0, 80) == nil {
		t.Fatal("random local port must be refused")
	}
	_ = a.SaveForward("c", "ns", "services", "web", 8080, 80)
	_ = a.SaveForward("c", "ns", "services", "web", 8080, 80) // duplicate
	l := a.SavedForwards()
	if len(l) != 1 || l[0].Active {
		t.Fatalf("saved: %+v", l)
	}
	_ = a.RemoveSavedForward(l[0].ID)
	if len(a.SavedForwards()) != 0 {
		t.Fatal("not removed")
	}
}

func TestAuditRules(t *testing.T) {
	// image without tag, root, no limits and a literal password must all be reported
	spec := podSpecForTest()
	got := map[string]bool{}
	for _, i := range auditSpec("Deployment", "ns", "x", spec) {
		got[i.Rule] = true
	}
	for _, r := range []string{"privileged", "imageTag", "runAsRoot", "noLimits", "secretInEnv", "hostNetwork"} {
		if !got[r] {
			t.Errorf("rule %s not triggered (got %v)", r, got)
		}
	}
}

func podSpecForTest() *corev1.PodSpec {
	priv := true
	return &corev1.PodSpec{HostNetwork: true, Containers: []corev1.Container{{
		Name: "c", Image: "nginx:latest", SecurityContext: &corev1.SecurityContext{Privileged: &priv},
		Env: []corev1.EnvVar{{Name: "DB_PASSWORD", Value: "hunter2"}},
	}}}
}
