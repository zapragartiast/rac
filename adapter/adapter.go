// Package adapter holds adapter manifests and the registry the resolver
// queries. An adapter translates one capability into a backend fragment and
// carries the procedure knowledge; it never executes anything itself.
//
// In the v0.3 MVP adapters are compiled in. Only their manifests exist so far;
// procedures and checks arrive with the executor and the evaluator.
package adapter

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/go-version"
)

// Capability is a tool-neutral requirement derived from one ingredient.
type Capability struct {
	Kind     string // such as "compute", "runtime", "datastore"
	Name     string // such as "server", "node", "postgresql"
	Provider string // such as "hetzner"; empty when not provider-specific
}

func (c Capability) String() string {
	s := c.Kind + "." + c.Name
	if c.Provider != "" {
		s += "/" + c.Provider
	}
	return s
}

// OS is an operating system an adapter supports.
type OS struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// BackendSupport says an adapter can render for a backend.
type BackendSupport struct {
	Name       string `json:"name"`
	MinVersion string `json:"min_version"`
	// Provider is the OpenTofu/Terraform provider source, if any.
	Provider string `json:"provider,omitempty"`
}

// Manifest describes an adapter. It is plain data so that its checksum is
// stable and it can later be distributed as a versioned artifact.
type Manifest struct {
	Name     string           `json:"name"`
	Version  string           `json:"version"`
	Provides string           `json:"provides"`
	Backends []BackendSupport `json:"backends"`
	OS       []OS             `json:"os,omitempty"`
	// Versions are the release series of the software the adapter installs,
	// such as "22" for Node.js 22. Empty when the ingredient has no version.
	Versions   []string `json:"versions,omitempty"`
	Extensions []string `json:"extensions,omitempty"`
	// Options restricts other attributes, such as "engine": ["docker"]. A
	// requirement option not listed here is rejected.
	Options     map[string][]string `json:"options,omitempty"`
	Outputs     []string            `json:"outputs"`
	DataBearing bool                `json:"data_bearing"`
	// RequiresCredentials means the block must set credentials = secret(...).
	RequiresCredentials bool `json:"requires_credentials,omitempty"`
	// Role is the embedded Ansible role holding the procedure, if any.
	Role string `json:"role,omitempty"`
}

// Checksum is the sha256 of the manifest's canonical JSON plus the content of
// its role. encoding/json sorts map keys, so the value is stable across runs.
func (m Manifest) Checksum() string {
	b, err := json.Marshal(m)
	if err != nil {
		// A Manifest holds only strings, slices and string maps.
		panic(fmt.Sprintf("adapter %s: marshal manifest: %s", m.Name, err))
	}
	if m.Role != "" {
		b = append(b, roleDigest(m.Role)...)
	}
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// Backend returns the adapter's support entry for a backend.
func (m Manifest) Backend(name string) (BackendSupport, bool) {
	for _, b := range m.Backends {
		if b.Name == name {
			return b, true
		}
	}
	return BackendSupport{}, false
}

// HasOutput reports whether the adapter produces the named output.
func (m Manifest) HasOutput(name string) bool { return slices.Contains(m.Outputs, name) }

// Requirement is what one Recipe block asks of an adapter.
type Requirement struct {
	Capability Capability
	// Version is the Recipe's constraint; empty when the ingredient has none.
	Version string
	// HasCredentials says the block set credentials = secret(...).
	HasCredentials bool
	Extensions     []string
	Options        map[string]string
	OS             *OS
}

// Match checks whether the adapter accepts r. It returns the resolved release
// series (such as "22.x"), or the reason the adapter does not fit.
func (m Manifest) Match(r Requirement) (resolved string, err error) {
	if m.Provides != r.Capability.String() {
		return "", fmt.Errorf("provides %s, not %s", m.Provides, r.Capability)
	}
	if r.OS != nil && len(m.OS) > 0 && !m.supportsOS(*r.OS) {
		return "", fmt.Errorf("supports %s, not %s %s", describeOS(m.OS), r.OS.Name, r.OS.Version)
	}
	for _, ext := range r.Extensions {
		if !slices.Contains(m.Extensions, ext) {
			return "", fmt.Errorf("does not support extension %q (supports %s)", ext, listOrNone(m.Extensions))
		}
	}
	for _, k := range sortedKeys(r.Options) {
		if allowed := m.Options[k]; !slices.Contains(allowed, r.Options[k]) {
			return "", fmt.Errorf("does not support %s = %q (supports %s)", k, r.Options[k], listOrNone(allowed))
		}
	}
	if m.RequiresCredentials && !r.HasCredentials {
		return "", fmt.Errorf("needs credentials = secret(\"<path>\") to create its login")
	}
	if r.Version == "" {
		return "", nil
	}
	series, err := m.matchVersion(r.Version)
	if err != nil {
		return "", err
	}
	return series + ".x", nil
}

func (m Manifest) supportsOS(os OS) bool {
	v, err := version.NewVersion(os.Version)
	if err != nil {
		return false
	}
	for _, s := range m.OS {
		if s.Name != os.Name {
			continue
		}
		if c, err := version.NewConstraint(s.Version); err == nil && c.Check(v) {
			return true
		}
	}
	return false
}

// matchVersion picks the newest series that can satisfy the constraint. A
// series S counts as satisfying when S.0.0 or the last possible S release
// does, so "22", ">= 20" and "~> 22.1" all select series 22.
func (m Manifest) matchVersion(constraint string) (string, error) {
	c, err := version.NewConstraint(constraint)
	if err != nil {
		return "", err
	}
	best, bestV := "", (*version.Version)(nil)
	for _, s := range m.Versions {
		lo, err := version.NewVersion(s)
		if err != nil {
			continue
		}
		hi, err := version.NewVersion(s + ".999999.999999")
		if err != nil {
			hi = lo
		}
		if (c.Check(lo) || c.Check(hi)) && (bestV == nil || lo.GreaterThan(bestV)) {
			best, bestV = s, lo
		}
	}
	if best == "" {
		return "", fmt.Errorf("supports versions %s, none of which satisfies %q", listOrNone(m.Versions), constraint)
	}
	return best, nil
}

func describeOS(oss []OS) string {
	parts := make([]string, 0, len(oss))
	for _, o := range oss {
		parts = append(parts, o.Name+" "+o.Version)
	}
	return strings.Join(parts, ", ")
}

func listOrNone(xs []string) string {
	if len(xs) == 0 {
		return "none"
	}
	return strings.Join(xs, ", ")
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
