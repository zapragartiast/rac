// Package plan diffs the desired model against the last applied one,
// classifies every change, and orders the work into phases.
package plan

import (
	"encoding/json"
	"fmt"
)

// ChangeClass is how risky a change is. Classes are ordered: a resource whose
// attributes change in several ways takes the highest class.
type ChangeClass int

// Change classes, from section 10 of the architecture.
const (
	// NoOp: desired equals current.
	NoOp ChangeClass = iota
	// InPlace: updated without interruption.
	InPlace
	// Restart: updated with a brief interruption.
	Restart
	// Replace: recreated; no data at risk.
	Replace
	// Migrate: data must move or be transformed.
	Migrate
	// Forbidden: would destroy production data.
	Forbidden
)

var classNames = map[ChangeClass]string{
	NoOp: "no-op", InPlace: "in-place", Restart: "restart",
	Replace: "replace", Migrate: "migrate", Forbidden: "forbidden",
}

func (c ChangeClass) String() string {
	if s, ok := classNames[c]; ok {
		return s
	}
	return fmt.Sprintf("ChangeClass(%d)", int(c))
}

// MarshalJSON writes the class by name so plan files stay readable and do
// not depend on the order of the constants.
func (c ChangeClass) MarshalJSON() ([]byte, error) { return json.Marshal(c.String()) }

// UnmarshalJSON reads a class written by MarshalJSON.
func (c *ChangeClass) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	for k, v := range classNames {
		if v == s {
			*c = k
			return nil
		}
	}
	return fmt.Errorf("unknown change class %q", s)
}

// Gate is what a change needs before it may run.
type Gate int

// Gates.
const (
	// Allowed runs without approval.
	Allowed Gate = iota
	// NeedsApproval runs only after explicit approval.
	NeedsApproval
	// NeedsMigration is blocked; it runs only through rcp migrate with a
	// declared strategy.
	NeedsMigration
	// Refused runs only with --allow-destroy plus a typed confirmation.
	Refused
)

// Gate returns what a change of class c needs before it may run. Only the
// first three classes run without approval.
func (c ChangeClass) Gate() Gate {
	switch c {
	case NoOp, InPlace, Restart:
		return Allowed
	case Replace:
		return NeedsApproval
	case Migrate:
		return NeedsMigration
	case Forbidden:
		return Refused
	}
	// Unreachable while the switch is exhaustive; refuse rather than guess.
	return Refused
}

// Action is what happens to a resource.
type Action string

// Actions.
const (
	ActionNone    Action = "none"
	ActionCreate  Action = "create"
	ActionUpdate  Action = "update"
	ActionReplace Action = "replace"
	ActionDestroy Action = "destroy"
)
