package ansible_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"radiant/rac/backend/ansible"
	"radiant/rac/internal/testkit"
)

// ANSIBLE_HOST_KEY_CHECKING=False is common on developer machines and in CI.
// Ansible would then put StrictHostKeyChecking=no ahead of rcp's own option,
// and ssh takes the first, so the pinned host key would not be checked.
func TestRunnerIgnoresInheritedAnsibleSettings(t *testing.T) {
	var got []string
	fake := &testkit.Tofu{OnRun: func(_ string, env []string, _ []string) { got = env }}
	r := ansible.Runner{Binary: "ansible-playbook", Exec: fake, Env: []string{
		"PATH=/usr/bin", "SSH_AUTH_SOCK=/agent",
		"ANSIBLE_HOST_KEY_CHECKING=False", "ANSIBLE_SSH_ARGS=-o ProxyCommand=evil", "ANSIBLE_LIBRARY=/planted",
		"ANSIBLE_CONFIG=/repo/ansible.cfg",
	}}
	dir := t.TempDir()
	for name, run := range map[string]func() error{
		"run":   func() error { return r.Run(context.Background(), dir, "x.yml", "secrets.yml") },
		"check": func() error { _, err := r.Check(context.Background(), dir, "x.yml", "secrets.yml"); return err },
	} {
		got = nil
		if err := run(); err != nil {
			t.Fatal(err)
		}
		var ansibleVars []string
		for _, kv := range got {
			if strings.HasPrefix(kv, "ANSIBLE_") {
				ansibleVars = append(ansibleVars, kv)
			}
		}
		for _, bad := range []string{"ANSIBLE_HOST_KEY_CHECKING=False", "ANSIBLE_SSH_ARGS=-o ProxyCommand=evil",
			"ANSIBLE_LIBRARY=/planted", "ANSIBLE_CONFIG=/repo/ansible.cfg"} {
			if slices.Contains(got, bad) {
				t.Errorf("%s: %s reached Ansible", name, bad)
			}
		}
		for _, want := range []string{"ANSIBLE_HOST_KEY_CHECKING=True", "ANSIBLE_CONFIG=" + filepath.Join(dir, "ansible.cfg"),
			"SSH_AUTH_SOCK=/agent", "PATH=/usr/bin"} {
			if !slices.Contains(got, want) {
				t.Errorf("%s: %s is missing from %v", name, want, ansibleVars)
			}
		}
	}
}

func TestRunDirIsPrivateAndHoldsTheSecrets(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	dir, err := ansible.NewRunDir()
	if err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(dir)
	if err != nil || fi.Mode().Perm() != 0o700 {
		t.Fatalf("run directory = %v, %v", fi, err)
	}
	file, err := ansible.WriteSecretsFile(dir, map[string]any{"password": "x"})
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(file) != dir {
		t.Errorf("the secrets file %s is outside the run directory", file)
	}
	second, err := ansible.NewRunDir()
	if err != nil {
		t.Fatal(err)
	}
	if second == dir {
		t.Error("every run needs a directory of its own")
	}
	ansible.RemoveRunDirs()
	for _, d := range []string{dir, second} {
		if _, err := os.Stat(d); !os.IsNotExist(err) {
			t.Errorf("%s is still there", d)
		}
	}
}
