// Package lock reads and writes recipe.lock, the pinned resolution of a
// Recipe's backends and adapters. The same Recipe and the same lock always
// produce the same plan.
package lock

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/hashicorp/go-version"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/gohcl"
	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/zclconf/go-cty/cty"

	"radiant/rac/backend"
	"radiant/rac/internal/source"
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
	Name string `hcl:"name,label"`
	// Constraint records the range the backend was resolved against. It is not
	// an input: every run computes the range from this rcp and the adapters, so
	// a lock cannot widen it and rcp lock rewrites a value that differs.
	Constraint string `hcl:"constraint"`
	Resolved   string `hcl:"resolved"`
	// DefRange is where the block is; it is not part of the lock's content.
	DefRange hcl.Range `hcl:",def_range"`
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
	src, err := source.Read(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, source.ReadFailure("Cannot read lock", path, err)
	}
	return Parse(path, src)
}

// Parse decodes lock content.
func Parse(filename string, src []byte) (*Lock, map[string]*hcl.File, hcl.Diagnostics) {
	if diags := source.Check(filename, src); diags.HasErrors() {
		return nil, map[string]*hcl.File{filename: {Bytes: src}}, diags
	}
	p := hclparse.NewParser()
	f, diags := p.ParseHCL(src, filename)
	if diags.HasErrors() || f == nil {
		return nil, p.Files(), diags
	}
	// Decoding evaluates expressions, so this has to come first.
	diags = append(diags, checkLiterals(f.Body)...)
	if diags.HasErrors() {
		return nil, p.Files(), diags
	}
	var l Lock
	diags = append(diags, gohcl.DecodeBody(f.Body, nil, &l)...)
	if diags.HasErrors() {
		return nil, p.Files(), diags
	}
	diags = append(diags, checkBackends(&l)...)
	if diags.HasErrors() {
		return nil, p.Files(), diags
	}
	return &l, p.Files(), diags
}

// checkLiterals requires every value in a lock to be a plain string. rcp only
// ever writes those, and a lock usually arrives with a repository: left to the
// decoder, a few kilobytes of nested "for" expressions exhaust memory and one
// huge number takes minutes to print.
func checkLiterals(body hcl.Body) hcl.Diagnostics {
	b, ok := body.(*hclsyntax.Body)
	if !ok {
		return hcl.Diagnostics{{Severity: hcl.DiagError, Summary: "Invalid lock",
			Detail: "A lock is written in HCL native syntax."}}
	}
	return checkBody(b)
}

func checkBody(b *hclsyntax.Body) hcl.Diagnostics {
	var diags hcl.Diagnostics
	attrs := slices.SortedFunc(maps.Values(b.Attributes), func(x, y *hclsyntax.Attribute) int {
		return cmp.Compare(x.SrcRange.Start.Byte, y.SrcRange.Start.Byte)
	})
	for _, a := range attrs {
		v, ok := source.LiteralString(a.Expr)
		switch {
		case !ok:
			diags = append(diags, lockError(a.Expr.Range(), "Expression not allowed in lock",
				fmt.Sprintf("%q must be a plain string. A lock holds no expressions.", a.Name)))
		case !printable(v):
			diags = append(diags, lockError(a.Expr.Range(), "Invalid lock value",
				fmt.Sprintf("%q holds a control or formatting character.", a.Name)))
		}
	}
	for _, block := range b.Blocks {
		for i, label := range block.Labels {
			if !printable(label) {
				diags = append(diags, lockError(block.LabelRanges[i], "Invalid lock value",
					fmt.Sprintf("A label of %q holds a control or formatting character.", block.Type)))
			}
		}
		diags = append(diags, checkBody(block.Body)...)
	}
	return diags
}

// printable reports text that is safe to print on one line of a terminal. It
// excludes ESC, line breaks and the bidirectional overrides that make text read
// differently from what it is.
func printable(s string) bool {
	return utf8.ValidString(s) && !strings.ContainsFunc(s, func(r rune) bool {
		return unicode.IsControl(r) || unicode.Is(unicode.Cf, r)
	})
}

// checkBackends refuses backend blocks no resolution can produce. Reading past
// them would pick a backend by file order, so a lock merged from two branches
// could move a deployment from OpenTofu to Terraform without anyone choosing it.
func checkBackends(l *Lock) hcl.Diagnostics {
	var diags hcl.Diagnostics
	byFamily := map[backend.Family]string{}
	for i := range l.Backends {
		b := &l.Backends[i]
		s, ok := backend.Lookup(b.Name)
		if !ok {
			diags = append(diags, lockError(b.DefRange, "Unknown backend in lock",
				fmt.Sprintf("This rcp cannot drive a backend named %q. Correct the block, or delete the lock and run \"rcp lock\".", b.Name)))
			continue
		}
		if other, taken := byFamily[s.Family]; taken {
			diags = append(diags, lockError(b.DefRange, "Conflicting backends in lock",
				fmt.Sprintf("The lock pins both %s and %s for the %s phase, and a deployment uses one. Keep the one that created this deployment.", other, b.Name, s.Family)))
		}
		byFamily[s.Family] = b.Name
		if _, err := version.NewConstraint(b.Constraint); err != nil {
			diags = append(diags, lockError(b.DefRange, "Invalid constraint in lock",
				fmt.Sprintf("%q is not a version constraint. Correct it, or delete the lock and run \"rcp lock\".", b.Constraint)))
		}
	}
	return diags
}

func lockError(rng hcl.Range, summary, detail string) *hcl.Diagnostic {
	return &hcl.Diagnostic{Severity: hcl.DiagError, Summary: summary, Detail: detail, Subject: &rng}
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
