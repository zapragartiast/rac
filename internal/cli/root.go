// Package cli implements the rcp command tree.
package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
)

// Exit codes. They are part of the CLI contract, so scripts can tell a bad
// Recipe from a broken invocation.
const (
	exitOK      = 0
	exitInvalid = 1 // a file was read and is wrong, or a check found a problem
	exitUsage   = 2 // wrong flags or arguments, a file that could not be read
)

var (
	// errInvalid marks a command that ran correctly but found errors to report.
	errInvalid = errors.New("recipe has errors")
	// errUnreadable marks a command that could not read a file it needs. Its
	// diagnostic is already printed, so only the exit code is left to give.
	errUnreadable = errors.New("unreadable input")
)

// Version is this release of rcp. CHANGELOG.md and README.md name it too, and
// TestVersion fails when they disagree. A build can still override it with
// -ldflags "-X radiant/rac/internal/cli.Version=...".
var Version = "1.0.0-alpha.1"

func newRoot(stdout, stderr io.Writer) *cobra.Command {
	root := &cobra.Command{
		Use:           "rcp",
		Short:         "Recipe as Code: deploy and verify an application from one Recipe",
		Version:       Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.AddCommand(newValidateCmd(), newDoctorCmd(), newLockCmd(), newPlanCmd(), newDeployCmd(),
		newDestroyCmd(), newStatusCmd(), newEvaluateCmd(), newReconcileCmd())
	return root
}

// terraformStyle accepts the single-dash long flags OpenTofu users type, such
// as "-out plan.bin" or "-destroy", which pflag would otherwise read as
// "-o ut" or a run of short flags.
func terraformStyle(args []string) []string {
	out := make([]string, len(args))
	for i, a := range args {
		if a == "-out" || strings.HasPrefix(a, "-out=") || a == "-destroy" || strings.HasPrefix(a, "-destroy=") {
			a = "-" + a
		}
		out[i] = a
	}
	return out
}

// Execute runs rcp with args and returns the process exit code.
func Execute(args []string, stdout, stderr io.Writer) int {
	root := newRoot(stdout, stderr)
	root.SetArgs(terraformStyle(args))
	err := root.Execute()
	switch {
	case err == nil:
		return exitOK
	case errors.Is(err, errInvalid):
		return exitInvalid
	case errors.Is(err, errUnreadable):
		return exitUsage
	default:
		_, _ = fmt.Fprintf(stderr, "Error: %s\n", maskUnprintable([]byte(err.Error())))
		return exitUsage
	}
}
