// Package testkit holds fakes shared by tests: a backend detector and a
// scripted OpenTofu executable. It is not used by rcp itself.
package testkit

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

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
// succeeds with no output. Calls records every subcommand in order. Like the
// real one, a successful "apply" leaves terraform.tfstate in the workspace.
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
	if args[0] == "apply" && r.Code == 0 && dir != "" {
		if err := os.WriteFile(filepath.Join(dir, "terraform.tfstate"), []byte("{}\n"), 0o600); err != nil {
			return nil, nil, 0, err
		}
	}
	return []byte(r.Stdout), []byte(r.Stderr), r.Code, nil
}

// Called returns the subcommands run so far, joined by spaces.
func (t *Tofu) Called() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return strings.Join(t.Calls, " ")
}

// Outputs is a typical "tofu output -json" for the AWS and Cloudflare
// adapters.
const Outputs = `{
  "server_id":   {"value": "4242", "sensitive": false, "type": "string"},
  "server_ipv4": {"value": "203.0.113.10", "sensitive": false, "type": "string"},
  "domain_fqdn": {"value": "app.example.com", "sensitive": false, "type": "string"}
}`

// CreateAll is a "tofu show -json" planning to create everything.
const CreateAll = `{"resource_changes": [
  {"address": "aws_key_pair.rac_deploy", "change": {"actions": ["create"]}},
  {"address": "aws_security_group.server", "change": {"actions": ["create"]}},
  {"address": "aws_instance.server", "change": {"actions": ["create"]}},
  {"address": "aws_eip.server", "change": {"actions": ["create"]}},
  {"address": "cloudflare_dns_record.domain", "change": {"actions": ["create"]}}
]}`

// DestroyAll is a "tofu show -json" of a destroy plan for the AWS and
// Cloudflare adapters.
const DestroyAll = `{"resource_changes": [
  {"address": "aws_key_pair.rac_deploy", "change": {"actions": ["delete"]}},
  {"address": "aws_security_group.server", "change": {"actions": ["delete"]}},
  {"address": "aws_instance.server", "change": {"actions": ["delete"]}},
  {"address": "aws_eip.server", "change": {"actions": ["delete"]}},
  {"address": "cloudflare_dns_record.domain", "change": {"actions": ["delete"]}}
]}`

// Prober is a scripted evaluate.Prober. Everything answers healthily unless a
// field says otherwise.
type Prober struct {
	mu sync.Mutex
	// FailRemote fails remote commands containing any of these strings.
	FailRemote []string
	Addrs      []string
	LookupErr  error
	Expiry     time.Time
	TLSErr     error
	Status     int
	HTTPErr    error
	Commands   []string
	URLs       []string
}

// Remote implements evaluate.Prober.
func (p *Prober) Remote(_ context.Context, cmd string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Commands = append(p.Commands, cmd)
	for _, f := range p.FailRemote {
		if strings.Contains(cmd, f) {
			return errors.New("exit status 1")
		}
	}
	return nil
}

// LookupHost implements evaluate.Prober.
func (p *Prober) LookupHost(context.Context, string) ([]string, error) {
	return p.Addrs, p.LookupErr
}

// TLSExpiry implements evaluate.Prober.
func (p *Prober) TLSExpiry(context.Context, string) (time.Time, error) {
	return p.Expiry, p.TLSErr
}

// HTTPStatus implements evaluate.Prober.
func (p *Prober) HTTPStatus(_ context.Context, url string) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.URLs = append(p.URLs, url)
	return p.Status, p.HTTPErr
}

// HealthyProber answers like a deployment that passes every check, as seen at
// now, with the address in Outputs.
func HealthyProber(now time.Time) *Prober {
	return &Prober{Addrs: []string{"203.0.113.10"}, Expiry: now.Add(60 * 24 * time.Hour), Status: 200}
}
