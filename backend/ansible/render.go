// Package ansible renders the host workspace (inventory, playbooks, roles)
// and drives ansible-playbook. Adapters build data structures instead of
// templating text, and every value from a Recipe or a secret is tagged !unsafe
// so Ansible never treats it as a template.
package ansible

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"radiant/rac/adapter"
	"radiant/rac/model"
	"radiant/rac/plan"
	"radiant/rac/recipe"
)

// Root is where applications live on a host.
const Root = "/opt/rac"

// Config is the workspace's ansible.cfg.
const Config = `[defaults]
inventory = inventory.json
roles_path = roles
host_key_checking = True
retry_files_enabled = False
interpreter_python = auto_silent

[ssh_connection]
pipelining = True
`

func marshal(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Target is the host a workspace configures.
type Target struct {
	Host           string
	KeyPath        string
	KnownHostsPath string
	// ForwardAgent lets the host fetch a private repository with the
	// operator's SSH agent; the deploy key is never copied to the host.
	ForwardAgent bool
}

// Inventory renders inventory.json. Host keys are checked strictly against
// the known_hosts file written from the key pinned in Wait for host.
func Inventory(t Target) ([]byte, error) {
	args := []string{
		"-o UserKnownHostsFile=" + quote(t.KnownHostsPath),
		"-o StrictHostKeyChecking=yes",
		"-o IdentitiesOnly=yes",
	}
	if t.ForwardAgent {
		args = append(args, "-o ForwardAgent=yes")
	}
	return marshal(map[string]any{"all": map[string]any{"hosts": map[string]any{
		t.Host: map[string]any{
			"ansible_user":                 "root",
			"ansible_ssh_private_key_file": t.KeyPath,
			"ansible_ssh_common_args":      strings.Join(args, " "),
		},
	}}})
}

func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// PlaybookName returns the playbook file of a stage.
func PlaybookName(s plan.Stage) string {
	return strings.ReplaceAll(strings.ToLower(s.String()), " ", "-") + ".yml"
}

// Playbook renders the playbook of one stage from the desired model. It holds
// no secret values: roles read those from rac_secrets, passed in a temporary
// file for the duration of the phase.
func Playbook(s plan.Stage, m model.Model, reg *adapter.Registry) ([]byte, error) {
	roles := []any{}
	for _, r := range m.Resources {
		if plan.StageOf(r.Kind) != s || r.Kind == model.KindProcess || r.Kind == model.KindSchedule {
			continue
		}
		manifest, ok := reg.Get(r.Adapter)
		if !ok || manifest.Role == "" {
			return nil, fmt.Errorf("adapter %s has no Ansible role", r.Adapter)
		}
		vars, err := roleVars(r, m)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", r.ID, err)
		}
		entry := map[string]any{"role": manifest.Role}
		if len(vars) > 0 {
			entry["vars"] = unsafeData{vars}
		}
		roles = append(roles, entry)
	}
	return renderYAML([]any{map[string]any{
		"name":             s.String(),
		"hosts":            "all",
		"gather_facts":     true,
		"any_errors_fatal": true,
		"roles":            roles,
	}})
}

// sqlName derives a safe SQL and system name from an application label.
func sqlName(label string) string { return strings.ReplaceAll(label, "-", "_") }

func appName(m model.Model) string {
	if r, ok := m.Get("app"); ok && r.Attrs["name"] != "" {
		return r.Attrs["name"]
	}
	return "app"
}

func series(resolved string) string { return strings.TrimSuffix(resolved, ".x") }

func roleVars(r model.Resource, m model.Model) (map[string]any, error) {
	switch r.Adapter {
	case "nginx-ubuntu":
		return nginxVars(m), nil
	case "node-ubuntu":
		return map[string]any{"node_series": series(r.Attrs["version"])}, nil
	case "docker-ubuntu":
		return nil, nil
	case "postgresql-pgdg":
		var exts []string
		if v := r.Attrs["extensions"]; v != "" {
			if err := json.Unmarshal([]byte(v), &exts); err != nil {
				return nil, err
			}
		}
		packages, extensions := []string{}, []string{}
		for _, e := range exts {
			if e == "pgvector" {
				packages = append(packages, "postgresql-"+series(r.Attrs["version"])+"-pgvector")
				extensions = append(extensions, "vector")
			}
		}
		name := sqlName(appName(m))
		return map[string]any{
			"pg_series": series(r.Attrs["version"]), "pg_packages": packages, "pg_extensions": extensions,
			"pg_user": name, "pg_database": name,
		}, nil
	case "redis-ubuntu":
		return map[string]any{"redis_series": series(r.Attrs["version"])}, nil
	case "certbot-cloudflare":
		vars := map[string]any{"tls_hostname": r.Attrs["hostname"]}
		for _, p := range m.Resources {
			if p.Kind == model.KindProxy {
				for k, v := range nginxVars(m) {
					vars[k] = v
				}
			}
		}
		return vars, nil
	case "app-systemd", "app-container":
		return appVars(r, m)
	}
	return nil, fmt.Errorf("no Ansible rendering for adapter %s", r.Adapter)
}

func nginxVars(m model.Model) map[string]any {
	serverName := "_"
	if d, ok := m.Get("domain"); ok {
		serverName = d.Attrs["hostname"]
	}
	port := ""
	if web, ok := m.Get("app.process.web"); ok {
		port = web.Attrs["port"]
	}
	return map[string]any{"nginx_site": m.Recipe, "nginx_server_name": serverName, "nginx_upstream_port": port}
}

func appVars(r model.Resource, m model.Model) (map[string]any, error) {
	name := appName(m)
	mode := "systemd"
	if r.Adapter == "app-container" {
		mode = "container"
	}
	build, err := list(r.Attrs["build.commands"])
	if err != nil {
		return nil, err
	}
	release, err := list(r.Attrs["release.commands"])
	if err != nil {
		return nil, err
	}
	processes, schedules := []map[string]any{}, []map[string]any{}
	for _, x := range m.Resources {
		switch x.Kind {
		case model.KindProcess:
			replicas, err := strconv.Atoi(x.Attrs["replicas"])
			if err != nil {
				return nil, fmt.Errorf("%s replicas: %w", x.ID, err)
			}
			p := map[string]any{
				"name": strings.TrimPrefix(x.ID, "app.process."), "command": x.Attrs["command"], "replicas": replicas,
			}
			if port := x.Attrs["port"]; port != "" {
				n, err := strconv.Atoi(port)
				if err != nil {
					return nil, fmt.Errorf("%s port: %w", x.ID, err)
				}
				p["port"] = n
			}
			processes = append(processes, p)
		case model.KindSchedule:
			cal, err := recipe.OnCalendar(x.Attrs["cron"])
			if err != nil {
				return nil, fmt.Errorf("%s: %w", x.ID, err)
			}
			schedules = append(schedules, map[string]any{
				"name": strings.TrimPrefix(x.ID, "app.schedule."), "command": x.Attrs["command"], "on_calendar": cal,
			})
		case model.KindServer, model.KindDomain, model.KindTLS, model.KindProxy,
			model.KindRuntime, model.KindDatastore, model.KindApp:
		}
	}
	return map[string]any{
		"rac_app": name, "rac_app_mode": mode, "rac_root": Root + "/" + name,
		"rac_repository": r.Attrs["repository"], "rac_ref": r.Attrs["ref"], "rac_image": r.Attrs["image"],
		"rac_build_commands": build, "rac_release_commands": release,
		"rac_processes": processes, "rac_schedules": schedules, "rac_env_names": envNames(r),
	}, nil
}

func envNames(r model.Resource) []string {
	names := []string{}
	for k := range r.Attrs {
		if n, ok := strings.CutPrefix(k, "env."); ok {
			names = append(names, n)
		}
	}
	sortStrings(names)
	return names
}

func list(v string) ([]string, error) {
	out := []string{}
	if v == "" {
		return out, nil
	}
	if err := json.Unmarshal([]byte(v), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// NeedsAgent reports whether a repository is fetched over SSH.
func NeedsAgent(m model.Model) bool {
	r, ok := m.Get("app")
	if !ok {
		return false
	}
	repo := r.Attrs["repository"]
	return repo != "" && !strings.HasPrefix(repo, "https://") && !strings.HasPrefix(repo, "http://")
}

// WriteRoles copies the embedded roles into the workspace, removing roles
// that are no longer shipped.
func WriteRoles(dir string) error {
	dst := filepath.Join(dir, "roles")
	if err := os.RemoveAll(dst); err != nil {
		return err
	}
	return fs.WalkDir(adapter.RolesFS, "roles", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(dir, filepath.FromSlash(p))
		if d.IsDir() {
			return os.MkdirAll(target, 0o700)
		}
		b, err := adapter.RolesFS.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0o600)
	})
}

// Secrets is everything secret a phase needs, in memory only.
type Secrets struct {
	// Vars is written to a temporary 0600 file and passed as rac_secrets.
	Vars map[string]any
	// Values lists every secret value, for redaction.
	Values []string
	// Public are the outputs safe to store: no passwords.
	Public map[string]string
}

// BuildSecrets resolves the model's secrets and evaluates the application's
// environment. stored holds outputs of earlier phases; secret resolves
// secret() references; cloudflareToken is passed through for TLS.
func BuildSecrets(m model.Model, stored map[string]string, secret func(string) (string, error), cloudflareToken string) (*Secrets, error) {
	s := &Secrets{Vars: map[string]any{}, Public: map[string]string{}}
	values := map[string]string{}
	for k, v := range stored {
		values[k] = v
	}
	track := func(path string) (string, error) {
		v, err := secret(path)
		if err == nil {
			s.Values = append(s.Values, v)
		}
		return v, err
	}
	if cloudflareToken != "" {
		s.Vars["cloudflare_api_token"] = cloudflareToken
		s.Values = append(s.Values, cloudflareToken)
	}
	for _, r := range m.Resources {
		switch r.Adapter {
		case "postgresql-pgdg":
			pw, err := recipe.EvalString(r.Attrs["credentials"], nil, track)
			if err != nil {
				return nil, fmt.Errorf("%s credentials: %w", r.ID, err)
			}
			s.Vars["postgresql_password"] = pw
			name := sqlName(appName(m))
			url := "postgresql://" + urlUserPassword(name, pw) + "@127.0.0.1:5432/" + name
			values[r.ID+".url"] = url
			s.Values = append(s.Values, url)
			s.Public[r.ID+".host"], s.Public[r.ID+".port"] = "127.0.0.1", "5432"
		case "redis-ubuntu":
			url := "redis://127.0.0.1:6379/0"
			if c := r.Attrs["credentials"]; c != "" {
				pw, err := recipe.EvalString(c, nil, track)
				if err != nil {
					return nil, fmt.Errorf("%s credentials: %w", r.ID, err)
				}
				s.Vars["redis_password"] = pw
				url = "redis://" + urlPassword(pw) + "@127.0.0.1:6379/0"
				s.Values = append(s.Values, url)
			}
			values[r.ID+".url"] = url
			s.Public[r.ID+".host"], s.Public[r.ID+".port"] = "127.0.0.1", "6379"
		case "node-ubuntu":
			s.Public[r.ID+".path"] = "/usr/bin/node"
		case "docker-ubuntu":
			s.Public[r.ID+".socket"] = "/var/run/docker.sock"
		case "nginx-ubuntu":
			if web, ok := m.Get("app.process.web"); ok {
				s.Public[r.ID+".upstream"] = "127.0.0.1:" + web.Attrs["port"]
			}
		}
	}
	for k, v := range s.Public {
		values[k] = v
	}

	env := map[string]string{}
	if app, ok := m.Get("app"); ok {
		for k, src := range app.Attrs {
			name, isEnv := strings.CutPrefix(k, "env.")
			if !isEnv {
				continue
			}
			v, err := recipe.EvalString(src, values, track)
			if err != nil {
				return nil, fmt.Errorf("environment %s: %w", name, err)
			}
			if strings.ContainsAny(v, "\n\r") {
				return nil, fmt.Errorf("environment %s contains a line break, which an environment file cannot hold", name)
			}
			env[name] = v
		}
	}
	s.Vars["app_env"] = env
	return s, nil
}
