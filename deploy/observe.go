package deploy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"radiant/rac/backend/ansible"
	"radiant/rac/backend/tofu"
	"radiant/rac/evaluate"
	"radiant/rac/model"
	"radiant/rac/plan"
	"radiant/rac/receipt"
	"radiant/rac/state"
)

// reachableCheck is the check that stands for the connection to the host.
const reachableCheck = "server.reachable"

// evaluatePhase is the last phase of a deploy.
func (e *Executor) evaluatePhase(ctx context.Context, p *plan.Plan, ph plan.Phase, report *Report) (PhaseResult, error) {
	res := PhaseResult{Phase: ph}
	rec, err := e.startPhase(ctx, p, ph, "")
	if err != nil {
		return res, err
	}
	e.logf("Phase %d  %s: running checks", ph.Number, ph.Name)
	result, err := e.evaluateDeployment(ctx, p.Recipe.Name, p.Desired)
	if err != nil {
		return e.failPhase(ctx, res, rec, err, nil)
	}
	report.Evaluation = &result
	if !result.OK() {
		return e.failPhase(ctx, res, rec, fmt.Errorf("%w: %d checks", ErrEvaluationFailed, len(result.Failures())), nil)
	}
	res.Status = "ok"
	return res, e.finishPhase(ctx, rec)
}

// evaluateDeployment runs every check and stores the result. A host that
// cannot be reached is a failed check, not a broken run: finding that out is
// what an evaluation is for.
func (e *Executor) evaluateDeployment(ctx context.Context, name string, m model.Model) (evaluate.Result, error) {
	var result evaluate.Result
	stored, err := e.Store.Outputs(ctx, name)
	if err != nil {
		return result, err
	}
	checks, err := evaluate.Checks(evaluate.Inputs{Model: m, Outputs: stored, Now: e.Now})
	if err != nil {
		return result, err
	}
	reachable := evaluate.CheckResult{ID: reachableCheck, Source: evaluate.Derived, OK: true}
	host, err := hostAddress(stored)
	var (
		prober      evaluate.Prober
		closeProber func()
	)
	if err == nil {
		prober, closeProber, err = e.Prober(ctx, host, stored["server.host_key"])
	}
	if err != nil {
		reachable.OK, reachable.Detail = false, err.Error()
		result.Checks = []evaluate.CheckResult{reachable}
	} else {
		defer closeProber()
		result = evaluate.Run(ctx, checks, prober, e.Evaluation)
		result.Checks = append([]evaluate.CheckResult{reachable}, result.Checks...)
	}
	return result, e.Store.RecordEvaluation(ctx, name, state.Observation{At: e.Now(), OK: result.OK(), Data: result.JSON()})
}

// Summarize turns an evaluation into its receipt form.
func Summarize(r evaluate.Result) receipt.Evaluation {
	var s receipt.Evaluation
	s.Derived, s.DerivedFailed = r.Count(evaluate.Derived)
	s.Explicit, s.ExplicitFailed = r.Count(evaluate.Explicit)
	for _, f := range r.Failures() {
		s.Failures = append(s.Failures, receipt.Failure{ID: f.ID, Detail: f.Detail})
	}
	return s
}

func (e *Executor) receiptFor(ctx context.Context, p *plan.Plan, order int64, planDigest string, started time.Time, report *Report, status state.Lifecycle, runErr error) receipt.Receipt {
	r := receipt.Receipt{
		Order: order, Host: e.hostLabel(ctx, p), Recipe: p.Recipe.Name, Version: p.Recipe.Version,
		LockDigest: p.LockDigest, PlanDigest: planDigest, Actor: e.Actor,
		StartedAt: started, FinishedAt: e.Now(), Status: string(status),
	}
	for _, b := range p.Backends {
		r.Backends = append(r.Backends, receipt.Backend{Name: b.Name, Version: b.Version})
	}
	for _, ph := range report.Phases {
		r.Phases = append(r.Phases, receipt.Phase{
			Number: ph.Phase.Number, Name: ph.Phase.Name, Backend: ph.Phase.Backend, Status: ph.Status, Detail: ph.Detail,
		})
	}
	for _, c := range p.Changes {
		switch c.Action {
		case plan.ActionCreate:
			r.Changes.Create++
		case plan.ActionUpdate:
			r.Changes.Update++
		case plan.ActionReplace:
			r.Changes.Replace++
		case plan.ActionDestroy:
			r.Changes.Destroy++
		case plan.ActionNone:
		}
	}
	if report.Evaluation != nil {
		s := Summarize(*report.Evaluation)
		r.Evaluation = &s
	}
	if runErr != nil {
		r.Error = runErr.Error()
	}
	return r
}

func (e *Executor) hostLabel(ctx context.Context, p *plan.Plan) string {
	m := p.Desired
	if p.IsDestroy() {
		m = *p.Removed
	}
	if d, ok := m.Get("domain"); ok && d.Attrs["hostname"] != "" {
		return d.Attrs["hostname"]
	}
	if stored, err := e.Store.Outputs(ctx, p.Recipe.Name); err == nil && stored["server.ipv4"] != "" {
		return stored["server.ipv4"]
	}
	return p.Recipe.Name
}

// closeOrder stores the outcome: the lifecycle, the order, and the receipt file.
func (e *Executor) closeOrder(ctx context.Context, name string, status state.Lifecycle, r receipt.Receipt) error {
	raw, err := r.JSON()
	if err != nil {
		return err
	}
	return errors.Join(
		e.Store.SetLifecycle(ctx, name, status, e.Now()),
		e.Store.FinishOrder(ctx, r.Order, string(status), string(raw), e.Now()),
		writeIfChanged(receipt.PathFor(e.WorkDir, r.Order), raw),
	)
}

// Evaluate runs the checks of the applied deployment and updates its
// lifecycle. It changes nothing on the host.
func (e *Executor) Evaluate(ctx context.Context, a *state.Applied) (evaluate.Result, state.Lifecycle, error) {
	var result evaluate.Result
	if err := e.Store.Acquire(ctx, a.Recipe, e.Owner, e.Now(), e.LeaseTTL); err != nil {
		return result, "", err
	}
	defer func() { _ = e.Store.Release(context.WithoutCancel(ctx), a.Recipe, e.Owner) }()

	result, err := e.evaluateDeployment(ctx, a.Recipe, a.Model)
	if err != nil {
		return result, "", err
	}
	life, err := e.observed(ctx, a.Recipe, result.OK())
	return result, life, err
}

// DriftKind says which layer has drifted.
type DriftKind string

// Drift kinds.
const (
	DriftInfrastructure DriftKind = "infrastructure"
	DriftConfiguration  DriftKind = "configuration"
	DriftHealth         DriftKind = "health"
)

// DriftItem is one difference between the applied model and reality.
type DriftItem struct {
	Kind    DriftKind `json:"kind"`
	Subject string    `json:"subject"`
	Detail  string    `json:"detail,omitempty"`
}

// DriftReport is what one reconcile found.
type DriftReport struct {
	Items []DriftItem `json:"items"`
	// Lifecycle is the deployment's state after this report.
	Lifecycle state.Lifecycle `json:"-"`
}

// Drifted reports whether anything differs.
func (r DriftReport) Drifted() bool { return len(r.Items) > 0 }

// Observe compares reality with the applied model and repairs nothing: this is
// the report mode of the reconciler. It holds the lease, because a backend plan
// and a check-mode playbook would collide with a running deploy.
func (e *Executor) Observe(ctx context.Context, a *state.Applied) (*DriftReport, error) {
	if err := e.Store.Acquire(ctx, a.Recipe, e.Owner, e.Now(), e.LeaseTTL); err != nil {
		return nil, err
	}
	defer func() { _ = e.Store.Release(context.WithoutCancel(ctx), a.Recipe, e.Owner) }()

	if err := e.preflight(a.Recipe, a.Model); err != nil {
		return nil, err
	}
	report := &DriftReport{}
	infra, err := e.infraDrift(ctx, a)
	if err != nil {
		return nil, err
	}
	report.Items = append(report.Items, infra...)

	result, err := e.evaluateDeployment(ctx, a.Recipe, a.Model)
	if err != nil {
		return nil, err
	}
	for _, f := range result.Failures() {
		report.Items = append(report.Items, DriftItem{Kind: DriftHealth, Subject: f.ID, Detail: f.Detail})
	}
	// Without a connection a check-mode playbook could only repeat that.
	if !slices.ContainsFunc(result.Failures(), func(c evaluate.CheckResult) bool { return c.ID == reachableCheck }) {
		config, err := e.configDrift(ctx, a)
		if err != nil {
			return nil, err
		}
		report.Items = append(report.Items, config...)
	}

	raw, err := json.Marshal(report)
	if err != nil {
		return nil, err
	}
	if err := e.Store.RecordDrift(ctx, a.Recipe, state.Observation{At: e.Now(), OK: !report.Drifted(), Data: string(raw)}); err != nil {
		return nil, err
	}
	report.Lifecycle, err = e.observed(ctx, a.Recipe, !report.Drifted())
	return report, err
}

// infraDrift asks the backend for a plan of the applied model. The saved plan
// is never applied; the next deploy makes its own.
func (e *Executor) infraDrift(ctx context.Context, a *state.Applied) ([]DriftItem, error) {
	var (
		resources []model.Resource
		name      string
	)
	for _, r := range a.Model.Resources {
		if plan.StageOf(r.Kind) == plan.StageInfrastructure {
			resources = append(resources, r)
			name = r.Backend
		}
	}
	if len(resources) == 0 {
		return nil, nil
	}
	ws, err := tofu.Render(resources, tofu.Inputs{Recipe: a.Recipe, DeployKey: e.DeployKey})
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(e.WorkDir, "workspaces", "infra-"+name)
	if err := writeIfChanged(filepath.Join(dir, "main.tf.json"), ws.JSON); err != nil {
		return nil, err
	}
	runner, err := e.Runner(name)
	if err != nil {
		return nil, err
	}
	if err := runner.Init(ctx, dir); err != nil {
		return nil, err
	}
	changed, err := runner.Plan(ctx, dir)
	if err != nil || !changed {
		return nil, err
	}
	planned, err := runner.Show(ctx, dir)
	if err != nil {
		return nil, err
	}
	var items []DriftItem
	for _, c := range planned {
		if slices.Equal(c.Actions, []string{"no-op"}) || slices.Equal(c.Actions, []string{"read"}) {
			continue
		}
		items = append(items, DriftItem{Kind: DriftInfrastructure, Subject: c.Address, Detail: strings.Join(c.Actions, ", ")})
	}
	return items, nil
}

// configDrift runs each host playbook in check mode. A playbook that cannot
// finish means the configuration is unconfirmed, so it is reported as drift.
func (e *Executor) configDrift(ctx context.Context, a *state.Applied) ([]DriftItem, error) {
	var items []DriftItem
	for _, stage := range []plan.Stage{plan.StageHostStack, plan.StageTLS, plan.StageApplication} {
		if !slices.ContainsFunc(a.Model.Resources, func(r model.Resource) bool { return plan.StageOf(r.Kind) == stage }) {
			continue
		}
		found, err := e.checkStage(ctx, a, stage)
		if err != nil {
			return nil, err
		}
		items = append(items, found...)
	}
	return items, nil
}

func (e *Executor) checkStage(ctx context.Context, a *state.Applied, stage plan.Stage) ([]DriftItem, error) {
	ph := plan.Phase{Stage: stage, Name: stage.String(), Backend: "ansible"}
	book, err := ansible.Playbook(stage, a.Model, e.Registry)
	if err != nil {
		return nil, err
	}
	run, err := e.prepareHost(ctx, a.Recipe, ph, a.Model, book)
	defer run.cleanup()
	if err != nil {
		return nil, errors.New(redact(err.Error(), run.secrets))
	}
	e.logf("%s: checking", stage)
	tasks, err := run.runner.Check(ctx, run.dir, ansible.PlaybookName(stage), run.file)
	if err != nil {
		return []DriftItem{{
			Kind: DriftConfiguration, Subject: stage.String(),
			Detail: "the check could not finish: " + redact(err.Error(), run.secrets),
		}}, nil
	}
	items := make([]DriftItem, 0, len(tasks))
	for _, task := range tasks {
		items = append(items, DriftItem{Kind: DriftConfiguration, Subject: stage.String() + ": " + task, Detail: "would change"})
	}
	return items, nil
}

// observed moves the lifecycle after an evaluation or a drift report.
func (e *Executor) observed(ctx context.Context, name string, ok bool) (state.Lifecycle, error) {
	current, err := e.Store.GetLifecycle(ctx, name)
	if err != nil {
		return "", err
	}
	next := current.AfterObservation(ok)
	if next == current {
		return current, nil
	}
	return next, e.Store.SetLifecycle(ctx, name, next, e.Now())
}
