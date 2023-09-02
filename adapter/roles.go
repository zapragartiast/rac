package adapter

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"path"
	"slices"
)

// RolesFS holds the Ansible roles, the procedure knowledge of the adapters
// that configure hosts. Each adapter names its role in its manifest, and the
// role's content is part of the adapter's checksum: a changed procedure is a
// changed adapter, which the lock notices.
//
//go:embed all:roles
var RolesFS embed.FS

// roleDigest hashes every file of a role, names included.
func roleDigest(role string) string {
	root := path.Join("roles", role)
	var files []string
	err := fs.WalkDir(RolesFS, root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		panic(fmt.Sprintf("adapter role %s: %s", role, err))
	}
	slices.Sort(files)
	h := sha256.New()
	for _, f := range files {
		b, err := RolesFS.ReadFile(f)
		if err != nil {
			panic(fmt.Sprintf("adapter role %s: %s", role, err))
		}
		_, _ = fmt.Fprintf(h, "%s %d\n", f, len(b))
		_, _ = h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil))
}
