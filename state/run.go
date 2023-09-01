package state

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// PhaseStatus is the outcome of a phase.
type PhaseStatus string

// Phase statuses.
const (
	PhaseRunning   PhaseStatus = "running"
	PhaseSucceeded PhaseStatus = "succeeded"
	PhaseFailed    PhaseStatus = "failed"
)

// PhaseRecord is the last run of one phase of a deployment.
type PhaseRecord struct {
	Deployment  string
	Phase       string
	Backend     string
	InputDigest string
	Status      PhaseStatus
	Detail      string
	StartedAt   time.Time
	FinishedAt  time.Time
}

// RecordPhase stores the latest record of a phase.
func (s *Store) RecordPhase(ctx context.Context, r PhaseRecord) error {
	finished := ""
	if !r.FinishedAt.IsZero() {
		finished = r.FinishedAt.UTC().Format(time.RFC3339Nano)
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO phase_records (deployment, phase, backend, input_digest, status, detail, started_at, finished_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(deployment, phase) DO UPDATE SET
			backend = excluded.backend, input_digest = excluded.input_digest,
			status = excluded.status, detail = excluded.detail,
			started_at = excluded.started_at, finished_at = excluded.finished_at`,
		r.Deployment, r.Phase, r.Backend, r.InputDigest, string(r.Status), r.Detail,
		r.StartedAt.UTC().Format(time.RFC3339Nano), finished)
	return err
}

// LastPhase returns the latest record of a phase, or nil.
func (s *Store) LastPhase(ctx context.Context, deployment, phase string) (*PhaseRecord, error) {
	r := PhaseRecord{Deployment: deployment, Phase: phase}
	var status, started, finished string
	err := s.db.QueryRowContext(ctx, `
		SELECT backend, input_digest, status, detail, started_at, finished_at
		FROM phase_records WHERE deployment = ? AND phase = ?`, deployment, phase,
	).Scan(&r.Backend, &r.InputDigest, &status, &r.Detail, &started, &finished)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	r.Status = PhaseStatus(status)
	if r.StartedAt, err = time.Parse(time.RFC3339Nano, started); err != nil {
		return nil, err
	}
	if finished != "" {
		if r.FinishedAt, err = time.Parse(time.RFC3339Nano, finished); err != nil {
			return nil, err
		}
	}
	return &r, nil
}

// SetOutputs stores outputs produced by a phase, replacing earlier values of
// the same names. Only non-sensitive values belong here: secrets stay in the
// secret manager and RaC keeps references.
func (s *Store) SetOutputs(ctx context.Context, deployment string, values map[string]string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	for name, v := range values {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO outputs (deployment, name, value) VALUES (?, ?, ?)
			ON CONFLICT(deployment, name) DO UPDATE SET value = excluded.value`,
			deployment, name, v); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

// Outputs returns all stored outputs of a deployment.
func (s *Store) Outputs(ctx context.Context, deployment string) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT name, value FROM outputs WHERE deployment = ?", deployment)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[string]string{}
	for rows.Next() {
		var name, value string
		if err := rows.Scan(&name, &value); err != nil {
			return nil, err
		}
		out[name] = value
	}
	return out, rows.Err()
}

// LeaseError reports that another run holds the deployment.
type LeaseError struct {
	Owner string
	Until time.Time
}

func (e *LeaseError) Error() string {
	return fmt.Sprintf("another run (%s) holds this deployment until %s", e.Owner, e.Until.UTC().Format(time.RFC3339))
}

// Acquire takes the deployment's lease for ttl. Only one run per deployment
// may execute at a time; an expired lease is taken over.
func (s *Store) Acquire(ctx context.Context, deployment, owner string, now time.Time, ttl time.Duration) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var holder, until string
	err = tx.QueryRowContext(ctx, "SELECT owner, expires_at FROM leases WHERE deployment = ?", deployment).Scan(&holder, &until)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return err
	default:
		exp, perr := time.Parse(time.RFC3339Nano, until)
		if perr != nil {
			return perr
		}
		if holder != owner && now.Before(exp) {
			return &LeaseError{Owner: holder, Until: exp}
		}
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO leases (deployment, owner, expires_at) VALUES (?, ?, ?)
		ON CONFLICT(deployment) DO UPDATE SET owner = excluded.owner, expires_at = excluded.expires_at`,
		deployment, owner, now.Add(ttl).UTC().Format(time.RFC3339Nano)); err != nil {
		return err
	}
	return tx.Commit()
}

// Release gives up a lease held by owner.
func (s *Store) Release(ctx context.Context, deployment, owner string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM leases WHERE deployment = ? AND owner = ?", deployment, owner)
	return err
}
