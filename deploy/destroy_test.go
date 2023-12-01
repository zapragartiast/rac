package deploy_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"radiant/rac/deploy"
	"radiant/rac/internal/testkit"
	"radiant/rac/plan"
	"radiant/rac/state"
)

var destroyAll = map[string]testkit.Response{"plan": {Code: 2}, "show": {Stdout: testkit.DestroyAll}}

func destroyPlan(t *testing.T, prev *state.Applied) *plan.Plan {
	t.Helper()
	in := plan.Input{
		Desired:    desired(t),
		Recipe:     plan.RecipeRef{Name: "webapp-production", Version: "1.0.0", Digest: "sha256:r"},
		LockDigest: "sha256:l",
	}
	if prev != nil {
		d, err := prev.Digest()
		if err != nil {
			t.Fatal(err)
		}
		in.Prev, in.Base = &prev.Model, &plan.Base{Version: prev.Version, Digest: d}
	}
	return plan.NewDestroy(in)
}

// withBackendState gives the Infrastructure workspace an OpenTofu state, as a
// first deploy that created a server and then failed leaves it.
func withBackendState(t *testing.T, r *rig) string {
	t.Helper()
	path := filepath.Join(r.dir, "workspaces", "infra-opentofu", "terraform.tfstate")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

var none = deploy.DestroyOptions{}

func TestDestroyDeletesAndForgets(t *testing.T) {
	r := newRig(t, allPhases)
	a := deployed(t, r)
	r.fake.Calls = nil
	r.fake.Responses = destroyAll
	var planArgs []string
	r.fake.OnRun = func(_ string, _ []string, args []string) {
		if args[0] == "plan" {
			planArgs = args
		}
	}

	ctx := context.Background()
	rep, err := r.ex.Destroy(ctx, approve(t, destroyPlan(t, a), deploy.Approvals{Destroy: true}), none)
	if err != nil {
		t.Fatal(err)
	}
	if got := r.fake.Called(); got != "init plan show apply" {
		t.Errorf("calls = %q; nothing but a backend destroy may run", got)
	}
	if !slices.Contains(planArgs, "-destroy") {
		t.Errorf("plan args = %v, want -destroy", planArgs)
	}
	if !rep.Complete || len(rep.Phases) != 1 || rep.Phases[0].Status != "destroyed" {
		t.Errorf("report = %+v", rep)
	}
	if applied, _ := r.store.LastApplied(ctx, "webapp-production"); applied != nil {
		t.Error("a destroyed deployment must have nothing applied")
	}
	if out, _ := r.store.Outputs(ctx, "webapp-production"); len(out) != 0 {
		t.Errorf("outputs = %v; the old host key must not pin the next server", out)
	}
	if life, _ := r.store.GetLifecycle(ctx, "webapp-production"); life != state.Destroyed {
		t.Errorf("lifecycle = %s", life)
	}
	order, err := r.store.LastOrder(ctx, "webapp-production")
	if err != nil || order == nil || order.ID != 2 || order.Status != "DESTROYED" {
		t.Fatalf("order = %+v, %v", order, err)
	}
	var receipt struct {
		Host    string `json:"host"`
		Status  string `json:"status"`
		Changes struct {
			Destroy int `json:"destroy"`
		} `json:"changes"`
	}
	raw, err := os.ReadFile(filepath.Join(r.dir, "receipts", "2.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &receipt); err != nil {
		t.Fatal(err)
	}
	if receipt.Host != "app.example.com" || receipt.Status != "DESTROYED" || receipt.Changes.Destroy != len(a.Model.Resources) {
		t.Errorf("receipt = %+v", receipt)
	}
}

func TestFailedDestroyKeepsWhatWasApplied(t *testing.T) {
	r := newRig(t, allPhases)
	a := deployed(t, r)
	r.fake.Responses = map[string]testkit.Response{
		"plan": {Code: 2}, "show": {Stdout: testkit.DestroyAll}, "apply": {Code: 1, Stderr: "server is locked"},
	}
	ctx := context.Background()
	rep, err := r.ex.Destroy(ctx, approve(t, destroyPlan(t, a), deploy.Approvals{Destroy: true}), none)
	if err == nil || !strings.Contains(err.Error(), "server is locked") {
		t.Fatalf("got %v", err)
	}
	if rep == nil || rep.Receipt.Status != "FAILED" {
		t.Errorf("a failed destroy still leaves a receipt: %+v", rep)
	}
	if applied, _ := r.store.LastApplied(ctx, "webapp-production"); applied == nil {
		t.Error("a failed destroy must keep the applied state, so the same plan can run again")
	}
	if out, _ := r.store.Outputs(ctx, "webapp-production"); out["server.host_key"] == "" {
		t.Error("a failed destroy must keep the pinned host key")
	}
	if life, _ := r.store.GetLifecycle(ctx, "webapp-production"); life != state.Failed {
		t.Errorf("lifecycle = %s", life)
	}
}

// A destroy whose OpenTofu apply went through but whose state store write
// failed finds an empty state the next time; it finishes the job.
func TestDestroyWithNothingLeftIsUnchanged(t *testing.T) {
	r := newRig(t, map[string]testkit.Response{"plan": {Code: 0}})
	withBackendState(t, r)
	rep, err := r.ex.Destroy(context.Background(), approve(t, destroyPlan(t, nil), deploy.Approvals{Destroy: true}), none)
	if err != nil {
		t.Fatal(err)
	}
	if got := r.fake.Called(); got != "init plan" {
		t.Errorf("calls = %q, want no show or apply", got)
	}
	if rep.Phases[0].Status != "unchanged" {
		t.Errorf("status = %s", rep.Phases[0].Status)
	}
}

func TestDestroyGuardrails(t *testing.T) {
	for name, show := range map[string]string{
		"creates":   `{"resource_changes": [{"address": "aws_instance.server", "change": {"actions": ["create"]}}]}`,
		"not owned": `{"resource_changes": [{"address": "aws_ebs_volume.data", "change": {"actions": ["delete"]}}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, map[string]testkit.Response{"plan": {Code: 2}, "show": {Stdout: show}})
			withBackendState(t, r)
			_, err := r.ex.Destroy(context.Background(), approve(t, destroyPlan(t, nil), deploy.Approvals{Destroy: true}), none)
			if err == nil || !strings.Contains(err.Error(), "nothing was applied") {
				t.Fatalf("expected the guardrail, got %v", err)
			}
			if strings.Contains(r.fake.Called(), "apply") {
				t.Error("apply must not run after the guardrail fires")
			}
		})
	}
}

func TestDestroyNeedsOnlyProviderCredentials(t *testing.T) {
	r := newRig(t, destroyAll)
	withBackendState(t, r)
	r.ex.Secrets = nil // a teardown resolves no secrets
	r.ex.Getenv = func(k string) string {
		if k == "CLOUDFLARE_API_TOKEN" {
			return ""
		}
		return "x"
	}
	_, err := r.ex.Destroy(context.Background(), approve(t, destroyPlan(t, nil), deploy.Approvals{Destroy: true}), none)
	if err == nil || !strings.Contains(err.Error(), "CLOUDFLARE_API_TOKEN is not set") {
		t.Fatalf("got %v", err)
	}
	if r.fake.Called() != "" {
		t.Errorf("no backend command should run, got %q", r.fake.Called())
	}

	r.ex.Getenv = func(string) string { return "x" }
	if _, err := r.ex.Destroy(context.Background(), approve(t, destroyPlan(t, nil), deploy.Approvals{Destroy: true}), none); err != nil {
		t.Fatalf("with credentials and no secrets: %v", err)
	}
}

func TestDestroyAndDeployPlansDoNotMix(t *testing.T) {
	r := newRig(t, allPhases)
	if _, err := r.ex.Run(context.Background(), approve(t, destroyPlan(t, nil), deploy.Approvals{Destroy: true})); err == nil {
		t.Error("Run must refuse a destroy plan")
	}
	if _, err := r.ex.Destroy(context.Background(), approve(t, newPlan(t, nil), deploy.Approvals{}), none); !errors.Is(err, deploy.ErrNotDestroyPlan) {
		t.Errorf("Destroy must refuse a deploy plan, got %v", err)
	}
	if r.fake.Called() != "" {
		t.Errorf("nothing may reach the backend, got %q", r.fake.Called())
	}
}

func TestDestroyGates(t *testing.T) {
	p := destroyPlan(t, nil)
	var ge *deploy.GateError
	if _, err := deploy.Approve(p, deploy.Approvals{Replace: true}); !errors.As(err, &ge) ||
		!slices.Contains(ge.Refused, "server") || !slices.Contains(ge.Refused, "datastore.postgresql") {
		t.Fatalf("data-bearing removals need --allow-destroy, got %v", err)
	}
	if len(ge.NeedApproval) != 0 {
		t.Errorf("running a destroy plan approves its replace-class removals, got %v", ge.NeedApproval)
	}
	if _, err := deploy.Approve(p, deploy.Approvals{Destroy: true}); err != nil {
		t.Errorf("--allow-destroy should approve it: %v", err)
	}
}

func TestDestroyWithNothingDeployedIsRefused(t *testing.T) {
	r := newRig(t, destroyAll)
	_, err := r.ex.Destroy(context.Background(), approve(t, destroyPlan(t, nil), deploy.Approvals{Destroy: true}), none)
	if !errors.Is(err, deploy.ErrNothingToDestroy) {
		t.Fatalf("got %v", err)
	}
	if r.fake.Called() != "" {
		t.Errorf("nothing may reach the backend, got %q", r.fake.Called())
	}
	if order, _ := r.store.LastOrder(context.Background(), "webapp-production"); order != nil {
		t.Errorf("a destroy of nothing must not leave an order: %+v", order)
	}
}

// Someone removed .rac/workspaces. OpenTofu would find nothing to delete, and
// the server would run on while RaC reported it destroyed.
func TestDestroyRefusesWhenBackendStateIsLost(t *testing.T) {
	r := newRig(t, allPhases)
	a := deployed(t, r)
	if err := os.RemoveAll(filepath.Join(r.dir, "workspaces")); err != nil {
		t.Fatal(err)
	}
	r.fake.Responses = map[string]testkit.Response{"plan": {Code: 0}}
	ctx := context.Background()
	_, err := r.ex.Destroy(ctx, approve(t, destroyPlan(t, a), deploy.Approvals{Destroy: true}), none)
	if !errors.Is(err, deploy.ErrBackendStateLost) {
		t.Fatalf("got %v", err)
	}
	for _, want := range []string{"server 4242 at 203.0.113.10", "Nothing was started", "--forget"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error lacks %q: %v", want, err)
		}
	}
	if r.fake.Called() != "" {
		t.Errorf("nothing may reach the backend, got %q", r.fake.Called())
	}
	if applied, _ := r.store.LastApplied(ctx, "webapp-production"); applied == nil {
		t.Error("the applied state must stay")
	}
	if life, _ := r.store.GetLifecycle(ctx, "webapp-production"); life != state.Ready {
		t.Errorf("lifecycle = %s, want it untouched", life)
	}
}

func TestForgetALostDeployment(t *testing.T) {
	r := newRig(t, allPhases)
	a := deployed(t, r)
	if err := os.RemoveAll(filepath.Join(r.dir, "workspaces")); err != nil {
		t.Fatal(err)
	}
	r.ex.Getenv = func(string) string { return "" } // no credentials needed: nothing reaches the provider
	ctx := context.Background()
	rep, err := r.ex.Destroy(ctx, approve(t, destroyPlan(t, a), deploy.Approvals{Destroy: true}), deploy.DestroyOptions{Forget: true})
	if err != nil {
		t.Fatal(err)
	}
	if r.fake.Called() != "" {
		t.Errorf("nothing may reach the backend, got %q", r.fake.Called())
	}
	ph := rep.Phases[0]
	if ph.Status != "forgotten" || !strings.Contains(ph.Detail, "server 4242 at 203.0.113.10 may still exist") {
		t.Errorf("phase = %+v", ph)
	}
	if rep.Receipt.Status != "DESTROYED" {
		t.Errorf("receipt = %+v", rep.Receipt)
	}
	if applied, _ := r.store.LastApplied(ctx, "webapp-production"); applied != nil {
		t.Error("a forgotten deployment has nothing applied")
	}
}

func TestForgetIsRefusedWhileTheStateIsThere(t *testing.T) {
	r := newRig(t, allPhases)
	a := deployed(t, r)
	_, err := r.ex.Destroy(context.Background(), approve(t, destroyPlan(t, a), deploy.Approvals{Destroy: true}), deploy.DestroyOptions{Forget: true})
	if err == nil || !strings.Contains(err.Error(), "--forget is only for") {
		t.Fatalf("got %v", err)
	}
	if r.fake.Called() != "" {
		t.Errorf("nothing may reach the backend, got %q", r.fake.Called())
	}
}

// A destroy that fails before anything was handed to the backend to delete
// leaves a running deployment in the state it was in; the order is FAILED.
func TestFailedDestroyBeforeDeletingKeepsTheLifecycle(t *testing.T) {
	for name, responses := range map[string]map[string]testkit.Response{
		"init fails":      {"init": {Code: 1, Stderr: "Failed to query available provider packages"}},
		"guardrail fires": {"plan": {Code: 2}, "show": {Stdout: `{"resource_changes": [{"address": "aws_instance.server", "change": {"actions": ["create"]}}]}`}},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t, allPhases)
			a := deployed(t, r)
			ctx := context.Background()
			if err := r.store.SetLifecycle(ctx, "webapp-production", state.Healthy, time.Now()); err != nil {
				t.Fatal(err)
			}
			r.fake.Responses = responses
			rep, err := r.ex.Destroy(ctx, approve(t, destroyPlan(t, a), deploy.Approvals{Destroy: true}), none)
			if err == nil {
				t.Fatal("the destroy should fail")
			}
			if strings.Contains(r.fake.Called(), "apply") {
				t.Fatalf("calls = %q", r.fake.Called())
			}
			if life, _ := r.store.GetLifecycle(ctx, "webapp-production"); life != state.Healthy {
				t.Errorf("lifecycle = %s, want HEALTHY: nothing was deleted", life)
			}
			order, _ := r.store.LastOrder(ctx, "webapp-production")
			if order == nil || order.Status != "FAILED" || rep.Receipt.Status != "FAILED" {
				t.Errorf("order = %+v, receipt = %s", order, rep.Receipt.Status)
			}
		})
	}
}
