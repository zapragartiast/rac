package plan_test

import (
	"bytes"
	"slices"
	"testing"

	"radiant/rac/model"
	"radiant/rac/plan"
)

func TestDestroyRemovesEverythingInOnePhase(t *testing.T) {
	prev := desired(t, example(t))
	p := plan.NewDestroy(plan.Input{Desired: prev, Prev: &prev, Recipe: plan.RecipeRef{Name: prev.Recipe}})
	if !p.IsDestroy() {
		t.Fatal("a destroy plan must say so")
	}
	if len(p.Desired.Resources) != 0 {
		t.Errorf("a destroy plan desires nothing, got %d resources", len(p.Desired.Resources))
	}
	if len(p.Changes) != len(prev.Resources) {
		t.Fatalf("changes = %d, want one per resource (%d)", len(p.Changes), len(prev.Resources))
	}
	for _, c := range p.Changes {
		if c.Action != plan.ActionDestroy {
			t.Errorf("%s: action %s", c.ID, c.Action)
		}
	}
	// Data goes with the datastores and with the server they live on.
	want(t, change(t, p, "server"), plan.ActionDestroy, plan.Forbidden)
	want(t, change(t, p, "datastore.postgresql"), plan.ActionDestroy, plan.Forbidden)
	want(t, change(t, p, "domain"), plan.ActionDestroy, plan.Replace)
	want(t, change(t, p, "app.schedule.cleanup"), plan.ActionDestroy, plan.InPlace)

	if len(p.Phases) != 1 {
		t.Fatalf("phases = %+v, want one", p.Phases)
	}
	ph := p.Phases[0]
	if ph.Stage != plan.StageInfrastructure || ph.Backend != "opentofu" || len(ph.Changes) != len(p.Changes) {
		t.Errorf("phase = %+v", ph)
	}
}

// A first deploy that failed was never recorded, but it may have created a
// server. The destroy plan has to cover what the Recipe describes.
func TestDestroyWithNothingAppliedCoversTheRecipe(t *testing.T) {
	m := desired(t, example(t))
	p := plan.NewDestroy(plan.Input{Desired: m})
	if p.Removed == nil || len(p.Removed.Resources) != len(m.Resources) {
		t.Fatalf("removed = %+v", p.Removed)
	}
	if _, ok := p.Change("server"); !ok {
		t.Error("the server must be in the plan")
	}
}

// What was applied is what exists; the Recipe only adds what was never
// recorded, after it.
func TestDestroyPrefersTheAppliedModel(t *testing.T) {
	src := example(t)
	prev := desired(t, src)
	next := desired(t, src, `version = "8"`, `version = "7"`)
	prev.Resources = slices.DeleteFunc(prev.Resources, func(r model.Resource) bool { return r.ID == "app.schedule.cleanup" })

	p := plan.NewDestroy(plan.Input{Desired: next, Prev: &prev})
	redis, ok := p.Removed.Get("datastore.redis")
	if !ok || redis.Attrs["version"] != "8.x" {
		t.Errorf("redis = %+v, want the applied version 8", redis)
	}
	last := p.Removed.Resources[len(p.Removed.Resources)-1]
	if last.ID != "app.schedule.cleanup" {
		t.Errorf("the resource only the Recipe has comes last, got %s", last.ID)
	}
}

func TestDestroyPlanRoundTrips(t *testing.T) {
	m := desired(t, example(t))
	p := plan.NewDestroy(plan.Input{Desired: m, Prev: &m})
	b, err := p.Encode()
	if err != nil {
		t.Fatal(err)
	}
	back, err := plan.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	if !back.IsDestroy() {
		t.Error("the destroy mark is lost on decode")
	}
	b2, err := back.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b, b2) {
		t.Error("a destroy plan encodes differently after a round trip")
	}

	normal, err := plan.New(plan.Input{Desired: m}).Encode()
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(normal, []byte(`"removed"`)) {
		t.Error("a deploy plan must not carry a removed model")
	}
}
