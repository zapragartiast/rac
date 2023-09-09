// Package deploy executes a saved, approved plan phase by phase.
package deploy

import (
	"errors"
	"fmt"
	"strings"

	"radiant/rac/plan"
)

// Approvals are what the person running the deploy explicitly allowed.
type Approvals struct {
	// Replace approves changes of class replace.
	Replace bool
	// Destroy approves changes of class forbidden. The CLI sets it only for
	// --allow-destroy together with a typed confirmation.
	Destroy bool
}

// ApprovedPlan is a plan whose every change passed its gate. It can only be
// made by Approve, so the executor cannot run a plan that skipped approval.
type ApprovedPlan struct {
	plan *plan.Plan
	// deletable holds the resources the backend may delete or replace.
	deletable map[string]bool
}

// Plan returns the approved plan.
func (a *ApprovedPlan) Plan() *plan.Plan { return a.plan }

// GateError lists the changes that kept a plan from being approved.
type GateError struct {
	NeedApproval  []string
	NeedMigration []string
	Refused       []string
}

func (e *GateError) Error() string {
	var parts []string
	if len(e.NeedApproval) > 0 {
		parts = append(parts, "needs approval (--approve-replace): "+strings.Join(e.NeedApproval, ", "))
	}
	if len(e.NeedMigration) > 0 {
		parts = append(parts, "blocked until rcp migrate with a declared strategy: "+strings.Join(e.NeedMigration, ", "))
	}
	if len(e.Refused) > 0 {
		parts = append(parts, "refused, would destroy data (--allow-destroy): "+strings.Join(e.Refused, ", "))
	}
	return "plan not approved; " + strings.Join(parts, "; ")
}

// Approve checks every change of p against its gate. Running a destroy plan is
// itself the approval its replace-class removals need; its forbidden ones still
// need Destroy.
func Approve(p *plan.Plan, a Approvals) (*ApprovedPlan, error) {
	if p == nil {
		return nil, errors.New("no plan")
	}
	var ge GateError
	deletable := map[string]bool{}
	for _, c := range p.Changes {
		switch c.Class.Gate() {
		case plan.Allowed:
		case plan.NeedsApproval:
			if !a.Replace && !p.IsDestroy() {
				ge.NeedApproval = append(ge.NeedApproval, c.ID)
			}
		case plan.NeedsMigration:
			ge.NeedMigration = append(ge.NeedMigration, c.ID)
		case plan.Refused:
			if !a.Destroy {
				ge.Refused = append(ge.Refused, c.ID)
			}
		}
		if c.Action == plan.ActionReplace || c.Action == plan.ActionDestroy {
			deletable[c.ID] = true
		}
	}
	if len(ge.NeedApproval)+len(ge.NeedMigration)+len(ge.Refused) > 0 {
		return nil, &ge
	}
	return &ApprovedPlan{plan: p, deletable: deletable}, nil
}

// Current is what is on disk now, to compare with what the plan was made of.
type Current struct {
	RecipeDigest string
	LockDigest   string
	// BaseDigest is the digest of the last applied state, "" when none.
	BaseDigest string
}

// ErrStalePlan means the Recipe, lock or applied state changed after the plan
// was made, so the plan no longer describes what would run.
var ErrStalePlan = errors.New("stale plan")

// CheckFresh refuses a plan made from something other than what is on disk:
// what was reviewed must be exactly what runs.
func CheckFresh(p *plan.Plan, cur Current) error {
	base := ""
	if p.Base != nil {
		base = p.Base.Digest
	}
	var why []string
	if p.Recipe.Digest != cur.RecipeDigest {
		why = append(why, "the Recipe changed")
	}
	if p.LockDigest != cur.LockDigest {
		why = append(why, "the lock changed")
	}
	if base != cur.BaseDigest {
		why = append(why, "the deployment changed since the plan was made")
	}
	if len(why) > 0 {
		return fmt.Errorf("%w: %s; run rcp plan again", ErrStalePlan, strings.Join(why, ", "))
	}
	return nil
}

// ErrPlanMismatch means a saved plan is not the plan its Recipe, lock and applied
// state produce.
var ErrPlanMismatch = errors.New("plan does not match its sources")

// CheckMatches refuses a saved plan that differs from rebuilt, the plan made again
// from what is on disk. CheckFresh only compares digests the plan itself records,
// so it says nothing about the rest of the file: without this, editing a change's
// class skips its approval, editing its action lets the backend delete what was
// never approved, and editing the desired model runs what nobody reviewed, all
// while the Recipe still looks clean.
func CheckMatches(saved, rebuilt *plan.Plan) error {
	differ, err := saved.Differences(rebuilt)
	if err != nil {
		return err
	}
	if len(differ) > 0 {
		return fmt.Errorf("%w: %s differs from what the Recipe, lock and applied state produce. "+
			"The file was edited, or another version of rcp made it; run rcp plan again",
			ErrPlanMismatch, strings.Join(differ, ", "))
	}
	return nil
}
