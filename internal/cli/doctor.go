package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"radiant/rac/backend"
	"radiant/rac/lock"
)

// errUnhealthy marks a doctor run that found a problem.
var errUnhealthy = fmt.Errorf("%w: doctor found problems", errInvalid)

func newDoctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor [recipe.rcp]",
		Short: "Show detected backends, their versions and whether they satisfy the lock",
		Long: `Doctor detects OpenTofu, Terraform and Ansible on this machine. When the
Recipe has a lock, it checks each locked backend against its constraint;
otherwise it checks that every backend family has a usable backend.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			lockPath := lock.PathFor(recipeArg(args))
			var l *lock.Lock
			if _, err := os.Stat(lockPath); err == nil {
				parsed, files, d := lock.Read(lockPath)
				if d.HasErrors() {
					return report(cmd.ErrOrStderr(), files, d, false)
				}
				l = parsed
			} else if !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			if !doctor(cmd, cmd.OutOrStdout(), l, lockPath) {
				return errUnhealthy
			}
			return nil
		},
	}
}

// doctor prints the report and returns whether everything is usable.
func doctor(cmd *cobra.Command, w io.Writer, l *lock.Lock, lockPath string) bool {
	found := map[string]backend.Availability{}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "Backend\tVersion\tSupported\tStatus\tPath")
	for _, s := range backend.All() {
		a := detector.Detect(cmd.Context(), s)
		found[s.Name] = a
		status := "ok"
		switch {
		case !a.Found:
			status = a.Reason
		case !backend.Satisfies(a.Version, s.Supported()):
			status = "unsupported version"
		}
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", s.Name, dash(a.Version), s.Supported(), status, dash(a.Path))
	}
	_, _ = fmt.Fprintln(tw)

	healthy := true
	if l != nil {
		_, _ = fmt.Fprintf(tw, "Lock\t%s\n", lockPath)
		for _, b := range l.Backends {
			a := found[b.Name]
			status := "ok"
			switch {
			case !a.Found:
				status, healthy = "missing: "+a.Reason, false
			case !backend.Satisfies(a.Version, b.Constraint):
				status, healthy = fmt.Sprintf("installed %s is outside the lock", a.Version), false
			case a.Version != b.Resolved:
				status = fmt.Sprintf("ok, installed %s differs from pinned %s", a.Version, b.Resolved)
			}
			_, _ = fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\n", b.Name, b.Resolved, b.Constraint, status)
		}
	} else {
		_, _ = fmt.Fprintf(tw, "Lock\tnone at %s; checking that each phase has a usable backend\n", lockPath)
		for _, f := range backend.Families() {
			usable := ""
			for _, s := range backend.InFamily(f) {
				if a := found[s.Name]; a.Found && backend.Satisfies(a.Version, s.Supported()) {
					usable = s.Name
					break
				}
			}
			if usable == "" {
				healthy = false
				usable = "none usable"
			}
			_, _ = fmt.Fprintf(tw, "  %s\t%s\n", f, usable)
		}
	}
	_ = tw.Flush()
	return healthy
}
