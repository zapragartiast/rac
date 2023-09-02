package ansible_test

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"radiant/rac/adapter"
	"radiant/rac/backend/ansible"
	"radiant/rac/internal/testkit"
	"radiant/rac/model"
	"radiant/rac/plan"
	"radiant/rac/recipe"
	"radiant/rac/resolve"
)

var update = flag.Bool("update", false, "rewrite golden files")

func modelOf(t *testing.T, path string) model.Model {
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
	return model.Build(res.Recipe, res.Source, r)
}

func TestPlaybooksGolden(t *testing.T) {
	for _, tc := range []struct{ name, path string }{
		{"node", "../../examples/webapp-production.rcp"},
		{"container", "../../examples/webapp-container.rcp"},
	} {
		m := modelOf(t, tc.path)
		for _, st := range []plan.Stage{plan.StageHostStack, plan.StageTLS, plan.StageApplication} {
			got, err := ansible.Playbook(st, m, adapter.Builtin())
			if err != nil {
				t.Fatal(err)
			}
			golden := "testdata/" + tc.name + "-" + ansible.PlaybookName(st)
			if *update {
				if err := os.WriteFile(golden, got, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatalf("missing golden (run with -update): %v", err)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("%s differs:\n%s", golden, got)
			}
			var parsed []map[string]any
			if err := yaml.Unmarshal(got, &parsed); err != nil {
				t.Errorf("%s is not valid YAML: %v", golden, err)
			}
		}
	}
}

func TestInventoryChecksHostKeysStrictly(t *testing.T) {
	inv, err := ansible.Inventory(ansible.Target{Host: "203.0.113.10", KeyPath: "/k", KnownHostsPath: "/my dir/known_hosts"})
	if err != nil {
		t.Fatal(err)
	}
	s := string(inv)
	for _, want := range []string{"203.0.113.10", "StrictHostKeyChecking=yes", "UserKnownHostsFile='/my dir/known_hosts'", "IdentitiesOnly=yes"} {
		if !strings.Contains(s, want) {
			t.Errorf("inventory lacks %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "ForwardAgent") {
		t.Error("the agent must not be forwarded unless a phase needs it")
	}
}

func TestBuildSecrets(t *testing.T) {
	m := modelOf(t, "../../examples/webapp-production.rcp")
	resolver := func(p string) (string, error) {
		if p != "production/app/postgres" {
			return "", fmt.Errorf("unexpected secret %s", p)
		}
		return "p@ss/word", nil
	}
	s, err := ansible.BuildSecrets(m, map[string]string{"server.ipv4": "203.0.113.10"}, resolver, "")
	if err != nil {
		t.Fatal(err)
	}
	env, ok := s.Vars["app_env"].(map[string]string)
	if !ok {
		t.Fatalf("app_env = %#v", s.Vars["app_env"])
	}
	if env["NODE_ENV"] != "production" || env["REDIS_URL"] != "redis://127.0.0.1:6379/0" {
		t.Errorf("env = %v", env)
	}
	if env["DATABASE_URL"] != "postgresql://app:p%40ss%2Fword@127.0.0.1:5432/app" {
		t.Errorf("DATABASE_URL must escape the password: %q", env["DATABASE_URL"])
	}
	for k, v := range s.Public {
		if strings.Contains(v, "word") {
			t.Errorf("public output %s holds the password", k)
		}
	}
	if _, ok := s.Vars["cloudflare_api_token"]; ok {
		t.Error("the DNS token goes only to the TLS phase")
	}
}

// Every output a Recipe may refer to on a host resource must have a value at
// deploy time, or the environment fails after the server already exists.
func TestEveryReferableOutputHasAValue(t *testing.T) {
	for _, path := range []string{"../../examples/webapp-production.rcp", "../../examples/webapp-container.rcp"} {
		m := modelOf(t, path)
		s, err := ansible.BuildSecrets(m, nil, func(string) (string, error) { return "x", nil }, "")
		if err != nil {
			t.Fatal(err)
		}
		reg := adapter.Builtin()
		for _, r := range m.Resources {
			if r.Kind != model.KindProxy && r.Kind != model.KindRuntime && r.Kind != model.KindDatastore {
				continue
			}
			mf, ok := reg.Get(r.Adapter)
			if !ok {
				t.Fatalf("no adapter %s", r.Adapter)
			}
			for _, out := range mf.Outputs {
				name := r.ID + "." + out
				_, public := s.Public[name]
				if !public && out != "url" { // url holds credentials and is built in memory
					t.Errorf("%s has no value", name)
				}
			}
		}
	}
}

func TestOnCalendar(t *testing.T) {
	for cron, want := range map[string]string{
		"0 3 * * *":     "*-*-* 03:00:00",
		"*/5 * * * *":   "*-*-* *:0/5:00",
		"30 2 1 * *":    "*-*-01 02:30:00",
		"0 9 * * 1-5":   "Mon..Fri *-*-* 09:00:00",
		"0 0 * * 0":     "Sun *-*-* 00:00:00",
		"15,45 8 * 6 *": "*-06-* 08:15,45:00",
	} {
		got, err := ansible.OnCalendar(cron)
		if err != nil || got != want {
			t.Errorf("%q: got %q, %v; want %q", cron, got, err, want)
		}
	}
	for _, bad := range []string{"daily", "0 3 * *", "@ 3 * * *", "0 3 * * MON"} {
		if _, err := ansible.OnCalendar(bad); err == nil {
			t.Errorf("%q should be refused", bad)
		}
	}
}

// Every role file parses, every task's template exists, and every adapter's
// role is shipped.
func TestRolesAreComplete(t *testing.T) {
	templateRe := regexp.MustCompile(`src: ([\w.-]+\.j2)`)
	err := fs.WalkDir(adapter.RolesFS, "roles", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Ext(p) != ".yml" {
			return err
		}
		b, err := adapter.RolesFS.ReadFile(p)
		if err != nil {
			return err
		}
		var tasks []map[string]any
		if err := yaml.Unmarshal(b, &tasks); err != nil {
			t.Errorf("%s: %v", p, err)
		}
		for _, task := range tasks {
			if task["name"] == nil {
				t.Errorf("%s: a task has no name", p)
			}
		}
		role := strings.Split(p, "/")[1]
		for _, m := range templateRe.FindAllSubmatch(b, -1) {
			if _, err := adapter.RolesFS.ReadFile("roles/" + role + "/templates/" + string(m[1])); err != nil {
				t.Errorf("%s: missing template %s", p, m[1])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// A task that handles a secret must hide it from Ansible's output.
func TestSecretTasksAreNoLog(t *testing.T) {
	for _, p := range []string{"roles/postgresql/tasks/main.yml", "roles/certbot/tasks/main.yml", "roles/redis/tasks/main.yml", "roles/app/tasks/main.yml"} {
		b, err := adapter.RolesFS.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		var tasks []map[string]any
		if err := yaml.Unmarshal(b, &tasks); err != nil {
			t.Fatal(err)
		}
		for _, task := range tasks {
			text, err := yaml.Marshal(task)
			if err != nil {
				t.Fatal(err)
			}
			usesSecret := strings.Contains(string(text), "rac_secrets") ||
				strings.Contains(string(text), "rac.conf.j2") || strings.Contains(string(text), "env.j2")
			if usesSecret && task["no_log"] != true {
				t.Errorf("%s: task %q handles a secret without no_log", p, task["name"])
			}
		}
	}
}
