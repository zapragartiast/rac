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

// Run applies a playbook. secretsFile, a YAML file of {"rac_secrets": ...}, is
// passed as extra vars. Ansible reports task failures on stdout, so both
// streams go into the error, which the caller redacts.
func (r Runner) Run(ctx context.Context, dir, playbook, secretsFile string) error {
	stdout, stderr, code, err := r.Exec.Run(ctx, dir, r.env(dir), r.Binary, playbook, "-e", "@"+secretsFile)
	if err != nil {
		return fmt.Errorf("%s: %w", r.Binary, err)
	}
	if code != 0 {
		return fmt.Errorf("%s %s exited with %d:\n%s\n%s", r.Binary, playbook, code, tail(stdout, 30), tail(stderr, 10))
	}
	return nil
}

// Check runs a playbook in check mode and returns the tasks that would change
// something, in order. It never passes --diff: a diff would print the secrets
// in rendered files. Only task names are read from the output.
func (r Runner) Check(ctx context.Context, dir, playbook, secretsFile string) ([]string, error) {
	env := append(r.env(dir), "ANSIBLE_STDOUT_CALLBACK=default")
	stdout, stderr, code, err := r.Exec.Run(ctx, dir, env, r.Binary, playbook, "-e", "@"+secretsFile, "--check")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", r.Binary, err)
	}
	if code != 0 {
		return nil, fmt.Errorf("%s %s --check exited with %d:\n%s\n%s", r.Binary, playbook, code, tail(stdout, 10), tail(stderr, 5))
	}
	return changedTasks(string(stdout)), nil
}

// changedTasks reads the default callback's output: a header line per task,
// then a line per host or loop item.
func changedTasks(stdout string) []string {
	var out []string
	current := ""
	for line := range strings.Lines(stdout) {
		switch {
		case strings.HasPrefix(line, "TASK ["), strings.HasPrefix(line, "RUNNING HANDLER ["):
			_, rest, _ := strings.Cut(line, "[")
			current, _, _ = strings.Cut(rest, "] *")
		case strings.HasPrefix(line, "changed: ["):
			if current != "" && !slices.Contains(out, current) {
				out = append(out, current)
			}
		}
	}
	return out
}

func (r Runner) env(dir string) []string {
	return append(append([]string(nil), r.Env...),
		"ANSIBLE_CONFIG="+filepath.Join(dir, "ansible.cfg"),
		"ANSIBLE_NOCOLOR=1",
		"ANSIBLE_FORCE_COLOR=0",
	)
}

// WriteSecretsFile stores vars in a new 0600 temporary file. The caller
// removes it when the phase ends.
func WriteSecretsFile(vars map[string]any) (string, error) {
	data, err := renderYAML(map[string]any{"rac_secrets": unsafeData{vars}})
	if err != nil {
		return "", err
	}
	f, err := os.CreateTemp("", "rac-secrets-*.yml")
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
