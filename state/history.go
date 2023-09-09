package state

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// historyLimit bounds evaluation and drift history per deployment.
const historyLimit = 200

// Lifecycle is the state of a deployment.
type Lifecycle string

// Lifecycle states, from section 11 of the architecture.
const (
	Pending   Lifecycle = "PENDING"
	Deploying Lifecycle = "DEPLOYING"
	Ready     Lifecycle = "READY"
	Healthy   Lifecycle = "HEALTHY"
	Degraded  Lifecycle = "DEGRADED"
	Failed    Lifecycle = "FAILED"
	// Destroying and Destroyed are the teardown of rcp destroy. A failed
	// teardown is FAILED, like a failed deploy.
	Destroying Lifecycle = "DESTROYING"
	Destroyed  Lifecycle = "DESTROYED"
)

// AfterObservation returns the state after evaluating a deployment or looking
// for drift: READY or DEGRADED become HEALTHY when all is well, and HEALTHY or
// READY become DEGRADED when it is not. A deployment that is mid-deploy or has
// failed or been destroyed stays where it is: only a successful deploy brings
// it back.
func (l Lifecycle) AfterObservation(ok bool) Lifecycle {
	switch l {
	case Ready, Healthy, Degraded:
		if ok {
			return Healthy
		}
		return Degraded
	case Pending, Deploying, Failed, Destroying, Destroyed:
		return l
	}
	return l
}

// SetLifecycle stores the state of a deployment.
func (s *Store) SetLifecycle(ctx context.Context, deployment string, l Lifecycle, at time.Time) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO lifecycle (deployment, state, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(deployment) DO UPDATE SET state = excluded.state, updated_at = excluded.updated_at`,
		deployment, string(l), at.UTC().Format(time.RFC3339Nano))
	return err
}

// GetLifecycle returns the state of a deployment; PENDING when none is stored.
func (s *Store) GetLifecycle(ctx context.Context, deployment string) (Lifecycle, error) {
	var v string
	err := s.db.QueryRowContext(ctx, "SELECT state FROM lifecycle WHERE deployment = ?", deployment).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return Pending, nil
	}
	return Lifecycle(v), err
}

// Order is one deploy request and its outcome.
type Order struct {
	ID            int64
	Deployment    string
	Actor         string
	RecipeVersion string
	LockDigest    string
	PlanDigest    string
	StartedAt     time.Time
	FinishedAt    time.Time
	Status        string
	// Receipt is the receipt as JSON.
	Receipt string
}

// NewOrder records the start of a run and returns its number. Together with
// FinishOrder it is the audit trail: who ran what.
func (s *Store) NewOrder(ctx context.Context, o Order) (int64, error) {
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO orders (deployment, actor, recipe_version, lock_digest, plan_digest, started_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		o.Deployment, o.Actor, o.RecipeVersion, o.LockDigest, o.PlanDigest, o.StartedAt.UTC().Format(time.RFC3339Nano))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// FinishOrder records the outcome of a run.
func (s *Store) FinishOrder(ctx context.Context, id int64, status, receipt string, at time.Time) error {
	_, err := s.db.ExecContext(ctx, "UPDATE orders SET status = ?, receipt = ?, finished_at = ? WHERE id = ?",
		status, receipt, at.UTC().Format(time.RFC3339Nano), id)
	return err
}

// LastOrder returns the latest order of a deployment, or nil.
func (s *Store) LastOrder(ctx context.Context, deployment string) (*Order, error) {
	o := Order{Deployment: deployment}
	var started, finished string
	err := s.db.QueryRowContext(ctx, `
		SELECT id, actor, recipe_version, lock_digest, plan_digest, started_at, finished_at, status, receipt
		FROM orders WHERE deployment = ? ORDER BY id DESC LIMIT 1`, deployment,
	).Scan(&o.ID, &o.Actor, &o.RecipeVersion, &o.LockDigest, &o.PlanDigest, &started, &finished, &o.Status, &o.Receipt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if o.StartedAt, err = time.Parse(time.RFC3339Nano, started); err != nil {
		return nil, err
	}
	if finished != "" {
		if o.FinishedAt, err = time.Parse(time.RFC3339Nano, finished); err != nil {
			return nil, err
		}
	}
	return &o, nil
}

// Observation is one stored evaluation or drift report.
type Observation struct {
	At time.Time
	// OK is true for a passing evaluation or a report without drift.
	OK bool
	// Data is the result as JSON.
	Data string
}

// RecordEvaluation stores an evaluation and trims the history.
func (s *Store) RecordEvaluation(ctx context.Context, deployment string, o Observation) error {
	return s.record(ctx, "evaluations", "ok", "results", deployment, o.At, o.OK, o.Data)
}

// RecordDrift stores a drift report and trims the history.
func (s *Store) RecordDrift(ctx context.Context, deployment string, o Observation) error {
	return s.record(ctx, "drift_reports", "drifted", "report", deployment, o.At, !o.OK, o.Data)
}

// record takes table and column names from the two callers above only.
func (s *Store) record(ctx context.Context, table, flag, data, deployment string, at time.Time, set bool, value string) error {
	n := 0
	if set {
		n = 1
	}
	insert := fmt.Sprintf("INSERT INTO %s (deployment, at, %s, %s) VALUES (?, ?, ?, ?)", table, flag, data) //nolint:gosec // constant names
	if _, err := s.db.ExecContext(ctx, insert, deployment, at.UTC().Format(time.RFC3339Nano), n, value); err != nil {
		return err
	}
	const trimSQL = "DELETE FROM %s WHERE deployment = ? AND id NOT IN (SELECT id FROM %s WHERE deployment = ? ORDER BY id DESC LIMIT ?)"
	trim := fmt.Sprintf(trimSQL, table, table) //nolint:gosec // constant names
	_, err := s.db.ExecContext(ctx, trim, deployment, deployment, historyLimit)
	return err
}

// LastEvaluation returns the latest evaluation, or nil.
func (s *Store) LastEvaluation(ctx context.Context, deployment string) (*Observation, error) {
	var o Observation
	var at string
	var ok int
	err := s.db.QueryRowContext(ctx,
		"SELECT at, ok, results FROM evaluations WHERE deployment = ? ORDER BY id DESC LIMIT 1", deployment,
	).Scan(&at, &ok, &o.Data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	o.OK = ok == 1
	o.At, err = time.Parse(time.RFC3339Nano, at)
	return &o, err
}

// LastDrift returns the latest drift report, or nil. OK means no drift.
func (s *Store) LastDrift(ctx context.Context, deployment string) (*Observation, error) {
	var o Observation
	var at string
	var drifted int
	err := s.db.QueryRowContext(ctx,
		"SELECT at, drifted, report FROM drift_reports WHERE deployment = ? ORDER BY id DESC LIMIT 1", deployment,
	).Scan(&at, &drifted, &o.Data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	o.OK = drifted == 0
	o.At, err = time.Parse(time.RFC3339Nano, at)
	return &o, err
}
