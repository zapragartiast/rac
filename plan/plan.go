package plan

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"

	"radiant/rac/model"
)

// FormatVersion is the plan file format this rcp writes and reads.
const FormatVersion = 1

// RecipeRef identifies the Recipe a plan was made from.
type RecipeRef struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Digest  string `json:"digest"`
}

// BackendRef is a backend and the version the plan was made for.
type BackendRef struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// Base is the applied state a plan was diffed against.
type Base struct {
	Version string `json:"version"`
	Digest  string `json:"digest"`
}

// Plan is a classified, ordered set of changes. A plan holds no timestamps,
// so the same Recipe, lock and base always produce the same plan bytes.
//
// rcp deploy makes the plan again from what is on disk and runs a saved plan only
// when the two are the same, so what was reviewed is what runs.
type Plan struct {
	Format     int          `json:"format"`
	Recipe     RecipeRef    `json:"recipe"`
	LockDigest string       `json:"lock_digest"`
	Backends   []BackendRef `json:"backends"`
	// Base is nil when nothing has been deployed yet.
	Base    *Base       `json:"base,omitempty"`
	Phases  []Phase     `json:"phases"`
	Changes []Change    `json:"changes"`
	Desired model.Model `json:"desired"`
	// Removed is set only on a destroy plan: the model being torn down. A
	// destroy plan's Desired is empty.
	Removed *model.Model `json:"removed,omitempty"`
}

// Input is everything a plan is made from.
type Input struct {
	Desired    model.Model
	Recipe     RecipeRef
	LockDigest string
	Backends   []BackendRef
	// Prev is the last applied model; nil when nothing has been deployed.
	Prev *model.Model
	Base *Base
}

// New diffs, classifies and orders the changes of in.
func New(in Input) *Plan {
	changes := Diff(in.Prev, in.Desired)
	return &Plan{
		Format:     FormatVersion,
		Recipe:     in.Recipe,
		LockDigest: in.LockDigest,
		Backends:   in.Backends,
		Base:       in.Base,
		Phases:     phases(changes),
		Changes:    changes,
		Desired:    in.Desired,
	}
}

// NewDestroy plans removing the whole deployment. in.Prev is the last applied
// model and in.Desired what the Recipe describes now. A first deploy that
// failed is never recorded as applied but may have created a server, so the
// plan removes both: everything applied, then whatever the Recipe has that was
// never recorded. Where both have a resource, the applied one is what exists.
//
// Everything runs in one Infrastructure phase: the host stack, TLS and the
// application live on the server and go with it.
func NewDestroy(in Input) *Plan {
	removed := model.Model{Recipe: in.Desired.Recipe, Version: in.Desired.Version}
	if in.Prev != nil {
		removed.Recipe, removed.Version = in.Prev.Recipe, in.Prev.Version
		removed.Resources = append(removed.Resources, in.Prev.Resources...)
	}
	for _, r := range in.Desired.Resources {
		if _, ok := removed.Get(r.ID); !ok {
			removed.Resources = append(removed.Resources, r)
		}
	}

	changes := make([]Change, 0, len(removed.Resources))
	ph := Phase{Number: 1, Stage: StageInfrastructure, Name: StageInfrastructure.String()}
	for _, r := range removed.Resources {
		changes = append(changes, Change{
			ID: r.ID, Kind: r.Kind, Adapter: r.Adapter, Backend: r.Backend,
			Action: ActionDestroy, Class: destroyClass(r),
		})
		ph.Changes = append(ph.Changes, r.ID)
		if ph.Backend == "" && StageOf(r.Kind) == StageInfrastructure {
			ph.Backend = r.Backend
		}
	}
	var phases []Phase
	if ph.Backend != "" {
		phases = []Phase{ph}
	}
	return &Plan{
		Format:     FormatVersion,
		Recipe:     in.Recipe,
		LockDigest: in.LockDigest,
		Backends:   in.Backends,
		Base:       in.Base,
		Phases:     phases,
		Changes:    changes,
		Desired:    model.Model{Recipe: removed.Recipe, Version: removed.Version},
		Removed:    &removed,
	}
}

// IsDestroy reports whether p tears the deployment down. rcp deploy refuses
// such a plan and rcp destroy refuses any other.
func (p *Plan) IsDestroy() bool { return p.Removed != nil }

// Change returns the change for a resource ID.
func (p *Plan) Change(id string) (Change, bool) {
	for _, c := range p.Changes {
		if c.ID == id {
			return c, true
		}
	}
	return Change{}, false
}

// Summary counts a plan's changes.
type Summary struct {
	Actions map[Action]int
	Classes map[ChangeClass]int
	// Gated lists, per gate, the changes that need more than Allowed.
	Gated map[Gate][]string
}

// Summarize counts the plan's changes by action, class and gate.
func (p *Plan) Summarize() Summary {
	s := Summary{Actions: map[Action]int{}, Classes: map[ChangeClass]int{}, Gated: map[Gate][]string{}}
	for _, c := range p.Changes {
		s.Actions[c.Action]++
		s.Classes[c.Class]++
		if g := c.Class.Gate(); g != Allowed {
			s.Gated[g] = append(s.Gated[g], c.ID)
		}
	}
	return s
}

// Encode renders the plan as indented JSON.
func (p *Plan) Encode() ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(p); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Decode reads a plan written by Encode.
func Decode(b []byte) (*Plan, error) {
	var p Plan
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return nil, fmt.Errorf("reading plan: %w", err)
	}
	if p.Format != FormatVersion {
		return nil, fmt.Errorf("plan format %d is not supported by this rcp (expects %d)", p.Format, FormatVersion)
	}
	return &p, nil
}

// Differences names the top-level parts of the plan that differ from other, in a
// stable order. It works on the encoded form, so a field added to Plan is covered
// without changing this. It returns names only: the values may be someone's edit,
// and they should not reach a terminal or a log.
func (p *Plan) Differences(other *Plan) ([]string, error) {
	mine, err := p.sections()
	if err != nil {
		return nil, err
	}
	theirs, err := other.sections()
	if err != nil {
		return nil, err
	}
	names := slices.Collect(maps.Keys(mine))
	for name := range theirs {
		if _, ok := mine[name]; !ok {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	var out []string
	for _, name := range names {
		if !bytes.Equal(mine[name], theirs[name]) {
			out = append(out, name)
		}
	}
	return out, nil
}

func (p *Plan) sections() (map[string]json.RawMessage, error) {
	raw, err := p.Encode()
	if err != nil {
		return nil, err
	}
	var s map[string]json.RawMessage
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, err
	}
	return s, nil
}

// WriteFile saves the plan. It is readable by the owner only: it names
// secrets by reference, but the environment's literal values are visible.
func (p *Plan) WriteFile(path string) error {
	b, err := p.Encode()
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}
