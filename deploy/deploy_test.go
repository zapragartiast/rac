package deploy_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"radiant/rac/adapter"
	"radiant/rac/backend/ansible"
	"radiant/rac/backend/sshhost"
	"radiant/rac/backend/tofu"
	"radiant/rac/deploy"
	"radiant/rac/internal/testkit"
	"radiant/rac/model"
	"radiant/rac/plan"
	"radiant/rac/recipe"
	"radiant/rac/resolve"
	"radiant/rac/secrets"
	"radiant/rac/state"
)

const (
	testPassword = "pa55-w0rd-unique"
	testHostKey  = "ssh-ed25519 AAAAhostkey"
)

func desired(t *testing.T) model.Model {
	t.Helper()
	res, diags := recipe.Load("../examples/webapp-production.rcp")
	if diags.HasErrors() || res.Recipe == nil {
		t.Fatal(diags.Error())
	}
	r, diags := resolve.Resolve(context.Background(), res.Recipe, res.Source, nil, resolve.Options{
		Registry: adapter.Builtin(), Detector: testkit.Detector{"opentofu": "1.10.6", "ansible": "2.18.3"},
	})
	if diags.HasErrors() || r == nil {
		t.Fatal(diags.Error())
	}
	return model.Build(res.Recipe, res.Source, r)
}

func newPlan(t *testing.T, prev *model.Model) *plan.Plan {
	t.Helper()
	return plan.New(plan.Input{
		Desired: desired(t),
		Recipe:  plan.RecipeRef{Name: "webapp-production", Version: "1.0.0", Digest: "sha256:r"},
		Prev:    prev, LockDigest: "sha256:l",
	})
}

type rig struct {
	store *state.Store
	fake  *testkit.Tofu
	ex    *deploy.Executor
	dir   string
	// pinned records what the waiter was asked to verify.
	pinned []string
}

func newRig(t *testing.T, responses map[string]testkit.Response) *rig {
	t.Helper()
	dir := t.TempDir()
	st, err := state.Open(context.Background(), filepath.Join(dir, "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	fake := &testkit.Tofu{Responses: responses}
	now := time.Date(2026, 11, 6, 10, 0, 0, 0, time.UTC)
	r := &rig{store: st, fake: fake, dir: dir}
	r.ex = &deploy.Executor{
		Store:   st,
		WorkDir: dir,
		Runner: func(string) (tofu.Runner, error) {
			return tofu.Runner{Binary: "tofu", Exec: fake}, nil
		},
		Ansible: func() (ansible.Runner, error) {
			return ansible.Runner{Binary: "ansible-playbook", Exec: fake}, nil
		},
		Waiter: func(_ context.Context, _, pinned string) (string, error) {
			r.pinned = append(r.pinned, pinned)
			return testHostKey, nil
		},
		Secrets:   secrets.Env{Getenv: func(string) string { return testPassword }},
		Registry:  adapter.Builtin(),
		KeyPath:   filepath.Join(dir, "deploy_key"),
		DeployKey: "ssh-ed25519 AAAAtest rac",
		Owner:     "test",
		LeaseTTL:  time.Hour,
		Now:       func() time.Time { return now },
		Getenv:    func(string) string { return "token" },
	}
	return r
}

var allPhases = map[string]testkit.Response{
	"plan": {Code: 2}, "show": {Stdout: testkit.CreateAll}, "output": {Stdout: testkit.Outputs},
}

func approve(t *testing.T, p *plan.Plan, a deploy.Approvals) *deploy.ApprovedPlan {
	t.Helper()
	ap, err := deploy.Approve(p, a)
	if err != nil {
		t.Fatal(err)
	}
	return ap
}

func TestRunsEveryPhaseUpToEvaluate(t *testing.T) {
	r := newRig(t, allPhases)
	rep, err := r.ex.Run(context.Background(), approve(t, newPlan(t, nil), deploy.Approvals{}))
	if !errors.Is(err, deploy.ErrIncomplete) || !strings.Contains(err.Error(), "Evaluate") {
		t.Fatalf("expected to stop before Evaluate, got %v", err)
	}
	if got := r.fake.Called(); got != "init plan show apply output host-stack.yml tls.yml application.yml" {
		t.Errorf("calls = %q", got)
	}
	if rep == nil || len(rep.Phases) != 6 {
		t.Fatalf("report = %+v", rep)
	}
	want := []string{"applied", "ready", "applied", "applied", "applied", "not run"}
	for i, ph := range rep.Phases {
		if ph.Status != want[i] {
			t.Errorf("phase %d (%s) = %s, want %s", i+1, ph.Phase.Name, ph.Status, want[i])
		}
	}
	ctx := context.Background()
	out, err := r.store.Outputs(ctx, "webapp-production")
	if err != nil {
		t.Fatal(err)
	}
	for name, v := range map[string]string{
		"server.ipv4": "203.0.113.10", "domain.fqdn": "app.example.com", "server.host_key": testHostKey,
		"datastore.postgresql.host": "127.0.0.1", "datastore.redis.port": "6379", "runtime.node.path": "/usr/bin/node",
		"proxy.nginx.upstream": "127.0.0.1:3000",
	} {
		if out[name] != v {
			t.Errorf("output %s = %q, want %q", name, out[name], v)
		}
	}
	for _, phase := range []string{"Infrastructure", "Wait for host", "Host stack", "TLS", "Application"} {
		rec, err := r.store.LastPhase(ctx, "webapp-production", phase)
		if err != nil || rec == nil || rec.Status != state.PhaseSucceeded {
			t.Errorf("phase record %s = %+v, %v", phase, rec, err)
		}
	}
	if applied, _ := r.store.LastApplied(ctx, "webapp-production"); applied != nil {
		t.Error("an incomplete deploy must not be recorded as applied")
	}
}

// Secrets reach the phase through a temporary 0600 file and nowhere else.
func TestSecretsStayOutOfEverythingStored(t *testing.T) {
	r := newRig(t, allPhases)
	var secretsFiles []string
	var sawURL, sawToken bool
	r.fake.OnRun = func(_ string, _ []string, args []string) {
		if !strings.HasSuffix(args[0], ".yml") {
			return
		}
		file := strings.TrimPrefix(args[2], "@")
		secretsFiles = append(secretsFiles, file)
		fi, err := os.Stat(file)
		if err != nil {
			t.Errorf("secrets file: %v", err)
			return
		}
		if fi.Mode().Perm() != 0o600 {
			t.Errorf("secrets file mode = %v", fi.Mode().Perm())
		}
		b, err := os.ReadFile(file)
		if err != nil {
			t.Error(err)
			return
		}
		if strings.Contains(string(b), "postgresql://app:"+testPassword+"@127.0.0.1:5432/app") {
			sawURL = true
		}
		if args[0] == "tls.yml" && strings.Contains(string(b), `"cloudflare_api_token": "token"`) {
			sawToken = true
		}
		if args[0] != "tls.yml" && strings.Contains(string(b), "cloudflare_api_token") {
			t.Errorf("%s received the DNS token", args[0])
		}
	}
	ctx := context.Background()
	if _, err := r.ex.Run(ctx, approve(t, newPlan(t, nil), deploy.Approvals{})); !errors.Is(err, deploy.ErrIncomplete) {
		t.Fatal(err)
	}
	if !sawURL || !sawToken {
		t.Errorf("secrets not delivered: url=%v token=%v", sawURL, sawToken)
	}
	for _, f := range secretsFiles {
		if _, err := os.Stat(f); !os.IsNotExist(err) {
			t.Errorf("secrets file %s outlived its phase", f)
		}
	}
	out, err := r.store.Outputs(ctx, "webapp-production")
	if err != nil {
		t.Fatal(err)
	}
	for name, v := range out {
		if strings.Contains(v, testPassword) {
			t.Errorf("output %s holds the password", name)
		}
	}
	if _, ok := out["datastore.postgresql.url"]; ok {
		t.Error("the URL holds a password and must not be stored")
	}
	err = filepath.WalkDir(r.dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if strings.Contains(string(b), testPassword) {
			t.Errorf("%s holds the password", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestFailureIsRedacted(t *testing.T) {
	responses := map[string]testkit.Response{
		"plan": {Code: 2}, "show": {Stdout: testkit.CreateAll}, "output": {Stdout: testkit.Outputs},
		"host-stack.yml": {Code: 2, Stdout: "fatal: role failed with password " + testPassword},
	}
	r := newRig(t, responses)
	_, err := r.ex.Run(context.Background(), approve(t, newPlan(t, nil), deploy.Approvals{}))
	if err == nil {
		t.Fatal("expected a failure")
	}
	if strings.Contains(err.Error(), testPassword) || !strings.Contains(err.Error(), "***") {
		t.Errorf("error not redacted: %v", err)
	}
	rec, _ := r.store.LastPhase(context.Background(), "webapp-production", "Host stack")
	if rec == nil || rec.Status != state.PhaseFailed || strings.Contains(rec.Detail, testPassword) {
		t.Errorf("record = %+v", rec)
	}
	if strings.Contains(r.fake.Called(), "tls.yml") {
		t.Error("later phases must not run after a failure")
	}
}

func TestHostKeyIsPinnedAndVerified(t *testing.T) {
	r := newRig(t, allPhases)
	ctx := context.Background()
	if _, err := r.ex.Run(ctx, approve(t, newPlan(t, nil), deploy.Approvals{})); !errors.Is(err, deploy.ErrIncomplete) {
		t.Fatal(err)
	}
	if _, err := r.ex.Run(ctx, approve(t, newPlan(t, nil), deploy.Approvals{})); !errors.Is(err, deploy.ErrIncomplete) {
		t.Fatal(err)
	}
	if len(r.pinned) != 2 || r.pinned[0] != "" || r.pinned[1] != testHostKey {
		t.Errorf("pinned = %q; first contact should pin, the next should verify", r.pinned)
	}
	kh, err := os.ReadFile(filepath.Join(r.dir, "workspaces", "host-ansible", "known_hosts"))
	if err != nil || string(kh) != "203.0.113.10 "+testHostKey+"\n" {
		t.Errorf("known_hosts = %q, %v", kh, err)
	}
	inv, err := os.ReadFile(filepath.Join(r.dir, "workspaces", "host-ansible", "inventory.json"))
	if err != nil || !strings.Contains(string(inv), "StrictHostKeyChecking=yes") {
		t.Errorf("inventory = %s, %v", inv, err)
	}
}

func TestChangedHostKeyStopsBeforeConfiguring(t *testing.T) {
	r := newRig(t, allPhases)
	r.ex.Waiter = func(context.Context, string, string) (string, error) {
		return "", sshhost.ErrHostKeyChanged
	}
	_, err := r.ex.Run(context.Background(), approve(t, newPlan(t, nil), deploy.Approvals{}))
	if err == nil || !strings.Contains(err.Error(), "host key changed") {
		t.Fatalf("got %v", err)
	}
	if strings.Contains(r.fake.Called(), ".yml") {
		t.Errorf("nothing may be configured: %s", r.fake.Called())
	}
}

func TestPreflightStopsBeforeCreatingAnything(t *testing.T) {
	r := newRig(t, allPhases)
	r.ex.Secrets = secrets.Env{Getenv: func(string) string { return "" }}
	_, err := r.ex.Run(context.Background(), approve(t, newPlan(t, nil), deploy.Approvals{}))
	if err == nil || !strings.Contains(err.Error(), "RAC_SECRET_PRODUCTION_APP_POSTGRES") {
		t.Fatalf("got %v", err)
	}
	if r.fake.Called() != "" {
		t.Errorf("no backend may run: %s", r.fake.Called())
	}
}

func TestNoChangesSkipsApply(t *testing.T) {
	r := newRig(t, map[string]testkit.Response{"plan": {Code: 0}, "output": {Stdout: testkit.Outputs}})
	rep, _ := r.ex.Run(context.Background(), approve(t, newPlan(t, nil), deploy.Approvals{}))
	if got := r.fake.Called(); strings.Contains(got, "show") || strings.Contains(got, "apply") {
		t.Errorf("calls = %q, want no show or apply", got)
	}
	if rep == nil || len(rep.Phases) == 0 {
		t.Fatalf("report = %+v", rep)
	}
	if rep.Phases[0].Status != "unchanged" {
		t.Errorf("status = %s", rep.Phases[0].Status)
	}
}

func TestGuardrailStopsUnapprovedDelete(t *testing.T) {
	// The RaC plan says create; OpenTofu says it would replace the server.
	r := newRig(t, map[string]testkit.Response{
		"plan": {Code: 2},
		"show": {Stdout: `{"resource_changes": [{"address": "hcloud_server.server", "change": {"actions": ["delete", "create"]}}]}`},
	})
	_, err := r.ex.Run(context.Background(), approve(t, newPlan(t, nil), deploy.Approvals{}))
	if err == nil || !strings.Contains(err.Error(), "did not approve") {
		t.Fatalf("expected the guardrail, got %v", err)
	}
	if strings.Contains(r.fake.Called(), "apply") {
		t.Error("apply must not run after the guardrail fires")
	}
	rec, _ := r.store.LastPhase(context.Background(), "webapp-production", "Infrastructure")
	if rec == nil || rec.Status != state.PhaseFailed {
		t.Errorf("phase should be recorded as failed: %+v", rec)
	}
}

func TestMissingCredentialStopsBeforeBackend(t *testing.T) {
	r := newRig(t, nil)
	r.ex.Getenv = func(k string) string {
		if k == "HCLOUD_TOKEN" {
			return ""
		}
		return "x"
	}
	_, err := r.ex.Run(context.Background(), approve(t, newPlan(t, nil), deploy.Approvals{}))
	if err == nil || !strings.Contains(err.Error(), "HCLOUD_TOKEN is not set") {
		t.Fatalf("got %v", err)
	}
	if r.fake.Called() != "" {
		t.Errorf("no backend command should run, got %q", r.fake.Called())
	}
}

func TestLeaseBlocksConcurrentRun(t *testing.T) {
	r := newRig(t, nil)
	if err := r.store.Acquire(context.Background(), "webapp-production", "someone-else", time.Date(2026, 11, 6, 10, 0, 0, 0, time.UTC), time.Hour); err != nil {
		t.Fatal(err)
	}
	_, err := r.ex.Run(context.Background(), approve(t, newPlan(t, nil), deploy.Approvals{}))
	var le *state.LeaseError
	if !errors.As(err, &le) {
		t.Fatalf("expected a lease error, got %v", err)
	}
}

func TestApproveGates(t *testing.T) {
	m := desired(t)
	prev := m
	prev.Resources = append([]model.Resource(nil), m.Resources...)
	for i := range prev.Resources {
		if prev.Resources[i].ID == "domain" {
			prev.Resources[i].Attrs = map[string]string{"hostname": "old.example.com", "provider": "cloudflare", "zone": "example.com"}
		}
	}
	p := newPlan(t, &prev)
	var ge *deploy.GateError
	if _, err := deploy.Approve(p, deploy.Approvals{}); !errors.As(err, &ge) || len(ge.NeedApproval) != 1 {
		t.Fatalf("a hostname change needs approval, got %v", err)
	}
	if _, err := deploy.Approve(p, deploy.Approvals{Replace: true}); err != nil {
		t.Fatalf("--approve-replace should approve it: %v", err)
	}

	withRedis := m
	withoutRedis := model.Model{Recipe: m.Recipe, Version: m.Version}
	for _, r := range m.Resources {
		if r.ID != "datastore.redis" {
			withoutRedis.Resources = append(withoutRedis.Resources, r)
		}
	}
	forbidden := plan.New(plan.Input{Desired: withoutRedis, Prev: &withRedis})
	if _, err := deploy.Approve(forbidden, deploy.Approvals{Replace: true}); !errors.As(err, &ge) || len(ge.Refused) != 1 {
		t.Fatalf("removing a datastore must be refused even with --approve-replace, got %v", err)
	}
}

func TestCheckFresh(t *testing.T) {
	p := newPlan(t, nil)
	if err := deploy.CheckFresh(p, deploy.Current{RecipeDigest: "sha256:r", LockDigest: "sha256:l"}); err != nil {
		t.Fatal(err)
	}
	err := deploy.CheckFresh(p, deploy.Current{RecipeDigest: "sha256:other", LockDigest: "sha256:l", BaseDigest: "sha256:b"})
	if err == nil {
		t.Fatal("expected a stale plan")
	}
	if msg := err.Error(); !errors.Is(err, deploy.ErrStalePlan) || !strings.Contains(msg, "Recipe changed") ||
		!strings.Contains(msg, "deployment changed") {
		t.Errorf("got %v", err)
	}
}
