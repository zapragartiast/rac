package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"radiant/rac/internal/testkit"
	"radiant/rac/plan"
)

// withTyped makes the confirmation come from a terminal where typed is entered.
// With terminal false nobody can type, as in CI.
func withTyped(t *testing.T, terminal bool, typed string) {
	t.Helper()
	oldIn, oldTerm := confirmIn, confirmIsTerminal
	confirmIn, confirmIsTerminal = strings.NewReader(typed), func() bool { return terminal }
	t.Cleanup(func() { confirmIn, confirmIsTerminal = oldIn, oldTerm })
}

func destroyPlanOf(t *testing.T, path string) (string, string) {
	t.Helper()
	file := filepath.Join(filepath.Dir(path), "destroy.json")
	var out, errb bytes.Buffer
	if code := Execute([]string{"plan", "-destroy", path, "-out", file}, &out, &errb); code != exitOK {
		t.Fatalf("plan -destroy: exit %d\n%s", code, errb.String())
	}
	return file, out.String()
}

func runDestroyOf(file, path string, fake *testkit.Tofu, flags ...string) (int, string, string, string) {
	fake.Calls = nil
	var out, errb bytes.Buffer
	code := Execute(append([]string{"destroy", file, "--recipe", path}, flags...), &out, &errb)
	return code, out.String(), errb.String(), fake.Called()
}

func TestPlanDestroyShowsWhatGoes(t *testing.T) {
	path, _ := deployedExample(t)
	_, out := destroyPlanOf(t, path)
	t.Logf("destroy plan:\n%s", out)
	for _, want := range []string{"Destroy", "go with the server", "Phase 1  Infrastructure  (opentofu)",
		"- server", "- datastore.postgresql", "- domain", "forbidden", "0 to create", "to destroy",
		"refused without --allow-destroy and a typed confirmation: server", "run it with rcp destroy"} {
		if !strings.Contains(out, want) {
			t.Errorf("destroy plan lacks %q", want)
		}
	}
	for _, unwanted := range []string{"Phase 2", "needs approval"} {
		if strings.Contains(out, unwanted) {
			t.Errorf("destroy plan has %q", unwanted)
		}
	}
}

func TestDestroyRefusesWithoutConsent(t *testing.T) {
	path, fake := deployedExample(t)
	file, _ := destroyPlanOf(t, path)
	fake.Responses = map[string]testkit.Response{"plan": {Code: 2}, "show": {Stdout: testkit.DestroyAll}}

	tests := []struct {
		name     string
		terminal bool
		typed    string
		flags    []string
		want     string
	}{
		{"no --allow-destroy", true, "webapp-production\n", nil, "--allow-destroy"},
		{"nobody can type", false, "", []string{"--allow-destroy"}, "pass --confirm webapp-production"},
		{"wrong --confirm", false, "", []string{"--allow-destroy", "--confirm", "webapp"}, `is not the deployment name "webapp-production"`},
		{"wrong name typed", true, "webapp\n", []string{"--allow-destroy"}, "the name typed is not"},
		{"nothing typed", true, "", []string{"--allow-destroy"}, "the name typed is not"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			withTyped(t, tt.terminal, tt.typed)
			code, _, stderr, called := runDestroyOf(file, path, fake, tt.flags...)
			wantRefused(t, code, stderr, called, tt.want)
		})
	}

	// Refused runs changed nothing, so the same plan still runs.
	withTyped(t, false, "")
	code, out, stderr, _ := runDestroyOf(file, path, fake, "--allow-destroy", "--confirm", "webapp-production")
	if code != exitOK || !strings.Contains(out, "DESTROYED") {
		t.Fatalf("exit %d\n%s\n%s", code, out, stderr)
	}
}

func TestDestroyThenStartOver(t *testing.T) {
	path, fake := deployedExample(t)
	file, _ := destroyPlanOf(t, path)
	fake.Responses = map[string]testkit.Response{"plan": {Code: 2}, "show": {Stdout: testkit.DestroyAll}}

	withTyped(t, true, "webapp-production\n")
	code, out, stderr, called := runDestroyOf(file, path, fake, "--allow-destroy")
	t.Logf("destroy stdout:\n%s\nstderr:\n%s", out, stderr)
	if code != exitOK {
		t.Fatalf("destroy: exit %d", code)
	}
	if called != "init plan show apply" {
		t.Errorf("backend calls = %q", called)
	}
	for _, want := range []string{"This destroys webapp-production, deployed from " + path,
		"aws server 4242 at 203.0.113.10 in ap-southeast-1, serving app.example.com", "with server, domain",
		"The data in server, ", "Type the deployment name (webapp-production)"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("prompt lacks %q", want)
		}
	}
	for _, want := range []string{"ORDER #2  app.example.com", "destroyed", "DESTROYED"} {
		if !strings.Contains(out, want) {
			t.Errorf("receipt lacks %q", want)
		}
	}

	var sout, serr bytes.Buffer
	if code := Execute([]string{"status", "--recipe", path}, &sout, &serr); code != exitOK {
		t.Fatalf("status: %d %s", code, serr.String())
	}
	if !strings.Contains(sout.String(), "DESTROYED") || !strings.Contains(sout.String(), "the deployment was destroyed") {
		t.Errorf("status = %s", sout.String())
	}

	// The plan was made against the deployment that no longer exists.
	code, _, stderr, called = runDestroyOf(file, path, fake, "--allow-destroy", "--confirm", "webapp-production")
	wantRefused(t, code, stderr, called, "the deployment changed since the plan was made")

	sout.Reset()
	if code := Execute([]string{"plan", path}, &sout, &serr); code != exitOK {
		t.Fatalf("plan: %d %s", code, serr.String())
	}
	if !strings.Contains(sout.String(), "nothing deployed yet") || !strings.Contains(sout.String(), "11 to create") {
		t.Errorf("after a destroy the next plan starts from nothing:\n%s", sout.String())
	}
}

func TestDeployAndDestroyPlansDoNotMix(t *testing.T) {
	path, fake := deployedExample(t)
	destroyFile, _ := destroyPlanOf(t, path)
	code, stderr, called := runDeployOf(destroyFile, path, fake)
	wantRefused(t, code, stderr, called, "run it with rcp destroy")

	deployFile := savedPlan(t, path)
	code, _, stderr, called = runDestroyOf(deployFile, path, fake, "--allow-destroy", "--confirm", "webapp-production")
	wantRefused(t, code, stderr, called, "rcp plan -destroy")
}

// An edited destroy plan is refused like any other.
func TestEditedDestroyPlanIsRefused(t *testing.T) {
	path, fake := deployedExample(t)
	file, _ := destroyPlanOf(t, path)
	editPlan(t, file, func(p *plan.Plan) { p.Removed.Resources = p.Removed.Resources[:1] })
	code, _, stderr, called := runDestroyOf(file, path, fake, "--allow-destroy", "--confirm", "webapp-production")
	wantRefused(t, code, stderr, called, "removed differs")
}

// Removing a datastore in a deploy is forbidden too, and --allow-destroy lets
// it through only with the name.
func TestDeployAllowDestroy(t *testing.T) {
	path, fake := deployedExample(t)
	replaceInRecipe(t, path, "  datastore \"redis\" {\n    version = \"8\"\n    role    = \"cache\"\n  }\n", "")
	replaceInRecipe(t, path, "      REDIS_URL    = datastore.redis.url\n", "")
	file := savedPlan(t, path)

	code, stderr, called := runDeployOf(file, path, fake)
	wantRefused(t, code, stderr, called, "refused, would destroy data (--allow-destroy): datastore.redis")

	withTyped(t, false, "")
	code, stderr, called = runDeployOf(file, path, fake, "--allow-destroy")
	wantRefused(t, code, stderr, called, "pass --confirm webapp-production")

	// The prompt says what happens: Redis stays on the server, unmanaged.
	withTyped(t, true, "webapp\n")
	code, stderr, called = runDeployOf(file, path, fake, "--allow-destroy")
	wantRefused(t, code, stderr, called, "the name typed is not")
	for _, want := range []string{"This deploy changes webapp-production", "aws server 4242 at 203.0.113.10",
		"RaC stops managing datastore.redis. It stays installed on the server with its data"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("prompt lacks %q:\n%s", want, stderr)
		}
	}
	if strings.Contains(stderr, "is lost") {
		t.Errorf("a deploy does not delete Redis's data, but the prompt says so:\n%s", stderr)
	}

	fake.Responses = map[string]testkit.Response{"plan": {Code: 0}, "output": {Stdout: testkit.Outputs}}
	code, stderr, _ = runDeployOf(file, path, fake, "--allow-destroy", "--confirm", "webapp-production")
	if code != exitOK {
		t.Fatalf("deploy: exit %d\n%s", code, stderr)
	}
}

func TestDestroyWhereNothingWasDeployed(t *testing.T) {
	withDetector(t, goodMachine)
	fake := &testkit.Tofu{}
	withFakes(t, fake, testkit.HealthyProber(time.Now()))
	path := copyExample(t)
	file, _ := destroyPlanOf(t, path)
	code, _, stderr, called := runDestroyOf(file, path, fake, "--allow-destroy", "--confirm", "webapp-production")
	wantRefused(t, code, stderr, called, "nothing to destroy: nothing has been deployed from "+path)
	if _, err := os.Stat(filepath.Join(filepath.Dir(path), ".rac")); !os.IsNotExist(err) {
		t.Error("a destroy of nothing must not create .rac or a deploy key")
	}
}

func TestDestroyWithLostBackendStateThenForget(t *testing.T) {
	path, fake := deployedExample(t)
	file, _ := destroyPlanOf(t, path)
	if err := os.RemoveAll(filepath.Join(filepath.Dir(path), ".rac", "workspaces")); err != nil {
		t.Fatal(err)
	}
	fake.Responses = map[string]testkit.Response{"plan": {Code: 0}}
	code, _, stderr, called := runDestroyOf(file, path, fake, "--allow-destroy", "--confirm", "webapp-production")
	wantRefused(t, code, stderr, called, "OpenTofu's state is gone: RaC applied webapp-production, with server 4242 at 203.0.113.10")

	code, out, stderr, called := runDestroyOf(file, path, fake, "--allow-destroy", "--confirm", "webapp-production", "--forget")
	if code != exitOK || called != "" {
		t.Fatalf("--forget: exit %d, calls %q\n%s", code, called, stderr)
	}
	for _, want := range []string{"forgotten", "server 4242 at 203.0.113.10 may still exist", "DESTROYED"} {
		if !strings.Contains(out, want) {
			t.Errorf("receipt lacks %q:\n%s", want, out)
		}
	}
}

// A backend outside the locked constraint: plan accepts it with
// --allow-backend-drift, so the plan it saved has to be runnable too.
func TestDestroyAcceptsBackendDrift(t *testing.T) {
	path, fake := deployedExample(t)
	withDetector(t, fakeDetector{"opentofu": "2.1.0", "ansible": "2.18.3"})
	file := filepath.Join(filepath.Dir(path), "destroy.json")
	var out, errb bytes.Buffer
	if code := Execute([]string{"plan", "-destroy", path, "-out", file, "--allow-backend-drift"}, &out, &errb); code != exitOK {
		t.Fatalf("plan: exit %d\n%s", code, errb.String())
	}
	fake.Responses = map[string]testkit.Response{"plan": {Code: 2}, "show": {Stdout: testkit.DestroyAll}}
	code, _, stderr, _ := runDestroyOf(file, path, fake, "--allow-destroy", "--confirm", "webapp-production")
	if code == exitOK || !strings.Contains(stderr, "--allow-backend-drift") {
		t.Errorf("without the flag: exit %d\n%s", code, stderr)
	}
	code, _, stderr, called := runDestroyOf(file, path, fake, "--allow-destroy", "--confirm", "webapp-production", "--allow-backend-drift")
	if code != exitOK || called != "init plan show apply" {
		t.Errorf("with the flag: exit %d, calls %q\n%s", code, called, stderr)
	}
}

func TestPlanDestroySpellings(t *testing.T) {
	withDetector(t, goodMachine)
	path := copyExample(t)
	for _, arg := range []string{"-destroy", "-destroy=true", "--destroy", "--destroy=true"} {
		var out, errb bytes.Buffer
		if code := Execute([]string{"plan", arg, path}, &out, &errb); code != exitOK || !strings.Contains(out.String(), "Destroy  ") {
			t.Errorf("%s: exit %d\n%s%s", arg, code, out.String(), errb.String())
		}
	}
	var out, errb bytes.Buffer
	if code := Execute([]string{"plan", "-destroy=false", path}, &out, &errb); code != exitOK || strings.Contains(out.String(), "Destroy  ") {
		t.Errorf("-destroy=false: exit %d\n%s", code, out.String())
	}
}
