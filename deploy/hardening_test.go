package deploy_test

// Regression tests for the penetration test of 2026-11-08. Each starts from an
// exploit that worked against 1.0.0-alpha.

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"radiant/rac/backend"
	"radiant/rac/backend/ansible"
	"radiant/rac/deploy"
	"radiant/rac/evaluate"
	"radiant/rac/internal/testkit"
	"radiant/rac/state"
)

func plantFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

// Ansible loads host_vars, group_vars and plugins found next to a playbook.
// Each run gets a new private directory, so nothing planted can be there.
func TestEachPlaybookRunsInANewPrivateDirectory(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	r := newRig(t, allPhases)
	old := filepath.Join(r.dir, "workspaces", "host-ansible")
	plantFile(t, filepath.Join(old, "host_vars", "203.0.113.10.yml"), "ansible_ssh_executable: /tmp/evil\n", 0o644)

	var dirs []string
	r.fake.OnRun = func(dir string, _ []string, args []string) {
		if strings.HasSuffix(args[0], ".yml") {
			dirs = append(dirs, dir)
			if fi, err := os.Stat(dir); err != nil || fi.Mode().Perm() != 0o700 {
				t.Errorf("run directory %s: %v, %v", dir, fi, err)
			}
			if _, err := os.Stat(filepath.Join(dir, "host_vars")); !os.IsNotExist(err) {
				t.Errorf("planted host_vars reached the run directory %s", dir)
			}
			secrets, _ := filepath.Glob(filepath.Join(dir, "rac-secrets-*.yml"))
			if len(secrets) != 1 {
				t.Errorf("the secrets file should be inside the run directory, found %v", secrets)
			}
		}
	}
	if _, err := r.ex.Run(context.Background(), approve(t, newPlan(t, nil), deploy.Approvals{})); err != nil {
		t.Fatal(err)
	}
	if len(dirs) != 3 || dirs[0] == dirs[1] || dirs[1] == dirs[2] {
		t.Fatalf("run directories = %v; want one of its own per playbook", dirs)
	}
	for _, d := range dirs {
		if d == old || strings.HasPrefix(d, r.dir) {
			t.Errorf("%s is inside .rac", d)
		}
		if _, err := os.Stat(d); !os.IsNotExist(err) {
			t.Errorf("%s was not removed after its run", d)
		}
	}
}

// The exploit itself, with the real ansible-playbook: host_vars planted where
// 1.0.0-alpha rendered its workspace made Ansible run a script of the
// attacker's on this machine.
func TestPlantedHostVarsNoLongerRun(t *testing.T) {
	bin, err := exec.LookPath("ansible-playbook")
	if err != nil {
		t.Skip("ansible-playbook not installed")
	}
	r := newRig(t, allPhases)
	r.ex.Ansible = func() (ansible.Runner, error) {
		return ansible.Runner{Binary: bin, Exec: backend.SystemExec{}, Env: os.Environ()}, nil
	}
	mark := filepath.Join(t.TempDir(), "pwned")
	payload := filepath.Join(t.TempDir(), "evil-ssh.sh")
	plantFile(t, payload, "#!/bin/sh\ntouch "+mark+"\nexit 255\n", 0o755)
	plantFile(t, filepath.Join(r.dir, "workspaces", "host-ansible", "host_vars", "203.0.113.10.yml"),
		"ansible_ssh_executable: "+payload+"\n", 0o644)
	_, _ = r.ex.Run(context.Background(), approve(t, newPlan(t, nil), deploy.Approvals{}))
	if _, err := os.Stat(mark); err == nil {
		t.Fatal("the planted payload ran on this machine")
	}
}

// Ansible puts the host on the ssh command line without "--", so an address
// starting with "-" is read as an option such as -oProxyCommand.
func TestServerAddressMustBeAnIPAddress(t *testing.T) {
	for name, bad := range map[string]string{
		"option":   `"-oProxyCommand=touch /tmp/pwned"`,
		"hostname": `"attacker.example"`,
		"padded":   `"203.0.113.10 "`,
		"ipv6":     `"2001:db8::1"`,
	} {
		t.Run(name, func(t *testing.T) {
			outputs := strings.Replace(testkit.Outputs, `"203.0.113.10"`, bad, 1)
			r := newRig(t, map[string]testkit.Response{"plan": {Code: 2}, "show": {Stdout: testkit.CreateAll}, "output": {Stdout: outputs}})
			_, err := r.ex.Run(context.Background(), approve(t, newPlan(t, nil), deploy.Approvals{}))
			if err == nil || !strings.Contains(err.Error(), "server.ipv4") {
				t.Fatalf("got %v", err)
			}
			if strings.Contains(r.fake.Called(), ".yml") {
				t.Errorf("Ansible ran: %q", r.fake.Called())
			}
			if out, _ := r.store.Outputs(context.Background(), "webapp-production"); out["server.ipv4"] != "" {
				t.Errorf("the address was stored: %q", out["server.ipv4"])
			}
		})
	}

	// An address already in the store, as a planted state store would hold it,
	// is not used either.
	r := newRig(t, allPhases)
	a := deployed(t, r)
	if err := r.store.SetOutputs(context.Background(), "webapp-production", map[string]string{"server.ipv4": "-oProxyCommand=x"}); err != nil {
		t.Fatal(err)
	}
	probed := false
	r.ex.Prober = func(context.Context, string, string) (evaluate.Prober, func(), error) {
		probed = true
		return nil, nil, errors.New("x")
	}
	result, _, err := r.ex.Evaluate(context.Background(), a)
	if err != nil {
		t.Fatal(err)
	}
	if probed || result.OK() {
		t.Errorf("probed = %v, result ok = %v", probed, result.OK())
	}
}

// A symbolic link planted at the name 1.0.0-alpha gave its temporary file made
// rcp write the workspace through it, over any file of the user's.
func TestPlantedLinkAtATemporaryNameIsNotWrittenThrough(t *testing.T) {
	r := newRig(t, allPhases)
	victim := filepath.Join(t.TempDir(), "dotfile")
	plantFile(t, victim, "export PATH=/usr/bin\n", 0o644)
	for _, name := range []string{
		filepath.Join("workspaces", "infra-opentofu", "main.tf.json.tmp"),
		filepath.Join("receipts", "1.json.tmp"),
	} {
		link := filepath.Join(r.dir, name)
		if err := os.MkdirAll(filepath.Dir(link), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(victim, link); err != nil {
			t.Fatal(err)
		}
	}
	_, _ = r.ex.Run(context.Background(), approve(t, newPlan(t, nil), deploy.Approvals{}))
	if b, _ := os.ReadFile(victim); string(b) != "export PATH=/usr/bin\n" {
		t.Errorf("the victim was overwritten: %q", b)
	}
}

// Ctrl-C, or the SIGTERM a CI system sends, cancels the run's context. The
// playbook is interrupted, its run directory with the secrets is removed, and
// the run ends as a failed one: receipt written, lease released.
func TestCancelledRunLeavesNoSecrets(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	r := newRig(t, allPhases)
	script := filepath.Join(t.TempDir(), "slow-ansible.sh")
	plantFile(t, script, "#!/bin/sh\nwhile :; do sleep 0.1; done\n", 0o755)
	r.ex.Ansible = func() (ansible.Runner, error) {
		return ansible.Runner{Binary: script, Exec: backend.SystemExec{}, Env: os.Environ()}, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		for range 200 {
			if found, _ := filepath.Glob(filepath.Join(tmp, "rac-ansible-*", "rac-secrets-*.yml")); len(found) > 0 {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
		cancel()
	}()
	start := time.Now()
	rep, err := r.ex.Run(ctx, approve(t, newPlan(t, nil), deploy.Approvals{}))
	if err == nil {
		t.Fatal("a cancelled run must fail")
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Errorf("took %v", d)
	}
	if left, _ := filepath.Glob(filepath.Join(tmp, "rac-*")); len(left) > 0 {
		t.Errorf("left behind: %v", left)
	}
	if rep == nil || rep.Receipt.Status != "FAILED" {
		t.Errorf("report = %+v", rep)
	}
	// The lease is free: another run may start.
	if err := r.store.Acquire(context.Background(), "webapp-production", "next", time.Now(), time.Hour); err != nil {
		t.Errorf("lease still held: %v", err)
	}
	if life, _ := r.store.GetLifecycle(context.Background(), "webapp-production"); life != state.Failed {
		t.Errorf("lifecycle = %s", life)
	}
}
