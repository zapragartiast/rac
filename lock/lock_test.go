package lock_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"radiant/rac/lock"
)

// A lock is read before anything else about a deploy is checked, and it usually
// arrives with the repository, so it gets the same limits as a Recipe.
func TestParseRefusesPathologicalInput(t *testing.T) {
	for name, src := range map[string]string{
		"nesting":  "a = " + strings.Repeat("(", 100000),
		"blocks":   strings.Repeat("b {\n", 100000),
		"too long": strings.Repeat("#\n", 1<<20),
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, diags := lock.Parse("recipe.lock", []byte(src)); !diags.HasErrors() {
				t.Error("accepted")
			}
		})
	}
}

const lockHeader = `recipe "x" {
  version = "1"
  digest  = "d"
}
`

func backendBlock(name, constraint, resolved string) string {
	return "backend \"" + name + "\" {\n  constraint = " + constraint + "\n  resolved   = " + resolved + "\n}\n"
}

// rcp only writes plain strings. Decoding anything else evaluates it, and with
// the decoder a small file could exhaust memory or run for minutes.
func TestParseRefusesExpressions(t *testing.T) {
	list := strings.TrimSuffix(strings.Repeat("1,", 1000), ",")
	for name, expr := range map[string]string{
		"nested for":     "[for a in [" + list + "] : [for b in [" + list + "] : [for c in [" + list + "] : 1]]]",
		"for in string":  `"%{for a in [` + list + `]}%{for b in [` + list + `]}%{for c in [` + list + `]}x%{endfor}%{endfor}%{endfor}"`,
		"huge number":    "1e100000000",
		"number":         "1",
		"bool":           "true",
		"null":           "null",
		"interpolation":  `"${1 + 1}"`,
		"reference":      "something.else",
		"function":       `upper("a")`,
		"conditional":    `true ? "a" : "b"`,
		"parentheses":    `("a")`,
		"list":           `["a"]`,
		"object":         `{ a = "b" }`,
		"template ifdef": `"%{if true}a%{endif}"`,
	} {
		t.Run(name, func(t *testing.T) {
			src := lockHeader + backendBlock("opentofu", expr, `"1"`)
			start := time.Now()
			_, _, diags := lock.Parse("recipe.lock", []byte(src))
			if took := time.Since(start); took > 30*time.Second {
				t.Errorf("took %s", took)
			}
			if !diags.HasErrors() || !strings.Contains(diags.Error(), "Expression not allowed in lock") {
				t.Errorf("got %v", diags)
			}
		})
	}
}

func TestParseRefusesExpressionsAnywhere(t *testing.T) {
	for name, src := range map[string]string{
		"recipe":    "recipe \"x\" {\n  version = 1\n  digest = \"d\"\n}\n",
		"top level": "a = [for x in [1] : x]\n" + lockHeader,
		"adapter":   lockHeader + "adapter \"a\" {\n  provides = 1 + 1\n  version = \"1\"\n  backend = \"ansible\"\n  checksum = \"c\"\n}\n",
		"unknown":   lockHeader + "other {\n  a = [for x in [1] : x]\n}\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, diags := lock.Parse("recipe.lock", []byte(src)); !diags.HasErrors() || !strings.Contains(diags.Error(), "Expression not allowed") {
				t.Errorf("got %v", diags)
			}
		})
	}
}

// Every value here reaches a terminal sooner or later.
func TestParseRefusesControlCharacters(t *testing.T) {
	for name, src := range map[string]string{
		"escape in value":    lockHeader + backendBlock("opentofu", `">= 1"`, `"1\u001b[2J"`),
		"line break":         lockHeader + backendBlock("opentofu", `">= 1"`, `"1\n  forged row"`),
		"tab":                lockHeader + backendBlock("opentofu", `">= 1"`, `"1\tforged"`),
		"carriage return":    lockHeader + backendBlock("opentofu", `">= 1"`, `"1\rforged"`),
		"bidi override":      lockHeader + backendBlock("opentofu", `">= 1"`, "\"1\u202e\""),
		"escape in label":    lockHeader + backendBlock(`a\u001b[31mb`, `">= 1"`, `"1"`),
		"escape in recipe":   "recipe \"x\\u001b[2J\" {\n  version = \"1\"\n  digest = \"d\"\n}\n",
		"escape in adapter":  lockHeader + "adapter \"a\" {\n  provides = \"p\\u001b[2J\"\n  version = \"1\"\n  backend = \"ansible\"\n  checksum = \"c\"\n}\n",
		"heredoc line break": lockHeader + "backend \"opentofu\" {\n  constraint = \">= 1\"\n  resolved = <<EOT\n1\n2\nEOT\n}\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, diags := lock.Parse("recipe.lock", []byte(src)); !diags.HasErrors() || !strings.Contains(diags.Error(), "Invalid lock value") {
				t.Errorf("got %v", diags)
			}
		})
	}
}

func TestParseChecksBackends(t *testing.T) {
	tofu := backendBlock("opentofu", `">= 1.8, < 2.0"`, `"1.10.6"`)
	for name, tt := range map[string]struct{ src, want string }{
		"unknown":          {lockHeader + backendBlock("pulumi", `">= 1"`, `"1"`), "Unknown backend in lock"},
		"two in a family":  {lockHeader + tofu + backendBlock("terraform", `">= 1.5, < 2.0"`, `"1.9.0"`), "Conflicting backends in lock"},
		"the same twice":   {lockHeader + tofu + tofu, "Conflicting backends in lock"},
		"bad constraint":   {lockHeader + backendBlock("opentofu", `"banana"`, `"1"`), "Invalid constraint in lock"},
		"empty constraint": {lockHeader + backendBlock("opentofu", `""`, `"1"`), "Invalid constraint in lock"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, diags := lock.Parse("recipe.lock", []byte(tt.src)); !diags.HasErrors() || !strings.Contains(diags.Error(), tt.want) {
				t.Errorf("got %v", diags)
			}
		})
	}
}

// One backend per family is the rule; two families are the normal case.
func TestParseAcceptsOneBackendPerFamily(t *testing.T) {
	src := lockHeader + backendBlock("ansible", `">= 2.16, < 3.0"`, `"2.18.3"`) + backendBlock("terraform", `">= 1.5, < 2.0"`, `"1.9.0"`)
	l, _, diags := lock.Parse("recipe.lock", []byte(src))
	if diags.HasErrors() || l == nil || len(l.Backends) != 2 {
		t.Errorf("got %+v, %v", l, diags)
	}
}

// Encode must produce what Parse accepts, including text hclwrite has to escape.
func TestEncodedValuesThatNeedEscapingReadBack(t *testing.T) {
	want := &lock.Lock{
		Recipe:   lock.Recipe{Name: "a", Version: "1.0.0+a$${b}%%{c}", Digest: `quote " and back\slash ünï`},
		Backends: []lock.Backend{{Name: "opentofu", Constraint: ">= 1.10, < 2.0", Resolved: "1.10.6-rc1"}},
		Adapters: []lock.Adapter{{Name: "a", Provides: "${not.an.expression}", Version: "%{not a template}", Backend: "opentofu", Checksum: "c"}},
	}
	got, _, diags := lock.Parse("recipe.lock", want.Encode())
	if diags.HasErrors() || got == nil {
		t.Fatalf("%v\n%s", diags, want.Encode())
	}
	if got.Recipe != want.Recipe || got.Adapters[0] != want.Adapters[0] {
		t.Errorf("got %+v and %+v", got.Recipe, got.Adapters[0])
	}
}

// Nothing a lock holds may panic the parser or run for long.
func FuzzParse(f *testing.F) {
	f.Add(lockHeader + backendBlock("opentofu", `">= 1.8, < 2.0"`, `"1.10.6"`))
	f.Add(lockHeader + backendBlock("pulumi", `[for a in [1] : a]`, `"${1}"`))
	f.Add(`recipe "\u001b" { version = 1e100000000 digest = "%{for a in [1]}x%{endfor}" }`)
	f.Fuzz(func(t *testing.T, src string) {
		start := time.Now()
		l, _, diags := lock.Parse("recipe.lock", []byte(src))
		if took := time.Since(start); took > 30*time.Second {
			t.Errorf("took %s", took)
		}
		if !diags.HasErrors() && l == nil {
			t.Error("no lock and no error")
		}
		if l != nil {
			// What parsed has to survive being written and read again.
			if _, _, again := lock.Parse("recipe.lock", l.Encode()); again.HasErrors() {
				t.Errorf("re-reading failed: %v\n%s", again, l.Encode())
			}
		}
	})
}

func TestReadRefusesADirectory(t *testing.T) {
	if _, _, diags := lock.Read(t.TempDir()); !diags.HasErrors() || !strings.Contains(diags.Error(), "Cannot read lock") {
		t.Errorf("got %v", diags)
	}
}

func TestReadOfAMissingFileIsNotAnError(t *testing.T) {
	l, _, diags := lock.Read(filepath.Join(t.TempDir(), "recipe.lock"))
	if l != nil || diags.HasErrors() {
		t.Errorf("got %v, %v", l, diags)
	}
}

func TestEncodedLockReadsBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recipe.lock")
	want := &lock.Lock{
		Recipe:   lock.Recipe{Name: "a", Version: "1.0.0", Digest: "sha256:0"},
		Backends: []lock.Backend{{Name: "opentofu", Constraint: ">= 1.10, < 2.0", Resolved: "1.10.6"}},
	}
	if err := os.WriteFile(path, want.Encode(), 0o600); err != nil {
		t.Fatal(err)
	}
	got, _, diags := lock.Read(path)
	if diags.HasErrors() || got == nil || got.Backends[0].Resolved != "1.10.6" {
		t.Errorf("got %+v, %v", got, diags)
	}
}
