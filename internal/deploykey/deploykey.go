// Package deploykey manages the dedicated SSH key RaC deploys with. The
// private key never leaves the machine; only the public key is sent to the
// provider.
package deploykey

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/ssh"

	"radiant/rac/internal/racdir"
)

// Key is a loaded deploy key.
type Key struct {
	// Path is the private key file.
	Path string
	// Public is the public key in authorized_keys format, without a newline.
	Public string
	// Fingerprint is the SHA256 fingerprint of the public key.
	Fingerprint string
	Signer      ssh.Signer
}

// PathFor returns the deploy key path for a Recipe: <dir>/.rac/deploy_key.
func PathFor(recipePath string) string {
	return filepath.Join(filepath.Dir(recipePath), ".rac", "deploy_key")
}

// LoadOrCreate loads the key at path, generating an ed25519 key first when
// none exists. A private key readable by others is refused.
func LoadOrCreate(path string) (*Key, error) {
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		if err := generate(path); err != nil {
			return nil, err
		}
	}
	return Load(path)
}

// Load loads the existing key at path. A private key readable by others is
// refused.
func Load(path string) (*Key, error) {
	if err := racdir.Check(filepath.Dir(path)); err != nil {
		return nil, err
	}
	fi, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if fi.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("deploy key %s is accessible by other users (mode %v); run chmod 600", path, fi.Mode().Perm())
	}
	return load(path)
}

func generate(path string) error {
	if err := racdir.Ensure(filepath.Dir(path)); err != nil {
		return err
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	block, err := ssh.MarshalPrivateKey(priv, "rac deploy key")
	if err != nil {
		return err
	}
	// O_EXCL: never overwrite a key another process just created.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // path is the RaC state directory
	if err != nil {
		return err
	}
	if err := pem.Encode(f, block); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	sshPub, err := ssh.NewPublicKey(pub)
	if err != nil {
		return err
	}
	return os.WriteFile(path+".pub", ssh.MarshalAuthorizedKey(sshPub), 0o644) //nolint:gosec // a public key
}

func load(path string) (*Key, error) {
	raw, err := os.ReadFile(path) //nolint:gosec // path is the RaC state directory
	if err != nil {
		return nil, err
	}
	signer, err := ssh.ParsePrivateKey(raw)
	if err != nil {
		return nil, fmt.Errorf("deploy key %s: %w", path, err)
	}
	pub := signer.PublicKey()
	return &Key{
		Path:        path,
		Public:      strings.TrimSpace(string(ssh.MarshalAuthorizedKey(pub))),
		Fingerprint: ssh.FingerprintSHA256(pub),
		Signer:      signer,
	}, nil
}
