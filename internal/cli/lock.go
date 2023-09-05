package cli

import (
	"fmt"
	"io"
	"maps"
	"text/tabwriter"

	"github.com/hashicorp/hcl/v2"
	"github.com/spf13/cobra"

	"radiant/rac/adapter"
	"radiant/rac/backend"
	"radiant/rac/internal/source"
	"radiant/rac/lock"
	"radiant/rac/recipe"
	"radiant/rac/resolve"
)

// detector finds backends; tests replace it.
var detector backend.Detector = backend.SystemDetector{}

type lockFlags struct {
	allowBackendDrift bool
	noColor           bool
}

func newLockCmd() *cobra.Command {
	var f lockFlags
	cmd := &cobra.Command{
		Use:   "lock [recipe.rcp]",
		Short: "Resolve adapters and backends and pin them in the Recipe's lock file",
		Long: `Resolve maps every block of the Recipe to a capability, selects an adapter
and a backend for it, and writes the result next to the Recipe (recipe.rcp →
recipe.lock). An existing lock is honoured: its backend choice is never
changed, and a Recipe that no longer fits it is an error.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runLock(cmd, recipeArg(args), f, false)
		},
	}
	update := &cobra.Command{
		Use:   "update [recipe.rcp]",
		Short: "Re-select adapters and re-pin backend versions, keeping the backend choice",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runLock(cmd, recipeArg(args), f, true)
		},
	}
	for _, c := range []*cobra.Command{cmd, update} {
		c.Flags().BoolVar(&f.allowBackendDrift, "allow-backend-drift", false, "accept an installed backend outside the locked constraint")
		c.Flags().BoolVar(&f.noColor, "no-color", false, "disable colored diagnostics")
	}
	cmd.AddCommand(update)
	return cmd
}

func recipeArg(args []string) string {
	if len(args) == 1 {
		return args[0]
	}
	return "recipe.rcp"
}

// locked is a validated Recipe with its resolution written to the lock.
type locked struct {
	recipe   recipe.Result
	result   *resolve.Result
	lockPath string
	created  bool
	changed  bool
}

// lockStatus says what happened to the lock file.
func (l *locked) lockStatus() string {
	switch {
	case l.created:
		return "created"
	case l.changed:
		return "updated"
	}
	return "unchanged"
}

// resolveAndLock loads and validates the Recipe, resolves it against its
// lock, and writes the lock. Diagnostics go to stderr; a nil result with a
// nil error never happens.
func resolveAndLock(cmd *cobra.Command, path string, f lockFlags, update bool) (*locked, error) {
	return resolveRecipe(cmd, path, f, update, true)
}

// resolveRecipe is resolveAndLock with the lock write optional: deploy
// resolves only to compare the result with the plan's lock digest.
func resolveRecipe(cmd *cobra.Command, path string, f lockFlags, update, write bool) (*locked, error) {
	stderr := cmd.ErrOrStderr()
	color := !f.noColor && isTerminal(stderr)

	res, diags := recipe.Load(path)
	if diags.HasErrors() || res.Recipe == nil {
		return nil, report(stderr, res.Files, diags, color)
	}

	lockPath := lock.PathFor(path)
	existing, lockFiles, lockDiags := lock.Read(lockPath)
	files := maps.Clone(res.Files)
	maps.Copy(files, lockFiles)
	diags = append(diags, lockDiags...)
	if diags.HasErrors() {
		return nil, report(stderr, files, diags, color)
	}

	result, rdiags := resolve.Resolve(cmd.Context(), res.Recipe, res.Source, existing, resolve.Options{
		Registry:          adapter.Builtin(),
		Detector:          detector,
		Update:            update,
		AllowBackendDrift: f.allowBackendDrift,
	})
	diags = append(diags, rdiags...)
	if err := writeDiagnostics(stderr, files, diags, color); err != nil {
		return nil, err
	}
	if diags.HasErrors() || result == nil {
		return nil, errInvalid
	}

	changed := false
	if write {
		var err error
		if changed, err = lock.Write(lockPath, result.Lock); err != nil {
			return nil, fmt.Errorf("writing %s: %w", lockPath, err)
		}
	}
	return &locked{recipe: res, result: result, lockPath: lockPath, created: existing == nil, changed: changed}, nil
}

func runLock(cmd *cobra.Command, path string, f lockFlags, update bool) error {
	l, err := resolveAndLock(cmd, path, f, update)
	if err != nil {
		return err
	}
	return printResolution(cmd.OutOrStdout(), l.recipe.Recipe, l.result, l.lockPath, l.lockStatus())
}

func report(w io.Writer, files map[string]*hcl.File, diags hcl.Diagnostics, color bool) error {
	if err := writeDiagnostics(w, files, diags, color); err != nil {
		return err
	}
	return diagnosedError(diags)
}

// diagnosedError is the error for diagnostics that have been printed. It decides
// the exit code: a file that could not be read is a different failure from a
// file that was read and is wrong.
func diagnosedError(diags hcl.Diagnostics) error {
	if source.IsUnreadable(diags) {
		return errUnreadable
	}
	return errInvalid
}

func printResolution(w io.Writer, r *recipe.Recipe, res *resolve.Result, lockPath, status string) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintf(tw, "Recipe\t%s@%s\n", r.Name, r.Version)
	for _, s := range res.Backends {
		_, _ = fmt.Fprintf(tw, "Backend\t%s %s\t%s\t%s\n", s.Spec.Name, s.Availability.Version, s.Constraint, s.Availability.Path)
	}
	_, _ = fmt.Fprintln(tw)
	_, _ = fmt.Fprintln(tw, "Block\tCapability\tAdapter\tBackend\tResolved")
	for _, b := range res.Bindings {
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s %s\t%s\t%s\n",
			b.Source, b.Requirement.Capability, b.Adapter.Name, b.Adapter.Version, b.Backend, dash(b.Resolved))
	}
	_, _ = fmt.Fprintln(tw)
	_, _ = fmt.Fprintf(tw, "Lock\t%s %s\n", lockPath, status)
	return tw.Flush()
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
