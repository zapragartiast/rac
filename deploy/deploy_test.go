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
	"radiant/rac/backend/tofu"
	"radiant/rac/deploy"
	"radiant/rac/internal/testkit"
	"radiant/rac/model"
	"radiant/rac/plan"
	"radiant/rac/recipe"
	"radiant/rac/resolve"
	"radiant/rac/state"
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
	return &rig{store: st, fake: fake, dir: dir, ex: &deploy.Executor{
		Store:   st,
		WorkDir: dir,
		Runner: func(string) (tofu.Runner, error) {
			return tofu.Runner{Binary: "tofu", Exec: fake}, nil
		},
		DeployKey: "ssh-ed25519 AAAAtest rac",
		Owner:     "test",
		LeaseTTL:  time.Hour,
		Now:       func() time.Time { return now },
		Getenv:    func(string) string { return "token" },
	}}
}

func approve(t *testing.T, p *plan.Plan, a deploy.Approvals) *deploy.ApprovedPlan {
	t.Helper()
	ap, err := deploy.Approve(p, a)
	if err != nil {
		t.Fatal(err)
	}
	return ap
}

func TestInfrastructurePhaseAppliesAndStops(t *testing.T) {
	r := newRig(t, map[string]testkit.Response{
		"plan": {Code: 2}, "show": {Stdout: testkit.CreateAll}, "output": {Stdout: testkit.Outputs},
	})
	rep, err := r.ex.Run(context.Background(), approve(t, newPlan(t, nil), deploy.Approvals{}))
	if !errors.Is(err, deploy.ErrIncomplete) || !strings.Contains(err.Error(), "Wait for host") {
		t.Fatalf("expected to stop before Wait for host, got %v", err)
	}
	if got := r.fake.Called(); got != "init plan show apply output" {
		t.Errorf("tofu calls = %q", got)
	}
	if rep == nil || len(rep.Phases) < 2 {
		t.Fatalf("report = %+v", rep)
	}
	if rep.Phases[0].Status != "applied" || rep.Phases[1].Status != "not run" || rep.Complete {
		t.Errorf("report = %+v", rep.Phases)
	}
	out, err := r.store.Outputs(context.Background(), "webapp-production")
	if err != nil || out["server.ipv4"] != "203.0.113.10" || out["domain.fqdn"] != "app.example.com" {
		t.Errorf("outputs = %v, %v", out, err)
	}
	rec, err := r.store.LastPhase(context.Background(), "webapp-production", "Infrastructure")
	if err != nil || rec == nil || rec.Status != state.PhaseSucceeded {
		t.Errorf("phase record = %+v, %v", rec, err)
	}
	ws, err := os.ReadFile(filepath.Join(r.dir, "workspaces", "infra-opentofu", "main.tf.json"))
	if err != nil || !strings.Contains(string(ws), "hcloud_server") {
		t.Errorf("workspace not rendered: %v", err)
	}
	if applied, _ := r.store.LastApplied(context.Background(), "webapp-production"); applied != nil {
		t.Error("an incomplete deploy must not be recorded as applied")
	}
}

func TestNoChangesSkipsApply(t *testing.T) {
	r := newRig(t, map[string]testkit.Response{"plan": {Code: 0}, "output": {Stdout: testkit.Outputs}})
	rep, _ := r.ex.Run(context.Background(), approve(t, newPlan(t, nil), deploy.Approvals{}))
	if got := r.fake.Called(); got != "init plan output" {
		t.Errorf("tofu calls = %q, want no show or apply", got)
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
