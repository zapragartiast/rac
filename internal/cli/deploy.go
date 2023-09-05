package cli

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/user"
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
	"radiant/rac/evaluate"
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

// hostProber connects to a deployed host for checks; tests replace it.
var hostProber = func(ctx context.Context, key ssh.Signer, host, hostKey string) (evaluate.Prober, func(), error) {
	if host == "" || hostKey == "" {
		return nil, nil, errors.New("the host address or host key is missing from the output store")
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	conn, err := sshhost.Connect(ctx, sshhost.Target{
		Addr: net.JoinHostPort(host, "22"), User: "root", Signer: key, Pinned: hostKey,
	})
	if err != nil {
		return nil, nil, err
	}
	return evaluate.System{Conn: conn}, func() { _ = conn.Close() }, nil
}

// deployChecks retries for five minutes: DNS propagates and processes start.
var deployChecks = evaluate.Options{Attempts: 30, Interval: 10 * time.Second}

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
a Recipe, lock or deployment that has changed since, a plan that differs from
what those produce, as an edited file does, and a plan with changes that have
not passed their gate. Provider credentials come from the
environment (HCLOUD_TOKEN, CLOUDFLARE_API_TOKEN) and are never stored.

Secrets come from RAC_SECRET_* variables, named after their path:
secret("production/app/postgres") reads RAC_SECRET_PRODUCTION_APP_POSTGRES.
They are used for the phase that needs them and never stored.

The last phase evaluates the deployment. Only a passing evaluation records it
as applied and marks it READY; any failure marks it FAILED. Either way a receipt
is written to .rac/receipts and the exit code is 1 when evaluation fails.`,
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
	applied, err := st.LastApplied(ctx, l.recipe.Recipe.Name)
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
	rebuilt, err := planFrom(l, applied)
	if err != nil {
		return err
	}
	if err := deploy.CheckMatches(p, rebuilt); err != nil {
		return err
	}
	// From here on nothing depends on the file. What runs is the plan made from
	// the sources, which has just been shown to be the one that was reviewed.
	approved, err := deploy.Approve(rebuilt, approvals)
	if err != nil {
		return err
	}

	key, err := deploykey.LoadOrCreate(deploykey.PathFor(recipePath))
	if err != nil {
		return err
	}
	ex, err := executorFor(cmd, st, key, recipePath)
	if err != nil {
		return err
	}
	ex.Evaluation = deployChecks
	report, runErr := ex.Run(context.WithoutCancel(ctx), approved)
	w := cmd.OutOrStdout()
	_, _ = fmt.Fprintf(w, "Deploy key %s\n\n", key.Fingerprint)
	if report != nil {
		report.Receipt.Render(w)
	}
	if errors.Is(runErr, deploy.ErrEvaluationFailed) {
		return errInvalid
	}
	return runErr
}

// executorFor builds the executor all commands that reach a deployment share.
func executorFor(cmd *cobra.Command, st *state.Store, key *deploykey.Key, recipePath string) (*deploy.Executor, error) {
	workDir, err := filepath.Abs(filepath.Join(filepath.Dir(recipePath), ".rac"))
	if err != nil {
		return nil, err
	}
	keyPath, err := filepath.Abs(key.Path)
	if err != nil {
		return nil, err
	}
	host, _ := os.Hostname()
	actor := host
	if u, err := user.Current(); err == nil {
		actor = u.Username + "@" + host
	}
	return &deploy.Executor{
		Store:   st,
		WorkDir: workDir,
		Runner:  runnerFor,
		Ansible: ansibleRunner,
		Waiter: func(ctx context.Context, host, pinned string) (string, error) {
			return hostWaiter(ctx, key.Signer, host, pinned)
		},
		Prober: func(ctx context.Context, host, hostKey string) (evaluate.Prober, func(), error) {
			return hostProber(ctx, key.Signer, host, hostKey)
		},
		Secrets:   secrets.Env{Getenv: getenv},
		Registry:  adapter.Builtin(),
		DeployKey: key.Public,
		KeyPath:   keyPath,
		Actor:     actor,
		Owner:     fmt.Sprintf("%s:%d", host, os.Getpid()),
		LeaseTTL:  time.Hour,
		Now:       time.Now,
		Getenv:    getenv,
		Log:       cmd.ErrOrStderr(),
	}, nil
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
