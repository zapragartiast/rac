package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"radiant/rac/backend"
	"radiant/rac/evaluate"
	"radiant/rac/internal/testkit"
	"radiant/rac/plan"
	"radiant/rac/state"
)

func TestValidateExitCodes(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  string
		wantErr  string
	}{
		{
			name:     "valid recipe",
			args:     []string{"validate", "../../examples/webapp-production.rcp"},
			wantCode: exitOK,
			wantOut:  "Recipe webapp-production@1.0.0 is valid.",
		},
		{
			name:     "invalid recipe",
			args:     []string{"validate", "--no-color", "../../recipe/testdata/invalid/floating-version.rcp"},
			wantCode: exitInvalid,
			wantErr:  "Error: Floating version",
		},
		{
			name:     "missing file",
			args:     []string{"validate", "does-not-exist.rcp"},
			wantCode: exitUsage,
			wantErr:  "Cannot read Recipe",
		},
		{
			name:     "too many arguments",
			args:     []string{"validate", "a.rcp", "b.rcp"},
			wantCode: exitUsage,
			wantErr:  "accepts at most 1 arg",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := Execute(tt.args, &stdout, &stderr)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d\nstderr: %s", code, tt.wantCode, stderr.String())
			}
			if !strings.Contains(stdout.String(), tt.wantOut) {
				t.Errorf("stdout = %q, want it to contain %q", stdout.String(), tt.wantOut)
			}
			if !strings.Contains(stderr.String(), tt.wantErr) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), tt.wantErr)
			}
		})
	}
}

type fakeDetector map[string]string

func (f fakeDetector) Detect(_ context.Context, s backend.Spec) backend.Availability {
	v, ok := f[s.Name]
	if !ok {
		return backend.Availability{Backend: s.Name, Reason: s.Binary + " not found on PATH"}
	}
	return backend.Availability{Backend: s.Name, Path: "/usr/bin/" + s.Binary, Version: v, Found: true}
}

func withDetector(t *testing.T, d backend.Detector) {
	t.Helper()
	old := detector
	detector = d
	t.Cleanup(func() { detector = old })
}

func copyExample(t *testing.T) string {
	t.Helper()
	src, err := os.ReadFile("../../examples/webapp-production.rcp")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "recipe.rcp")
	if err := os.WriteFile(path, src, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLockWritesThenKeepsLock(t *testing.T) {
	withDetector(t, fakeDetector{"opentofu": "1.10.6", "ansible": "2.18.3"})
	path := copyExample(t)

	var out, errb bytes.Buffer
	if code := Execute([]string{"lock", path}, &out, &errb); code != exitOK {
		t.Fatalf("first lock: exit %d\n%s", code, errb.String())
	}
	if !strings.Contains(out.String(), "created") {
		t.Errorf("first lock should create the file:\n%s", out.String())
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(path), "recipe.lock")); err != nil {
		t.Fatalf("recipe.lock not written: %v", err)
	}

	out.Reset()
	if code := Execute([]string{"lock", path}, &out, &errb); code != exitOK {
		t.Fatalf("second lock: exit %d\n%s", code, errb.String())
	}
	if !strings.Contains(out.String(), "unchanged") {
		t.Errorf("second lock should leave the file unchanged:\n%s", out.String())
	}

	// The lock now names OpenTofu; removing it must fail, not fall back.
	withDetector(t, fakeDetector{"terraform": "1.9.0", "ansible": "2.18.3"})
	errb.Reset()
	if code := Execute([]string{"lock", "--no-color", path}, &out, &errb); code != exitInvalid {
		t.Fatalf("missing locked backend: exit %d", code)
	}
	if !strings.Contains(errb.String(), "Locked backend not available") {
		t.Errorf("stderr = %s", errb.String())
	}

	// Doctor reports the same problem against the lock.
	out.Reset()
	if code := Execute([]string{"doctor", path}, &out, &errb); code != exitInvalid {
		t.Fatalf("doctor: exit %d\n%s", code, out.String())
	}
	for _, want := range []string{"Locked backend not available", "tofu not found"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("doctor output lacks %q:\n%s", want, out.String())
		}
	}
}

func TestDoctorWithoutLock(t *testing.T) {
	withDetector(t, fakeDetector{"opentofu": "1.10.6", "ansible": "2.18.3"})
	var out, errb bytes.Buffer
	path := filepath.Join(t.TempDir(), "recipe.rcp")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if code := Execute([]string{"doctor", path}, &out, &errb); code != exitOK {
		t.Fatalf("doctor: exit %d\n%s", code, out.String())
	}
	for _, want := range []string{"opentofu", "terraform not found on PATH", "infra", "host"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("doctor output lacks %q:\n%s", want, out.String())
		}
	}
}

func TestPlanFirstDeployThenChanges(t *testing.T) {
	withDetector(t, fakeDetector{"opentofu": "1.10.6", "ansible": "2.18.3"})
	path := copyExample(t)
	dir := filepath.Dir(path)

	var out, errb bytes.Buffer
	planFile := filepath.Join(dir, "plan.json")
	if code := Execute([]string{"plan", path, "-out", planFile}, &out, &errb); code != exitOK {
		t.Fatalf("plan: exit %d\n%s", code, errb.String())
	}
	t.Logf("first plan:\n%s", out.String())
	for _, want := range []string{"Lock", "created", "nothing deployed yet", "Phase 1", "Infrastructure", "opentofu",
		"Phase 6", "Evaluate", "11 to create", "every change runs without approval", "saved to"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("first plan lacks %q", want)
		}
	}
	if fi, err := os.Stat(planFile); err != nil {
		t.Errorf("plan file not written: %v", err)
	} else if fi.Mode().Perm() != 0o600 {
		t.Errorf("plan file mode = %v, want 0600", fi.Mode().Perm())
	}
	if _, err := os.Stat(filepath.Join(dir, ".rac")); !os.IsNotExist(err) {
		t.Error("plan must not create the state store")
	}

	// Pretend the first plan was applied.
	raw, err := os.ReadFile(planFile)
	if err != nil {
		t.Fatal(err)
	}
	p, err := plan.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	st, err := state.Open(context.Background(), state.PathFor(path))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.RecordApplied(context.Background(), state.Applied{
		Recipe: p.Recipe.Name, Version: p.Recipe.Version, LockDigest: p.LockDigest,
		Model: p.Desired, AppliedAt: time.Date(2026, 11, 6, 9, 0, 0, 0, time.UTC),
	}); err != nil {
		t.Fatal(err)
	}
	_ = st.Close()

	// More workers, and Redis removed.
	src, _ := os.ReadFile(path)
	edited := strings.Replace(string(src), "replicas = 2", "replicas = 3", 1)
	edited = strings.Replace(edited, "  datastore \"redis\" {\n    version = \"8\"\n    role    = \"cache\"\n  }\n", "", 1)
	edited = strings.Replace(edited, "      REDIS_URL    = datastore.redis.url\n", "", 1)
	if err := os.WriteFile(path, []byte(edited), 0o600); err != nil {
		t.Fatal(err)
	}

	out.Reset()
	errb.Reset()
	if code := Execute([]string{"plan", path}, &out, &errb); code != exitOK {
		t.Fatalf("second plan: exit %d\n%s", code, errb.String())
	}
	t.Logf("second plan:\n%s", out.String())
	for _, want := range []string{"webapp-production@1.0.0, applied 2026-11-06 09:00 UTC", "updated",
		"~ app.process.worker", "replicas: 2 → 3", "restart",
		"- datastore.redis", "forbidden", "env.REDIS_URL",
		"refused without --allow-destroy and a typed confirmation: datastore.redis", "not saved"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("second plan lacks %q", want)
		}
	}
}

// withFakes replaces everything that would reach the outside.
func withFakes(t *testing.T, fake *testkit.Tofu, prober *testkit.Prober) {
	t.Helper()
	oldExec, oldEnv, oldWaiter, oldProber, oldChecks := tofuExec, getenv, hostWaiter, hostProber, deployChecks
	tofuExec, getenv = fake, func(string) string { return "token" }
	hostWaiter = func(context.Context, ssh.Signer, string, string) (string, error) {
		return "ssh-ed25519 AAAAhostkey", nil
	}
	hostProber = func(context.Context, ssh.Signer, string, string) (evaluate.Prober, func(), error) {
		return prober, func() {}, nil
	}
	deployChecks = evaluate.Options{Attempts: 1}
	t.Cleanup(func() {
		tofuExec, getenv, hostWaiter, hostProber, deployChecks = oldExec, oldEnv, oldWaiter, oldProber, oldChecks
	})
}

func TestStatusEvaluateReconcileBeforeDeploy(t *testing.T) {
	path := copyExample(t)
	var out, errb bytes.Buffer
	if code := Execute([]string{"status", "--recipe", path}, &out, &errb); code != exitOK {
		t.Fatalf("status: %d %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "webapp-production: nothing deployed yet") {
		t.Errorf("status = %s", out.String())
	}
	for _, sub := range []string{"evaluate", "reconcile"} {
		errb.Reset()
		if code := Execute([]string{sub, "--recipe", path}, &out, &errb); code != exitUsage {
			t.Fatalf("%s: exit %d", sub, code)
		}
		if !strings.Contains(errb.String(), "nothing has been applied to webapp-production") {
			t.Errorf("%s stderr = %s", sub, errb.String())
		}
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(path), ".rac")); !os.IsNotExist(err) {
		t.Error("looking at nothing must not create state or a deploy key")
	}
}

func TestDeployThenObserve(t *testing.T) {
	withDetector(t, fakeDetector{"opentofu": "1.10.6", "ansible": "2.18.3"})
	fake := &testkit.Tofu{Responses: map[string]testkit.Response{
		"plan": {Code: 2}, "show": {Stdout: testkit.CreateAll}, "output": {Stdout: testkit.Outputs},
	}}
	prober := testkit.HealthyProber(time.Now())
	withFakes(t, fake, prober)

	path := copyExample(t)
	planFile := filepath.Join(filepath.Dir(path), "plan.json")
	var out, errb bytes.Buffer
	if code := Execute([]string{"plan", path, "-out", planFile}, &out, &errb); code != exitOK {
		t.Fatalf("plan: %d %s", code, errb.String())
	}

	out.Reset()
	errb.Reset()
	code := Execute([]string{"deploy", planFile, "--recipe", path}, &out, &errb)
	t.Logf("deploy stdout:\n%s\nstderr:\n%s", out.String(), errb.String())
	if code != exitOK {
		t.Fatalf("deploy: exit %d", code)
	}
	for _, want := range []string{"Deploy key SHA256:", "ORDER #1  app.example.com", "webapp-production@1.0.0",
		"opentofu 1.10.6, ansible 2.18.3", "applied  4 outputs", "host key pinned", "Evaluate", "16 derived checks, 1 explicit check", "READY"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("deploy output lacks %q", want)
		}
	}
	if fake.Called() != "init plan show apply output host-stack.yml tls.yml application.yml" {
		t.Errorf("tofu calls = %q", fake.Called())
	}

	out.Reset()
	if code := Execute([]string{"status", "--recipe", path}, &out, &errb); code != exitOK {
		t.Fatalf("status: %d %s", code, errb.String())
	}
	t.Logf("status:\n%s", out.String())
	for _, want := range []string{"READY", "webapp-production@1.0.0", "#1 READY", "ok  16 derived checks"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("status lacks %q", want)
		}
	}

	out.Reset()
	if code := Execute([]string{"evaluate", "--recipe", path}, &out, &errb); code != exitOK {
		t.Fatalf("evaluate: %d %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "HEALTHY") {
		t.Errorf("evaluate = %s", out.String())
	}

	prober.FailRemote = []string{"pg_isready"}
	out.Reset()
	if code := Execute([]string{"evaluate", "--recipe", path}, &out, &errb); code != exitInvalid {
		t.Fatalf("a failing check should exit %d, got %d", exitInvalid, code)
	}
	for _, want := range []string{"FAILED", "x datastore.postgresql.accepts", "DEGRADED"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("evaluate lacks %q:\n%s", want, out.String())
		}
	}

	out.Reset()
	if code := Execute([]string{"reconcile", "--recipe", path}, &out, &errb); code != exitInvalid {
		t.Fatalf("drift should exit %d, got %d", exitInvalid, code)
	}
	if !strings.Contains(out.String(), "health") || !strings.Contains(out.String(), "datastore.postgresql.accepts") {
		t.Errorf("reconcile = %s", out.String())
	}

	prober.FailRemote = nil
	fake.Responses = map[string]testkit.Response{"plan": {Code: 0}}
	out.Reset()
	if code := Execute([]string{"reconcile", "webapp-production", "--recipe", path}, &out, &errb); code != exitOK {
		t.Fatalf("reconcile: %d\n%s", code, out.String())
	}
	if !strings.Contains(out.String(), "none") || !strings.Contains(out.String(), "HEALTHY") {
		t.Errorf("reconcile = %s", out.String())
	}

	out.Reset()
	if code := Execute([]string{"status", "webapp-production", "--recipe", path}, &out, &errb); code != exitOK {
		t.Fatalf("status: %d", code)
	}
	if !strings.Contains(out.String(), "Reconciled") || !strings.Contains(out.String(), "HEALTHY") {
		t.Errorf("status = %s", out.String())
	}

	// Editing the Recipe after planning makes the saved plan stale.
	src, _ := os.ReadFile(path)
	if err := os.WriteFile(path, []byte(strings.Replace(string(src), "replicas = 2", "replicas = 3", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	errb.Reset()
	if code := Execute([]string{"deploy", planFile, "--recipe", path}, &out, &errb); code != exitUsage {
		t.Fatalf("stale plan: exit %d", code)
	}
	if !strings.Contains(errb.String(), "stale plan: the Recipe changed") {
		t.Errorf("stderr = %s", errb.String())
	}
}
