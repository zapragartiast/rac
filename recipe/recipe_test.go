package recipe_test

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"

	"radiant/rac/recipe"
)

var update = flag.Bool("update", false, "rewrite golden files")

// TestExamplesAreValid keeps the shipped examples in step with the schema.
func TestExamplesAreValid(t *testing.T) {
	paths, err := filepath.Glob("../examples/*.rcp")
	if err != nil || len(paths) == 0 {
		t.Fatalf("no examples found: %v", err)
	}
	for _, p := range paths {
		t.Run(filepath.Base(p), func(t *testing.T) {
			res, diags := recipe.Load(p)
			if len(diags) > 0 {
				t.Fatalf("expected no diagnostics, got:\n%s", render(t, res.Files, diags))
			}
			if res.Recipe == nil {
				t.Fatal("expected a decoded Recipe")
			}
		})
	}
}

// TestInvalid compares the diagnostics of each testdata/invalid/*.rcp with
// its .golden file. Run `go test ./recipe -update` to rewrite them.
func TestInvalid(t *testing.T) {
	paths, err := filepath.Glob("testdata/invalid/*.rcp")
	if err != nil || len(paths) == 0 {
		t.Fatalf("no invalid fixtures found: %v", err)
	}
	for _, p := range paths {
		t.Run(strings.TrimSuffix(filepath.Base(p), ".rcp"), func(t *testing.T) {
			src, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			// A fixed name keeps golden files independent of the checkout path.
			name := filepath.Base(p)
			res, diags := recipe.Parse(name, src)
			if !diags.HasErrors() {
				t.Fatal("expected at least one error")
			}
			got := render(t, res.Files, diags)

			golden := strings.TrimSuffix(p, ".rcp") + ".golden"
			if *update {
				if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatalf("missing golden file (run with -update): %v", err)
			}
			if got != string(want) {
				t.Errorf("diagnostics differ from %s\n--- got ---\n%s\n--- want ---\n%s", golden, got, want)
			}
		})
	}
}

// TestParseIsDeterministic guards the "same input, same output" goal: map
// iteration must never leak into diagnostics order.
func TestParseIsDeterministic(t *testing.T) {
	src, err := os.ReadFile("testdata/invalid/environment.rcp")
	if err != nil {
		t.Fatal(err)
	}
	first := ""
	for i := range 20 {
		res, diags := recipe.Parse("environment.rcp", src)
		got := render(t, res.Files, diags)
		if i == 0 {
			first = got
		} else if got != first {
			t.Fatalf("run %d produced different diagnostics", i)
		}
	}
}

func render(t *testing.T, files map[string]*hcl.File, diags hcl.Diagnostics) string {
	t.Helper()
	var buf bytes.Buffer
	if err := hcl.NewDiagnosticTextWriter(&buf, files, 100, false).WriteDiagnostics(diags); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}
