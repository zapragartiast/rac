package cli

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"radiant/rac/adapter"
	"radiant/rac/backend"
	"radiant/rac/lock"
	"radiant/rac/resolve"
)

// errUnhealthy marks a doctor run that found a problem.
var errUnhealthy = fmt.Errorf("%w: doctor found problems", errInvalid)

func newDoctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor [recipe.rcp]",
		Short: "Show detected backends, their versions and whether they satisfy the lock",
		Long: `Doctor detects OpenTofu, Terraform and Ansible on this machine, then applies
the rules lock, plan and deploy use to each phase: a backend the lock pins must
be installed in a version this rcp accepts, and a phase with no pin needs one
usable backend. It checks backends only. Whether the lock still fits the Recipe
and this rcp's adapters is what "rcp lock" reports.

Naming a Recipe that does not exist is an error. With no argument and no
recipe.rcp, doctor still checks the machine.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := recipeArg(args)
			if len(args) == 1 {
				if err := requireFile(path); err != nil {
					return err
				}
			}
			lockPath := lock.PathFor(path)
			l, files, diags := lock.Read(lockPath)
			if diags.HasErrors() {
				return report(cmd.ErrOrStderr(), files, diags, false)
			}
			healthy, err := doctor(cmd.Context(), cmd.OutOrStdout(), l, lockPath)
			if err != nil {
				return err
			}
			if !healthy {
				return errUnhealthy
			}
			return nil
		},
	}
}

// requireFile refuses a Recipe path that names nothing. Falling through to the
// check without a lock would turn a typing mistake in a pipeline into a pass.
func requireFile(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("recipe: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("recipe: %s is not a regular file", path)
	}
	return nil
}

// detected answers from one round of detection, so the report and its verdict
// cannot disagree and a slow tool is not asked twice.
type detected map[string]backend.Availability

// Detect implements backend.Detector.
func (d detected) Detect(_ context.Context, s backend.Spec) backend.Availability { return d[s.Name] }

// doctor prints the report and returns whether every phase is usable. The
// report is written once at the end, so failing to write it is one error.
func doctor(ctx context.Context, w io.Writer, l *lock.Lock, lockPath string) (bool, error) {
	var buf bytes.Buffer
	tw := tabwriter.NewWriter(&buf, 0, 0, 2, ' ', 0)

	found := detected{}
	writeRow(tw, "Backend", "Version", "Supported", "Status", "Path")
	for _, s := range backend.All() {
		a := detector.Detect(ctx, s)
		found[s.Name] = a
		status := "ok"
		switch {
		case !a.Found:
			status = a.Reason
		case !backend.Satisfies(a.Version, s.Supported()):
			status = "unsupported version"
		}
		writeRow(tw, s.Name, dash(a.Version), s.Supported(), status, dash(a.Path))
	}
	writeRow(tw)

	if l != nil {
		writeRow(tw, "Lock", lockPath)
	} else {
		writeRow(tw, "Lock", "none at "+lockPath+"; checking that each phase has a usable backend")
	}
	checks := resolve.CheckBackends(ctx, l, resolve.Options{Registry: adapter.Builtin(), Detector: found})
	healthy := true
	var problems []string
	for _, c := range checks {
		if !c.Usable {
			healthy = false
			problems = append(problems, c.Detail)
		}
		if l != nil {
			writeLockRow(tw, c, l, found)
			continue
		}
		usable := c.Backend
		if !c.Usable {
			usable = "none usable"
		}
		writeRow(tw, "  "+string(c.Family), usable)
	}
	_ = tw.Flush() // writes to a bytes.Buffer, which does not fail

	for _, p := range problems {
		_, _ = fmt.Fprintf(&buf, "\n%s\n", printableCell(p))
	}
	_, err := w.Write(buf.Bytes())
	return healthy, err
}

// writeLockRow prints one phase against the lock.
func writeLockRow(tw io.Writer, c resolve.FamilyCheck, l *lock.Lock, found detected) {
	pinned, isPinned := l.Backend(c.Backend)
	writeRow(tw, "  "+string(c.Family), dash(c.Backend), dash(pinned.Resolved), dash(c.Constraint),
		lockRowStatus(c, pinned, isPinned, found[c.Backend]))
}

func lockRowStatus(c resolve.FamilyCheck, pinned lock.Backend, isPinned bool, installed backend.Availability) string {
	switch {
	case !c.Usable:
		return c.Summary
	case !isPinned:
		return "ok, not pinned yet; rcp lock will pin it"
	}
	status := "ok"
	if installed.Version != pinned.Resolved {
		status += fmt.Sprintf(", installed %s differs from pinned %s", installed.Version, pinned.Resolved)
	}
	if pinned.Constraint != c.Constraint {
		status += fmt.Sprintf(", lock records %q and rcp lock will rewrite it", pinned.Constraint)
	}
	return status
}

// writeRow prints one tab-separated row of the report. Nothing in it reaches the
// terminal unmasked: values come from a lock that may belong to someone else and
// from whatever answered on PATH.
func writeRow(tw io.Writer, cells ...string) {
	for i, c := range cells {
		cells[i] = printableCell(c)
	}
	_, _ = fmt.Fprintln(tw, strings.Join(cells, "\t"))
}

// printableCell masks what maskUnprintable leaves alone for a source listing but
// would break a table: a tab starts a column and a line break starts a row.
func printableCell(s string) string {
	return cellBreaks.Replace(string(maskUnprintable([]byte(s))))
}

var cellBreaks = strings.NewReplacer("\t", "?", "\n", "?", "\r", "?")
