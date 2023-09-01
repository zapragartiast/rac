// Package resolve maps a Recipe to capabilities, selects the adapter and the
// backend for each, and records the choice in recipe.lock.
//
// Backends are detected once, at the first resolution, and pinned. Every
// later run uses the locked choice or fails loudly: RaC never falls back to
// another backend silently, because OpenTofu and Terraform state diverge.
package resolve

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/hashicorp/hcl/v2"

	"radiant/rac/adapter"
	"radiant/rac/backend"
	"radiant/rac/lock"
	"radiant/rac/recipe"
)

// Options configures a resolution.
type Options struct {
	Registry *adapter.Registry
	Detector backend.Detector
	// Update re-selects adapters and re-pins backend versions instead of
	// reusing the lock. The locked backend choice is kept even then:
	// switching backend is a separate, explicit operation.
	Update bool
	// AllowBackendDrift accepts an installed backend outside the locked
	// constraint, with a warning.
	AllowBackendDrift bool
}

// Binding is the resolution of one Recipe block.
type Binding struct {
	Source      string
	Requirement adapter.Requirement
	Adapter     adapter.Manifest
	Backend     string
	// Resolved is the release series the adapter will install, such as
	// "22.x"; empty when the ingredient has no version.
	Resolved string

	ref string
}

// Selection is the backend chosen for one family.
type Selection struct {
	Spec         backend.Spec
	Availability backend.Availability
	Constraint   string
}

// Result is a complete resolution.
type Result struct {
	Bindings []Binding
	Backends []Selection
	Lock     *lock.Lock
}

// Digest returns the digest recorded for Recipe source in the lock.
func Digest(src []byte) string {
	sum := sha256.Sum256(src)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// Resolve resolves r. src is the Recipe source, used for its digest; existing
// is the current lock, or nil when there is none.
func Resolve(ctx context.Context, r *recipe.Recipe, src []byte, existing *lock.Lock, opts Options) (*Result, hcl.Diagnostics) {
	var diags hcl.Diagnostics
	if existing != nil && existing.Recipe.Name != r.Name {
		return nil, hcl.Diagnostics{errorAt(r.NameRange, "Lock belongs to another Recipe",
			"The lock was resolved for Recipe %q, not %q. Remove it or point rcp at the matching Recipe.", existing.Recipe.Name, r.Name)}
	}

	needs := requirements(r)
	bindings := make([]Binding, 0, len(needs))
	for _, n := range needs {
		b, d := bindAdapter(n, existing, opts)
		diags = append(diags, d...)
		if d.HasErrors() {
			continue
		}
		bindings = append(bindings, b)
	}
	diags = append(diags, checkOutputs(r, bindings)...)
	if diags.HasErrors() {
		return nil, diags
	}

	selections, d := selectBackends(ctx, r, bindings, existing, opts)
	diags = append(diags, d...)
	if diags.HasErrors() {
		return nil, diags
	}
	byFamily := map[backend.Family]string{}
	for _, s := range selections {
		byFamily[s.Spec.Family] = s.Spec.Name
	}
	for i := range bindings {
		bindings[i].Backend = byFamily[familyOf(bindings[i].Adapter)]
	}

	return &Result{
		Bindings: bindings,
		Backends: selections,
		Lock:     buildLock(r, src, bindings, selections),
	}, diags
}

// bindAdapter selects the adapter for one requirement: the locked one when
// there is a lock, otherwise the first registered adapter that accepts it.
func bindAdapter(n need, existing *lock.Lock, opts Options) (Binding, hcl.Diagnostics) {
	capability := n.req.Capability.String()
	b := Binding{Source: n.source, Requirement: n.req, ref: n.ref}

	if existing != nil && !opts.Update {
		if pinned, ok := existing.AdapterFor(capability); ok {
			m, ok := opts.Registry.Get(pinned.Name)
			switch {
			case !ok:
				return b, hcl.Diagnostics{errorAt(n.rng, "Locked adapter unavailable",
					"recipe.lock pins adapter %s for %s, but this rcp does not include it. Run \"rcp lock update\" to choose again.", pinned.Name, n.source)}
			case m.Version != pinned.Version || m.Checksum() != pinned.Checksum:
				return b, hcl.Diagnostics{errorAt(n.rng, "Locked adapter changed",
					"recipe.lock pins %s %s (%s), but this rcp has %s %s (%s). Run \"rcp lock update\" to accept it.",
					pinned.Name, pinned.Version, short(pinned.Checksum), m.Name, m.Version, short(m.Checksum()))}
			}
			resolved, err := m.Match(n.req)
			if err != nil {
				return b, hcl.Diagnostics{errorAt(n.rng, "Recipe no longer fits the locked adapter",
					"%s: adapter %s %s. Run \"rcp lock update\" to choose again.", n.source, m.Name, err)}
			}
			if resolved != pinned.Resolved {
				return b, hcl.Diagnostics{errorAt(n.rng, "Recipe differs from the lock",
					"recipe.lock pins %s at %s, but the Recipe now resolves to %s. Run \"rcp lock update\" to re-pin it.",
					n.source, orNone(pinned.Resolved), orNone(resolved))}
			}
			b.Adapter, b.Resolved = m, resolved
			return b, nil
		}
	}

	candidates := opts.Registry.Providing(n.req.Capability)
	if len(candidates) == 0 {
		return b, hcl.Diagnostics{errorAt(n.rng, "No adapter for capability",
			"%s needs %s, and no adapter in this release of RaC provides it.", n.source, capability)}
	}
	reasons := make([]string, 0, len(candidates))
	for _, m := range candidates {
		resolved, err := m.Match(n.req)
		if err == nil {
			b.Adapter, b.Resolved = m, resolved
			return b, nil
		}
		reasons = append(reasons, fmt.Sprintf("%s %s", m.Name, err))
	}
	return b, hcl.Diagnostics{errorAt(n.rng, "No adapter accepts this block",
		"%s needs %s, but no adapter accepts it: %s.", n.source, capability, strings.Join(reasons, "; "))}
}

// checkOutputs requires every reference in the application's environment to
// name an output the referenced ingredient's adapter produces.
func checkOutputs(r *recipe.Recipe, bindings []Binding) hcl.Diagnostics {
	if r.Application == nil {
		return nil
	}
	byRef := map[string]adapter.Manifest{}
	for _, b := range bindings {
		byRef[b.ref] = b.Adapter
	}
	var diags hcl.Diagnostics
	for _, tr := range r.Application.Environment.Variables() {
		parts := traversalNames(tr)
		if len(parts) < 2 {
			continue
		}
		ref, output := strings.Join(parts[:len(parts)-1], "."), parts[len(parts)-1]
		m, ok := byRef[ref]
		if !ok || m.HasOutput(output) {
			continue
		}
		diags = append(diags, errorAt(tr.SourceRange(), "Unknown output",
			"%s has no output %q. Its adapter %s produces: %s.", ref, output, m.Name, strings.Join(m.Outputs, ", ")))
	}
	return diags
}

func traversalNames(tr hcl.Traversal) []string {
	names := []string{tr.RootName()}
	for _, step := range tr[1:] {
		a, ok := step.(hcl.TraverseAttr)
		if !ok {
			return nil
		}
		names = append(names, a.Name)
	}
	return names
}

func buildLock(r *recipe.Recipe, src []byte, bindings []Binding, selections []Selection) *lock.Lock {
	l := &lock.Lock{Recipe: lock.Recipe{Name: r.Name, Version: r.Version, Digest: Digest(src)}}
	for _, s := range selections {
		l.Backends = append(l.Backends, lock.Backend{
			Name: s.Spec.Name, Constraint: s.Constraint, Resolved: s.Availability.Version,
		})
	}
	for _, b := range bindings {
		support, _ := b.Adapter.Backend(b.Backend)
		l.Adapters = append(l.Adapters, lock.Adapter{
			Name: b.Adapter.Name, Provides: b.Adapter.Provides, Version: b.Adapter.Version,
			Backend: b.Backend, Provider: support.Provider, Resolved: b.Resolved,
			Checksum: b.Adapter.Checksum(),
		})
	}
	return l
}

func errorAt(rng hcl.Range, summary, detail string, args ...any) *hcl.Diagnostic {
	r := rng
	return &hcl.Diagnostic{Severity: hcl.DiagError, Summary: summary, Detail: fmt.Sprintf(detail, args...), Subject: &r}
}

func warningAt(rng hcl.Range, summary, detail string, args ...any) *hcl.Diagnostic {
	d := errorAt(rng, summary, detail, args...)
	d.Severity = hcl.DiagWarning
	return d
}

func short(checksum string) string {
	if len(checksum) > len("sha256:")+8 {
		return checksum[:len("sha256:")+8] + "…"
	}
	return checksum
}

func orNone(s string) string {
	if s == "" {
		return "no version"
	}
	return s
}
