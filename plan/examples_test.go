package plan_test

import (
	"os"
	"path/filepath"
	"testing"

	"radiant/rac/adapter"
	"radiant/rac/backend/ansible"
	"radiant/rac/backend/tofu"
	"radiant/rac/model"
	"radiant/rac/plan"
)

// TestExamplesRender keeps every Recipe in examples/ deployable as far as
// RaC can tell without a provider: it resolves, its infrastructure renders
// through the provider adapters, which apply the rules that validate and plan
// do not, and every host phase renders a playbook. The tutorial and the
// examples README point new users at these files.
func TestExamplesRender(t *testing.T) {
	files, err := filepath.Glob("../examples/*.rcp")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 5 {
		t.Fatalf("found %d examples, want at least 5", len(files))
	}
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			src, err := os.ReadFile(file) //nolint:gosec // the repository's own examples
			if err != nil {
				t.Fatal(err)
			}
			m := desired(t, string(src))

			var infra []model.Resource
			stages := map[plan.Stage]bool{}
			for _, r := range m.Resources {
				s := plan.StageOf(r.Kind)
				if s == plan.StageInfrastructure {
					infra = append(infra, r)
				}
				stages[s] = true
			}
			if _, err := tofu.Render(infra, tofu.Inputs{Recipe: m.Recipe, DeployKey: "ssh-ed25519 AAAAexample"}); err != nil {
				t.Fatalf("infrastructure: %v", err)
			}
			for _, s := range []plan.Stage{plan.StageHostStack, plan.StageTLS, plan.StageApplication} {
				if !stages[s] {
					continue
				}
				if _, err := ansible.Playbook(s, m, adapter.Builtin()); err != nil {
					t.Fatalf("playbook for stage %v: %v", s, err)
				}
			}
		})
	}
}
