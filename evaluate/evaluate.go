// Package evaluate judges a realised environment against its Recipe. Derived
// checks come from what the Recipe declares, so it never repeats itself;
// explicit checks are what only the application owner knows. Every check
// only reads: nothing here changes a host.
package evaluate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"radiant/rac/model"
)

// Source says where a check comes from.
type Source string

// Check sources.
const (
	Derived  Source = "derived"
	Explicit Source = "explicit"
)

// Prober reaches the deployment.
type Prober interface {
	// Remote runs a read-only command on the host; a non-zero exit is an error.
	Remote(ctx context.Context, cmd string) error
	// LookupHost resolves a name from this machine.
	LookupHost(ctx context.Context, host string) ([]string, error)
	// TLSExpiry connects to host:443, verifies the certificate against the
	// system roots, and returns when it expires.
	TLSExpiry(ctx context.Context, host string) (time.Time, error)
	// HTTPStatus requests a URL without following redirects.
	HTTPStatus(ctx context.Context, url string) (int, error)
}

// Check is one judgement.
type Check struct {
	ID     string
	Source Source
	run    func(context.Context, Prober) error
}

// CheckResult is the outcome of one check.
type CheckResult struct {
	ID     string `json:"id"`
	Source Source `json:"source"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail,omitempty"`
}

// Result is the outcome of an evaluation.
type Result struct {
	Checks []CheckResult `json:"checks"`
}

// OK reports whether every check passed.
func (r Result) OK() bool {
	return !slices.ContainsFunc(r.Checks, func(c CheckResult) bool { return !c.OK })
}

// Count returns how many checks of a source there are, and how many failed.
func (r Result) Count(s Source) (total, failed int) {
	for _, c := range r.Checks {
		if c.Source == s {
			total++
			if !c.OK {
				failed++
			}
		}
	}
	return total, failed
}

// Failures lists the failed checks.
func (r Result) Failures() []CheckResult {
	var out []CheckResult
	for _, c := range r.Checks {
		if !c.OK {
			out = append(out, c)
		}
	}
	return out
}

// JSON renders the result for the state store.
func (r Result) JSON() string {
	b, err := json.Marshal(r)
	if err != nil {
		panic(err) // plain strings and booleans always marshal
	}
	return string(b)
}

// minCertLife is how long a certificate must still be valid to pass.
const minCertLife = 7 * 24 * time.Hour

// Inputs is what checks are derived from.
type Inputs struct {
	Model model.Model
	// Outputs are the stored outputs, such as server.ipv4.
	Outputs map[string]string
	Now     func() time.Time
}

// Checks derives every check of a deployment, in a stable order.
func Checks(in Inputs) ([]Check, error) {
	var out []Check
	add := func(id string, run func(context.Context, Prober) error) {
		out = append(out, Check{ID: id, Source: Derived, run: run})
	}
	remote := func(id, cmd string) {
		add(id, func(ctx context.Context, p Prober) error { return p.Remote(ctx, cmd) })
	}
	app := appName(in.Model)
	entry := publicEntry(in)
	for _, r := range in.Model.Resources {
		name := strings.TrimPrefix(r.ID, "app.process.")
		switch r.Kind {
		case model.KindServer, model.KindApp:
			// A server answers by running every other check; the application
			// is judged through its processes.
		case model.KindDomain:
			addDNS(in, r, add)
		case model.KindTLS:
			addTLS(in, r, add)
		case model.KindProxy:
			remote(r.ID+".running", "systemctl is-active --quiet nginx && nginx -t -q")
			if entry != "" {
				add(r.ID+".upstream", func(ctx context.Context, p Prober) error {
					code, err := p.HTTPStatus(ctx, entry+"/")
					if err != nil {
						return err
					}
					if code == 502 || code == 503 || code == 504 {
						return fmt.Errorf("the proxy answered %d: it cannot reach the application", code)
					}
					return nil
				})
			}
		case model.KindRuntime:
			if r.Adapter == "docker-ubuntu" {
				remote(r.ID+".running", "systemctl is-active --quiet docker")
			} else {
				remote(r.ID+".version", "node --version | grep -q "+shellQuote("^v"+series(r)+`\.`))
			}
		case model.KindDatastore:
			addDatastore(in.Model, r, remote)
		case model.KindProcess:
			replicas, err := strconv.Atoi(r.Attrs["replicas"])
			if err != nil {
				return nil, fmt.Errorf("%s replicas: %w", r.ID, err)
			}
			for i := 1; i <= replicas; i++ {
				remote(fmt.Sprintf("%s.%d.running", r.ID, i),
					"systemctl is-active --quiet "+shellQuote(fmt.Sprintf("rac-%s-%s@%d.service", app, name, i)))
			}
			if port := r.Attrs["port"]; port != "" {
				remote(r.ID+".port", "bash -c "+shellQuote("</dev/tcp/127.0.0.1/"+port))
			}
		case model.KindSchedule:
			timer := shellQuote(fmt.Sprintf("rac-%s-%s.timer", app, strings.TrimPrefix(r.ID, "app.schedule.")))
			remote(r.ID+".timer", "systemctl is-enabled --quiet "+timer+" && systemctl is-active --quiet "+timer)
		}
	}
	for _, c := range in.Model.Checks {
		out = append(out, explicitCheck(in, c, entry))
	}
	return out, nil
}

func addDNS(in Inputs, r model.Resource, add func(string, func(context.Context, Prober) error)) {
	host, want := r.Attrs["hostname"], in.Outputs["server.ipv4"]
	add(r.ID+".resolves", func(ctx context.Context, p Prober) error {
		addrs, err := p.LookupHost(ctx, host)
		if err != nil {
			return err
		}
		if !slices.Contains(addrs, want) {
			return fmt.Errorf("%s resolves to %s, not %s", host, strings.Join(addrs, ", "), want)
		}
		return nil
	})
}

func addTLS(in Inputs, r model.Resource, add func(string, func(context.Context, Prober) error)) {
	host := r.Attrs["hostname"]
	add(r.ID+".valid", func(ctx context.Context, p Prober) error {
		expiry, err := p.TLSExpiry(ctx, host)
		if err != nil {
			return err
		}
		if left := expiry.Sub(in.Now()); left < minCertLife {
			return fmt.Errorf("the certificate for %s expires %s", host, expiry.UTC().Format(time.RFC3339))
		}
		return nil
	})
}

func addDatastore(m model.Model, r model.Resource, remote func(string, string)) {
	switch r.Adapter {
	case "postgresql-pgdg":
		db := strings.ReplaceAll(appName(m), "-", "_")
		remote(r.ID+".accepts", "pg_isready -q -h 127.0.0.1")
		remote(r.ID+".version", "runuser -u postgres -- psql -X -tAc 'SHOW server_version' -d postgres | grep -q "+shellQuote("^"+series(r)+`\.`))
		var exts []string
		if v := r.Attrs["extensions"]; v != "" && json.Unmarshal([]byte(v), &exts) == nil {
			for _, e := range exts {
				name := e
				if e == "pgvector" {
					name = "vector"
				}
				remote(r.ID+".extension."+e, fmt.Sprintf("runuser -u postgres -- psql -X -tAc %s -d %s | grep -q 1",
					shellQuote("SELECT 1 FROM pg_extension WHERE extname = '"+strings.ReplaceAll(name, "'", "''")+"'"), shellQuote(db)))
			}
		}
	case "redis-ubuntu":
		// NOAUTH still proves the server answers; the password stays out of
		// the command line.
		remote(r.ID+".answers", "redis-cli -h 127.0.0.1 ping 2>&1 | grep -Eq 'PONG|NOAUTH'")
		remote(r.ID+".version", "redis-server --version | grep -q "+shellQuote("v="+series(r)+`\.`))
	}
}

// publicEntry is where the application answers from outside, or "" when it
// has no proxy to answer through.
func publicEntry(in Inputs) string {
	hasProxy := slices.ContainsFunc(in.Model.Resources, func(r model.Resource) bool { return r.Kind == model.KindProxy })
	if !hasProxy {
		return ""
	}
	if d, ok := in.Model.Get("domain"); ok {
		if _, tls := in.Model.Get("tls"); tls {
			return "https://" + d.Attrs["hostname"]
		}
		return "http://" + d.Attrs["hostname"]
	}
	return "http://" + in.Outputs["server.ipv4"]
}

// explicitCheck goes through the public entry when there is one, because that
// is what users reach; otherwise it asks the web process from the host.
func explicitCheck(in Inputs, c model.HTTPCheck, entry string) Check {
	check := Check{ID: "evaluate.http." + c.Name, Source: Explicit}
	if entry != "" {
		check.run = func(ctx context.Context, p Prober) error {
			code, err := p.HTTPStatus(ctx, entry+c.Path)
			if err != nil {
				return err
			}
			if code != c.Expect {
				return fmt.Errorf("%s returned %d, expected %d", c.Path, code, c.Expect)
			}
			return nil
		}
		return check
	}
	check.run = func(ctx context.Context, p Prober) error {
		web, ok := in.Model.Get("app.process.web")
		if !ok || web.Attrs["port"] == "" {
			return errors.New("no proxy and no web process with a port to request")
		}
		url := "http://127.0.0.1:" + web.Attrs["port"] + c.Path
		err := p.Remote(ctx, fmt.Sprintf(`test "$(curl -s -o /dev/null -w '%%{http_code}' --max-time 10 %s)" = "%d"`, shellQuote(url), c.Expect))
		if err != nil {
			return fmt.Errorf("%s did not return %d", c.Path, c.Expect)
		}
		return nil
	}
	return check
}

// Options controls retries. A freshly deployed application needs a moment:
// DNS propagates and processes start.
type Options struct {
	Attempts int
	Interval time.Duration
}

// Run runs the checks, retrying only those still failing.
func Run(ctx context.Context, checks []Check, p Prober, o Options) Result {
	res := Result{Checks: make([]CheckResult, len(checks))}
	for i, c := range checks {
		res.Checks[i] = CheckResult{ID: c.ID, Source: c.Source, Detail: "not run"}
	}
	attempts := max(o.Attempts, 1)
	for a := range attempts {
		pending := false
		for i, c := range checks {
			if res.Checks[i].OK {
				continue
			}
			if err := c.run(ctx, p); err != nil {
				res.Checks[i].Detail = err.Error()
				pending = true
				continue
			}
			res.Checks[i].OK, res.Checks[i].Detail = true, ""
		}
		if !pending || a == attempts-1 {
			break
		}
		select {
		case <-ctx.Done():
			return res
		case <-time.After(o.Interval):
		}
	}
	return res
}

func appName(m model.Model) string {
	if r, ok := m.Get("app"); ok && r.Attrs["name"] != "" {
		return r.Attrs["name"]
	}
	return "app"
}

func series(r model.Resource) string { return strings.TrimSuffix(r.Attrs["version"], ".x") }

func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
