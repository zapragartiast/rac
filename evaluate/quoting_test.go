package evaluate_test

import (
	"context"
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

// Checks run as root on the host. validate refuses an application label like
// this one, but the model can also come from an edited plan or state file.
func TestRemoteCommandsQuoteEveryName(t *testing.T) {
	res, diags := recipe.Load("../examples/webapp-production.rcp")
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
	const hostile = "a; touch /tmp/pwned #"
	for i := range m.Resources {
		if m.Resources[i].ID == "app" {
			m.Resources[i].Attrs["name"] = hostile
		}
	}
	checks, err := evaluate.Checks(evaluate.Inputs{
		Model:   m,
		Outputs: map[string]string{"server.ipv4": "203.0.113.10"},
		Now:     func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	p := healthy()
	run(t, checks, p)

	seen := 0
	for _, cmd := range p.Commands {
		if !strings.Contains(cmd, hostile) {
			continue
		}
		seen++
		// Every occurrence must sit inside a quoted word.
		for rest := cmd; ; {
			i := strings.Index(rest, hostile)
			if i < 0 {
				break
			}
			if strings.Count(rest[:i], "'")%2 != 1 {
				t.Errorf("unquoted: %s", cmd)
			}
			rest = rest[i+len(hostile):]
			if strings.Count(rest, "'")%2 != 1 {
				t.Errorf("unquoted: %s", cmd)
			}
			if j := strings.Index(rest, "'"); j >= 0 {
				rest = rest[j+1:]
			}
		}
	}
	if seen == 0 {
		t.Error("no command used the name, so this test checks nothing")
	}
}
