package ansible

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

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

// env is the inherited environment without any ANSIBLE_ setting, plus rcp's
// own. Ansible lets its variables override ansible.cfg, and some override the
// inventory too: ANSIBLE_HOST_KEY_CHECKING=False, common on developer machines
// and in CI, puts StrictHostKeyChecking=no ahead of rcp's own option, and ssh
// takes the first, so the pinned host key would no longer be checked. Others
// add ssh arguments or load modules and plugins. rcp's ansible.cfg says
// everything a run needs.
func (r Runner) env(dir string) []string {
	env := slices.DeleteFunc(slices.Clone(r.Env), func(kv string) bool { return strings.HasPrefix(kv, "ANSIBLE_") })
	return append(env,
		"ANSIBLE_CONFIG="+filepath.Join(dir, "ansible.cfg"),
		"ANSIBLE_HOST_KEY_CHECKING=True",
		"ANSIBLE_NOCOLOR=1",
		"ANSIBLE_FORCE_COLOR=0",
	)
}

// runDirs are the run directories not yet removed.
var runDirs = struct {
	sync.Mutex
	open map[string]bool
}{open: map[string]bool{}}

// NewRunDir makes a private directory for one playbook run: its workspace and
// its secrets file. It is new for every run and nobody else can open it.
// Ansible loads host_vars, group_vars and plugins found next to a playbook or
// an inventory, so a directory that outlives a run is a place to plant them.
func NewRunDir() (string, error) {
	dir, err := os.MkdirTemp("", "rac-ansible-*")
	if err != nil {
		return "", err
	}
	runDirs.Lock()
	runDirs.open[dir] = true
	runDirs.Unlock()
	return dir, nil
}

// RemoveRunDir removes a run directory and the secrets in it.
func RemoveRunDir(dir string) error {
	runDirs.Lock()
	delete(runDirs.open, dir)
	runDirs.Unlock()
	return os.RemoveAll(dir)
}

// RemoveRunDirs removes every run directory still there. rcp calls it when a
// second interrupt makes it exit at once, so that no secrets are left behind.
func RemoveRunDirs() {
	runDirs.Lock()
	dirs := make([]string, 0, len(runDirs.open))
	for dir := range runDirs.open {
		dirs = append(dirs, dir)
	}
	runDirs.Unlock()
	for _, dir := range dirs {
		_ = RemoveRunDir(dir)
	}
}

// WriteSecretsFile stores vars in a new 0600 file in dir, a run directory.
// Removing the run directory removes it.
func WriteSecretsFile(dir string, vars map[string]any) (string, error) {
	data, err := renderYAML(map[string]any{"rac_secrets": unsafeData{vars}})
	if err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, "rac-secrets-*.yml")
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
