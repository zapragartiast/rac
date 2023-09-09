// Package state is RaC's orchestration state store: SQLite locally under
// .rac/state.db. It holds RaC's own facts only; infrastructure state stays
// with OpenTofu or Terraform, and secrets stay in the secret manager.
//
// It records the last applied model of each deployment (which the planner
// diffs against), phase records, outputs, orders with their receipts, the
// lifecycle state, and a bounded history of evaluations and drift reports.
package state

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite" // registers the "sqlite" driver

	"radiant/rac/internal/racdir"
	"radiant/rac/model"
)

// migrations[i] moves the schema from version i to i+1. The version is
// stored in PRAGMA user_version. Migrations are append-only.
var migrations = []string{
	`CREATE TABLE deployments (
		name           TEXT PRIMARY KEY,
		recipe_version TEXT NOT NULL,
		lock_digest    TEXT NOT NULL,
		model          TEXT NOT NULL,
		applied_at     TEXT NOT NULL
	);`,
	`CREATE TABLE phase_records (
		deployment   TEXT NOT NULL,
		phase        TEXT NOT NULL,
		backend      TEXT NOT NULL,
		input_digest TEXT NOT NULL,
		status       TEXT NOT NULL,
		detail       TEXT NOT NULL DEFAULT '',
		started_at   TEXT NOT NULL,
		finished_at  TEXT NOT NULL DEFAULT '',
		PRIMARY KEY (deployment, phase)
	);
	CREATE TABLE outputs (
		deployment TEXT NOT NULL,
		name       TEXT NOT NULL,
		value      TEXT NOT NULL,
		PRIMARY KEY (deployment, name)
	);
	CREATE TABLE leases (
		deployment TEXT PRIMARY KEY,
		owner      TEXT NOT NULL,
		expires_at TEXT NOT NULL
	);`,
	`CREATE TABLE orders (
		id             INTEGER PRIMARY KEY AUTOINCREMENT,
		deployment     TEXT NOT NULL,
		actor          TEXT NOT NULL,
		recipe_version TEXT NOT NULL,
		lock_digest    TEXT NOT NULL,
		plan_digest    TEXT NOT NULL,
		started_at     TEXT NOT NULL,
		finished_at    TEXT NOT NULL DEFAULT '',
		status         TEXT NOT NULL DEFAULT '',
		receipt        TEXT NOT NULL DEFAULT ''
	);
	CREATE TABLE evaluations (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		deployment TEXT NOT NULL,
		at         TEXT NOT NULL,
		ok         INTEGER NOT NULL,
		results    TEXT NOT NULL
	);
	CREATE TABLE drift_reports (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		deployment TEXT NOT NULL,
		at         TEXT NOT NULL,
		drifted    INTEGER NOT NULL,
		report     TEXT NOT NULL
	);
	CREATE TABLE lifecycle (
		deployment TEXT PRIMARY KEY,
		state      TEXT NOT NULL,
		updated_at TEXT NOT NULL
	);`,
}

// schemaVersion is the version this rcp reads and writes.
var schemaVersion = len(migrations)

// ErrNoState is returned by OpenReadOnly when no state store exists yet.
var ErrNoState = errors.New("no state store")

// PathFor returns the state store path for a Recipe: <dir>/.rac/state.db.
func PathFor(recipePath string) string {
	return filepath.Join(filepath.Dir(recipePath), ".rac", "state.db")
}

// Store is an open state store.
type Store struct {
	db *sql.DB
}

// Applied is what was last applied to a deployment.
type Applied struct {
	Recipe     string
	Version    string
	LockDigest string
	Model      model.Model
	AppliedAt  time.Time
}

// Open opens the store at path for writing, creating and migrating it. Its
// directory must be one rcp made; see racdir.
func Open(ctx context.Context, path string) (*Store, error) {
	if err := racdir.Ensure(filepath.Dir(path)); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dsn(path, "rwc"))
	if err != nil {
		return nil, err
	}
	s := &Store{db: db}
	if err := s.migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// OpenReadOnly opens an existing store without changing it. Planning uses it,
// so that a plan never creates or alters state.
func OpenReadOnly(ctx context.Context, path string) (*Store, error) {
	// A .rac rcp did not make is reported even without a store in it, so that
	// rcp plan says so before rcp deploy refuses it.
	if err := racdir.CheckIfPresent(filepath.Dir(path)); err != nil {
		return nil, err
	}
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNoState
	}
	db, err := sql.Open("sqlite", dsn(path, "ro"))
	if err != nil {
		return nil, err
	}
	var v int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&v); err != nil {
		_ = db.Close()
		return nil, err
	}
	// Reading needs only what version 1 already has; an older store is
	// migrated by the next deploy, which opens it for writing.
	if v < 1 || v > schemaVersion {
		_ = db.Close()
		return nil, fmt.Errorf("state store %s has schema version %d; this rcp reads 1 to %d", path, v, schemaVersion)
	}
	return &Store{db: db}, nil
}

func dsn(path, mode string) string {
	q := url.Values{}
	q.Set("mode", mode)
	q.Add("_pragma", "busy_timeout(5000)")
	q.Add("_pragma", "foreign_keys(1)")
	return "file:" + path + "?" + q.Encode()
}

func (s *Store) migrate(ctx context.Context) error {
	var v int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&v); err != nil {
		return err
	}
	if v > schemaVersion {
		return fmt.Errorf("state store has schema version %d, newer than this rcp (%d)", v, schemaVersion)
	}
	for ; v < schemaVersion; v++ {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, migrations[v]); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("migrating state store to version %d: %w", v+1, err)
		}
		if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", v+1)); err != nil {
			_ = tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

// Close closes the store.
func (s *Store) Close() error { return s.db.Close() }

// LastApplied returns what was last applied to the named deployment, or nil
// when nothing has been applied.
func (s *Store) LastApplied(ctx context.Context, name string) (*Applied, error) {
	var (
		a       = Applied{Recipe: name}
		rawJSON string
		at      string
	)
	err := s.db.QueryRowContext(ctx,
		"SELECT recipe_version, lock_digest, model, applied_at FROM deployments WHERE name = ?", name,
	).Scan(&a.Version, &a.LockDigest, &rawJSON, &at)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(rawJSON), &a.Model); err != nil {
		return nil, fmt.Errorf("state for %s: %w", name, err)
	}
	if a.AppliedAt, err = time.Parse(time.RFC3339Nano, at); err != nil {
		return nil, fmt.Errorf("state for %s: %w", name, err)
	}
	return &a, nil
}

// RecordApplied stores a as the last applied state of its deployment.
func (s *Store) RecordApplied(ctx context.Context, a Applied) error {
	raw, err := json.Marshal(a.Model)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO deployments (name, recipe_version, lock_digest, model, applied_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET
			recipe_version = excluded.recipe_version,
			lock_digest    = excluded.lock_digest,
			model          = excluded.model,
			applied_at     = excluded.applied_at`,
		a.Recipe, a.Version, a.LockDigest, string(raw), a.AppliedAt.UTC().Format(time.RFC3339Nano))
	return err
}

// Forget removes what RaC knows about a deployment that no longer exists: its
// applied model, its outputs, which include the pinned host key, and its phase
// records. The next plan then starts from nothing, and the next server gets a
// host key of its own. Orders, the lifecycle and the observation history stay:
// they are the audit trail.
func (s *Store) Forget(ctx context.Context, name string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	for _, q := range []string{
		"DELETE FROM deployments WHERE name = ?",
		"DELETE FROM outputs WHERE deployment = ?",
		"DELETE FROM phase_records WHERE deployment = ?",
	} {
		if _, err := tx.ExecContext(ctx, q, name); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

// Digest identifies an applied state for a plan's base. Two plans against the
// same applied state carry the same digest.
func (a *Applied) Digest() (string, error) {
	if a == nil {
		return "", nil
	}
	raw, err := json.Marshal(struct {
		Version, LockDigest string
		Model               model.Model
		AppliedAt           string
	}{a.Version, a.LockDigest, a.Model, a.AppliedAt.UTC().Format(time.RFC3339Nano)})
	if err != nil {
		return "", err
	}
	return digest(raw), nil
}
