//go:build unix

package source_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/hashicorp/hcl/v2"

	"radiant/rac/internal/source"
)

func TestReadReturnsARegularFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recipe.rcp")
	if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := source.Read(path)
	if err != nil || string(got) != "hello" {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestReadKeepsNotExist(t *testing.T) {
	if _, err := source.Read(filepath.Join(t.TempDir(), "nope")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("got %v", err)
	}
}

func TestReadRefusesADirectory(t *testing.T) {
	if _, err := source.Read(t.TempDir()); err == nil || !strings.Contains(err.Error(), "not a regular file") {
		t.Errorf("got %v", err)
	}
}

// Opening a FIFO blocks until a writer appears, so this must not even open it.
func TestReadDoesNotHangOnAFIFO(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pipe")
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := source.Read(path)
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "not a regular file") {
			t.Errorf("got %v", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("Read blocked on a FIFO")
	}
}

func TestReadRefusesALargeFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "large")
	if err := os.WriteFile(path, make([]byte, source.MaxBytes+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := source.Read(path); err == nil || !strings.Contains(err.Error(), "larger than") {
		t.Errorf("got %v", err)
	}
	if err := os.WriteFile(path, make([]byte, source.MaxBytes), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := source.Read(path); err != nil {
		t.Errorf("a file at the limit was refused: %v", err)
	}
}

func TestCheck(t *testing.T) {
	nested := func(n int) string { return "a = " + strings.Repeat("(", n) + "1" + strings.Repeat(")", n) }
	operators := func(n int) string { return "a = " + strings.Repeat("!", n) + "true" }
	for _, tc := range []struct {
		name, src, want string
	}{
		{"nothing", "", ""},
		{"a block", "recipe \"a\" {\n  version = \"1.0.0\"\n}\n", ""},
		{"nesting at the limit", nested(source.MaxNesting), ""},
		{"nesting past the limit", nested(source.MaxNesting + 1), "File too complex"},
		{"nesting in a template", `a = "` + strings.Repeat(`${"`, source.MaxNesting+1), "File too complex"},
		{"sibling brackets do not add up", strings.Repeat("a = (1)\n", source.MaxNesting*2), ""},
		{"operators at the limit", operators(source.MaxOperators), ""},
		{"operators past the limit", operators(source.MaxOperators + 1), "File too complex"},
		{"line at the limit", strings.Repeat("#", source.MaxLineBytes-1) + "\n", ""},
		{"line past the limit", strings.Repeat("#", source.MaxLineBytes+1) + "\n", "Line too long"},
		{"file past the limit", strings.Repeat("#\n", source.MaxBytes/2+1), "File too large"},
		{"text in a comment does not count", "# " + strings.Repeat("(!", 2000) + "\n", ""},
		{"text in a string does not count", `a = "` + strings.Repeat("(!", 2000) + `"`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diags := source.Check("test.rcp", []byte(tc.src))
			switch {
			case tc.want == "" && diags.HasErrors():
				t.Errorf("refused: %s", diags.Error())
			case tc.want != "" && !strings.Contains(diags.Error(), tc.want):
				t.Errorf("want %q, got %q", tc.want, diags.Error())
			}
		})
	}
}

func TestReadFailureIsMarkedUnreadable(t *testing.T) {
	failure := source.ReadFailure("Cannot read thing", "a.rcp", errors.New("permission denied"))
	if !source.IsUnreadable(failure) {
		t.Error("a read failure is not marked")
	}
	if !failure.HasErrors() || !strings.Contains(failure.Error(), "Reading a.rcp failed: permission denied") {
		t.Errorf("got %v", failure)
	}
	other := source.Check("a.rcp", []byte(strings.Repeat("#\n", source.MaxBytes)))
	if !other.HasErrors() || source.IsUnreadable(other) {
		t.Errorf("a file that was read and refused is not a read failure: %v", other)
	}
	if source.IsUnreadable(nil) || source.IsUnreadable(hcl.Diagnostics{nil}) {
		t.Error("nothing to report is not a read failure")
	}
}
