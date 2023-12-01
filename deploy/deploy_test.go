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

	"radiant/rac/adapter"
	"radiant/rac/backend/ansible"
	"radiant/rac/backend/sshhost"
	"radiant/rac/backend/tofu"
	"radiant/rac/deploy"
	"radiant/rac/evaluate"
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
	prober *testkit.Prober
}

func newRig(t *testing.T, responses map[string]testkit.Response) *rig {
	t.Helper()
	dir := filepath.Join(t.TempDir(), ".rac")
	st, err := state.Open(context.Background(), filepath.Join(dir, "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	fake := &testkit.Tofu{Responses: responses}
	now := time.Date(2026, 11, 6, 10, 0, 0, 0, time.UTC)
	r := &rig{store: st, fake: fake, dir: dir, prober: testkit.HealthyProber(now)}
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
		Prober: func(context.Context, string, string) (evaluate.Prober, func(), error) {
			return r.prober, func() {}, nil
		},
		Actor:     "tester@host",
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

func TestRunsEveryPhaseThroughEvaluate(t *testing.T) {
	r := newRig(t, allPhases)
	rep, err := r.ex.Run(context.Background(), approve(t, newPlan(t, nil), deploy.Approvals{}))
	if err != nil {
		t.Fatal(err)
	}
	if got := r.fake.Called(); got != "init plan show apply output host-stack.yml tls.yml application.yml" {
		t.Errorf("calls = %q", got)
	}
	if rep == nil || len(rep.Phases) != 6 || !rep.Complete {
		t.Fatalf("report = %+v", rep)
	}
	want := []string{"applied", "ready", "applied", "applied", "applied", "ok"}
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
	for _, phase := range []string{"Infrastructure", "Wait for host", "Host stack", "TLS", "Application", "Evaluate"} {
		rec, err := r.store.LastPhase(ctx, "webapp-production", phase)
		if err != nil || rec == nil || rec.Status != state.PhaseSucceeded {
			t.Errorf("phase record %s = %+v, %v", phase, rec, err)
		}
	}
	if applied, _ := r.store.LastApplied(ctx, "webapp-production"); applied == nil {
		t.Error("a passing deploy must be recorded as applied")
	}
	if life, _ := r.store.GetLifecycle(ctx, "webapp-production"); life != state.Ready {
		t.Errorf("lifecycle = %s", life)
	}
	order, err := r.store.LastOrder(ctx, "webapp-production")
	if err != nil || order == nil {
		t.Fatalf("order = %+v, %v", order, err)
	}
	if order.Status != "READY" || order.Actor != "tester@host" || !strings.HasPrefix(order.PlanDigest, "sha256:") {
		t.Errorf("order = %+v", order)
	}
	var receipt struct {
		Order      int64  `json:"order"`
		Host       string `json:"host"`
		Status     string `json:"status"`
		Evaluation struct {
			Derived  int `json:"derived"`
			Explicit int `json:"explicit"`
		} `json:"evaluation"`
	}
	raw, err := os.ReadFile(filepath.Join(r.dir, "receipts", "1.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != order.Receipt {
		t.Error("the receipt file and the stored receipt differ")
	}
	if err := json.Unmarshal(raw, &receipt); err != nil {
		t.Fatal(err)
	}
	if receipt.Order != 1 || receipt.Host != "app.example.com" || receipt.Status != "READY" ||
		receipt.Evaluation.Derived != 16 || receipt.Evaluation.Explicit != 1 {
		t.Errorf("receipt = %+v", receipt)
	}
}

func TestFailedEvaluationIsNotApplied(t *testing.T) {
	r := newRig(t, allPhases)
	r.prober.FailRemote = []string{"rac-app-web@1"}
	ctx := context.Background()
	rep, err := r.ex.Run(ctx, approve(t, newPlan(t, nil), deploy.Approvals{}))
	if !errors.Is(err, deploy.ErrEvaluationFailed) {
		t.Fatalf("got %v", err)
	}
	if rep == nil || rep.Complete || rep.Receipt.Status != "FAILED" || rep.Receipt.Evaluation == nil {
		t.Fatalf("report = %+v", rep)
	}
	if f := rep.Receipt.Evaluation.Failures; len(f) != 1 || f[0].ID != "app.process.web.1.running" {
		t.Errorf("failures = %+v", f)
	}
	if applied, _ := r.store.LastApplied(ctx, "webapp-production"); applied != nil {
		t.Error("a failed evaluation must not be recorded as applied")
	}
	if life, _ := r.store.GetLifecycle(ctx, "webapp-production"); life != state.Failed {
		t.Errorf("lifecycle = %s", life)
	}
	if ev, _ := r.store.LastEvaluation(ctx, "webapp-production"); ev == nil || ev.OK {
		t.Errorf("evaluation = %+v", ev)
	}
}

func TestFailedPhaseStillLeavesAReceipt(t *testing.T) {
	r := newRig(t, map[string]testkit.Response{
		"plan": {Code: 2}, "show": {Stdout: testkit.CreateAll}, "output": {Stdout: testkit.Outputs},
		"tls.yml": {Code: 2, Stdout: "fatal: failed with " + testPassword},
	})
	ctx := context.Background()
	rep, err := r.ex.Run(ctx, approve(t, newPlan(t, nil), deploy.Approvals{}))
	if err == nil || rep == nil {
		t.Fatalf("rep = %+v, err = %v", rep, err)
	}
	var statuses []string
	for _, ph := range rep.Phases {
		statuses = append(statuses, ph.Status)
	}
	if got := strings.Join(statuses, " "); got != "applied ready applied failed not run not run" {
		t.Errorf("statuses = %s", got)
	}
	raw, err := os.ReadFile(filepath.Join(r.dir, "receipts", "1.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), testPassword) || !strings.Contains(string(raw), `"status": "FAILED"`) {
		t.Errorf("receipt = %s", raw)
	}
	if life, _ := r.store.GetLifecycle(ctx, "webapp-production"); life != state.Failed {
		t.Errorf("lifecycle = %s", life)
	}
}

func TestUnreachableHostFailsEvaluation(t *testing.T) {
	r := newRig(t, allPhases)
	r.ex.Prober = func(context.Context, string, string) (evaluate.Prober, func(), error) {
		return nil, nil, sshhost.ErrHostKeyChanged
	}
	rep, err := r.ex.Run(context.Background(), approve(t, newPlan(t, nil), deploy.Approvals{}))
	if !errors.Is(err, deploy.ErrEvaluationFailed) || rep == nil || rep.Evaluation == nil {
		t.Fatalf("rep = %+v, err = %v", rep, err)
	}
	if f := rep.Evaluation.Failures(); len(f) != 1 || f[0].ID != "server.reachable" {
		t.Errorf("failures = %+v", f)
	}
}

func deployed(t *testing.T, r *rig) *state.Applied {
	t.Helper()
	ctx := context.Background()
	if _, err := r.ex.Run(ctx, approve(t, newPlan(t, nil), deploy.Approvals{})); err != nil {
		t.Fatal(err)
	}
	a, err := r.store.LastApplied(ctx, "webapp-production")
	if err != nil || a == nil {
		t.Fatalf("applied = %+v, %v", a, err)
	}
	r.fake.Calls = nil
	return a
}

func TestEvaluateMovesTheLifecycle(t *testing.T) {
	r := newRig(t, allPhases)
	a := deployed(t, r)
	ctx := context.Background()
	if res, life, err := r.ex.Evaluate(ctx, a); err != nil || !res.OK() || life != state.Healthy {
		t.Fatalf("res = %+v, life = %s, err = %v", res, life, err)
	}
	r.prober.FailRemote = []string{"pg_isready"}
	if res, life, err := r.ex.Evaluate(ctx, a); err != nil || res.OK() || life != state.Degraded {
		t.Fatalf("res = %+v, life = %s, err = %v", res, life, err)
	}
	r.prober.FailRemote = nil
	if _, life, _ := r.ex.Evaluate(ctx, a); life != state.Healthy {
		t.Errorf("recovered life = %s", life)
	}
	if r.fake.Called() != "" {
		t.Errorf("evaluate must not run a backend: %s", r.fake.Called())
	}
}

func TestObserveReportsCleanDeployment(t *testing.T) {
	r := newRig(t, allPhases)
	a := deployed(t, r)
	r.fake.Responses = map[string]testkit.Response{"plan": {Code: 0}}
	rep, err := r.ex.Observe(context.Background(), a)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Drifted() || rep.Lifecycle != state.Healthy {
		t.Errorf("report = %+v", rep)
	}
	if got := r.fake.Called(); got != "init plan host-stack.yml tls.yml application.yml" {
		t.Errorf("calls = %q", got)
	}
}

func TestObserveReportsDriftAndChangesNothing(t *testing.T) {
	r := newRig(t, allPhases)
	a := deployed(t, r)
	r.prober.FailRemote = []string{"redis-cli"}
	r.fake.Responses = map[string]testkit.Response{
		"plan": {Code: 2},
		"show": {Stdout: `{"resource_changes": [
			{"address": "cloudflare_record.domain", "change": {"actions": ["update"]}},
			{"address": "aws_instance.server", "change": {"actions": ["no-op"]}}]}`},
		"application.yml": {Stdout: "PLAY [Application] ****\nTASK [Gathering Facts] ****\nok: [h]\n" +
			"TASK [app : Render the environment] ****\nchanged: [h]\nTASK [app : Reload systemd] ****\nok: [h]\n"},
		"tls.yml": {Code: 2, Stdout: "fatal: [h]: FAILED! => password " + testPassword},
	}
	var ran [][]string
	r.fake.OnRun = func(_ string, _ []string, args []string) { ran = append(ran, args) }

	ctx := context.Background()
	rep, err := r.ex.Observe(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]deploy.DriftKind{}
	for _, item := range rep.Items {
		got[item.Subject] = item.Kind
		if strings.Contains(item.Detail, testPassword) {
			t.Errorf("drift detail holds the password: %s", item.Detail)
		}
	}
	for subject, kind := range map[string]deploy.DriftKind{
		"cloudflare_record.domain":                  deploy.DriftInfrastructure,
		"datastore.redis.answers":                   deploy.DriftHealth,
		"Application: app : Render the environment": deploy.DriftConfiguration,
		"TLS": deploy.DriftConfiguration,
	} {
		if got[subject] != kind {
			t.Errorf("%s = %q, want %s (items %+v)", subject, got[subject], kind, rep.Items)
		}
	}
	if _, ok := got["aws_instance.server"]; ok {
		t.Error("a no-op is not drift")
	}
	if rep.Lifecycle != state.Degraded {
		t.Errorf("lifecycle = %s", rep.Lifecycle)
	}
	for _, args := range ran {
		if args[0] == "apply" {
			t.Error("observing must never apply")
		}
		if strings.HasSuffix(args[0], ".yml") {
			if !slices.Contains(args, "--check") {
				t.Errorf("playbook ran without --check: %v", args)
			}
			if slices.Contains(args, "--diff") {
				t.Errorf("--diff would print secrets: %v", args)
			}
		}
	}
	stored, err := r.store.LastDrift(ctx, "webapp-production")
	if err != nil || stored == nil || stored.OK {
		t.Fatalf("stored = %+v, %v", stored, err)
	}
	if strings.Contains(stored.Data, testPassword) {
		t.Error("the stored report holds the password")
	}
	after, err := r.store.LastApplied(ctx, "webapp-production")
	if err != nil || after == nil || !after.AppliedAt.Equal(a.AppliedAt) {
		t.Errorf("observing must not change the applied state: %+v, %v", after, err)
	}
}

func TestObserveSkipsPlaybooksWhenUnreachable(t *testing.T) {
	r := newRig(t, allPhases)
	a := deployed(t, r)
	r.fake.Responses = map[string]testkit.Response{"plan": {Code: 0}}
	r.ex.Prober = func(context.Context, string, string) (evaluate.Prober, func(), error) {
		return nil, nil, errors.New("connection refused")
	}
	rep, err := r.ex.Observe(context.Background(), a)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Items) != 1 || rep.Items[0].Subject != "server.reachable" {
		t.Errorf("items = %+v", rep.Items)
	}
	if strings.Contains(r.fake.Called(), ".yml") {
		t.Errorf("calls = %s", r.fake.Called())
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
		if args[0] == "tls.yml" && strings.Contains(string(b), `"cloudflare_api_token": !unsafe "token"`) {
			sawToken = true
		}
		if args[0] != "tls.yml" && strings.Contains(string(b), "cloudflare_api_token") {
			t.Errorf("%s received the DNS token", args[0])
		}
	}
	ctx := context.Background()
	if _, err := r.ex.Run(ctx, approve(t, newPlan(t, nil), deploy.Approvals{})); err != nil {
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
	// The run directory is gone after the run, so read it while Ansible runs.
	var kh, inv []byte
	r.fake.OnRun = func(dir string, _ []string, args []string) {
		if args[0] == "host-stack.yml" {
			kh, _ = os.ReadFile(filepath.Join(dir, "known_hosts"))
			inv, _ = os.ReadFile(filepath.Join(dir, "inventory.json"))
		}
	}
	ctx := context.Background()
	for range 2 {
		if _, err := r.ex.Run(ctx, approve(t, newPlan(t, nil), deploy.Approvals{})); err != nil {
			t.Fatal(err)
		}
	}
	if len(r.pinned) != 2 || r.pinned[0] != "" || r.pinned[1] != testHostKey {
		t.Errorf("pinned = %q; first contact should pin, the next should verify", r.pinned)
	}
	if string(kh) != "203.0.113.10 "+testHostKey+"\n" {
		t.Errorf("known_hosts = %q", kh)
	}
	if !strings.Contains(string(inv), "StrictHostKeyChecking=yes") {
		t.Errorf("inventory = %s", inv)
	}
}

// replacePlan is a plan that moves the server to another location, which
// replaces it, against a deployment whose server has id prevID and a pinned key.
func replacePlan(t *testing.T, r *rig, prevID string) *deploy.ApprovedPlan {
	t.Helper()
	// A server that holds data is a migration, so this one is marked as holding
	// none; what matters here is only that the backend may replace it.
	m := desired(t)
	m.Resources = append([]model.Resource(nil), m.Resources...)
	for i := range m.Resources {
		if m.Resources[i].ID == "server" {
			m.Resources[i].DataBearing = false
		}
	}
	prev := m
	prev.Resources = append([]model.Resource(nil), m.Resources...)
	found := false
	for i := range prev.Resources {
		if prev.Resources[i].ID == "server" {
			attrs := map[string]string{}
			for k, v := range prev.Resources[i].Attrs {
				attrs[k] = v
			}
			attrs["location"] = "eu-west-1"
			prev.Resources[i].Attrs = attrs
			found = true
		}
	}
	if !found {
		t.Fatal("the example has no server")
	}
	p := plan.New(plan.Input{
		Desired: m,
		Recipe:  plan.RecipeRef{Name: "webapp-production", Version: "1.0.0", Digest: "sha256:r"},
		Prev:    &prev, LockDigest: "sha256:l",
	})
	if c, ok := p.Change("server"); !ok || c.Action != plan.ActionReplace {
		t.Fatalf("server change = %+v, want replace", c)
	}
	if err := r.store.SetOutputs(context.Background(), "webapp-production", map[string]string{
		"server.id": prevID, "server.ipv4": "203.0.113.10", "server.host_key": "ssh-ed25519 AAAAoldkey",
	}); err != nil {
		t.Fatal(err)
	}
	return approve(t, p, deploy.Approvals{Replace: true})
}

func TestReplacePlanRerunVerifiesThePinItMade(t *testing.T) {
	// The backend replaced server 1111 with 4242. The first run pins the new
	// server's key and fails later; the rerun of the same plan must verify
	// that key, not accept whatever answers.
	responses := map[string]testkit.Response{
		"plan": {Code: 2}, "show": {Stdout: testkit.CreateAll}, "output": {Stdout: testkit.Outputs},
		"host-stack.yml": {Code: 2},
	}
	r := newRig(t, responses)
	ap := replacePlan(t, r, "1111")
	ctx := context.Background()
	if _, err := r.ex.Run(ctx, ap); err == nil {
		t.Fatal("the first run should fail in Host stack")
	}
	delete(responses, "host-stack.yml")
	responses["plan"] = testkit.Response{Code: 0}
	if _, err := r.ex.Run(ctx, ap); err != nil {
		t.Fatal(err)
	}
	if len(r.pinned) != 2 || r.pinned[0] != "" || r.pinned[1] != testHostKey {
		t.Errorf("pinned = %q; the new server should be pinned once, then verified", r.pinned)
	}
}

func TestReplacePlanKeepsThePinWhileTheServerIsTheSame(t *testing.T) {
	// OpenTofu has nothing left to do: server 4242 is the one already pinned.
	r := newRig(t, map[string]testkit.Response{"plan": {Code: 0}, "output": {Stdout: testkit.Outputs}})
	if _, err := r.ex.Run(context.Background(), replacePlan(t, r, "4242")); err != nil {
		t.Fatal(err)
	}
	if len(r.pinned) != 1 || r.pinned[0] != "ssh-ed25519 AAAAoldkey" {
		t.Errorf("pinned = %q; the stored key belongs to this server and must be verified", r.pinned)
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
		"show": {Stdout: `{"resource_changes": [{"address": "aws_instance.server", "change": {"actions": ["delete", "create"]}}]}`},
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
		if k == "CLOUDFLARE_API_TOKEN" {
			return ""
		}
		return "x"
	}
	_, err := r.ex.Run(context.Background(), approve(t, newPlan(t, nil), deploy.Approvals{}))
	if err == nil || !strings.Contains(err.Error(), "CLOUDFLARE_API_TOKEN is not set") {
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

func TestCheckMatches(t *testing.T) {
	made := func() *plan.Plan {
		return plan.New(plan.Input{
			Recipe: plan.RecipeRef{Name: "a", Version: "1.0.0", Digest: "sha256:r"}, LockDigest: "sha256:l",
			Desired: model.Model{Recipe: "a", Resources: []model.Resource{{ID: "server", Kind: model.KindServer, Attrs: map[string]string{"size": "2cpu-4gb"}}}},
		})
	}
	if err := deploy.CheckMatches(made(), made()); err != nil {
		t.Errorf("identical plans: %v", err)
	}
	edited := made()
	edited.Changes[0].Class = plan.Forbidden
	edited.Desired.Resources[0].Attrs["size"] = "planted-value"
	err := deploy.CheckMatches(edited, made())
	if err == nil || !errors.Is(err, deploy.ErrPlanMismatch) {
		t.Fatalf("got %v", err)
	}
	if msg := err.Error(); !strings.Contains(msg, "changes, desired") || strings.Contains(msg, "planted-value") {
		t.Errorf("message = %q", msg)
	}
}
