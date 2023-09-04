// Package receipt is the record of one Order: what ran, who ran it, what was
// checked, and how it ended. It is written for every Order that started,
// including those that failed, and holds no secret values.
package receipt

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"
)

// Backend is a backend and the version the plan was made for.
type Backend struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// Phase is what happened to one phase.
type Phase struct {
	Number  int    `json:"number"`
	Name    string `json:"name"`
	Backend string `json:"backend"`
	Status  string `json:"status"`
	Detail  string `json:"detail,omitempty"`
}

// Changes counts the changes the Order set out to make.
type Changes struct {
	Create  int `json:"create"`
	Update  int `json:"update"`
	Replace int `json:"replace"`
	Destroy int `json:"destroy"`
}

// Failure is one failed check.
type Failure struct {
	ID     string `json:"id"`
	Detail string `json:"detail,omitempty"`
}

// Evaluation summarises an evaluation.
type Evaluation struct {
	Derived        int       `json:"derived"`
	DerivedFailed  int       `json:"derived_failed"`
	Explicit       int       `json:"explicit"`
	ExplicitFailed int       `json:"explicit_failed"`
	Failures       []Failure `json:"failures,omitempty"`
}

// Receipt is the record of one Order.
type Receipt struct {
	Order      int64       `json:"order"`
	Host       string      `json:"host"`
	Recipe     string      `json:"recipe"`
	Version    string      `json:"version"`
	LockDigest string      `json:"lock_digest"`
	PlanDigest string      `json:"plan_digest"`
	Backends   []Backend   `json:"backends"`
	Actor      string      `json:"actor"`
	StartedAt  time.Time   `json:"started_at"`
	FinishedAt time.Time   `json:"finished_at"`
	Phases     []Phase     `json:"phases"`
	Changes    Changes     `json:"changes"`
	Evaluation *Evaluation `json:"evaluation,omitempty"`
	Status     string      `json:"status"`
	Error      string      `json:"error,omitempty"`
}

// PathFor returns where the receipt of an Order is kept.
func PathFor(workDir string, order int64) string {
	return filepath.Join(workDir, "receipts", fmt.Sprintf("%d.json", order))
}

// JSON renders the receipt.
func (r Receipt) JSON() ([]byte, error) { return json.MarshalIndent(r, "", "  ") }

// Render writes the receipt for a terminal.
func (r Receipt) Render(w io.Writer) {
	line := func(label, value string) { _, _ = fmt.Fprintf(w, "%-10s %s\n", label, value) }

	_, _ = fmt.Fprintf(w, "ORDER #%d  %s\n\n", r.Order, r.Host)
	line("Recipe", r.Recipe+"@"+r.Version)
	backends := make([]string, 0, len(r.Backends))
	for _, b := range r.Backends {
		backends = append(backends, b.Name+" "+b.Version)
	}
	line("Backends", strings.Join(backends, ", "))
	line("Actor", r.Actor)
	line("Duration", r.FinishedAt.Sub(r.StartedAt).Round(time.Second).String())
	_, _ = fmt.Fprintln(w)

	for _, ph := range r.Phases {
		detail := ""
		if ph.Detail != "" {
			detail = "  " + ph.Detail
		}
		_, _ = fmt.Fprintf(w, "Phase %d  %-15s %-10s %s%s\n", ph.Number, ph.Name, ph.Backend, ph.Status, detail)
	}
	_, _ = fmt.Fprintln(w)

	if r.Evaluation != nil {
		r.Evaluation.Render(w)
	}
	line("Changes", r.Changes.String())
	line("Status", r.Status)
}

// Render writes the summary line and every failure.
func (e Evaluation) Render(w io.Writer) {
	_, _ = fmt.Fprintf(w, "%-10s %s\n", "Evaluation", e.String())
	for _, f := range e.Failures {
		_, _ = fmt.Fprintf(w, "  x %s: %s\n", f.ID, f.Detail)
	}
}

// OK reports whether every check passed.
func (e Evaluation) OK() bool { return e.DerivedFailed == 0 && e.ExplicitFailed == 0 }

func (e Evaluation) String() string {
	if e.OK() {
		return fmt.Sprintf("ok  %s, %s", plural(e.Derived, "derived check"), plural(e.Explicit, "explicit check"))
	}
	return fmt.Sprintf("FAILED  %d of %s, %d of %s", e.DerivedFailed, plural(e.Derived, "derived check"),
		e.ExplicitFailed, plural(e.Explicit, "explicit check"))
}

func (c Changes) String() string {
	var parts []string
	for _, p := range []struct {
		n    int
		verb string
	}{{c.Create, "create"}, {c.Update, "update"}, {c.Replace, "replace"}, {c.Destroy, "destroy"}} {
		if p.n > 0 {
			parts = append(parts, fmt.Sprintf("%d to %s", p.n, p.verb))
		}
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, ", ")
}

func plural(n int, noun string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, noun)
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
