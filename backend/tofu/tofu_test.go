package tofu_test

import (
	"bytes"
	"context"
	"flag"
	"os"
	"strings"
	"testing"

	"radiant/rac/adapter"
	"radiant/rac/backend/tofu"
	"radiant/rac/internal/testkit"
	"radiant/rac/model"
	"radiant/rac/plan"
	"radiant/rac/recipe"
	"radiant/rac/resolve"
)

var update = flag.Bool("update", false, "rewrite golden files")

const deployKey = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAITestKeyOnly rac deploy key"

func infraResources(t *testing.T, path string) []model.Resource {
	t.Helper()
	res, diags := recipe.Load(path)
	if diags.HasErrors() || res.Recipe == nil {
		t.Fatal(diags.Error())
	}
	r, diags := resolve.Resolve(context.Background(), res.Recipe, res.Source, nil, resolve.Options{
		Registry: adapter.Builtin(), Detector: testkit.Detector{"opentofu": "1.10.6", "ansible": "2.18.3"},
	})
	if diags.HasErrors() || r == nil {
		t.Fatal(diags.Error())
	}
	var out []model.Resource
	for _, x := range model.Build(res.Recipe, res.Source, r).Resources {
		if plan.StageOf(x.Kind) == plan.StageInfrastructure {
			out = append(out, x)
		}
	}
	return out
}

func TestRenderGolden(t *testing.T) {
	ws, err := tofu.Render(infraResources(t, "../../examples/webapp-production.rcp"),
		tofu.Inputs{Recipe: "webapp-production", DeployKey: deployKey})
	if err != nil {
		t.Fatal(err)
	}
	const golden = "testdata/webapp-production.main.tf.json"
	if *update {
		if err := os.WriteFile(golden, ws.JSON, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("missing golden (run with -update): %v", err)
	}
	if !bytes.Equal(ws.JSON, want) {
		t.Errorf("main.tf.json differs from %s:\n%s", golden, ws.JSON)
	}
	if strings.Join(ws.Env, ",") != "CLOUDFLARE_API_TOKEN,HCLOUD_TOKEN" {
		t.Errorf("env = %v", ws.Env)
	}
	if ws.Owners["hcloud_server.server"] != "server" || ws.Owners["cloudflare_dns_record.domain"] != "domain" {
		t.Errorf("owners = %v", ws.Owners)
	}
	if ws.Outputs["server_ipv4"] != "server.ipv4" {
		t.Errorf("outputs = %v", ws.Outputs)
	}
}

func TestRenderUnknownSize(t *testing.T) {
	rs := infraResources(t, "../../examples/webapp-production.rcp")
	if len(rs) == 0 {
		t.Fatal("no infrastructure resources")
	}
	rs[0].Attrs = map[string]string{"size": "64cpu-256gb", "os.name": "ubuntu", "os.version": "24.04"}
	if _, err := tofu.Render(rs, tofu.Inputs{Recipe: "x", DeployKey: deployKey}); err == nil ||
		!strings.Contains(err.Error(), "set type") {
		t.Errorf("expected a hint to set type, got %v", err)
	}
}

func TestCheckDeletes(t *testing.T) {
	owners := map[string]string{"hcloud_server.server": "server", "hcloud_ssh_key.rac_deploy": "server",
		"cloudflare_dns_record.domain": "domain"}
	changes := []tofu.ResourceChange{
		{Address: "hcloud_server.server", Actions: []string{"delete", "create"}},
		{Address: "cloudflare_dns_record.domain", Actions: []string{"update"}},
	}
	if err := tofu.CheckDeletes(changes, owners, map[string]bool{}); err == nil ||
		!strings.Contains(err.Error(), "hcloud_server.server (delete, create), part of server") {
		t.Errorf("unapproved replace must be stopped, got %v", err)
	}
	if err := tofu.CheckDeletes(changes, owners, map[string]bool{"server": true}); err != nil {
		t.Errorf("approved replace should pass: %v", err)
	}
	stray := []tofu.ResourceChange{{Address: "hcloud_volume.data[0]", Actions: []string{"delete"}}}
	if err := tofu.CheckDeletes(stray, owners, map[string]bool{"server": true}); err == nil {
		t.Error("deleting something no RaC resource owns must be stopped")
	}
}

func TestRunnerParsesShowAndOutputs(t *testing.T) {
	fake := &testkit.Tofu{Responses: map[string]testkit.Response{
		"plan":   {Code: 2},
		"show":   {Stdout: testkit.CreateAll},
		"output": {Stdout: testkit.Outputs},
	}}
	r := tofu.Runner{Binary: "tofu", Exec: fake}
	ctx := context.Background()
	changed, err := r.Plan(ctx, ".")
	if err != nil || !changed {
		t.Fatalf("plan: %v %v", changed, err)
	}
	rc, err := r.Show(ctx, ".")
	if err != nil || len(rc) != 3 || rc[1].Address != "hcloud_server.server" {
		t.Fatalf("show: %+v %v", rc, err)
	}
	out, err := r.Outputs(ctx, ".")
	if err != nil || string(out["server_ipv4"].Value) != `"203.0.113.10"` {
		t.Fatalf("outputs: %v %v", out, err)
	}

	failing := tofu.Runner{Binary: "tofu", Exec: &testkit.Tofu{Responses: map[string]testkit.Response{
		"plan": {Code: 1, Stderr: "Error: invalid token"},
	}}}
	if _, err := failing.Plan(ctx, "."); err == nil || !strings.Contains(err.Error(), "invalid token") {
		t.Errorf("plan failure should carry stderr, got %v", err)
	}
}
