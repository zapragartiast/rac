package tofu

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"

	"radiant/rac/backend"
)

// Exec runs a command. Tests substitute a fake.
type Exec = backend.Exec

// SystemExec runs real processes.
type SystemExec = backend.SystemExec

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

// configSuffixes are the files OpenTofu and Terraform read from a workspace
// directory as configuration or variables. Each can declare a provider block
// that sends credentials elsewhere, a data source that runs a program during
// plan, or a provisioner that runs one during apply.
var configSuffixes = []string{".tf", ".tf.json", ".tofu", ".tofu.json", ".tfvars", ".tfvars.json"}

// CheckWorkspace refuses a workspace that holds configuration rcp did not
// write. rcp writes main.tf.json only; OpenTofu keeps its state, its saved plan,
// its lock file and the .terraform directory there. Any other configuration
// file, a symbolic link or another directory means someone else wrote to it.
func CheckWorkspace(dir string) error {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var found []string
	for _, e := range entries {
		name := e.Name()
		switch {
		case e.Type()&fs.ModeSymlink != 0:
			found = append(found, name+" (a symbolic link)")
		case e.IsDir() && name != ".terraform":
			found = append(found, name+"/")
		case name == "main.tf.json":
		case slices.ContainsFunc(configSuffixes, func(s string) bool { return strings.HasSuffix(name, s) }):
			found = append(found, name)
		}
	}
	if len(found) > 0 {
		return fmt.Errorf("the workspace %s holds what rcp did not write: %s. OpenTofu would load it and run what it says, "+
			"so nothing was run. Remove it if you do not know where it came from", dir, strings.Join(found, ", "))
	}
	return nil
}

// BaseEnv returns the process environment plus the variables that make
// OpenTofu non-interactive, without those that would change what rcp's
// commands mean. TF_CLI_ARGS and TF_CLI_ARGS_<command> add arguments to every
// run: -refresh=false hides drift from rcp reconcile, -lock=false drops the
// state lock. TF_WORKSPACE moves the state out of the file rcp checks before a
// destroy.
func BaseEnv() []string {
	return append(scrub(os.Environ()), "TF_IN_AUTOMATION=1", "TF_INPUT=0")
}

func scrub(env []string) []string {
	return slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return name == "TF_CLI_ARGS" || strings.HasPrefix(name, "TF_CLI_ARGS_") || name == "TF_WORKSPACE"
	})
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

// Init initialises the workspace; it is idempotent. Every OpenTofu run of a
// phase starts here, so this is where a workspace holding what rcp did not
// write is refused.
func (r Runner) Init(ctx context.Context, dir string) error {
	if err := CheckWorkspace(dir); err != nil {
		return err
	}
	_, _, err := r.run(ctx, dir, []int{0}, "init", "-input=false", "-no-color")
	return err
}

// Plan saves a plan and reports whether it contains changes.
func (r Runner) Plan(ctx context.Context, dir string) (bool, error) {
	_, code, err := r.run(ctx, dir, []int{0, 2}, "plan", "-input=false", "-no-color", "-detailed-exitcode", "-out="+planFile)
	return code == 2, err
}

// PlanDestroy saves a plan that deletes everything in the workspace's state
// and reports whether there is anything to delete.
func (r Runner) PlanDestroy(ctx context.Context, dir string) (bool, error) {
	_, code, err := r.run(ctx, dir, []int{0, 2}, "plan", "-destroy", "-input=false", "-no-color", "-detailed-exitcode", "-out="+planFile)
	return code == 2, err
}

// CheckOnlyDeletes refuses a destroy plan that would do anything other than
// delete. OpenTofu never plans that for -destroy; the check keeps a broken
// backend from creating something while RaC reports a teardown.
func CheckOnlyDeletes(changes []ResourceChange) error {
	var problems []string
	for _, c := range changes {
		for _, a := range c.Actions {
			if a != "delete" && a != "no-op" {
				problems = append(problems, fmt.Sprintf("%s (%s)", c.Address, strings.Join(c.Actions, ", ")))
				break
			}
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("the backend's destroy plan does more than delete; nothing was applied:\n  %s",
			strings.Join(problems, "\n  "))
	}
	return nil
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
