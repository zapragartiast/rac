package plan_test

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"radiant/rac/adapter"
	"radiant/rac/backend"
	"radiant/rac/model"
	"radiant/rac/plan"
	"radiant/rac/recipe"
	"radiant/rac/resolve"
)

type fakeDetector map[string]string

func (f fakeDetector) Detect(_ context.Context, s backend.Spec) backend.Availability {
	v, ok := f[s.Name]
	if !ok {
		return backend.Availability{Backend: s.Name, Reason: "not found"}
	}
	return backend.Availability{Backend: s.Name, Version: v, Found: true}
}

func example(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../examples/webapp-production.rcp")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// desired builds the model of a Recipe source, optionally edited.
func desired(t *testing.T, src string, edits ...string) model.Model {
	t.Helper()
	for i := 0; i+1 < len(edits); i += 2 {
		if !strings.Contains(src, edits[i]) {
			t.Fatalf("edit target %q not found", edits[i])
		}
		src = strings.Replace(src, edits[i], edits[i+1], 1)
	}
	res, diags := recipe.Parse("recipe.rcp", []byte(src))
	if diags.HasErrors() || res.Recipe == nil {
		t.Fatalf("recipe: %s", diags.Error())
	}
	r, diags := resolve.Resolve(context.Background(), res.Recipe, res.Source, nil, resolve.Options{
		Registry: adapter.Builtin(),
		Detector: fakeDetector{"opentofu": "1.10.6", "ansible": "2.18.3"},
	})
	if diags.HasErrors() || r == nil {
		t.Fatalf("resolve: %s", diags.Error())
	}
	return model.Build(res.Recipe, res.Source, r)
}

func change(t *testing.T, p *plan.Plan, id string) plan.Change {
	t.Helper()
	c, ok := p.Change(id)
	if !ok {
		t.Fatalf("no change for %s", id)
	}
	return c
}

func want(t *testing.T, c plan.Change, action plan.Action, class plan.ChangeClass) {
	t.Helper()
	if c.Action != action || c.Class != class {
		t.Errorf("%s: got %s/%s, want %s/%s (diffs %+v)", c.ID, c.Action, c.Class, action, class, c.Diffs)
	}
}

func TestFirstDeployCreatesEverythingInPhases(t *testing.T) {
	p := plan.New(plan.Input{Desired: desired(t, example(t))})

	for _, c := range p.Changes {
		want(t, c, plan.ActionCreate, plan.InPlace)
	}
	var got []string
	for _, ph := range p.Phases {
		got = append(got, ph.Name+"/"+ph.Backend)
	}
	wantPhases := "Infrastructure/opentofu, Wait for host/rac, Host stack/ansible, TLS/ansible, Application/ansible, Evaluate/rac"
	if strings.Join(got, ", ") != wantPhases {
		t.Errorf("phases = %s\nwant     %s", strings.Join(got, ", "), wantPhases)
	}
	if len(p.Summarize().Gated) != 0 {
		t.Error("a first deploy needs no approval")
	}
}

func TestUnchangedRecipeIsNoOp(t *testing.T) {
	m := desired(t, example(t))
	p := plan.New(plan.Input{Desired: m, Prev: &m})
	for _, c := range p.Changes {
		want(t, c, plan.ActionNone, plan.NoOp)
	}
}

func TestClassification(t *testing.T) {
	src := example(t)
	prev := desired(t, src)
	tests := []struct {
		name   string
		edits  []string
		id     string
		action plan.Action
		class  plan.ChangeClass
		gate   plan.Gate
	}{
		{"worker replicas", []string{"replicas = 2", "replicas = 3"},
			"app.process.worker", plan.ActionUpdate, plan.Restart, plan.Allowed},
		{"schedule time", []string{`cron    = "0 3 * * *"`, `cron    = "0 4 * * *"`},
			"app.schedule.cleanup", plan.ActionUpdate, plan.InPlace, plan.Allowed},
		{"new release ref", []string{`ref        = "main"`, `ref        = "v1.2.0"`},
			"app", plan.ActionUpdate, plan.Restart, plan.Allowed},
		{"server resize", []string{`size     = "4cpu-8gb"`, `size     = "8cpu-16gb"`},
			"server", plan.ActionUpdate, plan.Restart, plan.Allowed},
		{"postgres major upgrade", []string{`version     = "18"`, `version     = "17"`},
			"datastore.postgresql", plan.ActionUpdate, plan.Migrate, plan.NeedsMigration},
		{"drop pgvector", []string{`extensions  = ["pgvector"]`, `extensions  = []`},
			"datastore.postgresql", plan.ActionUpdate, plan.Migrate, plan.NeedsMigration},
		{"new hostname", []string{`hostname = "app.example.com"`, `hostname = "www.example.com"`},
			"domain", plan.ActionReplace, plan.Replace, plan.NeedsApproval},
		{"remove worker process", []string{"process \"worker\" {\n      command  = \"node dist/worker.js\"\n      replicas = 2\n    }", ""},
			"app.process.worker", plan.ActionDestroy, plan.Restart, plan.Allowed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := plan.New(plan.Input{Desired: desired(t, src, tt.edits...), Prev: &prev})
			c := change(t, p, tt.id)
			want(t, c, tt.action, tt.class)
			if g := c.Class.Gate(); g != tt.gate {
				t.Errorf("gate = %d, want %d", g, tt.gate)
			}
		})
	}
}

func TestAddingAnExtensionIsInPlace(t *testing.T) {
	src := example(t)
	prev := desired(t, src, `extensions  = ["pgvector"]`, `extensions  = []`)
	p := plan.New(plan.Input{Desired: desired(t, src), Prev: &prev})
	want(t, change(t, p, "datastore.postgresql"), plan.ActionUpdate, plan.InPlace)
}

func TestRemovingADatastoreIsForbidden(t *testing.T) {
	src := example(t)
	prev := desired(t, src)
	next := desired(t, src,
		"  datastore \"redis\" {\n    version = \"8\"\n    role    = \"cache\"\n  }\n", "",
		"      REDIS_URL    = datastore.redis.url\n", "")
	p := plan.New(plan.Input{Desired: next, Prev: &prev})
	want(t, change(t, p, "datastore.redis"), plan.ActionDestroy, plan.Forbidden)
	if ids := p.Summarize().Gated[plan.Refused]; len(ids) != 1 || ids[0] != "datastore.redis" {
		t.Errorf("refused = %v", ids)
	}
}

// A server inherits data-bearing from what is placed on it, so replacing it
// is a Migrate, not a Replace.
func TestReplacingAServerWithDataIsMigrate(t *testing.T) {
	prev := desired(t, example(t))
	next := prev
	next.Resources = append([]model.Resource(nil), prev.Resources...)
	for i, r := range next.Resources {
		if r.ID == "server" {
			attrs := map[string]string{}
			for k, v := range r.Attrs {
				attrs[k] = v
			}
			attrs["os.version"] = "26.04"
			next.Resources[i].Attrs = attrs
		}
	}
	p := plan.New(plan.Input{Desired: next, Prev: &prev})
	want(t, change(t, p, "server"), plan.ActionReplace, plan.Migrate)
}

func TestSwitchingToContainerSwapsAdapters(t *testing.T) {
	src := example(t)
	prev := desired(t, src)
	container, err := os.ReadFile("../examples/webapp-container.rcp")
	if err != nil {
		t.Fatal(err)
	}
	next := desired(t, strings.Replace(string(container), `"webapp-container"`, `"webapp-production"`, 1))
	p := plan.New(plan.Input{Desired: next, Prev: &prev})

	app := change(t, p, "app")
	if app.PrevAdapter != "app-systemd" || app.Adapter != "app-container" {
		t.Errorf("app adapters = %s → %s", app.PrevAdapter, app.Adapter)
	}
	want(t, app, plan.ActionReplace, plan.Replace)
	want(t, change(t, p, "runtime.node"), plan.ActionDestroy, plan.Replace)
	want(t, change(t, p, "runtime.container"), plan.ActionCreate, plan.InPlace)
}

func TestPlanFileIsDeterministicAndRoundTrips(t *testing.T) {
	in := plan.Input{
		Desired:    desired(t, example(t)),
		Recipe:     plan.RecipeRef{Name: "webapp-production", Version: "1.0.0", Digest: "sha256:aa"},
		LockDigest: "sha256:bb",
		Backends:   []plan.BackendRef{{Name: "opentofu", Version: "1.10.6"}},
	}
	a, err := plan.New(in).Encode()
	if err != nil {
		t.Fatal(err)
	}
	b, err := plan.New(in).Encode()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("the same input produced different plan bytes")
	}
	p, err := plan.Decode(a)
	if err != nil {
		t.Fatal(err)
	}
	c, err := p.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, c) {
		t.Error("decode and re-encode changed the plan")
	}
	if !strings.Contains(string(a), `"class": "in-place"`) {
		t.Error("classes should be written by name")
	}
	if strings.Contains(string(a), "s3cret") {
		t.Error("plan must never hold secret values")
	}
	if !strings.Contains(string(a), `secret(\"production/app/postgres\")`) {
		t.Error("plan should keep the secret reference")
	}
}

func TestDecodeRejectsOtherFormats(t *testing.T) {
	if _, err := plan.Decode([]byte(`{"format": 99}`)); err == nil {
		t.Error("expected an error for an unknown format")
	}
	if _, err := plan.Decode([]byte(`{"format": 1, "surprise": true}`)); err == nil {
		t.Error("expected an error for an unknown field")
	}
}

func TestDifferencesNamesWhatDiffers(t *testing.T) {
	base := func() *plan.Plan {
		return plan.New(plan.Input{
			Recipe: plan.RecipeRef{Name: "a", Version: "1.0.0", Digest: "sha256:r"}, LockDigest: "sha256:l",
			Desired: model.Model{Recipe: "a", Resources: []model.Resource{{ID: "server", Kind: model.KindServer, Attrs: map[string]string{"size": "2cpu-4gb"}}}},
		})
	}
	if differ, err := base().Differences(base()); err != nil || len(differ) != 0 {
		t.Errorf("identical plans: %v, %v", differ, err)
	}

	edited := base()
	edited.LockDigest = "sha256:secret-looking-value"
	edited.Desired.Resources[0].Attrs["size"] = "planted"
	differ, err := edited.Differences(base())
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(differ, ","); got != "desired,lock_digest" {
		t.Errorf("got %q, want the names in a stable order", got)
	}

	// Base is left out of the file when nil, which still has to count as a difference.
	withBase := base()
	withBase.Base = &plan.Base{Version: "1.0.0", Digest: "sha256:b"}
	for _, pair := range [][2]*plan.Plan{{withBase, base()}, {base(), withBase}} {
		if differ, err := pair[0].Differences(pair[1]); err != nil || strings.Join(differ, ",") != "base" {
			t.Errorf("got %v, %v", differ, err)
		}
	}
}

// rcp deploy compares a plan read back from a file with one fresh from memory, so
// saving and loading must not change how a plan encodes, whatever its values hold.
func TestAPlanEncodesTheSameAfterASaveAndLoad(t *testing.T) {
	values := []string{
		"", " ", "<script>&amp;</script>", `"quoted" \back`, "line\nbreak\ttab\r", "  ",
		"�", "日本語 🚀", "é", "\x7f\x01", "${not.an.expression}", "null", "0", "1e6",
	}
	attrs := map[string]string{}
	for i, v := range values {
		attrs[fmt.Sprintf("attr%02d", i)] = v
	}
	prev := model.Model{Recipe: "a", Resources: []model.Resource{
		{ID: "server", Kind: model.KindServer, Attrs: map[string]string{"size": "old"}},
		{ID: "gone", Kind: model.KindProcess},
	}}
	for name, in := range map[string]plan.Input{
		"values": {
			Recipe:  plan.RecipeRef{Name: "a", Version: "1.0.0", Digest: "sha256:r"},
			Prev:    &prev,
			Base:    &plan.Base{Version: "0.9.0", Digest: "sha256:b"},
			Desired: model.Model{Recipe: "a", Resources: []model.Resource{{ID: "server", Kind: model.KindServer, Attrs: attrs}}},
		},
		"empty":       {},
		"no attrs":    {Desired: model.Model{Resources: []model.Resource{{ID: "x"}}}},
		"empty attrs": {Desired: model.Model{Resources: []model.Resource{{ID: "x", Attrs: map[string]string{}}}}},
		"no backends": {Backends: []plan.BackendRef{}},
	} {
		t.Run(name, func(t *testing.T) {
			p := plan.New(in)
			saved, err := p.Encode()
			if err != nil {
				t.Fatal(err)
			}
			loaded, err := plan.Decode(saved)
			if err != nil {
				t.Fatal(err)
			}
			differ, err := loaded.Differences(p)
			if err != nil {
				t.Fatal(err)
			}
			if len(differ) != 0 {
				t.Errorf("a save and load changed %v", differ)
			}
		})
	}
}
