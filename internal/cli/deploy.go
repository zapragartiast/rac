package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"radiant/rac/backend"
	"radiant/rac/backend/tofu"
	"radiant/rac/deploy"
	"radiant/rac/internal/deploykey"
	"radiant/rac/plan"
	"radiant/rac/resolve"
	"radiant/rac/state"
)

// tofuExec runs backend binaries; tests replace it.
var tofuExec tofu.Exec = tofu.SystemExec{}

// getenv reads provider credentials; tests replace it.
var getenv = os.Getenv

func newDeployCmd() *cobra.Command {
	var (
		f          lockFlags
		recipePath string
		approvals  deploy.Approvals
	)
	cmd := &cobra.Command{
		Use:   "deploy plan.json",
		Short: "Execute a saved plan, phase by phase",
		Long: `Deploy runs a plan saved with "rcp plan -out". It refuses a plan made from
a Recipe, lock or deployment that has changed since, and a plan with changes
that have not passed their gate. Provider credentials come from the
environment (HCLOUD_TOKEN, CLOUDFLARE_API_TOKEN) and are never stored.

This build executes the Infrastructure phase (OpenTofu or Terraform) and
stops before the phases that need Ansible.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runDeploy(cmd, args[0], recipePath, f, approvals)
		},
	}
	cmd.Flags().StringVar(&recipePath, "recipe", "recipe.rcp", "the Recipe the plan was made from")
	cmd.Flags().BoolVar(&approvals.Replace, "approve-replace", false, "approve changes of class replace")
	cmd.Flags().BoolVar(&f.noColor, "no-color", false, "disable colored diagnostics")
	return cmd
}

func runDeploy(cmd *cobra.Command, planPath, recipePath string, f lockFlags, approvals deploy.Approvals) error {
	ctx := cmd.Context()
	raw, err := os.ReadFile(planPath) //nolint:gosec // the plan the user named
	if err != nil {
		return err
	}
	p, err := plan.Decode(raw)
	if err != nil {
		return err
	}

	l, err := resolveRecipe(cmd, recipePath, f, false, false)
	if err != nil {
		return err
	}
	st, err := state.Open(ctx, state.PathFor(recipePath))
	if err != nil {
		return fmt.Errorf("opening state: %w", err)
	}
	defer func() { _ = st.Close() }()
	applied, err := st.LastApplied(ctx, p.Recipe.Name)
	if err != nil {
		return err
	}
	baseDigest, err := applied.Digest()
	if err != nil {
		return err
	}
	if err := deploy.CheckFresh(p, deploy.Current{
		RecipeDigest: resolve.Digest(l.recipe.Source),
		LockDigest:   resolve.Digest(l.result.Lock.Encode()),
		BaseDigest:   baseDigest,
	}); err != nil {
		return err
	}
	approved, err := deploy.Approve(p, approvals)
	if err != nil {
		return err
	}

	key, err := deploykey.LoadOrCreate(deploykey.PathFor(recipePath))
	if err != nil {
		return err
	}
	host, _ := os.Hostname()
	ex := &deploy.Executor{
		Store:     st,
		WorkDir:   filepath.Join(filepath.Dir(recipePath), ".rac"),
		Runner:    runnerFor,
		DeployKey: key.Public,
		Owner:     fmt.Sprintf("%s:%d", host, os.Getpid()),
		LeaseTTL:  time.Hour,
		Now:       time.Now,
		Getenv:    getenv,
		Log:       cmd.ErrOrStderr(),
	}
	report, runErr := ex.Run(context.WithoutCancel(ctx), approved)
	printReport(cmd.OutOrStdout(), p, report, key.Fingerprint)
	if errors.Is(runErr, deploy.ErrIncomplete) {
		_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "\n%s\n", runErr)
		return errInvalid
	}
	return runErr
}

func runnerFor(name string) (tofu.Runner, error) {
	spec, ok := backend.Lookup(name)
	if !ok || spec.Family != backend.Infra {
		return tofu.Runner{}, fmt.Errorf("%s is not an infrastructure backend", name)
	}
	bin := spec.Binary
	if _, isSystem := tofuExec.(tofu.SystemExec); isSystem {
		path, err := exec.LookPath(spec.Binary)
		if err != nil {
			return tofu.Runner{}, fmt.Errorf("%s not found on PATH", spec.Binary)
		}
		bin = path
	}
	return tofu.Runner{Binary: bin, Exec: tofuExec, Env: tofu.BaseEnv()}, nil
}

func printReport(w io.Writer, p *plan.Plan, r *deploy.Report, keyFingerprint string) {
	_, _ = fmt.Fprintf(w, "Recipe     %s@%s\n", p.Recipe.Name, p.Recipe.Version)
	_, _ = fmt.Fprintf(w, "Deploy key %s\n\n", keyFingerprint)
	if r == nil {
		return
	}
	for _, ph := range r.Phases {
		detail := ""
		if ph.Detail != "" {
			detail = "  " + ph.Detail
		}
		_, _ = fmt.Fprintf(w, "Phase %d  %-15s %-10s %s%s\n", ph.Phase.Number, ph.Phase.Name, ph.Phase.Backend, ph.Status, detail)
	}
	status := "DEPLOYING"
	if r.Complete {
		status = "READY"
	}
	_, _ = fmt.Fprintf(w, "\nStatus     %s\n", status)
}
