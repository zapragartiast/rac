package deploykey

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadOrCreate(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".rac", "deploy_key")
	k1, err := LoadOrCreate(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(k1.Public, "ssh-ed25519 ") || !strings.HasPrefix(k1.Fingerprint, "SHA256:") {
		t.Errorf("unexpected key %q %q", k1.Public, k1.Fingerprint)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("private key mode = %v", fi.Mode().Perm())
	}
	k2, err := LoadOrCreate(path)
	if err != nil {
		t.Fatal(err)
	}
	if k1.Fingerprint != k2.Fingerprint {
		t.Error("a second call must load the same key, not generate a new one")
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadOrCreate(path); err == nil {
		t.Error("a world-readable private key must be refused")
	}
}
