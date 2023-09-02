// Package testkit holds fakes shared by tests: a backend detector and a
// scripted OpenTofu executable. It is not used by rcp itself.
package testkit

import (
	"context"
	"strings"
	"sync"

	"radiant/rac/backend"
)

// Detector reports the versions it is given; a missing name is not installed.
type Detector map[string]string

// Detect implements backend.Detector.
func (d Detector) Detect(_ context.Context, s backend.Spec) backend.Availability {
	v, ok := d[s.Name]
	if !ok {
		return backend.Availability{Backend: s.Name, Reason: s.Binary + " not found on PATH"}
	}
	return backend.Availability{Backend: s.Name, Path: "/usr/bin/" + s.Binary, Version: v, Found: true}
}

// Response is the scripted result of one subcommand.
type Response struct {
	Stdout string
	Stderr string
	Code   int
}

// Tofu is a scripted tofu binary. Responses are keyed by subcommand
// ("init", "plan", "show", "apply", "output"); an unscripted subcommand
// succeeds with no output. Calls records every subcommand in order.
type Tofu struct {
	mu        sync.Mutex
	Responses map[string]Response
	Calls     []string
	// OnRun, if set, sees every command while it "runs".
	OnRun func(dir string, env []string, args []string)
}

// Run implements tofu.Exec.
func (t *Tofu) Run(_ context.Context, dir string, env []string, _ string, args ...string) ([]byte, []byte, int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(args) == 0 {
		return nil, []byte("no subcommand"), 1, nil
	}
	t.Calls = append(t.Calls, args[0])
	if t.OnRun != nil {
		t.OnRun(dir, env, args)
	}
	r := t.Responses[args[0]]
	return []byte(r.Stdout), []byte(r.Stderr), r.Code, nil
}

// Called returns the subcommands run so far, joined by spaces.
func (t *Tofu) Called() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return strings.Join(t.Calls, " ")
}

// Outputs is a typical "tofu output -json" for the Hetzner and Cloudflare
// adapters.
const Outputs = `{
  "server_id":   {"value": "4242", "sensitive": false, "type": "string"},
  "server_ipv4": {"value": "203.0.113.10", "sensitive": false, "type": "string"},
  "server_ipv6": {"value": "2001:db8::1", "sensitive": false, "type": "string"},
  "domain_fqdn": {"value": "app.example.com", "sensitive": false, "type": "string"}
}`

// CreateAll is a "tofu show -json" planning to create everything.
const CreateAll = `{"resource_changes": [
  {"address": "hcloud_ssh_key.rac_deploy", "change": {"actions": ["create"]}},
  {"address": "hcloud_server.server", "change": {"actions": ["create"]}},
  {"address": "cloudflare_dns_record.domain", "change": {"actions": ["create"]}}
]}`
