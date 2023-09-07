package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hashicorp/go-version"
)

// The version is stated in three places people read. They have to agree, or a
// release ships saying it is something else.
func TestVersion(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Execute([]string{"--version"}, &out, &errb); code != exitOK {
		t.Fatalf("exit %d\n%s", code, errb.String())
	}
	if got, want := out.String(), "rcp version "+Version+"\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if _, err := version.NewSemver(Version); err != nil {
		t.Errorf("%q is not a semantic version: %v", Version, err)
	}
	for file, want := range map[string]string{
		"../../CHANGELOG.md": "## [" + Version + "]",
		"../../README.md":    "`" + Version + "`",
	} {
		raw, err := os.ReadFile(file) //nolint:gosec // a fixed path in this repository
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), want) {
			t.Errorf("%s does not contain %s", file, want)
		}
	}
}

// The Recipe in the README is the first one anyone reads, and CI validates only
// the files in examples/.
func TestRecipeInTheReadmeIsValid(t *testing.T) {
	raw, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, found := strings.Cut(string(raw), "```hcl\n")
	if !found {
		t.Fatal("the README has no hcl block")
	}
	src, _, found := strings.Cut(rest, "```")
	if !found {
		t.Fatal("the hcl block is not closed")
	}
	path := filepath.Join(t.TempDir(), "recipe.rcp")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	if code := Execute([]string{"validate", "--no-color", path}, &out, &errb); code != exitOK {
		t.Errorf("exit %d\n%s", code, errb.String())
	}
}
