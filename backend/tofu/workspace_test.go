package tofu_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"radiant/rac/backend/tofu"
	"radiant/rac/internal/testkit"
)

// rcp writes main.tf.json; OpenTofu keeps its own files beside it. Anything
// else OpenTofu would load is someone else's, and is refused before OpenTofu
// runs: a planted data source runs a program during plan, a provisioner runs
// one during apply, and an override can send the provider token elsewhere.
func TestWorkspaceRefusesPlantedConfiguration(t *testing.T) {
	normal := func(t *testing.T) string {
		t.Helper()
		dir := t.TempDir()
		for _, name := range []string{"main.tf.json", "terraform.tfstate", "terraform.tfstate.backup", "tfplan",
			".terraform.lock.hcl", ".terraform.tfstate.lock.info", ".main.tf.json-123456", "crash.log"} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Mkdir(filepath.Join(dir, ".terraform"), 0o700); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	if err := tofu.CheckWorkspace(normal(t)); err != nil {
		t.Fatalf("what rcp and OpenTofu write must pass: %v", err)
	}
	if err := tofu.CheckWorkspace(filepath.Join(t.TempDir(), "missing")); err != nil {
		t.Errorf("a workspace not made yet must pass: %v", err)
	}

	for _, planted := range []string{"evil.tf", "zz_override.tf.json", "x.tofu", "x.tofu.json", "terraform.tfvars",
		"a.auto.tfvars.json", "modules/", "link"} {
		t.Run(planted, func(t *testing.T) {
			dir := normal(t)
			path := filepath.Join(dir, strings.TrimSuffix(planted, "/"))
			var err error
			switch {
			case strings.HasSuffix(planted, "/"):
				err = os.Mkdir(path, 0o700)
			case planted == "link":
				err = os.Symlink("/etc/hosts", path)
			default:
				err = os.WriteFile(path, []byte(`resource "terraform_data" "x" {}`), 0o600)
			}
			if err != nil {
				t.Fatal(err)
			}
			err = tofu.CheckWorkspace(dir)
			if err == nil || !strings.Contains(err.Error(), "rcp did not write") {
				t.Fatalf("got %v", err)
			}

			fake := &testkit.Tofu{}
			r := tofu.Runner{Binary: "tofu", Exec: fake}
			if err := r.Init(context.Background(), dir); err == nil {
				t.Error("init must refuse the workspace")
			}
			if fake.Called() != "" {
				t.Errorf("OpenTofu ran: %q", fake.Called())
			}
		})
	}
}

func TestBaseEnvDropsArgumentsThatChangeMeaning(t *testing.T) {
	t.Setenv("TF_CLI_ARGS", "-lock=false")
	t.Setenv("TF_CLI_ARGS_plan", "-refresh=false")
	t.Setenv("TF_WORKSPACE", "elsewhere")
	t.Setenv("TF_PLUGIN_CACHE_DIR", "/cache")
	env := strings.Join(tofu.BaseEnv(), "\n") + "\n"
	for _, gone := range []string{"TF_CLI_ARGS=", "TF_CLI_ARGS_plan=", "TF_WORKSPACE="} {
		if strings.Contains(env, gone) {
			t.Errorf("%s reached OpenTofu", gone)
		}
	}
	for _, kept := range []string{"TF_PLUGIN_CACHE_DIR=/cache\n", "TF_IN_AUTOMATION=1\n", "TF_INPUT=0\n"} {
		if !strings.Contains(env, kept) {
			t.Errorf("%q is missing", kept)
		}
	}
}
