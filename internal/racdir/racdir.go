// Package racdir guards the .rac directory. Everything in it is trusted: the
// state store, the deploy key, and the OpenTofu workspace, whose files OpenTofu
// loads and acts on. A .rac that came from a repository, an archive or a cache
// could run code on this machine, so rcp uses only one it made itself: a real
// directory, owned by this user, that nobody else can open.
//
// The check tells a directory rcp made from one git checked out or an archive
// unpacked under the usual umask of 022 or 002, which leaves it open to others.
// Under a umask of 077 the two look alike; the .gitignore rcp writes is what
// keeps .rac out of a repository in the first place.
package racdir

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// ErrUntrusted means a .rac directory was not made by rcp on this machine.
var ErrUntrusted = errors.New("untrusted .rac directory")

// gitignore keeps the whole directory, itself included, out of git.
const gitignore = `# Written by rcp. Never commit this directory: it holds the deploy key, the
# state, and the OpenTofu workspace, which runs whatever it contains.
*
`

// Ensure makes dir with mode 0700 when it does not exist, refuses one rcp did
// not make, and keeps a .gitignore in it.
func Ensure(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := Check(dir); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(dir, ".gitignore"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // inside the checked directory
	if errors.Is(err, fs.ErrExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := f.WriteString(gitignore); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// CheckIfPresent is Check for a directory that may not exist yet: one that
// does not is fine, since rcp makes it when it first needs it.
func CheckIfPresent(dir string) error {
	if _, err := os.Lstat(dir); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return Check(dir)
}

// Check refuses dir unless it is a real directory, owned by this user, with
// no permission for anyone else.
func Check(dir string) error {
	fi, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	switch {
	case fi.Mode()&fs.ModeSymlink != 0:
		return untrusted(dir, "it is a symbolic link")
	case !fi.IsDir():
		return untrusted(dir, "it is not a directory")
	case fi.Mode().Perm()&0o077 != 0:
		return untrusted(dir, fmt.Sprintf("it has mode %04o, and rcp makes it 0700", fi.Mode().Perm()))
	}
	if !ownedByMe(fi) {
		return untrusted(dir, "another user owns it")
	}
	return nil
}

func untrusted(dir, why string) error {
	return fmt.Errorf("%w: %s was not made by rcp on this machine: %s. "+
		"A .rac from a repository, an archive or a cache can run code on this machine through OpenTofu and Ansible, "+
		"and can send your secrets elsewhere. Delete it if it came from anywhere else, and never commit .rac. "+
		"If you made it yourself, run chmod 700 on it", ErrUntrusted, dir, why)
}
