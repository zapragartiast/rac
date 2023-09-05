package tofu_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"radiant/rac/adapter"
	"radiant/rac/backend/tofu"
	"radiant/rac/internal/testkit"
	"radiant/rac/model"
	"radiant/rac/recipe"
	"radiant/rac/resolve"
)

var servers = []struct {
	provider string
	attrs    map[string]string
	env      []string
	// root says a cloud-init config has to allow root login.
	root bool
	// firewall is what must open the proxy's ports; "" if the provider has
	// none by default.
	firewall string
	ipv6     bool
}{
	{provider: "digitalocean", attrs: map[string]string{"size": "4cpu-8gb", "location": "sgp1"}, env: []string{"DIGITALOCEAN_TOKEN"}, ipv6: true},
	{provider: "linode", attrs: map[string]string{"size": "4cpu-8gb", "location": "ap-south"}, env: []string{"LINODE_TOKEN"}, ipv6: true},
	{provider: "vultr", attrs: map[string]string{"size": "4cpu-8gb", "location": "sgp"}, env: []string{"VULTR_API_KEY"}, ipv6: true},
	{provider: "gcp", attrs: map[string]string{"size": "4cpu-8gb", "location": "asia-southeast1-b"}, env: []string{"GOOGLE_PROJECT"}, root: true, firewall: "google_compute_firewall"},
	{provider: "aws", attrs: map[string]string{"size": "4cpu-8gb", "location": "ap-southeast-1"}, root: true, firewall: "aws_security_group"},
	{
		provider: "contabo", attrs: map[string]string{"type": "V45", "location": "SIN", "image": "00000000-0000-0000-0000-000000000000"},
		env: []string{"CNTB_OAUTH2_CLIENT_ID", "CNTB_OAUTH2_CLIENT_SECRET", "CNTB_OAUTH2_PASS", "CNTB_OAUTH2_USER"},
	},
	{provider: "upcloud", attrs: map[string]string{"size": "4cpu-8gb", "location": "sg-sin1"}, root: true},
	{provider: "exoscale", attrs: map[string]string{"size": "4cpu-8gb", "location": "ch-gva-2"}, env: []string{"EXOSCALE_API_KEY", "EXOSCALE_API_SECRET"}, root: true, firewall: "exoscale_security_group_rule"},
}

func serverResource(provider string, attrs map[string]string) model.Resource {
	all := map[string]string{"provider": provider, "os.name": "ubuntu", "os.version": "24.04"}
	for k, v := range attrs {
		all[k] = v
	}
	return model.Resource{ID: "server", Kind: model.KindServer, Adapter: provider + "-server", Backend: "opentofu", Attrs: all}
}

func TestEveryServerAdapterRenders(t *testing.T) {
	for _, s := range servers {
		t.Run(s.provider, func(t *testing.T) {
			// A DNS record follows, as in a real Recipe: it needs server.ipv4.
			dns := model.Resource{ID: "domain", Kind: model.KindDomain, Adapter: "cloudflare-dns", Backend: "opentofu",
				Attrs: map[string]string{"hostname": "app.example.com", "zone": "example.com", "provider": "cloudflare"}}
			ws, err := tofu.Render([]model.Resource{serverResource(s.provider, s.attrs), dns},
				tofu.Inputs{Recipe: "webapp", DeployKey: deployKey})
			if err != nil {
				t.Fatal(err)
			}
			golden := filepath.Join("testdata", "servers", s.provider+".main.tf.json")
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

			var doc struct {
				Resource map[string]map[string]any `json:"resource"`
			}
			if err := json.Unmarshal(ws.JSON, &doc); err != nil {
				t.Fatal(err)
			}
			// The delete guardrail stops anything without an owner, so a
			// resource missing here would break the first replace.
			for typ, named := range doc.Resource {
				for name := range named {
					if _, ok := ws.Owners[typ+"."+name]; !ok {
						t.Errorf("%s.%s has no owner", typ, name)
					}
				}
			}
			if ws.Outputs["server_ipv4"] != "server.ipv4" || ws.Outputs["server_id"] != "server.id" {
				t.Errorf("outputs = %v", ws.Outputs)
			}
			if _, has := ws.Outputs["server_ipv6"]; has != s.ipv6 {
				t.Errorf("ipv6 output = %v, want %v", has, s.ipv6)
			}
			wantEnv := append(slices.Clone(s.env), "CLOUDFLARE_API_TOKEN")
			slices.Sort(wantEnv)
			if !slices.Equal(ws.Env, wantEnv) {
				t.Errorf("env = %v, want %v", ws.Env, wantEnv)
			}
			text := string(ws.JSON)
			if !strings.Contains(text, "AAAAC3NzaC1lZDI1NTE5AAAAITestKeyOnly") {
				t.Error("the deploy key is not installed")
			}
			if got := strings.Contains(text, "PermitRootLogin prohibit-password"); got != s.root {
				t.Errorf("root cloud-config = %v, want %v", got, s.root)
			}
			if s.firewall != "" {
				if _, ok := doc.Resource[s.firewall]; !ok {
					t.Errorf("no %s, so the proxy would be unreachable", s.firewall)
				}
				for _, port := range []string{"22", "80", "443"} {
					if !strings.Contains(text, port) {
						t.Errorf("port %s is not opened", port)
					}
				}
			}
		})
	}
}

// Every adapter whose image is looked up must not replace a running server
// when the provider publishes a newer one.
func TestLookedUpImagesCannotReplaceAServer(t *testing.T) {
	for provider, field := range map[string]string{
		"aws": `"ami"`, "gcp": `initialize_params[0].image`, "exoscale": `"template_id"`,
	} {
		for _, s := range servers {
			if s.provider != provider {
				continue
			}
			ws, err := tofu.Render([]model.Resource{serverResource(provider, s.attrs)}, tofu.Inputs{Recipe: "webapp", DeployKey: deployKey})
			if err != nil {
				t.Fatal(err)
			}
			i := strings.Index(string(ws.JSON), "ignore_changes")
			if i < 0 || !strings.Contains(string(ws.JSON)[i:], field) {
				t.Errorf("%s does not ignore %s", provider, field)
			}
		}
	}
}

func TestAWSRegionIsInTheProviderBlock(t *testing.T) {
	ws, err := tofu.Render([]model.Resource{serverResource("aws", map[string]string{"size": "2cpu-4gb", "location": "eu-west-1"})},
		tofu.Inputs{Recipe: "webapp", DeployKey: deployKey})
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Provider map[string]map[string]string `json:"provider"`
	}
	if err := json.Unmarshal(ws.JSON, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Provider["aws"]["region"] != "eu-west-1" {
		t.Errorf("provider = %v", doc.Provider)
	}
}

func TestServerAdapterRefusals(t *testing.T) {
	for _, tc := range []struct {
		name, provider string
		attrs          map[string]string
		want           string
	}{
		{"no location", "aws", map[string]string{"size": "2cpu-4gb"}, "needs location"},
		{"unknown size", "digitalocean", map[string]string{"size": "64cpu-256gb", "location": "sgp1"}, "set type"},
		{"no sizes at Contabo", "contabo", map[string]string{"size": "2cpu-4gb", "location": "EU", "image": "x"}, "set type"},
		{"Contabo needs an image", "contabo", map[string]string{"type": "V45", "location": "EU"}, "cntb get images"},
		{"image elsewhere is not ignored", "vultr", map[string]string{"size": "2cpu-4gb", "location": "sgp", "image": "x"}, "remove image"},
		{"image at Hetzner is not ignored", "hetzner", map[string]string{"size": "2cpu-4gb", "image": "x"}, "remove image"},
		{"region is not a zone at Google", "gcp", map[string]string{"size": "2cpu-4gb", "location": "europe"}, "not a Google Cloud zone"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tofu.Render([]model.Resource{serverResource(tc.provider, tc.attrs)}, tofu.Inputs{Recipe: "webapp", DeployKey: deployKey})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got %v, want %q", err, tc.want)
			}
		})
	}
}

// Each provider resolves from a Recipe, into a lock pinned to its own source.
func TestEveryProviderResolves(t *testing.T) {
	src, err := os.ReadFile("../../examples/webapp-production.rcp")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range servers {
		t.Run(s.provider, func(t *testing.T) {
			edited := strings.Replace(string(src), `provider = "hetzner"`, `provider = "`+s.provider+`"`, 1)
			path := filepath.Join(t.TempDir(), "recipe.rcp")
			if err := os.WriteFile(path, []byte(edited), 0o600); err != nil {
				t.Fatal(err)
			}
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
			m := model.Build(res.Recipe, res.Source, r)
			server, ok := m.Get("server")
			if !ok || server.Adapter != s.provider+"-server" {
				t.Errorf("server = %+v", server)
			}
		})
	}
}

// This downloads every provider, so it runs only when asked. It is the one
// check that the adapters match the real provider schemas.
func TestProvidersValidate(t *testing.T) {
	if os.Getenv("RAC_TOFU_VALIDATE") == "" {
		t.Skip("set RAC_TOFU_VALIDATE=1 to download the providers and validate")
	}
	bin, err := exec.LookPath("tofu")
	if err != nil {
		t.Skip("tofu is not installed")
	}
	files := map[string]string{"hetzner": filepath.Join("testdata", "webapp-production.main.tf.json")}
	for _, s := range servers {
		files[s.provider] = filepath.Join("testdata", "servers", s.provider+".main.tf.json")
	}
	for provider, file := range files {
		t.Run(provider, func(t *testing.T) {
			raw, err := os.ReadFile(file) //nolint:gosec // a test's own golden file
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "main.tf.json"), raw, 0o600); err != nil {
				t.Fatal(err)
			}
			for _, args := range [][]string{{"init", "-input=false", "-no-color"}, {"validate", "-no-color"}} {
				cmd := exec.CommandContext(context.Background(), bin, args...) //nolint:gosec // a test
				cmd.Dir = dir
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("tofu %s: %v\n%s", args[0], err, out)
				}
			}
		})
	}
}
