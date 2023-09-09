package deploy

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"radiant/rac/backend/tofu"
	"radiant/rac/model"
	"radiant/rac/plan"
	"radiant/rac/state"
)

// ErrNotDestroyPlan means rcp destroy was given a plan that does not tear the
// deployment down.
var ErrNotDestroyPlan = errors.New("not a destroy plan")

// ErrNothingToDestroy means nothing was ever applied and OpenTofu holds no
// state: there is nothing a destroy could delete.
var ErrNothingToDestroy = errors.New("nothing to destroy")

// ErrBackendStateLost means RaC applied the deployment but OpenTofu's state
// file is gone, so a destroy would delete nothing while the server may still
// run and bill.
var ErrBackendStateLost = errors.New("OpenTofu's state is gone")

// DestroyOptions change how Destroy treats a deployment whose backend state
// is gone.
type DestroyOptions struct {
	// Forget lets a destroy finish when RaC applied the deployment but
	// OpenTofu's state file is gone. Nothing is deleted: RaC forgets the
	// deployment, and the receipt names the server that may still exist.
	// Without it such a destroy is refused. With the state file present it is
	// refused too, since a normal destroy then deletes what is there.
	Forget bool
}

// stateFile is the file OpenTofu's local backend keeps in a workspace. The
// rendered workspaces declare no other backend.
const stateFile = "terraform.tfstate"

// Destroy tears a deployment down: one OpenTofu destroy of the Infrastructure
// workspace. The host stack, TLS and the application live on the server and go
// with it, so no playbook runs.
//
// A teardown that succeeds makes RaC forget the deployment, which also drops the
// pinned host key, and marks it DESTROYED. One that fails is FAILED and keeps
// what was applied, so planning the destroy again gives the same plan, and
// running it again deletes what is left. A failure before anything was handed to
// the backend to delete leaves the lifecycle as it was: the deployment still
// runs. Every destroy that started leaves a receipt.
func (e *Executor) Destroy(ctx context.Context, ap *ApprovedPlan, opts DestroyOptions) (*Report, error) {
	p := ap.plan
	if !p.IsDestroy() {
		return nil, ErrNotDestroyPlan
	}
	name := p.Recipe.Name
	if err := e.Store.Acquire(ctx, name, e.Owner, e.Now(), e.LeaseTTL); err != nil {
		return nil, err
	}
	defer func() { _ = e.Store.Release(context.WithoutCancel(ctx), name, e.Owner) }()

	lost, err := e.checkBackendState(ctx, p, opts)
	if err != nil {
		return nil, err
	}
	// Forgetting a deployment whose state is gone needs no workspace and no
	// credentials: nothing reaches the backend.
	var ws *tofu.Workspace
	if lost == "" {
		if ws, err = e.destroyWorkspace(p); err != nil {
			return nil, err
		}
		if err := e.credentialsFor(ws); err != nil {
			return nil, err
		}
	}

	encoded, err := p.Encode()
	if err != nil {
		return nil, err
	}
	before, err := e.Store.GetLifecycle(ctx, name)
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
	if err := e.Store.SetLifecycle(ctx, name, state.Destroying, started); err != nil {
		return nil, err
	}

	report := &Report{}
	// The receipt names the host, so read it before Forget removes the outputs.
	host := e.hostLabel(ctx, p)
	var (
		runErr  error
		touched bool // the backend was asked to delete something
	)
	for i, ph := range p.Phases {
		var (
			res PhaseResult
			err error
		)
		// ws is nil exactly when the state is lost and --forget was given.
		if ws == nil {
			res = PhaseResult{Status: "forgotten", Detail: "OpenTofu had no state, so nothing was deleted; " +
				lost + " may still exist: delete it in the provider console"}
		} else {
			var t bool
			res, t, err = e.teardown(ctx, ap, ph, ws)
			touched = touched || t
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
			runErr = fmt.Errorf("phase %d (%s): %w", ph.Number, ph.Name, err)
			break
		}
	}

	finish := context.WithoutCancel(ctx)
	status := state.Failed
	if runErr == nil {
		touched = true
		runErr = e.Store.Forget(finish, name)
	}
	if runErr == nil {
		status, report.Complete = state.Destroyed, true
	}
	report.Receipt = e.receiptFor(finish, p, order, planDigest, started, report, status, runErr)
	report.Receipt.Host = host
	closeErr := e.closeOrder(finish, name, status, report.Receipt)
	if !touched && restorable(before) {
		// The order failed, but the deployment is as it was.
		closeErr = errors.Join(closeErr, e.Store.SetLifecycle(finish, name, before, e.Now()))
	}
	return report, errors.Join(runErr, closeErr)
}

// restorable says whether a lifecycle state can be put back after a destroy
// that changed nothing. DEPLOYING and DESTROYING come from a run that was
// killed; FAILED is what a failed destroy sets anyway.
func restorable(l state.Lifecycle) bool {
	switch l {
	case state.Pending, state.Ready, state.Healthy, state.Degraded, state.Destroyed:
		return true
	case state.Deploying, state.Destroying, state.Failed:
	}
	return false
}

// checkBackendState looks for OpenTofu's state before anything starts. With
// nothing applied and no state, there is nothing to destroy. With something
// applied and no state, someone removed the workspace: a destroy would find
// nothing to delete and report success while the server runs on, so it is
// refused unless opts.Forget says the server is gone. It returns the server
// that may still exist when the destroy goes ahead without state.
func (e *Executor) checkBackendState(ctx context.Context, p *plan.Plan, opts DestroyOptions) (string, error) {
	if len(p.Phases) == 0 {
		return "", errors.New("the destroy plan has no Infrastructure phase")
	}
	dir := filepath.Join(e.WorkDir, "workspaces", "infra-"+p.Phases[0].Backend)
	_, err := os.Stat(filepath.Join(dir, stateFile))
	switch {
	case err == nil && opts.Forget:
		return "", fmt.Errorf("--forget is only for a deployment whose OpenTofu state is gone, and %s holds it; "+
			"run rcp destroy without --forget to delete what is there", dir)
	case err == nil:
		return "", nil
	case !errors.Is(err, fs.ErrNotExist):
		return "", err
	case p.Base == nil:
		return "", fmt.Errorf("%w: nothing was applied to %s, and OpenTofu holds no state in %s", ErrNothingToDestroy, p.Recipe.Name, dir)
	}
	server, err := e.serverLabel(ctx, p.Recipe.Name)
	if err != nil {
		return "", err
	}
	if !opts.Forget {
		return "", fmt.Errorf("%w: RaC applied %s, with %s, but %s holds no OpenTofu state, so nothing would be deleted. "+
			"Nothing was started. Restore %s there and run rcp plan -destroy again; "+
			"or, once you have deleted the server in the provider console yourself, run rcp destroy again with --forget",
			ErrBackendStateLost, p.Recipe.Name, server, dir, stateFile)
	}
	return server, nil
}

// serverLabel names the applied server as RaC recorded it.
func (e *Executor) serverLabel(ctx context.Context, name string) (string, error) {
	out, err := e.Store.Outputs(ctx, name)
	if err != nil {
		return "", err
	}
	label := "the server"
	if id := out["server.id"]; id != "" {
		label = "server " + id
	}
	if ip := out["server.ipv4"]; ip != "" {
		label += " at " + ip
	}
	return label, nil
}

// destroyWorkspace renders the Infrastructure workspace of what the plan
// removes. OpenTofu needs the providers configured to delete what its state
// holds.
func (e *Executor) destroyWorkspace(p *plan.Plan) (*tofu.Workspace, error) {
	var infra []model.Resource
	for _, r := range p.Removed.Resources {
		if plan.StageOf(r.Kind) == plan.StageInfrastructure {
			infra = append(infra, r)
		}
	}
	return tofu.Render(infra, tofu.Inputs{Recipe: p.Recipe.Name, DeployKey: e.DeployKey})
}

// credentialsFor checks the provider credentials before anything starts. A
// teardown needs no secrets: nothing is configured on the host.
func (e *Executor) credentialsFor(ws *tofu.Workspace) error {
	var problems []string
	for _, v := range ws.Env {
		if e.Getenv(v) == "" {
			problems = append(problems, v+" is not set; the provider needs it to authenticate")
		}
	}
	if len(problems) > 0 {
		slices.Sort(problems)
		return errors.New("nothing was started:\n  " + strings.Join(problems, "\n  "))
	}
	return nil
}

// teardown plans a destroy with the backend, checks that it only deletes what
// the RaC plan approved, and applies it. touched reports whether the backend
// was asked to delete anything, which a failed apply may have done in part.
func (e *Executor) teardown(ctx context.Context, ap *ApprovedPlan, ph plan.Phase, ws *tofu.Workspace) (res PhaseResult, touched bool, err error) {
	p := ap.plan
	res = PhaseResult{Phase: ph}
	dir := filepath.Join(e.WorkDir, "workspaces", "infra-"+ph.Backend)
	if err := writeIfChanged(filepath.Join(dir, "main.tf.json"), ws.JSON); err != nil {
		return res, false, err
	}
	rec, err := e.startPhase(ctx, p, ph, digest(ws.JSON))
	if err != nil {
		return res, false, err
	}
	fail := func(err error) (PhaseResult, bool, error) {
		res, err := e.failPhase(ctx, res, rec, err, nil)
		return res, touched, err
	}

	runner, err := e.Runner(ph.Backend)
	if err != nil {
		return fail(err)
	}
	e.logf("Phase %d  %s (%s): init", ph.Number, ph.Name, ph.Backend)
	if err := runner.Init(ctx, dir); err != nil {
		return fail(err)
	}
	e.logf("Phase %d  %s (%s): plan -destroy", ph.Number, ph.Name, ph.Backend)
	changed, err := runner.PlanDestroy(ctx, dir)
	if err != nil {
		return fail(err)
	}
	if !changed {
		res.Status, res.Detail = "unchanged", "nothing left to destroy"
		return res, false, e.finishPhase(ctx, rec)
	}
	planned, err := runner.Show(ctx, dir)
	if err != nil {
		return fail(err)
	}
	if err := tofu.CheckOnlyDeletes(planned); err != nil {
		return fail(err)
	}
	if err := tofu.CheckDeletes(planned, ws.Owners, ap.deletable); err != nil {
		return fail(err)
	}
	e.logf("Phase %d  %s (%s): apply", ph.Number, ph.Name, ph.Backend)
	touched = true
	if err := runner.Apply(ctx, dir); err != nil {
		return fail(err)
	}
	deleted := 0
	for _, c := range planned {
		if slices.Contains(c.Actions, "delete") {
			deleted++
		}
	}
	res.Status = "destroyed"
	res.Detail = fmt.Sprintf("%d backend resources deleted; the host stack went with the server", deleted)
	return res, true, e.finishPhase(ctx, rec)
}
