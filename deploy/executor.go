package deploy

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"radiant/rac/adapter"
	"radiant/rac/backend/ansible"
	"radiant/rac/backend/tofu"
	"radiant/rac/evaluate"
	"radiant/rac/model"
	"radiant/rac/plan"
	"radiant/rac/receipt"
	"radiant/rac/secrets"
	"radiant/rac/state"
)

// ErrEvaluationFailed means every phase ran but the deployment did not pass
// its checks. It is a finding to report, not a broken run.
var ErrEvaluationFailed = errors.New("evaluation failed")

// Executor runs approved plans.
type Executor struct {
	Store *state.Store
	// WorkDir is the .rac directory; workspaces are rendered below it.
	WorkDir string
	// Runner returns the runner for an infrastructure backend.
	Runner func(backend string) (tofu.Runner, error)
	// Ansible returns the runner for host configuration.
	Ansible func() (ansible.Runner, error)
	// Waiter waits until a host is ready and returns its host key. pinned is
	// the expected key, or "" on first contact.
	Waiter func(ctx context.Context, host, pinned string) (string, error)
	// Secrets resolves secret() references.
	Secrets secrets.Provider
	// Registry holds the adapters and their roles.
	Registry *adapter.Registry
	// DeployKey is the public deploy key; KeyPath is its private key file.
	DeployKey string
	KeyPath   string
	// Prober connects to a deployed host for checks. The returned function
	// closes the connection.
	Prober func(ctx context.Context, host, hostKey string) (evaluate.Prober, func(), error)
	// Evaluation sets the retries of the checks. A deploy retries, because DNS
	// and processes need a moment; an observation reports what it sees.
	Evaluation evaluate.Options
	// Actor names who ran this, for the audit trail.
	Actor string
	// Owner identifies this run in the deployment lease.
	Owner    string
	LeaseTTL time.Duration
	Now      func() time.Time
	Getenv   func(string) string
	// Log receives progress lines.
	Log io.Writer
}

// PhaseResult is what happened to one phase.
type PhaseResult struct {
	Phase  plan.Phase
	Status string // applied, unchanged, ready, ok, failed, not run
	Detail string
}

// Report is the outcome of a run.
type Report struct {
	Phases   []PhaseResult
	Complete bool
	// Evaluation is nil when the run did not get that far.
	Evaluation *evaluate.Result
	Receipt    receipt.Receipt
}

// Run executes the plan phase by phase. Each phase is a checkpoint: a failed
// run records where it stopped and the next run converges from there, since
// every backend operation is idempotent. Only a run whose evaluation passed is
// recorded as applied, and every run that started leaves a receipt.
func (e *Executor) Run(ctx context.Context, ap *ApprovedPlan) (*Report, error) {
	p := ap.plan
	if p.IsDestroy() {
		return nil, errors.New("this is a destroy plan; run it with rcp destroy")
	}
	name := p.Recipe.Name
	if err := e.Store.Acquire(ctx, name, e.Owner, e.Now(), e.LeaseTTL); err != nil {
		return nil, err
	}
	defer func() { _ = e.Store.Release(context.WithoutCancel(ctx), name, e.Owner) }()

	if err := e.preflight(name, p.Desired); err != nil {
		return nil, err
	}

	encoded, err := p.Encode()
	if err != nil {
		return nil, err
	}
	planDigest, started := digest(encoded), e.Now()
	order, err := e.Store.NewOrder(ctx, state.Order{
		Deployment: name, Actor: e.Actor, RecipeVersion: p.Recipe.Version,
		LockDigest: p.LockDigest, PlanDigest: planDigest, StartedAt: started,
	})
	if err != nil {
		return nil, err
	}
	if err := e.Store.SetLifecycle(ctx, name, state.Deploying, started); err != nil {
		return nil, err
	}

	report := &Report{}
	runErr := e.runPhases(ctx, ap, report)

	finish := context.WithoutCancel(ctx)
	status := state.Failed
	if runErr == nil {
		runErr = e.Store.RecordApplied(finish, state.Applied{
			Recipe: name, Version: p.Recipe.Version, LockDigest: p.LockDigest, Model: p.Desired, AppliedAt: e.Now(),
		})
	}
	if runErr == nil {
		status, report.Complete = state.Ready, true
	}
	report.Receipt = e.receiptFor(finish, p, order, planDigest, started, report, status, runErr)
	return report, errors.Join(runErr, e.closeOrder(finish, name, status, report.Receipt))
}

func (e *Executor) runPhases(ctx context.Context, ap *ApprovedPlan, report *Report) error {
	p := ap.plan
	for i, ph := range p.Phases {
		var (
			res PhaseResult
			err error
		)
		switch ph.Stage {
		case plan.StageInfrastructure:
			res, err = e.infrastructure(ctx, ap, ph)
		case plan.StageWaitForHost:
			res, err = e.waitForHost(ctx, ap, ph)
		case plan.StageHostStack, plan.StageTLS, plan.StageApplication:
			res, err = e.configureHost(ctx, ap, ph)
		case plan.StageEvaluate:
			res, err = e.evaluatePhase(ctx, p, ph, report)
		}
		if err != nil && res.Status == "" {
			res.Status = "failed"
		}
		res.Phase = ph
		report.Phases = append(report.Phases, res)
		if err != nil {
			for _, rest := range p.Phases[i+1:] {
				report.Phases = append(report.Phases, PhaseResult{Phase: rest, Status: "not run"})
			}
			return fmt.Errorf("phase %d (%s): %w", ph.Number, ph.Name, err)
		}
	}
	return nil
}

func (e *Executor) logf(format string, args ...any) {
	if e.Log != nil {
		_, _ = fmt.Fprintf(e.Log, format+"\n", args...)
	}
}

// infrastructure renders the OpenTofu workspace, plans, checks the plan
// against the approved changes, applies, and stores the outputs.
func (e *Executor) infrastructure(ctx context.Context, ap *ApprovedPlan, ph plan.Phase) (PhaseResult, error) {
	p := ap.plan
	res := PhaseResult{Phase: ph}
	var resources []model.Resource
	for _, r := range p.Desired.Resources {
		if plan.StageOf(r.Kind) == plan.StageInfrastructure {
			resources = append(resources, r)
		}
	}
	ws, err := tofu.Render(resources, tofu.Inputs{Recipe: p.Recipe.Name, DeployKey: e.DeployKey})
	if err != nil {
		return res, err
	}

	dir := filepath.Join(e.WorkDir, "workspaces", "infra-"+ph.Backend)
	if err := writeIfChanged(filepath.Join(dir, "main.tf.json"), ws.JSON); err != nil {
		return res, err
	}
	rec := state.PhaseRecord{
		Deployment: p.Recipe.Name, Phase: ph.Name, Backend: ph.Backend,
		InputDigest: digest(ws.JSON), Status: state.PhaseRunning, StartedAt: e.Now(),
	}
	if err := e.Store.RecordPhase(ctx, rec); err != nil {
		return res, err
	}
	fail := func(err error) (PhaseResult, error) {
		rec.Status, rec.Detail, rec.FinishedAt = state.PhaseFailed, err.Error(), e.Now()
		_ = e.Store.RecordPhase(context.WithoutCancel(ctx), rec)
		return res, err
	}

	runner, err := e.Runner(ph.Backend)
	if err != nil {
		return fail(err)
	}
	e.logf("Phase %d  %s (%s): init", ph.Number, ph.Name, ph.Backend)
	if err := runner.Init(ctx, dir); err != nil {
		return fail(err)
	}
	e.logf("Phase %d  %s (%s): plan", ph.Number, ph.Name, ph.Backend)
	changed, err := runner.Plan(ctx, dir)
	if err != nil {
		return fail(err)
	}
	if changed {
		planned, err := runner.Show(ctx, dir)
		if err != nil {
			return fail(err)
		}
		if err := tofu.CheckDeletes(planned, ws.Owners, ap.deletable); err != nil {
			return fail(err)
		}
		e.logf("Phase %d  %s (%s): apply", ph.Number, ph.Name, ph.Backend)
		if err := runner.Apply(ctx, dir); err != nil {
			return fail(err)
		}
		res.Status = "applied"
	} else {
		res.Status = "unchanged"
	}

	raw, err := runner.Outputs(ctx, dir)
	if err != nil {
		return fail(err)
	}
	outputs := map[string]string{}
	for wsName, racName := range ws.Outputs {
		v, ok := raw[wsName]
		if !ok {
			return fail(fmt.Errorf("output %s missing after apply", wsName))
		}
		if v.Sensitive {
			return fail(fmt.Errorf("output %s is sensitive; the output store keeps no secrets", wsName))
		}
		value := scalar(v.Value)
		if racName == "server.ipv4" || racName == "server.ipv6" {
			if err := checkAddress(racName, value); err != nil {
				return fail(fmt.Errorf("the backend returned %w", err))
			}
		}
		outputs[racName] = value
	}
	// A different server has a different host key, so its pin goes in the
	// same write as its id. Only an id change drops it: a rerun of a plan that
	// replaced the server finds the same id and verifies the key it pinned.
	returned := len(outputs)
	prev, err := e.Store.Outputs(ctx, p.Recipe.Name)
	if err != nil {
		return fail(err)
	}
	if id, ok := outputs["server.id"]; ok && prev["server.id"] != id {
		outputs["server.host_key"] = ""
	}
	if err := e.Store.SetOutputs(ctx, p.Recipe.Name, outputs); err != nil {
		return fail(err)
	}
	res.Detail = fmt.Sprintf("%d outputs", returned)
	rec.Status, rec.FinishedAt = state.PhaseSucceeded, e.Now()
	return res, e.Store.RecordPhase(ctx, rec)
}

// scalar renders a JSON output value: a string without quotes, anything else
// as compact JSON.
func scalar(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var buf bytes.Buffer
	if json.Compact(&buf, raw) == nil {
		return buf.String()
	}
	return string(raw)
}

// writeIfChanged replaces path with data through a new temporary file with a
// random name, so a symbolic link planted at a name rcp would use is never
// written through, and readers see the old file or the new one, never half.
func writeIfChanged(path string, data []byte) error {
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, data) { //nolint:gosec // RaC's own workspace
		return nil
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	_, werr := f.Write(data)
	if err := errors.Join(werr, f.Close()); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func digest(b []byte) string {
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:])
}
