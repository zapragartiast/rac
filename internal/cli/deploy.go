package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh"

	"radiant/rac/adapter"
	"radiant/rac/backend"
	"radiant/rac/backend/ansible"
	"radiant/rac/backend/sshhost"
	"radiant/rac/backend/tofu"
	"radiant/rac/deploy"
	"radiant/rac/internal/deploykey"
	"radiant/rac/plan"
	"radiant/rac/resolve"
	"radiant/rac/secrets"
	"radiant/rac/state"
)

// tofuExec runs backend binaries; tests replace it.
var tofuExec backend.Exec = backend.SystemExec{}

// hostWaiter waits for a new host; tests replace it.
var hostWaiter = func(ctx context.Context, key ssh.Signer, host, pinned string) (string, error) {
	return sshhost.Wait(ctx, sshhost.Target{
		Addr: net.JoinHostPort(host, "22"), User: "root", Signer: key, Pinned: pinned,
		Timeout: 10 * time.Minute, Interval: 5 * time.Second,
	})
}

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

Secrets come from RAC_SECRET_* variables, named after their path:
secret("production/app/postgres") reads RAC_SECRET_PRODUCTION_APP_POSTGRES.
They are used for the phase that needs them and never stored.

This build runs every phase up to Application and stops before Evaluate.`,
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
	workDir, err := filepath.Abs(filepath.Join(filepath.Dir(recipePath), ".rac"))
	if err != nil {
		return err
	}
	keyPath, err := filepath.Abs(key.Path)
	if err != nil {
		return err
	}
	ex := &deploy.Executor{
		Store:   st,
		WorkDir: workDir,
		Runner:  runnerFor,
		Ansible: ansibleRunner,
		Waiter: func(ctx context.Context, host, pinned string) (string, error) {
			return hostWaiter(ctx, key.Signer, host, pinned)
		},
		Secrets:   secrets.Env{Getenv: getenv},
		Registry:  adapter.Builtin(),
		DeployKey: key.Public,
		KeyPath:   keyPath,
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
	if _, isSystem := tofuExec.(backend.SystemExec); isSystem {
		path, err := exec.LookPath(spec.Binary)
		if err != nil {
			return tofu.Runner{}, fmt.Errorf("%s not found on PATH", spec.Binary)
		}
		bin = path
	}
	return tofu.Runner{Binary: bin, Exec: tofuExec, Env: tofu.BaseEnv()}, nil
}

func ansibleRunner() (ansible.Runner, error) {
	spec, ok := backend.Lookup("ansible")
	if !ok {
		return ansible.Runner{}, errors.New("no ansible backend")
	}
	bin := spec.Binary
	if _, isSystem := tofuExec.(backend.SystemExec); isSystem {
		path, err := exec.LookPath(spec.Binary)
		if err != nil {
			return ansible.Runner{}, fmt.Errorf("%s not found on PATH", spec.Binary)
		}
		bin = path
	}
	return ansible.Runner{Binary: bin, Exec: tofuExec, Env: os.Environ()}, nil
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
