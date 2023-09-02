package ansible

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"radiant/rac/backend"
)

func sortStrings(s []string) { slices.Sort(s) }

func urlUserPassword(user, pw string) string { return url.UserPassword(user, pw).String() }

func urlPassword(pw string) string { return url.UserPassword("", pw).String() }

// Runner drives ansible-playbook in a workspace directory.
type Runner struct {
	Binary string
	Exec   backend.Exec
	// Env is the environment passed to the binary.
	Env []string
}

// Run applies a playbook. secretsFile, a JSON file of {"rac_secrets": ...}, is
// passed as extra vars. Ansible reports task failures on stdout, so both
// streams go into the error, which the caller redacts.
func (r Runner) Run(ctx context.Context, dir, playbook, secretsFile string) error {
	env := append(append([]string(nil), r.Env...),
		"ANSIBLE_CONFIG="+filepath.Join(dir, "ansible.cfg"),
		"ANSIBLE_NOCOLOR=1",
		"ANSIBLE_FORCE_COLOR=0",
	)
	stdout, stderr, code, err := r.Exec.Run(ctx, dir, env, r.Binary, playbook, "-e", "@"+secretsFile)
	if err != nil {
		return fmt.Errorf("%s: %w", r.Binary, err)
	}
	if code != 0 {
		return fmt.Errorf("%s %s exited with %d:\n%s\n%s", r.Binary, playbook, code, tail(stdout, 30), tail(stderr, 10))
	}
	return nil
}

// WriteSecretsFile stores vars in a new 0600 temporary file. The caller
// removes it when the phase ends.
func WriteSecretsFile(vars map[string]any) (string, error) {
	data, err := marshal(map[string]any{"rac_secrets": vars})
	if err != nil {
		return "", err
	}
	f, err := os.CreateTemp("", "rac-secrets-*.json")
	if err != nil {
		return "", err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(f.Name())
		return "", err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

func tail(b []byte, n int) string {
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}
