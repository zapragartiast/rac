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
	exitInvalid = 1 // the Recipe has errors
	exitUsage   = 2 // wrong flags or arguments, unreadable input
)

// errInvalid marks a command that ran correctly but found errors to report.
var errInvalid = errors.New("recipe has errors")

// Version is set at build time with -ldflags "-X radiant/rac/internal/cli.Version=...".
var Version = "dev"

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
		newStatusCmd(), newEvaluateCmd(), newReconcileCmd())
	return root
}

// terraformStyle accepts the single-dash long flags OpenTofu users type, such
// as "-out plan.bin", which pflag would otherwise read as "-o ut".
func terraformStyle(args []string) []string {
	out := make([]string, len(args))
	for i, a := range args {
		if a == "-out" || strings.HasPrefix(a, "-out=") {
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
	default:
		_, _ = fmt.Fprintf(stderr, "Error: %s\n", err)
		return exitUsage
	}
}
