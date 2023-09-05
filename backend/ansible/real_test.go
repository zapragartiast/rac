package ansible_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"radiant/rac/adapter"
	"radiant/rac/backend"
	"radiant/rac/backend/ansible"
	"radiant/rac/plan"
)

// These tests use a real ansible-playbook, without any remote host. CI and
// machines without Ansible skip them.
func requireAnsible(t *testing.T) string {
	t.Helper()
	bin, err := exec.LookPath("ansible-playbook")
	if err != nil {
		t.Skip("ansible-playbook not installed")
	}
	return bin
}

func workspace(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := ansible.WriteRoles(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ansible.cfg"), []byte(ansible.Config), 0o600); err != nil {
		t.Fatal(err)
	}
	inv, err := ansible.Inventory(ansible.Target{Host: "203.0.113.10", KeyPath: "/k", KnownHostsPath: "/kh"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "inventory.json"), inv, 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func runPlaybook(t *testing.T, bin, dir string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(context.Background(), bin, args...) //nolint:gosec // a test
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "ANSIBLE_CONFIG="+filepath.Join(dir, "ansible.cfg"), "ANSIBLE_NOCOLOR=1",
		"ANSIBLE_LOCALHOST_WARNING=False", "ANSIBLE_INVENTORY_UNPARSED_WARNING=False")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("ansible-playbook %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func TestPlaybooksPassSyntaxCheck(t *testing.T) {
	bin := requireAnsible(t)
	for _, path := range []string{"../../examples/webapp-production.rcp", "../../examples/webapp-container.rcp"} {
		m := modelOf(t, path)
		dir := workspace(t)
		for _, st := range []plan.Stage{plan.StageHostStack, plan.StageTLS, plan.StageApplication} {
			book, err := ansible.Playbook(st, m, adapter.Builtin())
			if err != nil {
				t.Fatal(err)
			}
			name := ansible.PlaybookName(st)
			if err := os.WriteFile(filepath.Join(dir, name), book, 0o600); err != nil {
				t.Fatal(err)
			}
			runPlaybook(t, bin, dir, name, "--syntax-check")
		}
	}
}

// TestRunnerRunsARealPlaybook runs the real runner against a no-op playbook.
func TestRunnerRunsARealPlaybook(t *testing.T) {
	bin := requireAnsible(t)
	dir := workspace(t)
	book := `[{"hosts": "localhost", "connection": "local", "gather_facts": false, "tasks": [
	  {"name": "Secrets arrive", "ansible.builtin.assert": {"that": ["rac_secrets.x == 'y'"]}}]}]`
	if err := os.WriteFile(filepath.Join(dir, "ok.yml"), []byte(book), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := ansible.WriteSecretsFile(map[string]any{"x": "y"})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Remove(file) }()
	r := ansible.Runner{Binary: bin, Exec: backend.SystemExec{}, Env: os.Environ()}
	if err := r.Run(context.Background(), dir, "ok.yml", file); err != nil {
		t.Fatal(err)
	}
}

// renderAppRole renders the application role's templates and its unit
// expressions with real Jinja on this machine.
func renderAppRole(t *testing.T, path string) map[string]string {
	t.Helper()
	bin := requireAnsible(t)
	m := modelOf(t, path)
	dir := workspace(t)
	book, err := ansible.Playbook(plan.StageApplication, m, adapter.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	var parsed []struct {
		Roles []struct {
			Vars map[string]any `yaml:"vars"`
		} `yaml:"roles"`
	}
	if err := yaml.Unmarshal(book, &parsed); err != nil || len(parsed) == 0 || len(parsed[0].Roles) == 0 {
		t.Fatalf("playbook: %v", err)
	}

	raw, err := adapter.RolesFS.ReadFile("roles/app/tasks/main.yml")
	if err != nil {
		t.Fatal(err)
	}
	var tasks []map[string]any
	if err := yaml.Unmarshal(raw, &tasks); err != nil {
		t.Fatal(err)
	}
	var setFact map[string]any
	for _, task := range tasks {
		if task["name"] == "Work out the desired units" {
			setFact = task
		}
	}
	if setFact == nil {
		t.Fatal("no set_fact task")
	}

	out := filepath.Join(dir, "out")
	if err := os.Mkdir(out, 0o700); err != nil {
		t.Fatal(err)
	}
	template := func(src, dest, loop string) map[string]any {
		task := map[string]any{"name": "Render " + src, "ansible.builtin.template": map[string]any{"src": src, "dest": filepath.Join(out, dest)}}
		if loop != "" {
			task["loop"] = loop
			task["ansible.builtin.template"] = map[string]any{"src": src, "dest": filepath.Join(out, "{{ item.name }}-"+dest)}
		}
		return task
	}
	check := []map[string]any{
		template("env.j2", "env", ""),
		template("process.service.j2", "process", "{{ rac_processes }}"),
		template("schedule.service.j2", "schedule-service", "{{ rac_schedules }}"),
		template("schedule.timer.j2", "timer", "{{ rac_schedules }}"),
		setFact,
		{"name": "Save the units", "ansible.builtin.copy": map[string]any{
			"dest":    filepath.Join(out, "units"),
			"content": "{{ (app_instances + app_timer_names) | join(',') }}",
		}},
	}
	checkYAML, err := json.Marshal(check)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "roles/app/tasks/check.yml"), checkYAML, 0o600); err != nil {
		t.Fatal(err)
	}
	vars := parsed[0].Roles[0].Vars
	vars["rac_secrets"] = map[string]any{"app_env": map[string]string{
		"PLAIN": "value", "TRICKY": `a"b\c$d'e`,
	}}
	// The vars keep their !unsafe tags, so the templates see what a deploy sees.
	tagged, err := ansible.UnsafeYAML(vars)
	if err != nil {
		t.Fatal(err)
	}
	play := `[{"hosts": "localhost", "connection": "local", "gather_facts": false, "vars": ` + string(tagged) + `,
	  "tasks": [{"name": "Check", "ansible.builtin.include_role": {"name": "app", "tasks_from": "check.yml"}}]}]`
	if err := os.WriteFile(filepath.Join(dir, "check.yml"), []byte(play), 0o600); err != nil {
		t.Fatal(err)
	}
	runPlaybook(t, bin, dir, "check.yml")

	files := map[string]string{}
	entries, err := os.ReadDir(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(out, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[e.Name()] = string(b)
	}
	return files
}

func TestAppTemplatesRenderForNode(t *testing.T) {
	f := renderAppRole(t, "../../examples/webapp-production.rcp")
	if want := "rac-app-web@1.service,rac-app-worker@1.service,rac-app-worker@2.service,rac-app-cleanup.timer"; f["units"] != want {
		t.Errorf("units = %q, want %q", f["units"], want)
	}
	for _, want := range []string{`PLAIN="value"`, `TRICKY="a\"b\\c$d'e"`} {
		if !strings.Contains(f["env"], want) {
			t.Errorf("env lacks %s:\n%s", want, f["env"])
		}
	}
	web := f["web-process"]
	for _, want := range []string{"Environment=PORT=3000", "User=rac-app", "ExecStart=/opt/rac/app/bin/web.sh", "WorkingDirectory=/opt/rac/app/current"} {
		if !strings.Contains(web, want) {
			t.Errorf("web unit lacks %q:\n%s", want, web)
		}
	}
	if !strings.Contains(f["cleanup-timer"], "OnCalendar=*-*-* 03:00:00") {
		t.Errorf("timer:\n%s", f["cleanup-timer"])
	}
}

func TestAppTemplatesRenderForContainer(t *testing.T) {
	f := renderAppRole(t, "../../examples/webapp-container.rcp")
	web := f["web-process"]
	for _, want := range []string{
		"--network host", "-e PORT", "-e DATABASE_URL", "-e REDIS_URL",
		"registry.example.com/company/app:1.4.2 app serve", "ExecStop=/usr/bin/docker stop rac-app-web-%i",
	} {
		if !strings.Contains(web, want) {
			t.Errorf("web unit lacks %q:\n%s", want, web)
		}
	}
	if strings.Contains(web, "User=") {
		t.Errorf("a container unit runs under Docker, not a user:\n%s", web)
	}
}

func renderTemplate(t *testing.T, role, src string, vars map[string]any) string {
	t.Helper()
	bin := requireAnsible(t)
	dir := workspace(t)
	dest := filepath.Join(dir, "rendered")
	tasks, err := json.Marshal([]map[string]any{{
		"name": "Render", "ansible.builtin.template": map[string]any{"src": src, "dest": dest},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "roles", role, "tasks", "check.yml"), tasks, 0o600); err != nil {
		t.Fatal(err)
	}
	play, err := json.Marshal([]map[string]any{{
		"hosts": "localhost", "connection": "local", "gather_facts": false, "vars": vars,
		"tasks": []map[string]any{{"name": "Check", "ansible.builtin.include_role": map[string]any{"name": role, "tasks_from": "check.yml"}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "check.yml"), play, 0o600); err != nil {
		t.Fatal(err)
	}
	runPlaybook(t, bin, dir, "check.yml")
	b, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestNginxSiteRendersWithAndWithoutTLS(t *testing.T) {
	vars := func(hasCert bool) map[string]any {
		return map[string]any{
			"nginx_server_name": "app.example.com", "nginx_upstream_port": 3000,
			"nginx_cert": map[string]any{"stat": map[string]any{"exists": hasCert}},
		}
	}
	plain := renderTemplate(t, "nginx", "site.conf.j2", vars(false))
	if strings.Contains(plain, "ssl_certificate") || !strings.Contains(plain, "proxy_pass http://127.0.0.1:3000;") {
		t.Errorf("plain site:\n%s", plain)
	}
	tls := renderTemplate(t, "nginx", "site.conf.j2", vars(true))
	for _, want := range []string{"return 301 https://", "listen 443 ssl;", "/etc/letsencrypt/live/app.example.com/fullchain.pem", "proxy_pass http://127.0.0.1:3000;"} {
		if !strings.Contains(tls, want) {
			t.Errorf("TLS site lacks %q:\n%s", want, tls)
		}
	}
}

func TestRedisConfigRendersPasswordOnlyWhenSet(t *testing.T) {
	without := renderTemplate(t, "redis", "rac.conf.j2", map[string]any{"rac_secrets": map[string]any{}})
	if strings.Contains(without, "requirepass") || !strings.Contains(without, "bind 127.0.0.1") {
		t.Errorf("config:\n%s", without)
	}
	with := renderTemplate(t, "redis", "rac.conf.j2", map[string]any{"rac_secrets": map[string]any{"redis_password": "pw"}})
	if !strings.Contains(with, "requirepass pw") {
		t.Errorf("config:\n%s", with)
	}
}

// The drift report depends on the default callback's format, so this reads it
// from the real program. The play only touches a temporary path, and in check
// mode it must not create it.
func TestCheckReadsRealOutput(t *testing.T) {
	bin := requireAnsible(t)
	dir := workspace(t)
	target := filepath.Join(t.TempDir(), "would-exist")
	book := "- hosts: localhost\n  connection: local\n  gather_facts: false\n  tasks:\n" +
		"    - name: Unchanged\n      ansible.builtin.command: /usr/bin/true\n      changed_when: false\n" +
		"    - name: Would write the file\n      ansible.builtin.copy:\n        dest: " + target + "\n        content: x\n"
	if err := os.WriteFile(filepath.Join(dir, "check.yml"), []byte(book), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := ansible.WriteSecretsFile(map[string]any{"unused": "value"})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Remove(file) }()

	r := ansible.Runner{Binary: bin, Exec: backend.SystemExec{}, Env: append(os.Environ(), "ANSIBLE_LOCALHOST_WARNING=False")}
	tasks, err := r.Check(context.Background(), dir, "check.yml", file)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(tasks, ",") != "Would write the file" {
		t.Errorf("tasks = %q", tasks)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Error("check mode must not write")
	}
}
