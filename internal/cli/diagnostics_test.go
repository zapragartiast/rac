package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func recipeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "recipe.rcp")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDiagnosticsAreCapped(t *testing.T) {
	// 10,000 errors took more than 45 seconds to print before the cap. Counting
	// what was printed proves the cap holds. A time limit here would measure the
	// machine instead: with the race detector this takes 4 seconds on a laptop and
	// 23 on a CI runner.
	path := recipeFile(t, "recipe \"a\" {\n version = \"1.0.0\"\n application \"x\" {\n"+
		strings.Repeat("process \"web\" { command = \"\" }\n", 10000)+"}\n}\n")
	var stdout, stderr bytes.Buffer
	if code := Execute([]string{"validate", "--no-color", path}, &stdout, &stderr); code != exitInvalid {
		t.Errorf("exit code = %d\n%s", code, stderr.String())
	}
	if n := strings.Count(stderr.String(), "Error: "); n != maxDiagnostics {
		t.Errorf("printed %d errors", n)
	}
	if !strings.Contains(stderr.String(), " more.\n") {
		t.Errorf("does not say more were left out:\n%.300s", stderr.String())
	}
}

func TestDiagnosticsCannotDriveTheTerminal(t *testing.T) {
	for name, raw := range map[string]string{
		"ESC":          "\x1b[2J\x1b[1;1H",
		"8-bit CSI":    "\xc2\x9b2J",
		"lone byte":    "\x9b2J",
		"BEL":          "\x07",
		"bidi":         "\u202e",
		"backspace":    "\x08\x08",
		"carriage ESC": "\r\x1b]0;title\x07",
	} {
		t.Run(name, func(t *testing.T) {
			// The bad name makes the diagnostic print this very line.
			path := recipeFile(t, "recipe \"BAD\" { # "+raw+"looks fine\n version = \"1.0.0\"\n}\n")
			var stdout, stderr bytes.Buffer
			Execute([]string{"validate", "--no-color", path}, &stdout, &stderr)
			out := stderr.String()
			if !strings.Contains(out, "looks fine") {
				t.Fatalf("the source line was not printed:\n%s", out)
			}
			for _, b := range []byte{0x1b, 0x07, 0x08, 0x9b} {
				if strings.IndexByte(out, b) >= 0 {
					t.Errorf("byte %#x reached the terminal:\n%q", b, out)
				}
			}
			if strings.Contains(out, "\u202e") {
				t.Errorf("a bidi override reached the terminal:\n%q", out)
			}
		})
	}
}

func TestMaskUnprintableKeepsOffsetsAndText(t *testing.T) {
	src := "é 😀 tab\there\r\nline \x1b[0m \u202e \xff end"
	got := maskUnprintable([]byte(src))
	if len(got) != len(src) {
		t.Fatalf("length changed from %d to %d", len(src), len(got))
	}
	want := "é 😀 tab\there\r\nline ?[0m ??? ? end"
	if string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A Recipe a tool or a reviewer hands to rcp must not be able to hang it.
func TestValidateRefusesWhatItCannotRead(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Execute([]string{"validate", t.TempDir()}, &stdout, &stderr); code != exitUsage {
		t.Errorf("exit code = %d", code)
	}
	if !strings.Contains(stderr.String(), "not a regular file") {
		t.Errorf("stderr = %s", stderr.String())
	}
}

func TestDeepNestingIsAnErrorNotACrash(t *testing.T) {
	path := recipeFile(t, "recipe \"a\" {\n version = "+strings.Repeat("(", 16000)+"\n}\n")
	var stdout, stderr bytes.Buffer
	if code := Execute([]string{"validate", "--no-color", path}, &stdout, &stderr); code != exitInvalid {
		t.Errorf("exit code = %d", code)
	}
	if !strings.Contains(stderr.String(), "File too complex") {
		t.Errorf("stderr = %.300s", stderr.String())
	}
}
