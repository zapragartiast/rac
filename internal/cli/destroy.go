package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"radiant/rac/deploy"
	"radiant/rac/internal/deploykey"
	"radiant/rac/internal/racdir"
	"radiant/rac/plan"
	"radiant/rac/state"
)

// confirmIn is where a typed confirmation is read; tests replace it, along
// with confirmIsTerminal.
var (
	confirmIn         io.Reader = os.Stdin
	confirmIsTerminal           = func() bool { return term.IsTerminal(int(os.Stdin.Fd())) }
)

func newDestroyCmd() *cobra.Command {
	var (
		f          lockFlags
		recipePath string
		approvals  deploy.Approvals
		confirm    string
		opts       deploy.DestroyOptions
	)
	cmd := &cobra.Command{
		Use:   "destroy plan.json",
		Short: "Tear a deployment down by running a saved destroy plan",
		Long: `Destroy runs a plan saved with "rcp plan -destroy -out". It deletes the
server and the DNS record through OpenTofu or Terraform; the host stack, the
certificate and the application go with the server. It checks the plan against
its sources exactly as rcp deploy does.

Every destroy asks you to type the deployment name. Pass --confirm with that
name where no one can type it, such as in CI. Removing anything that holds
data, which on one server includes the server itself, also needs
--allow-destroy.

Provider credentials come from the environment, as for rcp deploy. No secrets
are needed. A destroy that succeeds marks the deployment DESTROYED and forgets
its applied state and pinned host key, so the next plan starts from nothing.
Every destroy that started leaves a receipt in .rac/receipts. One that fails
before anything was deleted leaves the deployment in the state it was in.

If OpenTofu's state file is gone while RaC still records the deployment as
applied, destroy refuses: it would delete nothing while the server runs on.
Restore the state file, or delete the server in the provider console yourself
and run destroy with --forget, which makes RaC forget the deployment without
deleting anything.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runDestroy(cmd, args[0], recipePath, f, approvals, confirm, opts)
		},
	}
	cmd.Flags().StringVar(&recipePath, "recipe", "recipe.rcp", "the Recipe the plan was made from")
	addDestroyFlags(cmd, &approvals, &confirm)
	cmd.Flags().BoolVar(&opts.Forget, "forget", false, "with OpenTofu's state gone, forget the deployment without deleting anything")
	cmd.Flags().BoolVar(&f.allowBackendDrift, "allow-backend-drift", false, "accept an installed backend outside the locked constraint")
	cmd.Flags().BoolVar(&f.noColor, "no-color", false, "disable colored diagnostics")
	return cmd
}

// addDestroyFlags adds the flags that let a run delete data.
func addDestroyFlags(cmd *cobra.Command, a *deploy.Approvals, confirm *string) {
	cmd.Flags().BoolVar(&a.Destroy, "allow-destroy", false, "allow changes of class forbidden, which delete data")
	cmd.Flags().StringVar(confirm, "confirm", "", "the deployment name, in place of typing it")
}

func runDestroy(cmd *cobra.Command, planPath, recipePath string, f lockFlags, approvals deploy.Approvals, confirm string, opts deploy.DestroyOptions) error {
	ctx := cmd.Context()
	if err := nothingDeployedHere(recipePath); err != nil {
		return err
	}
	rebuilt, st, err := checkedPlan(cmd, planPath, recipePath, f, true)
	if err != nil {
		return err
	}
	defer func() { _ = st.Close() }()
	approved, err := approveRun(cmd, rebuilt, approvals, confirm, st, recipePath)
	if err != nil {
		return err
	}

	// The deploy key is part of the rendered workspace. A missing one is
	// created; OpenTofu then also deletes the old key's provider resource.
	key, err := deploykey.LoadOrCreate(deploykey.PathFor(recipePath))
	if err != nil {
		return err
	}
	ex, err := executorFor(cmd, st, key, recipePath)
	if err != nil {
		return err
	}
	runCtx, stop := interruptible(context.WithoutCancel(ctx), cmd.ErrOrStderr())
	defer stop()
	report, runErr := ex.Destroy(runCtx, approved, opts)
	if report != nil {
		report.Receipt.Render(cmd.OutOrStdout())
	}
	return runErr
}

// nothingDeployedHere refuses a destroy where nothing was ever deployed: no
// state store and no OpenTofu state next to the Recipe. It runs before anything
// is opened, so such a destroy creates no .rac directory and no deploy key.
func nothingDeployedHere(recipePath string) error {
	if err := racdir.CheckIfPresent(filepath.Dir(state.PathFor(recipePath))); err != nil {
		return err
	}
	if _, err := os.Stat(state.PathFor(recipePath)); !errors.Is(err, fs.ErrNotExist) {
		return nil // there is a store, or something the next step reports better
	}
	racDir := filepath.Join(filepath.Dir(recipePath), ".rac")
	if found, _ := filepath.Glob(filepath.Join(racDir, "workspaces", "infra-*", "terraform.tfstate")); len(found) > 0 {
		return nil // the store was removed, but OpenTofu may hold a server
	}
	return fmt.Errorf("%w: nothing has been deployed from %s, and %s holds no state", deploy.ErrNothingToDestroy, recipePath, racDir)
}

// approveRun passes the plan through its gates and, when the run would delete
// something, asks for the deployment name. A destroy plan always asks; another
// plan asks only when --allow-destroy lets a forbidden change through. The gate
// comes first, so nobody types a name for a run that would be refused anyway.
func approveRun(cmd *cobra.Command, p *plan.Plan, a deploy.Approvals, confirm string, st *state.Store, recipePath string) (*deploy.ApprovedPlan, error) {
	approved, err := deploy.Approve(p, a)
	if err != nil {
		return nil, err
	}
	forbidden := p.Summarize().Gated[plan.Refused]
	if !p.IsDestroy() && len(forbidden) == 0 {
		return approved, nil
	}

	var why strings.Builder
	verb := "This deploy changes"
	if p.IsDestroy() {
		verb = "This destroys"
	}
	_, _ = fmt.Fprintf(&why, "%s %s, deployed from %s\n", verb, p.Recipe.Name, absPath(recipePath))
	if t := target(cmd.Context(), st, p); t != "" {
		_, _ = fmt.Fprintf(&why, "  %s\n", t)
	}
	if p.IsDestroy() {
		ids := make([]string, 0, len(p.Changes))
		for _, c := range p.Changes {
			ids = append(ids, c.ID)
		}
		_, _ = fmt.Fprintf(&why, "  with %s\n", strings.Join(ids, ", "))
	}
	// A destroy loses everything with the server. A deploy that drops a
	// datastore only stops managing it: the role does not uninstall anything.
	var lost, kept []string
	for _, id := range forbidden {
		c, _ := p.Change(id)
		if p.IsDestroy() || plan.StageOf(c.Kind) == plan.StageInfrastructure {
			lost = append(lost, id)
		} else {
			kept = append(kept, id)
		}
	}
	if len(lost) > 0 {
		_, _ = fmt.Fprintf(&why, "The data in %s is lost, and RaC cannot bring it back.\n", strings.Join(lost, ", "))
	}
	if len(kept) > 0 {
		_, _ = fmt.Fprintf(&why, "RaC stops managing %s. It stays installed on the server with its data, "+
			"and no later deploy configures or checks it.\n", strings.Join(kept, ", "))
	}
	if err := confirmName(cmd, p.Recipe.Name, confirm, string(maskUnprintable([]byte(why.String())))); err != nil {
		return nil, err
	}
	return approved, nil
}

// target names the server a run reaches, from the plan and the outputs RaC
// recorded, so that two deployments with the same name, such as copies of one
// Recipe in a staging and a production directory, are told apart at the prompt.
func target(ctx context.Context, st *state.Store, p *plan.Plan) string {
	m := p.Desired
	if p.IsDestroy() {
		m = *p.Removed
	}
	var parts []string
	if s, ok := m.Get("server"); ok {
		server := strings.TrimSpace(s.Attrs["provider"] + " server")
		if out, err := st.Outputs(ctx, p.Recipe.Name); err == nil {
			if id := out["server.id"]; id != "" {
				server += " " + id
			}
			if ip := out["server.ipv4"]; ip != "" {
				server += " at " + ip
			}
		}
		if loc := s.Attrs["location"]; loc != "" {
			server += " in " + loc
		}
		parts = append(parts, server)
	}
	if d, ok := m.Get("domain"); ok && d.Attrs["hostname"] != "" {
		parts = append(parts, "serving "+d.Attrs["hostname"])
	}
	return strings.Join(parts, ", ")
}

func absPath(path string) string {
	if abs, err := filepath.Abs(path); err == nil {
		return abs
	}
	return path
}

// errNotConfirmed means the typed name did not match; nothing was changed.
var errNotConfirmed = errors.New("not confirmed")

// confirmName requires the deployment name: from --confirm when given,
// otherwise typed at a terminal. Without a terminal and without --confirm it
// refuses, rather than wait on input nobody will give.
func confirmName(cmd *cobra.Command, name, given, why string) error {
	if given != "" {
		if given != name {
			return fmt.Errorf("%w: --confirm %q is not the deployment name %q; nothing was changed", errNotConfirmed, given, name)
		}
		return nil
	}
	if !confirmIsTerminal() {
		return fmt.Errorf("%w: this run deletes what cannot be recovered and needs the deployment name typed; "+
			"run it in a terminal, or pass --confirm %s", errNotConfirmed, name)
	}
	w := cmd.ErrOrStderr()
	_, _ = fmt.Fprintf(w, "%sType the deployment name (%s) to go ahead: ", why, name)
	line, err := bufio.NewReader(confirmIn).ReadString('\n')
	_, _ = fmt.Fprintln(w)
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	if strings.TrimSpace(line) != name {
		return fmt.Errorf("%w: the name typed is not %q; nothing was changed", errNotConfirmed, name)
	}
	return nil
}
