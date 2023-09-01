package tofu

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

// Exec runs a command. Tests substitute a fake.
type Exec interface {
	Run(ctx context.Context, dir string, env []string, name string, args ...string) (stdout, stderr []byte, exitCode int, err error)
}

// SystemExec runs real processes.
type SystemExec struct{}

// Run implements Exec. A non-zero exit is reported through exitCode, not err.
func (SystemExec) Run(ctx context.Context, dir string, env []string, name string, args ...string) ([]byte, []byte, int, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // the binary comes from backend detection
	cmd.Dir = dir
	cmd.Env = env
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return stdout.Bytes(), stderr.Bytes(), exitErr.ExitCode(), nil
	}
	return stdout.Bytes(), stderr.Bytes(), 0, err
}

// Runner drives one tofu or terraform binary in a workspace directory.
type Runner struct {
	// Binary is the path of tofu or terraform.
	Binary string
	Exec   Exec
	// Env is the environment passed to the binary. It carries provider
	// credentials, so it is never logged.
	Env []string
}

// planFile is the saved OpenTofu plan inside the workspace.
const planFile = "tfplan"

// BaseEnv returns the process environment plus the variables that make
// OpenTofu non-interactive.
func BaseEnv() []string {
	return append(os.Environ(), "TF_IN_AUTOMATION=1", "TF_INPUT=0")
}

func (r Runner) run(ctx context.Context, dir string, okCodes []int, args ...string) ([]byte, int, error) {
	if len(args) == 0 {
		return nil, 0, errors.New("no subcommand")
	}
	stdout, stderr, code, err := r.Exec.Run(ctx, dir, r.Env, r.Binary, args...)
	if err != nil {
		return nil, code, fmt.Errorf("%s %s: %w", r.Binary, args[0], err)
	}
	for _, ok := range okCodes {
		if code == ok {
			return stdout, code, nil
		}
	}
	return nil, code, fmt.Errorf("%s %s exited with %d:\n%s", r.Binary, args[0], code, tail(stderr, 20))
}

// Init initialises the workspace; it is idempotent.
func (r Runner) Init(ctx context.Context, dir string) error {
	_, _, err := r.run(ctx, dir, []int{0}, "init", "-input=false", "-no-color")
	return err
}

// Plan saves a plan and reports whether it contains changes.
func (r Runner) Plan(ctx context.Context, dir string) (bool, error) {
	_, code, err := r.run(ctx, dir, []int{0, 2}, "plan", "-input=false", "-no-color", "-detailed-exitcode", "-out="+planFile)
	return code == 2, err
}

// ResourceChange is one planned change as OpenTofu reports it.
type ResourceChange struct {
	Address string   `json:"address"`
	Actions []string `json:"actions"`
}

// Show returns the resource changes of the saved plan.
func (r Runner) Show(ctx context.Context, dir string) ([]ResourceChange, error) {
	out, _, err := r.run(ctx, dir, []int{0}, "show", "-json", "-no-color", planFile)
	if err != nil {
		return nil, err
	}
	var doc struct {
		ResourceChanges []struct {
			Address string `json:"address"`
			Change  struct {
				Actions []string `json:"actions"`
			} `json:"change"`
		} `json:"resource_changes"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		return nil, fmt.Errorf("reading plan JSON: %w", err)
	}
	changes := make([]ResourceChange, 0, len(doc.ResourceChanges))
	for _, rc := range doc.ResourceChanges {
		changes = append(changes, ResourceChange{Address: rc.Address, Actions: rc.Change.Actions})
	}
	return changes, nil
}

// Apply applies the saved plan, and only that plan.
func (r Runner) Apply(ctx context.Context, dir string) error {
	_, _, err := r.run(ctx, dir, []int{0}, "apply", "-input=false", "-no-color", planFile)
	return err
}

// OutputValue is one workspace output.
type OutputValue struct {
	Value     json.RawMessage `json:"value"`
	Sensitive bool            `json:"sensitive"`
}

// Outputs reads the workspace outputs.
func (r Runner) Outputs(ctx context.Context, dir string) (map[string]OutputValue, error) {
	out, _, err := r.run(ctx, dir, []int{0}, "output", "-json", "-no-color")
	if err != nil {
		return nil, err
	}
	values := map[string]OutputValue{}
	if err := json.Unmarshal(out, &values); err != nil {
		return nil, fmt.Errorf("reading outputs: %w", err)
	}
	return values, nil
}

var indexRe = regexp.MustCompile(`\[[^\]]*\]$`)

// CheckDeletes is the guardrail between the RaC plan and the backend's plan:
// OpenTofu may delete a resource (including deleting it to replace it) only
// when the RaC plan approved replacing or destroying the RaC resource that
// owns it. Anything else stops the run before apply.
func CheckDeletes(changes []ResourceChange, owners map[string]string, approved map[string]bool) error {
	var problems []string
	for _, c := range changes {
		if !contains(c.Actions, "delete") {
			continue
		}
		addr := indexRe.ReplaceAllString(c.Address, "")
		owner, ok := owners[addr]
		switch {
		case !ok:
			problems = append(problems, fmt.Sprintf("%s (%s), which no RaC resource owns", c.Address, strings.Join(c.Actions, ", ")))
		case !approved[owner]:
			problems = append(problems, fmt.Sprintf("%s (%s), part of %s", c.Address, strings.Join(c.Actions, ", "), owner))
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("the backend plans to delete what the RaC plan did not approve; nothing was applied:\n  %s",
			strings.Join(problems, "\n  "))
	}
	return nil
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

func tail(b []byte, n int) string {
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}
