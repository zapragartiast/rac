package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The exit code is how a script tells a problem with the pipeline, such as a
// wrong path, from a problem with a file's content. Every command that reads a
// file has to give the same answer, so each one runs here.
func TestUnreadableRecipeExitsTwoEverywhere(t *testing.T) {
	withDetector(t, goodMachine)
	missing := filepath.Join(t.TempDir(), "typo.rcp")
	for name, args := range map[string][]string{
		"validate":    {"validate", missing},
		"lock":        {"lock", missing},
		"lock update": {"lock", "update", missing},
		"plan":        {"plan", missing},
		"status":      {"status", "--recipe", missing},
		"evaluate":    {"evaluate", "--recipe", missing},
		"reconcile":   {"reconcile", "--recipe", missing},
	} {
		t.Run(name, func(t *testing.T) {
			var out, errb bytes.Buffer
			if code := Execute(args, &out, &errb); code != exitUsage {
				t.Errorf("exit %d, want %d\n%s", code, exitUsage, errb.String())
			}
			if !strings.Contains(errb.String(), "Cannot read Recipe") {
				t.Errorf("stderr = %q", errb.String())
			}
			if strings.Contains(errb.String(), errUnreadable.Error()) {
				t.Errorf("the marker error was printed: %q", errb.String())
			}
		})
	}
}

// plan and deploy need a real Recipe to get as far as the lock, so the lock is
// replaced with a directory, which is not a regular file.
func TestUnreadableLockExitsTwoEverywhere(t *testing.T) {
	for name, args := range map[string]func(path string) []string{
		"lock":        func(path string) []string { return []string{"lock", path} },
		"lock update": func(path string) []string { return []string{"lock", "update", path} },
		"plan":        func(path string) []string { return []string{"plan", path} },
		"doctor":      func(path string) []string { return []string{"doctor", path} },
	} {
		t.Run(name, func(t *testing.T) {
			withDetector(t, goodMachine)
			path := copyExample(t)
			if err := os.Mkdir(filepath.Join(filepath.Dir(path), "recipe.lock"), 0o750); err != nil {
				t.Fatal(err)
			}
			var out, errb bytes.Buffer
			if code := Execute(args(path), &out, &errb); code != exitUsage {
				t.Errorf("exit %d, want %d\n%s", code, exitUsage, errb.String())
			}
			if !strings.Contains(errb.String(), "Cannot read lock") {
				t.Errorf("stderr = %q", errb.String())
			}
		})
	}
}

func TestDeployWithAnUnreadableInputExitsTwo(t *testing.T) {
	for name, tt := range map[string]struct {
		breakIt func(t *testing.T, recipePath, lockPath string)
		want    string
	}{
		"recipe": {
			breakIt: func(t *testing.T, recipePath, _ string) {
				t.Helper()
				if err := os.Remove(recipePath); err != nil {
					t.Fatal(err)
				}
			},
			want: "Cannot read Recipe",
		},
		"lock": {
			breakIt: func(t *testing.T, _, lockPath string) {
				t.Helper()
				if err := os.Remove(lockPath); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(lockPath, 0o750); err != nil {
					t.Fatal(err)
				}
			},
			want: "Cannot read lock",
		},
	} {
		t.Run(name, func(t *testing.T) {
			withDetector(t, goodMachine)
			path := copyExample(t)
			dir := filepath.Dir(path)
			planFile := filepath.Join(dir, "plan.json")
			var out, errb bytes.Buffer
			if code := Execute([]string{"plan", path, "-out", planFile}, &out, &errb); code != exitOK {
				t.Fatalf("plan: exit %d\n%s", code, errb.String())
			}
			tt.breakIt(t, path, filepath.Join(dir, "recipe.lock"))
			errb.Reset()
			if code := Execute([]string{"deploy", planFile, "--recipe", path}, &out, &errb); code != exitUsage {
				t.Errorf("exit %d, want %d\n%s", code, exitUsage, errb.String())
			}
			if !strings.Contains(errb.String(), tt.want) {
				t.Errorf("stderr = %q", errb.String())
			}
		})
	}
}

// A file that was read and is wrong stays exit 1, so that the two cases can be
// told apart at all.
func TestWrongContentStillExitsOne(t *testing.T) {
	withDetector(t, goodMachine)

	badRecipe := filepath.Join(t.TempDir(), "recipe.rcp")
	if err := os.WriteFile(badRecipe, []byte("this is not a recipe"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, args := range map[string][]string{
		"validate": {"validate", "--no-color", badRecipe},
		"lock":     {"lock", "--no-color", badRecipe},
		"plan":     {"plan", "--no-color", badRecipe},
		"status":   {"status", "--no-color", "--recipe", badRecipe},
	} {
		t.Run(name, func(t *testing.T) {
			var out, errb bytes.Buffer
			if code := Execute(args, &out, &errb); code != exitInvalid {
				t.Errorf("exit %d, want %d\n%s", code, exitInvalid, errb.String())
			}
		})
	}

	t.Run("a lock that reads and is wrong", func(t *testing.T) {
		path := copyExample(t)
		if err := os.WriteFile(filepath.Join(filepath.Dir(path), "recipe.lock"), []byte("not a lock"), 0o600); err != nil {
			t.Fatal(err)
		}
		for _, args := range [][]string{{"lock", "--no-color", path}, {"doctor", path}} {
			var out, errb bytes.Buffer
			if code := Execute(args, &out, &errb); code != exitInvalid {
				t.Errorf("%s: exit %d, want %d\n%s", args[0], code, exitInvalid, errb.String())
			}
		}
	})
}

// A first run has no lock yet, which is not a failure to read one.
func TestMissingLockIsNotUnreadable(t *testing.T) {
	withDetector(t, goodMachine)
	path := copyExample(t)
	var out, errb bytes.Buffer
	if code := Execute([]string{"lock", "--no-color", path}, &out, &errb); code != exitOK {
		t.Errorf("exit %d\n%s", code, errb.String())
	}
}
