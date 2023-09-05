package resolve_test

import (
	"bytes"
	"context"
	"flag"
	"os"
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"

	"radiant/rac/adapter"
	"radiant/rac/backend"
	"radiant/rac/lock"
	"radiant/rac/recipe"
	"radiant/rac/resolve"
)

var update = flag.Bool("update", false, "rewrite golden files")

// fakeDetector reports the versions it is given; a missing name is not
// installed.
type fakeDetector map[string]string

func (f fakeDetector) Detect(_ context.Context, s backend.Spec) backend.Availability {
	v, ok := f[s.Name]
	if !ok {
		return backend.Availability{Backend: s.Name, Reason: s.Binary + " not found on PATH"}
	}
	return backend.Availability{Backend: s.Name, Path: "/usr/bin/" + s.Binary, Version: v, Found: true}
}

var allInstalled = fakeDetector{"opentofu": "1.10.6", "terraform": "1.9.0", "ansible": "2.18.3"}

func load(t *testing.T, path string) (*recipe.Recipe, []byte) {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	res, diags := recipe.Parse(path, src)
	if diags.HasErrors() {
		t.Fatalf("recipe has errors: %s", diags.Error())
	}
	return res.Recipe, src
}

func run(t *testing.T, r *recipe.Recipe, src []byte, existing *lock.Lock, opts resolve.Options) (*resolve.Result, hcl.Diagnostics) {
	t.Helper()
	if opts.Registry == nil {
		opts.Registry = adapter.Builtin()
	}
	return resolve.Resolve(context.Background(), r, src, existing, opts)
}

func mustResolve(t *testing.T, r *recipe.Recipe, src []byte, existing *lock.Lock, opts resolve.Options) *resolve.Result {
	t.Helper()
	res, diags := run(t, r, src, existing, opts)
	if diags.HasErrors() || res == nil {
		t.Fatalf("unexpected errors: %s", diags.Error())
	}
	return res
}

func wantError(t *testing.T, diags hcl.Diagnostics, summary string, detail ...string) {
	t.Helper()
	for _, d := range diags {
		if d.Severity == hcl.DiagError && d.Summary == summary {
			for _, s := range detail {
				if !strings.Contains(d.Detail, s) {
					t.Errorf("%q detail %q does not mention %q", summary, d.Detail, s)
				}
			}
			return
		}
	}
	t.Fatalf("expected error %q, got: %s", summary, diags.Error())
}

func backendOf(res *resolve.Result, f backend.Family) string {
	for _, s := range res.Backends {
		if s.Spec.Family == f {
			return s.Spec.Name + " " + s.Availability.Version
		}
	}
	return ""
}

// TestGoldenLock pins the lock written for the canonical example.
func TestGoldenLock(t *testing.T) {
	r, src := load(t, "../examples/webapp-production.rcp")
	got := mustResolve(t, r, src, nil, resolve.Options{Detector: allInstalled}).Lock.Encode()

	const golden = "testdata/webapp-production.lock"
	if *update {
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("missing golden file (run with -update): %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("lock differs from %s:\n%s", golden, got)
	}
}

// Section 7 of the architecture: backend detection.

func TestNoLockPrefersOpenTofu(t *testing.T) {
	r, src := load(t, "../examples/webapp-production.rcp")
	res := mustResolve(t, r, src, nil, resolve.Options{Detector: allInstalled})
	if got := backendOf(res, backend.Infra); got != "opentofu 1.10.6" {
		t.Errorf("infra backend = %q, want opentofu 1.10.6", got)
	}
	if got := backendOf(res, backend.Host); got != "ansible 2.18.3" {
		t.Errorf("host backend = %q, want ansible 2.18.3", got)
	}
}

func TestNoLockOnlyTerraform(t *testing.T) {
	r, src := load(t, "../examples/webapp-production.rcp")
	res := mustResolve(t, r, src, nil, resolve.Options{Detector: fakeDetector{"terraform": "1.9.0", "ansible": "2.18.3"}})
	if got := backendOf(res, backend.Infra); got != "terraform 1.9.0" {
		t.Errorf("infra backend = %q, want terraform 1.9.0", got)
	}
}

func TestLockedBackendMissingNeverFallsBack(t *testing.T) {
	r, src := load(t, "../examples/webapp-production.rcp")
	locked := mustResolve(t, r, src, nil, resolve.Options{Detector: allInstalled}).Lock

	// Terraform is installed, but the lock names OpenTofu.
	_, diags := run(t, r, src, locked, resolve.Options{Detector: fakeDetector{"terraform": "1.9.0", "ansible": "2.18.3"}})
	wantError(t, diags, "Locked backend not available", "opentofu", "never falls back")
}

func TestBackendOutsideLockedConstraint(t *testing.T) {
	r, src := load(t, "../examples/webapp-production.rcp")
	locked := mustResolve(t, r, src, nil, resolve.Options{Detector: allInstalled}).Lock
	tooNew := fakeDetector{"opentofu": "2.1.0", "ansible": "2.18.3"}

	_, diags := run(t, r, src, locked, resolve.Options{Detector: tooNew})
	wantError(t, diags, "Backend version outside the lock", "2.1.0", "--allow-backend-drift")

	res, diags := run(t, r, src, locked, resolve.Options{Detector: tooNew, AllowBackendDrift: true})
	if diags.HasErrors() || res == nil {
		t.Fatalf("--allow-backend-drift should accept it: %s", diags.Error())
	}
	if len(diags) == 0 {
		t.Error("expected a warning when drift is allowed")
	}
	if got := backendOf(res, backend.Infra); got != "opentofu 1.10.6" {
		t.Errorf("drift must not re-pin the lock, got %q", got)
	}
}

func TestNoBackendInstalled(t *testing.T) {
	r, src := load(t, "../examples/webapp-production.rcp")
	_, diags := run(t, r, src, nil, resolve.Options{Detector: fakeDetector{"ansible": "2.18.3"}})
	wantError(t, diags, "No usable backend", "opentofu or terraform", "tofu not found", "terraform not found")
}

func TestBackendBelowAdapterMinimum(t *testing.T) {
	r, src := load(t, "../examples/webapp-production.rcp")
	_, diags := run(t, r, src, nil, resolve.Options{Detector: fakeDetector{"opentofu": "1.6.0", "ansible": "2.18.3"}})
	wantError(t, diags, "No usable backend", "opentofu 1.6.0 is outside")
}

func TestPatchDifferenceKeepsLock(t *testing.T) {
	r, src := load(t, "../examples/webapp-production.rcp")
	locked := mustResolve(t, r, src, nil, resolve.Options{Detector: allInstalled}).Lock
	newer := fakeDetector{"opentofu": "1.10.7", "ansible": "2.18.3"}

	res, diags := run(t, r, src, locked, resolve.Options{Detector: newer})
	if diags.HasErrors() || res == nil {
		t.Fatal(diags.Error())
	}
	if !bytes.Equal(res.Lock.Encode(), locked.Encode()) {
		t.Error("a newer patch within the constraint must not change the lock")
	}

	res = mustResolve(t, r, src, locked, resolve.Options{Detector: newer, Update: true})
	if got := backendOf(res, backend.Infra); got != "opentofu 1.10.7" {
		t.Errorf("lock update should re-pin, got %q", got)
	}
}

func TestUpdateKeepsBackendChoice(t *testing.T) {
	r, src := load(t, "../examples/webapp-production.rcp")
	locked := mustResolve(t, r, src, nil, resolve.Options{Detector: fakeDetector{"terraform": "1.9.0", "ansible": "2.18.3"}}).Lock

	// OpenTofu is now installed too; update must not switch to it.
	res := mustResolve(t, r, src, locked, resolve.Options{Detector: allInstalled, Update: true})
	if got := backendOf(res, backend.Infra); got != "terraform 1.9.0" {
		t.Errorf("update switched backend: %q", got)
	}
}

// Determinism: the same Recipe and the same lock produce the same lock.
func TestRelockIsStable(t *testing.T) {
	r, src := load(t, "../examples/webapp-production.rcp")
	first := mustResolve(t, r, src, nil, resolve.Options{Detector: allInstalled}).Lock

	parsed, _, diags := lock.Parse("recipe.lock", first.Encode())
	if diags.HasErrors() {
		t.Fatal(diags.Error())
	}
	second := mustResolve(t, r, src, parsed, resolve.Options{Detector: allInstalled}).Lock
	if !bytes.Equal(first.Encode(), second.Encode()) {
		t.Errorf("re-resolving with the lock changed it:\n%s\nvs\n%s", first.Encode(), second.Encode())
	}
}

// Adapters.

func TestContainerVariantSwapsAdapters(t *testing.T) {
	r, src := load(t, "../examples/webapp-container.rcp")
	res := mustResolve(t, r, src, nil, resolve.Options{Detector: allInstalled})
	got := map[string]string{}
	for _, b := range res.Bindings {
		got[b.Source] = b.Adapter.Name
	}
	if got[`runtime "container"`] != "docker-ubuntu" || got[`application "app"`] != "app-container" {
		t.Errorf("container variant bindings = %v", got)
	}
}

func TestNoAdapterForVersion(t *testing.T) {
	r, src := parseInline(t, strings.Replace(exampleSrc(t), `version     = "18"`, `version     = ">= 19"`, 1))
	_, diags := run(t, r, src, nil, resolve.Options{Detector: allInstalled})
	wantError(t, diags, "No adapter accepts this block", "postgresql-pgdg", "16, 17, 18", ">= 19")
}

func TestNoAdapterForProvider(t *testing.T) {
	r, src := parseInline(t, strings.Replace(exampleSrc(t), `provider = "hetzner"`, `provider = "no-such-cloud"`, 1))
	_, diags := run(t, r, src, nil, resolve.Options{Detector: allInstalled})
	wantError(t, diags, "No adapter for capability", "compute.server/no-such-cloud")
}

func TestPostgresNeedsCredentials(t *testing.T) {
	r, src := parseInline(t, strings.Replace(exampleSrc(t), `credentials = secret("production/app/postgres")`, "", 1))
	_, diags := run(t, r, src, nil, resolve.Options{Detector: allInstalled})
	wantError(t, diags, "No adapter accepts this block", "needs credentials")
}

func TestUnknownOutput(t *testing.T) {
	r, src := parseInline(t, strings.Replace(exampleSrc(t), "datastore.redis.url", "datastore.redis.uri", 1))
	_, diags := run(t, r, src, nil, resolve.Options{Detector: allInstalled})
	wantError(t, diags, "Unknown output", `no output "uri"`, "host, port, url")
}

func TestRecipeDiffersFromLock(t *testing.T) {
	src17 := strings.Replace(exampleSrc(t), `version     = "18"`, `version     = "17"`, 1)
	r17, b17 := parseInline(t, src17)
	locked := mustResolve(t, r17, b17, nil, resolve.Options{Detector: allInstalled}).Lock

	r18, b18 := load(t, "../examples/webapp-production.rcp")
	_, diags := run(t, r18, b18, locked, resolve.Options{Detector: allInstalled})
	wantError(t, diags, "Recipe differs from the lock", "17.x", "18.x", "rcp lock update")

	res := mustResolve(t, r18, b18, locked, resolve.Options{Detector: allInstalled, Update: true})
	if a, _ := res.Lock.AdapterFor("datastore.postgresql"); a.Resolved != "18.x" {
		t.Errorf("lock update pinned %q, want 18.x", a.Resolved)
	}
}

func TestLockedAdapterChanged(t *testing.T) {
	r, src := load(t, "../examples/webapp-production.rcp")
	locked := mustResolve(t, r, src, nil, resolve.Options{Detector: allInstalled}).Lock
	for i := range locked.Adapters {
		if locked.Adapters[i].Name == "node-ubuntu" {
			locked.Adapters[i].Checksum = "sha256:0000000000000000"
		}
	}
	_, diags := run(t, r, src, locked, resolve.Options{Detector: allInstalled})
	wantError(t, diags, "Locked adapter changed", "node-ubuntu")
}

func TestLockForAnotherRecipe(t *testing.T) {
	r, src := load(t, "../examples/webapp-production.rcp")
	other := &lock.Lock{Recipe: lock.Recipe{Name: "something-else"}}
	_, diags := run(t, r, src, other, resolve.Options{Detector: allInstalled})
	wantError(t, diags, "Lock belongs to another Recipe")
}

func exampleSrc(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../examples/webapp-production.rcp")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func parseInline(t *testing.T, src string) (*recipe.Recipe, []byte) {
	t.Helper()
	res, diags := recipe.Parse("inline.rcp", []byte(src))
	if diags.HasErrors() {
		t.Fatalf("recipe has errors: %s", diags.Error())
	}
	return res.Recipe, []byte(src)
}

func checkOf(t *testing.T, checks []resolve.FamilyCheck, f backend.Family) resolve.FamilyCheck {
	t.Helper()
	for _, c := range checks {
		if c.Family == f {
			return c
		}
	}
	t.Fatalf("no check for family %s", f)
	return resolve.FamilyCheck{}
}

func TestCheckBackendsWithoutALock(t *testing.T) {
	checks := resolve.CheckBackends(context.Background(), nil, resolve.Options{Detector: fakeDetector{"terraform": "1.9.0"}})
	if c := checkOf(t, checks, backend.Infra); !c.Usable || c.Backend != "terraform" || c.Constraint != ">= 1.5, < 2.0" {
		t.Errorf("infra: %+v", c)
	}
	if c := checkOf(t, checks, backend.Host); c.Usable || c.Summary != "No usable backend" || !strings.Contains(c.Detail, "ansible-playbook not found") {
		t.Errorf("host: %+v", c)
	}
}

// The range comes from this rcp and the adapters in the lock, never from the
// constraint the lock records.
func TestCheckBackendsUsesTheComputedRange(t *testing.T) {
	reg := adapter.NewRegistry(adapter.Manifest{
		Name: "strict", Version: "0.1.0", Provides: "compute.server/strict",
		Backends: []adapter.BackendSupport{{Name: "opentofu", MinVersion: "1.9"}},
	})
	existing := &lock.Lock{
		Backends: []lock.Backend{{Name: "opentofu", Constraint: ">= 1.0, < 2.0", Resolved: "1.8.5"}},
		Adapters: []lock.Adapter{{Name: "strict"}, {Name: "not-in-this-rcp"}},
	}
	opts := resolve.Options{Registry: reg, Detector: fakeDetector{"opentofu": "1.8.5", "ansible": "2.18.3"}}
	c := checkOf(t, resolve.CheckBackends(context.Background(), existing, opts), backend.Infra)
	if c.Usable || c.Backend != "opentofu" || c.Constraint != ">= 1.9, < 2.0" || c.Summary != "Backend version outside the lock" {
		t.Errorf("got %+v", c)
	}
}

// A usable Terraform does not help a lock that pins OpenTofu, because their state
// diverges. Doctor has to say what a resolution would.
func TestCheckBackendsNeverFallsBack(t *testing.T) {
	existing := &lock.Lock{Backends: []lock.Backend{{Name: "opentofu", Constraint: ">= 1.8, < 2.0", Resolved: "1.10.6"}}}
	opts := resolve.Options{Detector: fakeDetector{"terraform": "1.9.0", "ansible": "2.18.3"}}
	c := checkOf(t, resolve.CheckBackends(context.Background(), existing, opts), backend.Infra)
	if c.Usable || c.Backend != "opentofu" || !strings.Contains(c.Detail, "never falls back") {
		t.Errorf("fell back to another backend: %+v", c)
	}
}
