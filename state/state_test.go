package state_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"radiant/rac/model"
	"radiant/rac/state"
)

func TestRecordAndReadBack(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), ".rac", "state.db")

	if _, err := state.OpenReadOnly(ctx, path); !errors.Is(err, state.ErrNoState) {
		t.Fatalf("missing store: got %v, want ErrNoState", err)
	}

	st, err := state.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if a, err := st.LastApplied(ctx, "app"); err != nil || a != nil {
		t.Fatalf("empty store: got %v, %v", a, err)
	}
	at := time.Date(2026, 11, 6, 10, 0, 0, 0, time.UTC)
	m := model.Model{Recipe: "app", Version: "1.0.0", Resources: []model.Resource{
		{ID: "server", Kind: model.KindServer, Attrs: map[string]string{"size": "4cpu-8gb"}},
	}}
	if err := st.RecordApplied(ctx, state.Applied{Recipe: "app", Version: "1.0.0", LockDigest: "sha256:1", Model: m, AppliedAt: at}); err != nil {
		t.Fatal(err)
	}
	m.Version = "1.1.0"
	if err := st.RecordApplied(ctx, state.Applied{Recipe: "app", Version: "1.1.0", LockDigest: "sha256:2", Model: m, AppliedAt: at.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	ro, err := state.OpenReadOnly(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ro.Close() }()
	a, err := ro.LastApplied(ctx, "app")
	if err != nil || a == nil {
		t.Fatalf("read back: %v, %v", a, err)
	}
	if a.Version != "1.1.0" || a.LockDigest != "sha256:2" || !a.AppliedAt.Equal(at.Add(time.Hour)) {
		t.Errorf("read back %+v", a)
	}
	if a.Model.Resources[0].Attrs["size"] != "4cpu-8gb" {
		t.Errorf("model not preserved: %+v", a.Model)
	}
	d1, _ := a.Digest()
	d2, _ := a.Digest()
	if d1 == "" || d1 != d2 {
		t.Error("digest should be stable and non-empty")
	}
}

func TestReadOnlyNeverWrites(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "state.db")
	st, err := state.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	_ = st.Close()
	ro, err := state.OpenReadOnly(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ro.Close() }()
	if err := ro.RecordApplied(ctx, state.Applied{Recipe: "x", AppliedAt: time.Now()}); err == nil {
		t.Error("a read-only store accepted a write")
	}
}

func TestLease(t *testing.T) {
	ctx := context.Background()
	st, err := state.Open(ctx, filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	now := time.Date(2026, 11, 6, 10, 0, 0, 0, time.UTC)

	if err := st.Acquire(ctx, "app", "a", now, time.Hour); err != nil {
		t.Fatal(err)
	}
	var le *state.LeaseError
	if err := st.Acquire(ctx, "app", "b", now.Add(time.Minute), time.Hour); !errors.As(err, &le) || le.Owner != "a" {
		t.Fatalf("second owner: got %v, want a LeaseError held by a", err)
	}
	if err := st.Acquire(ctx, "app", "b", now.Add(2*time.Hour), time.Hour); err != nil {
		t.Fatalf("an expired lease should be taken over: %v", err)
	}
	if err := st.Release(ctx, "app", "b"); err != nil {
		t.Fatal(err)
	}
	if err := st.Acquire(ctx, "app", "c", now.Add(2*time.Hour), time.Hour); err != nil {
		t.Fatalf("after release: %v", err)
	}
}

func TestPhasesAndOutputs(t *testing.T) {
	ctx := context.Background()
	st, err := state.Open(ctx, filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	now := time.Date(2026, 11, 6, 10, 0, 0, 0, time.UTC)

	if r, err := st.LastPhase(ctx, "app", "Infrastructure"); err != nil || r != nil {
		t.Fatalf("empty: %v %v", r, err)
	}
	rec := state.PhaseRecord{Deployment: "app", Phase: "Infrastructure", Backend: "opentofu",
		InputDigest: "sha256:1", Status: state.PhaseSucceeded, StartedAt: now, FinishedAt: now.Add(time.Minute)}
	if err := st.RecordPhase(ctx, rec); err != nil {
		t.Fatal(err)
	}
	got, err := st.LastPhase(ctx, "app", "Infrastructure")
	if err != nil || got == nil || got.Status != state.PhaseSucceeded || got.InputDigest != "sha256:1" {
		t.Fatalf("got %+v, %v", got, err)
	}
	if err := st.SetOutputs(ctx, "app", map[string]string{"server.ipv4": "203.0.113.10"}); err != nil {
		t.Fatal(err)
	}
	out, err := st.Outputs(ctx, "app")
	if err != nil || out["server.ipv4"] != "203.0.113.10" {
		t.Fatalf("outputs %v, %v", out, err)
	}
}
