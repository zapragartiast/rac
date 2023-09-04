package receipt_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"radiant/rac/receipt"
)

func sample() receipt.Receipt {
	start := time.Date(2026, 11, 7, 10, 0, 0, 0, time.UTC)
	return receipt.Receipt{
		Order: 7, Host: "app.example.com", Recipe: "webapp", Version: "1.0.0",
		Backends: []receipt.Backend{{Name: "opentofu", Version: "1.10.6"}, {Name: "ansible", Version: "2.18.3"}},
		Actor:    "zapra@laptop", StartedAt: start, FinishedAt: start.Add(92 * time.Second),
		Phases:     []receipt.Phase{{Number: 1, Name: "Infrastructure", Backend: "opentofu", Status: "applied", Detail: "4 outputs"}},
		Changes:    receipt.Changes{Create: 2, Destroy: 1},
		Evaluation: &receipt.Evaluation{Derived: 15, Explicit: 1},
		Status:     "READY",
	}
}

func TestRender(t *testing.T) {
	var b bytes.Buffer
	sample().Render(&b)
	for _, want := range []string{
		"ORDER #7  app.example.com", "webapp@1.0.0", "opentofu 1.10.6, ansible 2.18.3", "zapra@laptop", "1m32s",
		"Phase 1  Infrastructure", "applied  4 outputs", "ok  15 derived checks, 1 explicit check",
		"2 to create, 1 to destroy", "READY",
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("no %q in:\n%s", want, b.String())
		}
	}
}

func TestRenderFailures(t *testing.T) {
	r := sample()
	r.Evaluation = &receipt.Evaluation{Derived: 15, DerivedFailed: 1, Explicit: 1,
		Failures: []receipt.Failure{{ID: "tls.valid", Detail: "x509"}}}
	r.Status = "FAILED"
	var b bytes.Buffer
	r.Render(&b)
	for _, want := range []string{"FAILED  1 of 15 derived checks, 0 of 1 explicit check", "x tls.valid: x509", "FAILED"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("no %q in:\n%s", want, b.String())
		}
	}
}

func TestJSONRoundTrip(t *testing.T) {
	raw, err := sample().JSON()
	if err != nil {
		t.Fatal(err)
	}
	var back receipt.Receipt
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if back.Order != 7 || back.Evaluation == nil || back.Evaluation.Derived != 15 {
		t.Errorf("back = %+v", back)
	}
}
