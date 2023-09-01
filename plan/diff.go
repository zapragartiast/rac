package plan

import (
	"slices"

	"radiant/rac/model"
)

// AttrDiff is one changed attribute.
type AttrDiff struct {
	Name   string      `json:"name"`
	Before string      `json:"before,omitempty"`
	After  string      `json:"after,omitempty"`
	Class  ChangeClass `json:"class"`
}

// Change is what happens to one resource.
type Change struct {
	ID      string      `json:"id"`
	Kind    model.Kind  `json:"kind"`
	Adapter string      `json:"adapter"`
	Backend string      `json:"backend"`
	Action  Action      `json:"action"`
	Class   ChangeClass `json:"class"`
	// PrevAdapter is set when another adapter now provides the resource.
	PrevAdapter string     `json:"prev_adapter,omitempty"`
	Diffs       []AttrDiff `json:"diffs,omitempty"`
}

// Diff compares the desired model with the last applied one. prev is nil when
// nothing has been deployed. Changes follow the desired model's order, then
// removed resources in their previous order, so the result is deterministic.
func Diff(prev *model.Model, next model.Model) []Change {
	changes := make([]Change, 0, len(next.Resources))
	for _, r := range next.Resources {
		c := Change{ID: r.ID, Kind: r.Kind, Adapter: r.Adapter, Backend: r.Backend}
		var p model.Resource
		var found bool
		if prev != nil {
			p, found = prev.Get(r.ID)
		}
		switch {
		case !found:
			c.Action, c.Class = ActionCreate, InPlace
		case p.Adapter != r.Adapter:
			c.Action, c.PrevAdapter = ActionReplace, p.Adapter
			r.DataBearing = r.DataBearing || p.DataBearing
			c.Class = escalate(Replace, r)
		default:
			c.Diffs = attrDiffs(p, r)
			c.Action, c.Class = ActionNone, NoOp
			for _, d := range c.Diffs {
				c.Class = max(c.Class, d.Class)
			}
			switch {
			case c.Class == Replace:
				c.Action = ActionReplace
			case len(c.Diffs) > 0:
				c.Action = ActionUpdate
			}
			c.Class = escalate(c.Class, r)
		}
		changes = append(changes, c)
	}

	if prev != nil {
		for _, p := range prev.Resources {
			if _, ok := next.Get(p.ID); ok {
				continue
			}
			changes = append(changes, Change{
				ID: p.ID, Kind: p.Kind, Adapter: p.Adapter, Backend: p.Backend,
				Action: ActionDestroy, Class: destroyClass(p),
			})
		}
	}
	return changes
}

func attrDiffs(prev, next model.Resource) []AttrDiff {
	keys := make([]string, 0, len(prev.Attrs)+len(next.Attrs))
	for k := range prev.Attrs {
		keys = append(keys, k)
	}
	for k := range next.Attrs {
		if _, ok := prev.Attrs[k]; !ok {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)

	var diffs []AttrDiff
	for _, k := range keys {
		before, after := prev.Attrs[k], next.Attrs[k]
		if before == after {
			continue
		}
		diffs = append(diffs, AttrDiff{Name: k, Before: before, After: after, Class: attrClass(next, k, before, after)})
	}
	return diffs
}
