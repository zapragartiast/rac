package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"radiant/rac/deploy"
	"radiant/rac/evaluate"
	"radiant/rac/internal/deploykey"
	"radiant/rac/internal/racdir"
	"radiant/rac/recipe"
	"radiant/rac/state"
)

const timeLayout = "2006-01-02 15:04 UTC"

func stamp(t time.Time) string { return t.UTC().Format(timeLayout) }

// deploymentName is the name given, or the name in the Recipe.
func deploymentName(cmd *cobra.Command, args []string, recipePath string, noColor bool) (string, error) {
	if len(args) == 1 {
		return args[0], nil
	}
	stderr := cmd.ErrOrStderr()
	res, diags := recipe.Load(recipePath)
	if diags.HasErrors() || res.Recipe == nil {
		return "", report(stderr, res.Files, diags, !noColor && isTerminal(stderr))
	}
	return res.Recipe.Name, nil
}

func newStatusCmd() *cobra.Command {
	var (
		recipePath string
		noColor    bool
	)
	cmd := &cobra.Command{
		Use:   "status [name]",
		Short: "Show what is known about a deployment, without touching it",
		Long: `Status reads the state store only: it makes no network calls and runs no
checks. The name defaults to the one in the Recipe.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, err := deploymentName(cmd, args, recipePath, noColor)
			if err != nil {
				return err
			}
			return runStatus(cmd, name, recipePath)
		},
	}
	cmd.Flags().StringVar(&recipePath, "recipe", "recipe.rcp", "the Recipe whose state store to read")
	cmd.Flags().BoolVar(&noColor, "no-color", false, "disable colored diagnostics")
	return cmd
}

func runStatus(cmd *cobra.Command, name, recipePath string) error {
	ctx, w := cmd.Context(), cmd.OutOrStdout()
	path := state.PathFor(recipePath)
	if err := racdir.CheckIfPresent(filepath.Dir(path)); err != nil {
		return err
	}
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		_, _ = fmt.Fprintf(w, "%s: nothing deployed yet.\n", name)
		return nil
	}
	st, err := state.Open(ctx, path)
	if err != nil {
		return fmt.Errorf("opening state: %w", err)
	}
	defer func() { _ = st.Close() }()

	life, err := st.GetLifecycle(ctx, name)
	if err != nil {
		return err
	}
	applied, err := st.LastApplied(ctx, name)
	if err != nil {
		return err
	}
	order, err := st.LastOrder(ctx, name)
	if err != nil {
		return err
	}
	eval, err := st.LastEvaluation(ctx, name)
	if err != nil {
		return err
	}
	drift, err := st.LastDrift(ctx, name)
	if err != nil {
		return err
	}

	line := func(label, value string) { _, _ = fmt.Fprintf(w, "%-10s %s\n", label, value) }
	line("Deployment", name)
	line("State", string(life))
	switch {
	case applied != nil:
		line("Applied", fmt.Sprintf("%s@%s, %s", applied.Recipe, applied.Version, stamp(applied.AppliedAt)))
	case life == state.Destroyed:
		line("Applied", "nothing; the deployment was destroyed")
	default:
		line("Applied", "nothing yet")
	}
	if order != nil {
		outcome := order.Status
		if outcome == "" {
			outcome = "did not finish"
		}
		line("Last order", fmt.Sprintf("#%d %s, %s, by %s", order.ID, outcome, stamp(order.StartedAt), order.Actor))
	}
	if eval != nil {
		var r evaluate.Result
		if err := json.Unmarshal([]byte(eval.Data), &r); err != nil {
			return fmt.Errorf("stored evaluation: %w", err)
		}
		line("Checked", stamp(eval.At))
		deploy.Summarize(r).Render(w)
	}
	if drift != nil {
		var r deploy.DriftReport
		if err := json.Unmarshal([]byte(drift.Data), &r); err != nil {
			return fmt.Errorf("stored drift report: %w", err)
		}
		line("Reconciled", stamp(drift.At))
		printDrift(w, r)
	}
	return nil
}

// observer opens what evaluate and reconcile need. An existing deploy key is
// required: a new one could not log in anyway.
func observer(cmd *cobra.Command, args []string, recipePath string, noColor bool) (*deploy.Executor, *state.Applied, func(), error) {
	ctx := cmd.Context()
	name, err := deploymentName(cmd, args, recipePath, noColor)
	if err != nil {
		return nil, nil, nil, err
	}
	notApplied := fmt.Errorf("nothing has been applied to %s yet", name)
	path := state.PathFor(recipePath)
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil, notApplied
	}
	st, err := state.Open(ctx, path)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("opening state: %w", err)
	}
	closeStore := func() { _ = st.Close() }
	applied, err := st.LastApplied(ctx, name)
	if err == nil && applied == nil {
		err = notApplied
	}
	if err != nil {
		closeStore()
		return nil, nil, nil, err
	}
	key, err := deploykey.Load(deploykey.PathFor(recipePath))
	if err != nil {
		closeStore()
		return nil, nil, nil, err
	}
	ex, err := executorFor(cmd, st, key, recipePath)
	if err != nil {
		closeStore()
		return nil, nil, nil, err
	}
	return ex, applied, closeStore, nil
}

func newEvaluateCmd() *cobra.Command {
	var (
		recipePath string
		noColor    bool
	)
	cmd := &cobra.Command{
		Use:   "evaluate [name]",
		Short: "Run the checks of a deployment now",
		Long: `Evaluate runs the derived and explicit checks of what was last applied, once,
without retrying. It only reads, and it does not need provider credentials or
secrets. The exit code is 1 when a check fails.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ex, applied, done, err := observer(cmd, args, recipePath, noColor)
			if err != nil {
				return err
			}
			defer done()
			ctx, stop := interruptible(context.WithoutCancel(cmd.Context()), cmd.ErrOrStderr())
			defer stop()
			result, life, err := ex.Evaluate(ctx, applied)
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			deploy.Summarize(result).Render(w)
			_, _ = fmt.Fprintf(w, "%-10s %s\n", "State", life)
			if !result.OK() {
				return errInvalid
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&recipePath, "recipe", "recipe.rcp", "the Recipe whose state store to read")
	cmd.Flags().BoolVar(&noColor, "no-color", false, "disable colored diagnostics")
	return cmd
}

func newReconcileCmd() *cobra.Command {
	var (
		recipePath string
		noColor    bool
	)
	cmd := &cobra.Command{
		Use:   "reconcile [name]",
		Short: "Report drift between a deployment and what was applied",
		Long: `Reconcile compares reality with what was last applied, using a backend plan,
check-mode playbooks and the checks. It only reports: it repairs nothing, and a
later "rcp plan" and "rcp deploy" bring the deployment back. It needs the same
credentials and secrets as a deploy. The exit code is 1 when there is drift.

A Recipe that follows a branch reports drift when that branch moves, because a
deploy would build a new release.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ex, applied, done, err := observer(cmd, args, recipePath, noColor)
			if err != nil {
				return err
			}
			defer done()
			ctx, stop := interruptible(context.WithoutCancel(cmd.Context()), cmd.ErrOrStderr())
			defer stop()
			r, err := ex.Observe(ctx, applied)
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			printDrift(w, *r)
			_, _ = fmt.Fprintf(w, "%-10s %s\n", "State", r.Lifecycle)
			if r.Drifted() {
				return errInvalid
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&recipePath, "recipe", "recipe.rcp", "the Recipe whose state store to read")
	cmd.Flags().BoolVar(&noColor, "no-color", false, "disable colored diagnostics")
	return cmd
}

func printDrift(w io.Writer, r deploy.DriftReport) {
	if !r.Drifted() {
		_, _ = fmt.Fprintf(w, "%-10s none\n", "Drift")
		return
	}
	_, _ = fmt.Fprintf(w, "%-10s %d found\n", "Drift", len(r.Items))
	for _, item := range r.Items {
		_, _ = fmt.Fprintf(w, "  %-15s %s: %s\n", item.Kind, item.Subject, item.Detail)
	}
}
