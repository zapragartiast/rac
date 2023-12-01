package deploy

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"radiant/rac/backend/ansible"
	"radiant/rac/backend/tofu"
	"radiant/rac/model"
	"radiant/rac/plan"
	"radiant/rac/recipe"
	"radiant/rac/state"
)

// cloudflareTokenEnv is the credential certbot needs for the DNS-01 challenge.
const cloudflareTokenEnv = "CLOUDFLARE_API_TOKEN" //nolint:gosec // a variable name, not a credential

// preflight finds what a run would fail on later, before it creates anything:
// a server that bills by the hour should not exist because a secret was unset.
func (e *Executor) preflight(name string, m model.Model) error {
	var problems []string

	var infra []model.Resource
	for _, r := range m.Resources {
		if plan.StageOf(r.Kind) == plan.StageInfrastructure {
			infra = append(infra, r)
		}
	}
	ws, err := tofu.Render(infra, tofu.Inputs{Recipe: name, DeployKey: e.DeployKey})
	if err != nil {
		return err
	}
	for _, v := range ws.Env {
		if e.Getenv(v) == "" {
			problems = append(problems, v+" is not set; the provider needs it to authenticate")
		}
	}
	if _, hasTLS := m.Get("tls"); hasTLS && e.Getenv(cloudflareTokenEnv) == "" && !slices.Contains(ws.Env, cloudflareTokenEnv) {
		problems = append(problems, cloudflareTokenEnv+" is not set; the certificate needs it")
	}

	seen := map[string]bool{}
	for _, r := range m.Resources {
		for k, src := range r.Attrs {
			if k != "credentials" && !strings.HasPrefix(k, "env.") {
				continue
			}
			refs, err := recipe.SecretRefs(src)
			if err != nil {
				return fmt.Errorf("%s %s: %w", r.ID, k, err)
			}
			for _, path := range refs {
				if seen[path] {
					continue
				}
				seen[path] = true
				if _, err := e.Secrets.Resolve(path); err != nil {
					problems = append(problems, err.Error())
				}
			}
		}
	}
	if len(problems) > 0 {
		slices.Sort(problems)
		return errors.New("nothing was started:\n  " + strings.Join(problems, "\n  "))
	}
	return nil
}

// hostAddress returns the server's IPv4 address from the outputs and refuses
// anything else. It reaches the ssh command line, which Ansible builds without
// "--", so a value starting with "-" would be read as an option such as
// -oProxyCommand, and run on this machine.
func hostAddress(stored map[string]string) (string, error) {
	s := stored["server.ipv4"]
	if s == "" {
		return "", errors.New("server.ipv4 is missing from the output store")
	}
	if err := checkAddress("server.ipv4", s); err != nil {
		return "", err
	}
	return s, nil
}

// checkAddress refuses an output that should be an IP address but is not one,
// or is not written the plain way.
func checkAddress(name, s string) error {
	a, err := netip.ParseAddr(s)
	switch {
	case err != nil, a.Zone() != "", a.String() != s:
		return fmt.Errorf("%s %q is not an IP address", name, s)
	case name == "server.ipv4" && !a.Is4():
		return fmt.Errorf("%s %q is not an IPv4 address", name, s)
	case name == "server.ipv6" && !a.Is6():
		return fmt.Errorf("%s %q is not an IPv6 address", name, s)
	}
	return nil
}

// waitForHost waits for SSH and cloud-init and pins the host key. The stored
// key always belongs to the server that exists now: the Infrastructure phase
// clears it when the backend returns a different server id. So it is verified
// on every run, including a rerun of a plan that replaced the server.
func (e *Executor) waitForHost(ctx context.Context, ap *ApprovedPlan, ph plan.Phase) (PhaseResult, error) {
	p := ap.plan
	res := PhaseResult{Phase: ph}
	rec, err := e.startPhase(ctx, p, ph, "")
	if err != nil {
		return res, err
	}
	stored, err := e.Store.Outputs(ctx, p.Recipe.Name)
	if err != nil {
		return e.failPhase(ctx, res, rec, err, nil)
	}
	host, err := hostAddress(stored)
	if err != nil {
		return e.failPhase(ctx, res, rec, err, nil)
	}
	pinned := stored["server.host_key"]
	e.logf("Phase %d  %s: waiting for %s", ph.Number, ph.Name, host)
	key, err := e.Waiter(ctx, host, pinned)
	if err != nil {
		return e.failPhase(ctx, res, rec, err, nil)
	}
	if err := e.Store.SetOutputs(ctx, p.Recipe.Name, map[string]string{"server.host_key": key}); err != nil {
		return e.failPhase(ctx, res, rec, err, nil)
	}
	res.Status = "ready"
	if pinned == "" {
		res.Detail = "host key pinned"
	} else {
		res.Detail = "host key verified"
	}
	return res, e.finishPhase(ctx, rec)
}

// configureHost renders the host workspace and runs one playbook. Unlike the
// Infrastructure phase it always runs: secrets are not part of any stored
// digest, so running is the only way to know they converged, and the roles
// report no changes when nothing differs.
func (e *Executor) configureHost(ctx context.Context, ap *ApprovedPlan, ph plan.Phase) (PhaseResult, error) {
	p := ap.plan
	res := PhaseResult{Phase: ph}
	book, err := ansible.Playbook(ph.Stage, p.Desired, e.Registry)
	if err != nil {
		return res, err
	}
	rec, err := e.startPhase(ctx, p, ph, digest(book))
	if err != nil {
		return res, err
	}

	run, err := e.prepareHost(ctx, p.Recipe.Name, ph, p.Desired, book)
	defer run.cleanup()
	if err != nil {
		return e.failPhase(ctx, res, rec, err, run.secrets)
	}

	e.logf("Phase %d  %s (%s): run", ph.Number, ph.Name, ph.Backend)
	if err := run.runner.Run(ctx, run.dir, ansible.PlaybookName(ph.Stage), run.file); err != nil {
		return e.failPhase(ctx, res, rec, err, run.secrets)
	}
	if err := e.Store.SetOutputs(ctx, p.Recipe.Name, run.public); err != nil {
		return e.failPhase(ctx, res, rec, err, run.secrets)
	}
	res.Status = "applied"
	res.Detail = leftInstalled(p, ph)
	return res, e.finishPhase(ctx, rec)
}

// hostRun is a host workspace ready for one playbook.
type hostRun struct {
	runner ansible.Runner
	// dir is the run directory: private, new for this run, and removed with
	// everything in it, the secrets file included, by cleanup.
	dir string
	// file holds the secrets for the run.
	file string
	// secrets lists the secret values, for redaction.
	secrets []string
	public  map[string]string
}

func (h hostRun) cleanup() {
	if h.dir != "" {
		_ = ansible.RemoveRunDir(h.dir)
	}
}

// prepareHost resolves secrets and renders the workspace in a new run
// directory. It returns what it has so far even on an error, so the caller can
// redact and clean up.
func (e *Executor) prepareHost(ctx context.Context, name string, ph plan.Phase, m model.Model, book []byte) (hostRun, error) {
	var run hostRun
	stored, err := e.Store.Outputs(ctx, name)
	if err != nil {
		return run, err
	}
	if run.dir, err = ansible.NewRunDir(); err != nil {
		return run, err
	}
	token := ""
	if ph.Stage == plan.StageTLS {
		token = e.Getenv(cloudflareTokenEnv)
	}
	sec, err := ansible.BuildSecrets(m, stored, e.Secrets.Resolve, token)
	if err != nil {
		return run, err
	}
	run.secrets, run.public = sec.Values, sec.Public
	if err := e.writeHostWorkspace(run.dir, ph, m, stored, book); err != nil {
		return run, err
	}
	if run.runner, err = e.Ansible(); err != nil {
		return run, err
	}
	run.file, err = ansible.WriteSecretsFile(run.dir, sec.Vars)
	return run, err
}

// leftInstalled names what the plan removes but the roles do not uninstall.
// Processes and schedules are stopped by the application role.
func leftInstalled(p *plan.Plan, ph plan.Phase) string {
	var ids []string
	for _, id := range ph.Changes {
		c, ok := p.Change(id)
		if ok && c.Action == plan.ActionDestroy && c.Kind != model.KindProcess && c.Kind != model.KindSchedule {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return ""
	}
	return "left installed on the host: " + strings.Join(ids, ", ")
}

// writeHostWorkspace renders the playbook's workspace into dir, a run
// directory.
func (e *Executor) writeHostWorkspace(dir string, ph plan.Phase, m model.Model, stored map[string]string, book []byte) error {
	host, err := hostAddress(stored)
	if err != nil {
		return err
	}
	hostKey := stored["server.host_key"]
	if hostKey == "" {
		return errors.New("the host key is missing from the output store")
	}
	knownHosts := filepath.Join(dir, "known_hosts")
	inventory, err := ansible.Inventory(ansible.Target{
		Host: host, KeyPath: e.KeyPath, KnownHostsPath: knownHosts,
		ForwardAgent: ph.Stage == plan.StageApplication && ansible.NeedsAgent(m),
	})
	if err != nil {
		return err
	}
	if err := ansible.WriteRoles(dir); err != nil {
		return err
	}
	files := map[string][]byte{
		"ansible.cfg":                  []byte(ansible.Config),
		"inventory.json":               inventory,
		"known_hosts":                  []byte(host + " " + hostKey + "\n"),
		ansible.PlaybookName(ph.Stage): book,
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			return err
		}
	}
	return nil
}

func (e *Executor) startPhase(ctx context.Context, p *plan.Plan, ph plan.Phase, inputDigest string) (state.PhaseRecord, error) {
	rec := state.PhaseRecord{
		Deployment: p.Recipe.Name, Phase: ph.Name, Backend: ph.Backend,
		InputDigest: inputDigest, Status: state.PhaseRunning, StartedAt: e.Now(),
	}
	return rec, e.Store.RecordPhase(ctx, rec)
}

func (e *Executor) finishPhase(ctx context.Context, rec state.PhaseRecord) error {
	rec.Status, rec.FinishedAt = state.PhaseSucceeded, e.Now()
	return e.Store.RecordPhase(ctx, rec)
}

// failPhase records a failure with secret values removed: the record is
// stored, and the error reaches logs and receipts.
func (e *Executor) failPhase(ctx context.Context, res PhaseResult, rec state.PhaseRecord, err error, values []string) (PhaseResult, error) {
	// The original error keeps its chain unless it actually held a secret.
	if clean := redact(err.Error(), values); clean != err.Error() {
		err = errors.New(clean)
	}
	rec.Status, rec.Detail, rec.FinishedAt = state.PhaseFailed, err.Error(), e.Now()
	_ = e.Store.RecordPhase(context.WithoutCancel(ctx), rec)
	res.Status = "failed"
	return res, err
}

func redact(s string, values []string) string {
	// Longest first, so a URL holding a password is masked whole.
	sorted := slices.Clone(values)
	slices.SortFunc(sorted, func(a, b string) int { return len(b) - len(a) })
	for _, v := range sorted {
		if v != "" {
			s = strings.ReplaceAll(s, v, "***")
		}
	}
	return s
}
