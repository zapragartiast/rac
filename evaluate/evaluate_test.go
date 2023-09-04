package evaluate_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"radiant/rac/adapter"
	"radiant/rac/evaluate"
	"radiant/rac/internal/testkit"
	"radiant/rac/model"
	"radiant/rac/recipe"
	"radiant/rac/resolve"
)

var now = time.Date(2026, 11, 7, 10, 0, 0, 0, time.UTC)

func checksOf(t *testing.T, path string) []evaluate.Check {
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
	checks, err := evaluate.Checks(evaluate.Inputs{
		Model:   model.Build(res.Recipe, res.Source, r),
		Outputs: map[string]string{"server.ipv4": "203.0.113.10"},
		Now:     func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	return checks
}

func healthy() *testkit.Prober {
	return &testkit.Prober{Addrs: []string{"203.0.113.10"}, Expiry: now.Add(60 * 24 * time.Hour), Status: 200}
}

func run(t *testing.T, checks []evaluate.Check, p evaluate.Prober) evaluate.Result {
	t.Helper()
	return evaluate.Run(context.Background(), checks, p, evaluate.Options{Attempts: 1})
}

func failed(r evaluate.Result) []string {
	var ids []string
	for _, c := range r.Failures() {
		ids = append(ids, c.ID)
	}
	return ids
}

func TestDerivedChecksCoverTheRecipe(t *testing.T) {
	checks := checksOf(t, "../examples/webapp-production.rcp")
	var ids []string
	for _, c := range checks {
		ids = append(ids, c.ID)
	}
	want := []string{
		"domain.resolves", "tls.valid", "proxy.nginx.running", "proxy.nginx.upstream",
		"runtime.node.version", "datastore.postgresql.accepts", "datastore.postgresql.version",
		"datastore.postgresql.extension.pgvector", "datastore.redis.answers", "datastore.redis.version",
		"app.process.web.1.running", "app.process.web.port",
		"app.process.worker.1.running", "app.process.worker.2.running",
		"app.schedule.cleanup.timer", "evaluate.http.health",
	}
	if !slices.Equal(ids, want) {
		t.Errorf("checks:\n%s\nwant:\n%s", strings.Join(ids, "\n"), strings.Join(want, "\n"))
	}
	r := run(t, checks, healthy())
	if !r.OK() {
		t.Errorf("failures: %+v", r.Failures())
	}
	if total, _ := r.Count(evaluate.Explicit); total != 1 {
		t.Errorf("explicit = %d", total)
	}
	if total, _ := r.Count(evaluate.Derived); total != 15 {
		t.Errorf("derived = %d", total)
	}
}

func TestCommandsAreSpecific(t *testing.T) {
	p := healthy()
	run(t, checksOf(t, "../examples/webapp-production.rcp"), p)
	all := strings.Join(p.Commands, "\n")
	for _, want := range []string{
		`node --version | grep -q '^v22\.'`,
		"rac-app-worker@2.service",
		"SELECT 1 FROM pg_extension WHERE extname = '\\''vector'\\''",
		`grep -q 'v=8\.'`,
		"</dev/tcp/127.0.0.1/3000",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("no command contains %q:\n%s", want, all)
		}
	}
	if !slices.Contains(p.URLs, "https://app.example.com/health") {
		t.Errorf("urls = %v", p.URLs)
	}
}

func TestFailures(t *testing.T) {
	checks := checksOf(t, "../examples/webapp-production.rcp")
	for _, tc := range []struct {
		name   string
		mutate func(*testkit.Prober)
		want   string
	}{
		{"wrong address", func(p *testkit.Prober) { p.Addrs = []string{"198.51.100.1"} }, "domain.resolves"},
		{"dns error", func(p *testkit.Prober) { p.LookupErr = errors.New("no such host") }, "domain.resolves"},
		{"bad certificate", func(p *testkit.Prober) { p.TLSErr = errors.New("x509") }, "tls.valid"},
		{"expiring certificate", func(p *testkit.Prober) { p.Expiry = now.Add(time.Hour) }, "tls.valid"},
		{"process down", func(p *testkit.Prober) { p.FailRemote = []string{"rac-app-worker@2"} }, "app.process.worker.2.running"},
		{"redis down", func(p *testkit.Prober) { p.FailRemote = []string{"redis-cli"} }, "datastore.redis.answers"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := healthy()
			tc.mutate(p)
			got := failed(run(t, checks, p))
			if !slices.Equal(got, []string{tc.want}) {
				t.Errorf("failed = %v, want %s", got, tc.want)
			}
		})
	}

	p := healthy()
	p.Status = 502
	got := failed(run(t, checks, p))
	if !slices.Contains(got, "proxy.nginx.upstream") || !slices.Contains(got, "evaluate.http.health") {
		t.Errorf("a 502 fails the proxy and the health check: %v", got)
	}
	p.Status = 500
	got = failed(run(t, checks, p))
	if slices.Contains(got, "proxy.nginx.upstream") || !slices.Contains(got, "evaluate.http.health") {
		t.Errorf("a 500 means the proxy reached the application: %v", got)
	}
}

// flaky answers wrongly until enough attempts have passed.
type flaky struct {
	*testkit.Prober
	failures int
}

func (f *flaky) HTTPStatus(ctx context.Context, url string) (int, error) {
	if f.failures > 0 {
		f.failures--
		return 503, nil
	}
	return f.Prober.HTTPStatus(ctx, url)
}

func TestRetriesOnlyWhatFails(t *testing.T) {
	checks := checksOf(t, "../examples/webapp-production.rcp")
	p := &flaky{Prober: healthy(), failures: 2}
	r := evaluate.Run(context.Background(), checks, p, evaluate.Options{Attempts: 5, Interval: time.Millisecond})
	if !r.OK() {
		t.Fatalf("should converge: %+v", r.Failures())
	}
	once := 0
	for _, c := range p.Commands {
		if strings.Contains(c, "pg_isready") {
			once++
		}
	}
	if once != 1 {
		t.Errorf("a passing check ran %d times", once)
	}
}

func TestContainerRuntimeCheck(t *testing.T) {
	p := healthy()
	r := run(t, checksOf(t, "../examples/webapp-container.rcp"), p)
	if !r.OK() {
		t.Fatalf("failures: %+v", r.Failures())
	}
	if !slices.Contains(p.Commands, "systemctl is-active --quiet docker") {
		t.Errorf("commands = %v", p.Commands)
	}
}
