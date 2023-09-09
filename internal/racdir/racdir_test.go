package racdir_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"radiant/rac/internal/racdir"
)

func TestEnsureMakesAPrivateIgnoredDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".rac")
	if err := racdir.Ensure(dir); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o700 {
		t.Errorf("mode = %04o, want 0700", fi.Mode().Perm())
	}
	ignore, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil || !strings.HasSuffix(string(ignore), "\n*\n") {
		t.Errorf(".gitignore = %q, %v", ignore, err)
	}

	// A .gitignore someone edited is kept.
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("mine\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := racdir.Ensure(dir); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, ".gitignore")); string(b) != "mine\n" {
		t.Errorf(".gitignore was overwritten: %q", b)
	}
}

// What git checks out or an archive unpacks under the usual umask is open to
// others, unlike what rcp makes. That is how a .rac carrying planted files is
// told from one rcp made.
func TestCheckRefusesWhatRcpDidNotMake(t *testing.T) {
	base := t.TempDir()
	cloned := filepath.Join(base, "cloned")
	if err := os.Mkdir(cloned, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(cloned, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(base, "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	mine := filepath.Join(base, "mine")
	if err := racdir.Ensure(mine); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "link")
	if err := os.Symlink(mine, link); err != nil {
		t.Fatal(err)
	}

	for dir, want := range map[string]string{
		cloned: "it has mode 0755", file: "not a directory", link: "symbolic link",
	} {
		err := racdir.Check(dir)
		if err == nil || !errors.Is(err, racdir.ErrUntrusted) || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", filepath.Base(dir), err, want)
		}
		if err := racdir.Ensure(dir); err == nil {
			t.Errorf("Ensure(%s) must refuse it", filepath.Base(dir))
		}
	}
	if err := racdir.Check(mine); err != nil {
		t.Errorf("a directory rcp made must pass: %v", err)
	}
}
