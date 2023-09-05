package ansible_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"radiant/rac/adapter"
	"radiant/rac/backend/ansible"
	"radiant/rac/model"
	"radiant/rac/plan"
)

// tricky holds what a string must survive: Jinja, quoting, escapes, and
// characters PyYAML refuses when they are written raw.
const tricky = "é 😀 \x7f \u0085 \u202e\n\t\"'\\ {{ x }} {% y %} {# z #} ${a} %{b} !unsafe : # - [ ] { }"

func TestUnsafeYAMLRoundTrips(t *testing.T) {
	in := map[string]any{
		"string": tricky, "empty": "", "number": 3000, "yes": true, "nothing": nil,
		"list": []string{tricky}, "nested": map[string]any{"deep": []map[string]any{{"k": tricky}}},
		"no entries": map[string]any{}, "no items": []string{}, tricky: "a key",
	}
	raw, err := ansible.UnsafeYAML(in)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	if strings.Contains(s, `"string": "`) || strings.Contains(s, `"k": "`) {
		t.Errorf("a string has no tag:\n%s", s)
	}
	for _, r := range s {
		if r > 0x7e || (r < 0x20 && r != '\n') {
			t.Fatalf("raw %U in:\n%s", r, s)
		}
	}
	var got map[string]any
	if err := yaml.Unmarshal(raw, &got); err != nil {
		t.Fatalf("%v\n%s", err, s)
	}
	if got["string"] != tricky || got[tricky] != "a key" || got["number"] != 3000 || got["yes"] != true || got["nothing"] != nil {
		t.Errorf("got %#v", got)
	}
	if got["list"].([]any)[0] != tricky { //nolint:forcetypeassert // a failed assertion fails the test
		t.Errorf("list = %#v", got["list"])
	}
}

func TestPlaybookLeavesItsOwnFieldsUntagged(t *testing.T) {
	book, err := ansible.Playbook(plan.StageApplication, modelOf(t, "../../examples/webapp-production.rcp"), adapter.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	s := string(book)
	for _, want := range []string{`"hosts": "all"`, `"role": "app"`, `"name": "Application"`, `"rac_app": !unsafe "app"`, `"command": !unsafe "node dist/server.js"`, `"port": 3000`} {
		if !strings.Contains(s, want) {
			t.Errorf("no %s in:\n%s", want, s)
		}
	}
}

func TestSecretsFileIsTaggedAndPrivate(t *testing.T) {
	file, err := ansible.WriteSecretsFile(map[string]any{"password": tricky})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Remove(file) }()
	info, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v", info.Mode().Perm())
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"password": !unsafe "`) || !strings.Contains(string(raw), `"rac_secrets": {`) {
		t.Errorf("got:\n%s", raw)
	}
}

// probeRole does with its values what the shipped roles do: it writes them into
// a wrapper, passes them to a shell, renders them in a template, and sets a fact
// from them. It replaces the app role, whose real tasks need apt and systemd.
func probeRole(out string) string {
	task := func(name, body string) string { return "- name: " + name + "\n" + body + "\n" }
	return "---\n" +
		task("Wrapper", "  ansible.builtin.copy:\n    dest: "+out+"/wrapper-{{ ansible_loop.index }}\n    content: \"exec {{ item.command }}\"\n  loop: \"{{ rac_processes }}\"\n  loop_control:\n    extended: true") +
		task("Shell", "  ansible.builtin.shell: \"printf %s {{ rac_ref | quote }} > "+out+"/shell\"") +
		task("Argv", "  ansible.builtin.command:\n    argv: [cp, /dev/null, \"{{ out_dir }}/argv-{{ rac_app_mode }}\"]") +
		task("Fact", "  ansible.builtin.set_fact:\n    probe_fact: \"prefix {{ rac_repository | quote }}\"") +
		task("Use the fact", "  ansible.builtin.copy:\n    dest: "+out+"/fact\n    content: \"{{ probe_fact }}\"") +
		task("Template", "  ansible.builtin.template:\n    src: probe.j2\n    dest: "+out+"/template") +
		task("Secret", "  ansible.builtin.copy:\n    dest: "+out+"/secret\n    content: \"{{ rac_secrets.password }}\"") +
		task("Exact", "  ansible.builtin.copy:\n    dest: "+out+"/exact\n    content: \"{{ rac_secrets.tricky }}\"") +
		task("Keys", "  ansible.builtin.copy:\n    dest: "+out+"/keys\n    content: \"{{ rac_secrets.app_env | dict2items | map(attribute='key') | join(',') }}\"")
}

// TestRecipeValuesAreNeverTemplated runs the real Playbook and secrets file
// through a real ansible-playbook. The model is edited directly, as an edited
// plan.json would be, since validate now refuses these values.
func TestRecipeValuesAreNeverTemplated(t *testing.T) {
	bin := requireAnsible(t)
	dir := workspace(t)
	out := filepath.Join(dir, "out")
	if err := os.Mkdir(out, 0o700); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(dir, "MARKER")
	attack := "{{ lookup('pipe', 'touch " + marker + "') }}"

	m := modelOf(t, "../../examples/webapp-production.rcp")
	for i := range m.Resources {
		r := &m.Resources[i]
		switch {
		case r.ID == "app":
			r.Attrs["repository"], r.Attrs["ref"] = attack, attack
			r.Attrs["release.commands"], r.Attrs["build.commands"] = "", ""
		case r.Kind == model.KindProcess || r.Kind == model.KindSchedule:
			r.Attrs["command"] = attack
		}
	}
	book, err := ansible.Playbook(plan.StageApplication, m, adapter.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	// Only the facts differ from what a deploy runs; gathering them takes a minute.
	book = bytes.Replace(book, []byte(`"gather_facts": true`), []byte(`"gather_facts": false`), 1)
	if err := os.WriteFile(filepath.Join(dir, "book.yml"), book, 0o600); err != nil {
		t.Fatal(err)
	}

	roleDir := filepath.Join(dir, "roles", "app")
	if err := os.WriteFile(filepath.Join(roleDir, "tasks", "main.yml"), []byte(probeRole(out)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(roleDir, "templates", "probe.j2"),
		[]byte("ExecStart=/bin/sh -c {{ rac_ref | replace('%', '%%') | quote }}\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	secrets, err := ansible.WriteSecretsFile(map[string]any{
		"password": attack, "tricky": tricky, "app_env": map[string]string{attack: "value"},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Remove(secrets) }()

	base := []string{"book.yml", "-i", "localhost,", "-c", "local", "-e", "@" + secrets, "-e", "out_dir=" + out}

	// --check is what rcp reconcile --check runs, so it must be just as safe.
	runPlaybook(t, bin, dir, append(base, "--check")...)
	if _, err := os.Stat(marker); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a value ran on the control machine under --check: %v", err)
	}

	runPlaybook(t, bin, dir, base...)
	if _, err := os.Stat(marker); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a value ran on the control machine: %v", err)
	}
	for file, want := range map[string]string{
		"wrapper-1": "exec " + attack,
		"shell":     attack,
		"fact":      "prefix '" + strings.ReplaceAll(attack, "'", `'"'"'`) + "'",
		"secret":    attack,
		"exact":     tricky,
		"keys":      attack,
	} {
		got, err := os.ReadFile(filepath.Join(out, file))
		if err != nil {
			t.Errorf("%s: %v", file, err)
			continue
		}
		if string(got) != want {
			t.Errorf("%s = %q, want %q", file, got, want)
		}
	}
	rendered, err := os.ReadFile(filepath.Join(out, "template"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rendered), "{{ lookup(") {
		t.Errorf("template = %q", rendered)
	}
}

// TestTheAttackWorksWithoutTheTag shows the test above can fail: the same value,
// plain, runs on the control machine even under --check.
func TestTheAttackWorksWithoutTheTag(t *testing.T) {
	bin := requireAnsible(t)
	dir := workspace(t)
	marker := filepath.Join(dir, "MARKER")
	play, err := json.Marshal([]map[string]any{{
		"hosts": "localhost", "connection": "local", "gather_facts": false,
		"vars":  map[string]any{"value": "{{ lookup('pipe', 'touch " + marker + "') }}"},
		"tasks": []map[string]any{{"name": "Use it", "ansible.builtin.debug": map[string]any{"msg": "{{ value }}"}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "plain.yml"), play, 0o600); err != nil {
		t.Fatal(err)
	}
	runPlaybook(t, bin, dir, "plain.yml", "-i", "localhost,", "--check")
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("the plain value did not run, so TestRecipeValuesAreNeverTemplated proves nothing: %v", err)
	}
}
