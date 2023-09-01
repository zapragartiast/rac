// Package lock reads and writes recipe.lock, the pinned resolution of a
// Recipe's backends and adapters. The same Recipe and the same lock always
// produce the same plan.
package lock

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/gohcl"
	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/zclconf/go-cty/cty"
)

// Lock is the content of a recipe.lock file.
type Lock struct {
	Recipe   Recipe    `hcl:"recipe,block"`
	Backends []Backend `hcl:"backend,block"`
	Adapters []Adapter `hcl:"adapter,block"`
}

// Recipe records which Recipe the lock was resolved for.
type Recipe struct {
	Name    string `hcl:"name,label"`
	Version string `hcl:"version"`
	// Digest is the sha256 of the Recipe source at resolution time.
	Digest string `hcl:"digest"`
}

// Backend pins one backend.
type Backend struct {
	Name       string `hcl:"name,label"`
	Constraint string `hcl:"constraint"`
	Resolved   string `hcl:"resolved"`
}

// Adapter pins the adapter chosen for one capability.
type Adapter struct {
	Name     string `hcl:"name,label"`
	Provides string `hcl:"provides"`
	Version  string `hcl:"version"`
	Backend  string `hcl:"backend"`
	Provider string `hcl:"provider,optional"`
	Resolved string `hcl:"resolved,optional"`
	Checksum string `hcl:"checksum"`
}

// PathFor returns the lock path for a Recipe path: recipe.rcp → recipe.lock.
func PathFor(recipePath string) string {
	return strings.TrimSuffix(recipePath, filepath.Ext(recipePath)) + ".lock"
}

// Backend returns the pinned backend with the given name.
func (l *Lock) Backend(name string) (Backend, bool) {
	for _, b := range l.Backends {
		if b.Name == name {
			return b, true
		}
	}
	return Backend{}, false
}

// AdapterFor returns the adapter pinned for a capability.
func (l *Lock) AdapterFor(capability string) (Adapter, bool) {
	for _, a := range l.Adapters {
		if a.Provides == capability {
			return a, true
		}
	}
	return Adapter{}, false
}

// Read loads a lock file. It returns (nil, nil, nil) when the file does not
// exist, which is how a first resolution starts.
func Read(path string) (*Lock, map[string]*hcl.File, hcl.Diagnostics) {
	src, err := os.ReadFile(path) //nolint:gosec // the lock sits next to the Recipe the user named
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, hcl.Diagnostics{{Severity: hcl.DiagError, Summary: "Cannot read lock",
			Detail: fmt.Sprintf("Reading %s failed: %s.", path, err)}}
	}
	return Parse(path, src)
}

// Parse decodes lock content.
func Parse(filename string, src []byte) (*Lock, map[string]*hcl.File, hcl.Diagnostics) {
	p := hclparse.NewParser()
	f, diags := p.ParseHCL(src, filename)
	if diags.HasErrors() || f == nil {
		return nil, p.Files(), diags
	}
	var l Lock
	diags = append(diags, gohcl.DecodeBody(f.Body, nil, &l)...)
	if diags.HasErrors() {
		return nil, p.Files(), diags
	}
	return &l, p.Files(), diags
}

const header = "# This file is maintained by rcp. Do not edit it by hand.\n" +
	"# Refresh resolved versions with \"rcp lock update\".\n\n"

// Encode renders the lock canonically: backends and adapters sorted by name,
// so the same resolution always produces the same bytes.
func (l *Lock) Encode() []byte {
	backends := slices.Clone(l.Backends)
	slices.SortFunc(backends, func(a, b Backend) int { return strings.Compare(a.Name, b.Name) })
	adapters := slices.Clone(l.Adapters)
	slices.SortFunc(adapters, func(a, b Adapter) int { return strings.Compare(a.Name, b.Name) })

	f := hclwrite.NewEmptyFile()
	body := f.Body()
	body.AppendUnstructuredTokens(hclwrite.Tokens{{Type: hclsyntax.TokenComment, Bytes: []byte(header)}})

	rb := body.AppendNewBlock("recipe", []string{l.Recipe.Name}).Body()
	setString(rb, "version", l.Recipe.Version)
	setString(rb, "digest", l.Recipe.Digest)

	for _, b := range backends {
		body.AppendNewline()
		bb := body.AppendNewBlock("backend", []string{b.Name}).Body()
		setString(bb, "constraint", b.Constraint)
		setString(bb, "resolved", b.Resolved)
	}
	for _, a := range adapters {
		body.AppendNewline()
		ab := body.AppendNewBlock("adapter", []string{a.Name}).Body()
		setString(ab, "provides", a.Provides)
		setString(ab, "version", a.Version)
		setString(ab, "backend", a.Backend)
		if a.Provider != "" {
			setString(ab, "provider", a.Provider)
		}
		if a.Resolved != "" {
			setString(ab, "resolved", a.Resolved)
		}
		setString(ab, "checksum", a.Checksum)
	}
	return hclwrite.Format(f.Bytes())
}

func setString(b *hclwrite.Body, name, v string) { b.SetAttributeValue(name, cty.StringVal(v)) }

// Write stores the lock at path atomically and reports whether the file
// changed. An unchanged lock is not rewritten.
func Write(path string, l *Lock) (changed bool, err error) {
	data := l.Encode()
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, data) { //nolint:gosec // see Read
		return false, nil
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".recipe.lock-*")
	if err != nil {
		return false, err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return false, err
	}
	if err := tmp.Close(); err != nil {
		return false, err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil { //nolint:gosec // the lock holds no secrets and belongs in version control
		return false, err
	}
	return true, os.Rename(tmp.Name(), path)
}
