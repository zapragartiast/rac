package resolve

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/go-version"
	"github.com/hashicorp/hcl/v2"

	"radiant/rac/adapter"
	"radiant/rac/backend"
	"radiant/rac/lock"
	"radiant/rac/recipe"
)

// familyOf returns the family an adapter renders for. All of an adapter's
// backends belong to one family.
func familyOf(m adapter.Manifest) backend.Family {
	for _, b := range m.Backends {
		if s, ok := backend.Lookup(b.Name); ok {
			return s.Family
		}
	}
	return ""
}

// selectBackends picks one backend per family the bindings need.
func selectBackends(ctx context.Context, r *recipe.Recipe, bindings []Binding, existing *lock.Lock, opts Options) ([]Selection, hcl.Diagnostics) {
	var (
		diags      hcl.Diagnostics
		selections []Selection
	)
	for _, f := range backend.Families() {
		var adapters []adapter.Manifest
		for _, b := range bindings {
			if familyOf(b.Adapter) == f {
				adapters = append(adapters, b.Adapter)
			}
		}
		if len(adapters) == 0 {
			continue
		}
		var (
			s Selection
			d hcl.Diagnostics
		)
		if pinned, ok := lockedBackend(existing, f); ok {
			s, d = useLockedBackend(ctx, r.DefRange, pinned, adapters, opts)
		} else {
			s, d = detectBackend(ctx, r.DefRange, f, adapters, opts)
		}
		diags = append(diags, d...)
		if !d.HasErrors() {
			selections = append(selections, s)
		}
	}
	return selections, diags
}

// FamilyCheck is the verdict on one backend family.
type FamilyCheck struct {
	Family backend.Family
	// Backend is the backend that would be used, or the pinned one that cannot
	// be. It is empty when nothing is pinned and nothing is usable.
	Backend string
	// Constraint is the range the installed version has to be in. It is empty
	// when nothing is pinned and nothing is usable.
	Constraint string
	Usable     bool
	// Summary and Detail say why the family is not usable, in the words a
	// resolution would use.
	Summary, Detail string
}

// CheckBackends applies the rules of a resolution to the machine without
// needing a Recipe, so doctor cannot pass what lock, plan and deploy refuse.
// existing may be nil. Every family is checked because every Recipe this release
// accepts needs a server and an application; a Platform Recipe would change that.
// It does not consider --allow-backend-drift.
func CheckBackends(ctx context.Context, existing *lock.Lock, opts Options) []FamilyCheck {
	families := backend.Families()
	out := make([]FamilyCheck, 0, len(families))
	for _, f := range families {
		adapters := lockedAdapters(existing, opts.Registry, f)
		c := FamilyCheck{Family: f}
		var (
			s Selection
			d hcl.Diagnostics
		)
		if pinned, ok := lockedBackend(existing, f); ok {
			spec, _ := backend.Lookup(pinned.Name)
			c.Backend, c.Constraint = spec.Name, spec.Constraint(minVersion(spec.Name, adapters))
			s, d = useLockedBackend(ctx, hcl.Range{}, pinned, adapters, opts)
		} else {
			s, d = detectBackend(ctx, hcl.Range{}, f, adapters, opts)
		}
		if d.HasErrors() {
			for _, diag := range d {
				if diag.Severity == hcl.DiagError {
					c.Summary, c.Detail = diag.Summary, diag.Detail
					break
				}
			}
		} else {
			c.Usable, c.Backend, c.Constraint = true, s.Spec.Name, s.Constraint
		}
		out = append(out, c)
	}
	return out
}

// lockedAdapters returns the adapters a lock pins that render for family f. An
// adapter this rcp does not include is left out: a resolution reports that one
// itself, and it says nothing about the backend.
func lockedAdapters(existing *lock.Lock, reg *adapter.Registry, f backend.Family) []adapter.Manifest {
	if existing == nil || reg == nil {
		return nil
	}
	var out []adapter.Manifest
	for _, a := range existing.Adapters {
		if m, ok := reg.Get(a.Name); ok && familyOf(m) == f {
			out = append(out, m)
		}
	}
	return out
}

func lockedBackend(existing *lock.Lock, f backend.Family) (lock.Backend, bool) {
	if existing == nil {
		return lock.Backend{}, false
	}
	for _, b := range existing.Backends {
		if s, ok := backend.Lookup(b.Name); ok && s.Family == f {
			return b, true
		}
	}
	return lock.Backend{}, false
}

// useLockedBackend honours the lock's backend choice or fails. It never
// falls back to another backend of the same family.
func useLockedBackend(ctx context.Context, rng hcl.Range, pinned lock.Backend, adapters []adapter.Manifest, opts Options) (Selection, hcl.Diagnostics) {
	spec, _ := backend.Lookup(pinned.Name)
	if missing := unsupportedBy(spec.Name, adapters); len(missing) > 0 {
		return Selection{}, hcl.Diagnostics{errorAt(rng, "Locked backend not supported",
			"recipe.lock pins %s, but adapter %s does not support it.", spec.Name, strings.Join(missing, ", "))}
	}

	constraint := spec.Constraint(minVersion(spec.Name, adapters))
	avail := opts.Detector.Detect(ctx, spec)
	if !avail.Found {
		return Selection{}, hcl.Diagnostics{errorAt(rng, "Locked backend not available",
			"recipe.lock pins %s %s, but %s. RaC never falls back to another backend silently; install %s %s.",
			spec.Name, pinned.Resolved, avail.Reason, spec.Name, constraint)}
	}

	var diags hcl.Diagnostics
	if !backend.Satisfies(avail.Version, constraint) {
		if !opts.AllowBackendDrift {
			return Selection{}, hcl.Diagnostics{errorAt(rng, "Backend version outside the lock",
				"Installed %s %s is outside the locked constraint %q. Install a matching version, or pass --allow-backend-drift to accept it.",
				spec.Name, avail.Version, constraint)}
		}
		diags = append(diags, warningAt(rng, "Backend version outside the lock",
			"Using %s %s outside the locked constraint %q because --allow-backend-drift was given.", spec.Name, avail.Version, constraint))
	}

	sel := Selection{Spec: spec, Availability: avail, Constraint: constraint}
	if !opts.Update && avail.Version != pinned.Resolved {
		// Keep the pinned version in the lock so the lock does not churn
		// between machines; the difference is reported, not hidden.
		diags = append(diags, warningAt(rng, "Backend version differs from the lock",
			"recipe.lock pins %s %s; this machine has %s, which is within %q. Run \"rcp lock update\" to pin it.",
			spec.Name, pinned.Resolved, avail.Version, constraint))
		sel.Availability.Version = pinned.Resolved
	}
	return sel, diags
}

// detectBackend chooses the first backend of family f, in priority order,
// that every adapter supports and that is installed in a usable version.
func detectBackend(ctx context.Context, rng hcl.Range, f backend.Family, adapters []adapter.Manifest, opts Options) (Selection, hcl.Diagnostics) {
	var reasons []string
	for _, spec := range backend.InFamily(f) {
		if missing := unsupportedBy(spec.Name, adapters); len(missing) > 0 {
			reasons = append(reasons, fmt.Sprintf("%s is not supported by %s", spec.Name, strings.Join(missing, ", ")))
			continue
		}
		constraint := spec.Constraint(minVersion(spec.Name, adapters))
		avail := opts.Detector.Detect(ctx, spec)
		switch {
		case !avail.Found:
			reasons = append(reasons, avail.Reason)
		case !backend.Satisfies(avail.Version, constraint):
			reasons = append(reasons, fmt.Sprintf("%s %s is outside %q", spec.Name, avail.Version, constraint))
		default:
			return Selection{Spec: spec, Availability: avail, Constraint: constraint}, nil
		}
	}
	return Selection{}, hcl.Diagnostics{errorAt(rng, "No usable backend",
		"The %s phase needs one of %s, but none is usable: %s.", f, names(backend.InFamily(f)), strings.Join(reasons, "; "))}
}

// unsupportedBy lists the adapters that cannot render for backend name.
func unsupportedBy(name string, adapters []adapter.Manifest) []string {
	var out []string
	for _, m := range adapters {
		if _, ok := m.Backend(name); !ok && !slices.Contains(out, m.Name) {
			out = append(out, m.Name)
		}
	}
	return out
}

// minVersion is the highest minimum version the adapters ask of a backend.
func minVersion(name string, adapters []adapter.Manifest) string {
	best, bestV := "", (*version.Version)(nil)
	for _, m := range adapters {
		support, ok := m.Backend(name)
		if !ok {
			continue
		}
		v, err := version.NewVersion(support.MinVersion)
		if err == nil && (bestV == nil || v.GreaterThan(bestV)) {
			best, bestV = support.MinVersion, v
		}
	}
	return best
}

func names(specs []backend.Spec) string {
	out := make([]string, 0, len(specs))
	for _, s := range specs {
		out = append(out, s.Name)
	}
	return strings.Join(out, " or ")
}
