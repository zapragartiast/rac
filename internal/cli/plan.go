package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"radiant/rac/model"
	"radiant/rac/plan"
	"radiant/rac/resolve"
	"radiant/rac/state"
)

func newPlanCmd() *cobra.Command {
	var (
		f       lockFlags
		out     string
		destroy bool
	)
	cmd := &cobra.Command{
		Use:   "plan [recipe.rcp]",
		Short: "Resolve and lock the Recipe, then show its classified changes",
		Long: `Plan resolves the Recipe (writing its lock if needed), compares the desired
model with what was last applied, classifies every change, and orders the
work into phases. It changes no infrastructure and no state.

Changes of class replace need approval; migrate is blocked until run with
rcp migrate; forbidden is refused without --allow-destroy. Save the plan with
-out so that what was reviewed is exactly what rcp deploy runs.

With -destroy it plans tearing the whole deployment down instead. Run that plan
with rcp destroy.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := recipeArg(args)
			l, err := resolveAndLock(cmd, path, f, false)
			if err != nil {
				return err
			}
			p, base, err := buildPlan(cmd, path, l, destroy)
			if err != nil {
				return err
			}
			if out != "" {
				if err := p.WriteFile(out); err != nil {
					return fmt.Errorf("writing plan: %w", err)
				}
			}
			return printPlan(cmd.OutOrStdout(), p, l, base, out)
		},
	}
	cmd.Flags().StringVarP(&out, "out", "o", "", "save the plan to this file for rcp deploy or rcp destroy")
	cmd.Flags().BoolVar(&destroy, "destroy", false, "plan tearing the whole deployment down, for rcp destroy")
	cmd.Flags().BoolVar(&f.allowBackendDrift, "allow-backend-drift", false, "accept an installed backend outside the locked constraint")
	cmd.Flags().BoolVar(&f.noColor, "no-color", false, "disable colored diagnostics")
	return cmd
}

func buildPlan(cmd *cobra.Command, path string, l *locked, destroy bool) (*plan.Plan, *state.Applied, error) {
	ctx := cmd.Context()
	var applied *state.Applied
	st, err := state.OpenReadOnly(ctx, state.PathFor(path))
	switch {
	case errors.Is(err, state.ErrNoState):
	case err != nil:
		return nil, nil, fmt.Errorf("opening state: %w", err)
	default:
		defer func() { _ = st.Close() }()
		if applied, err = st.LastApplied(ctx, l.recipe.Recipe.Name); err != nil {
			return nil, nil, fmt.Errorf("reading state: %w", err)
		}
	}
	p, err := planFrom(l, applied, destroy)
	if err != nil {
		return nil, nil, err
	}
	return p, applied, nil
}

// planFrom makes the plan of a resolved Recipe against what was last applied,
// or with destroy the plan that tears it down. rcp plan saves its result, and
// rcp deploy and rcp destroy make it again to compare, so all of them have to
// come from here.
func planFrom(l *locked, applied *state.Applied, destroy bool) (*plan.Plan, error) {
	in := plan.Input{
		Desired:    model.Build(l.recipe.Recipe, l.recipe.Source, l.result),
		Recipe:     plan.RecipeRef{Name: l.recipe.Recipe.Name, Version: l.recipe.Recipe.Version, Digest: resolve.Digest(l.recipe.Source)},
		LockDigest: resolve.Digest(l.result.Lock.Encode()),
	}
	for _, s := range l.result.Backends {
		in.Backends = append(in.Backends, plan.BackendRef{Name: s.Spec.Name, Version: s.Availability.Version})
	}
	if applied != nil {
		d, err := applied.Digest()
		if err != nil {
			return nil, err
		}
		in.Prev = &applied.Model
		in.Base = &plan.Base{Version: applied.Version, Digest: d}
	}
	if destroy {
		return plan.NewDestroy(in), nil
	}
	return plan.New(in), nil
}

var actionSymbol = map[plan.Action]string{
	plan.ActionCreate: "+", plan.ActionUpdate: "~", plan.ActionReplace: "-/+", plan.ActionDestroy: "-",
}

func printPlan(w io.Writer, p *plan.Plan, l *locked, base *state.Applied, out string) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	pf := func(format string, args ...any) { _, _ = fmt.Fprintf(tw, format, args...) }

	pf("Recipe\t%s@%s\n", p.Recipe.Name, p.Recipe.Version)
	pf("Lock\t%s %s\n", l.lockPath, l.lockStatus())
	backends := make([]string, 0, len(p.Backends))
	for _, b := range p.Backends {
		backends = append(backends, b.Name+" "+b.Version)
	}
	pf("Backends\t%s\n", strings.Join(backends, ", "))
	if base == nil {
		pf("Compared to\tnothing deployed yet\n")
	} else {
		pf("Compared to\t%s@%s, applied %s\n", base.Recipe, base.Version, base.AppliedAt.UTC().Format("2006-01-02 15:04 UTC"))
	}
	if p.IsDestroy() {
		pf("Destroy\tthe whole deployment; the host stack, TLS and application go with the server\n")
	}
	pf("\n")
	_ = tw.Flush()

	for _, ph := range p.Phases {
		writePhase(w, p, ph)
	}

	s := p.Summarize()
	pf("Changes\t%d to create, %d to update, %d to replace, %d to destroy, %d unchanged\n",
		s.Actions[plan.ActionCreate], s.Actions[plan.ActionUpdate], s.Actions[plan.ActionReplace],
		s.Actions[plan.ActionDestroy], s.Actions[plan.ActionNone])
	gates := []struct {
		gate  plan.Gate
		label string
	}{
		{plan.NeedsApproval, "needs approval"},
		{plan.NeedsMigration, "blocked; needs rcp migrate with a declared strategy"},
		{plan.Refused, "refused without --allow-destroy and a typed confirmation"},
	}
	gated := false
	for _, g := range gates {
		if g.gate == plan.NeedsApproval && p.IsDestroy() {
			continue // running rcp destroy approves them
		}
		if ids := s.Gated[g.gate]; len(ids) > 0 {
			label := "Gate"
			if gated {
				label = ""
			}
			pf("%s\t%s: %s\n", label, g.label, strings.Join(ids, ", "))
			gated = true
		}
	}
	command := "rcp deploy"
	if p.IsDestroy() {
		command = "rcp destroy"
	}
	switch {
	case gated:
	case p.IsDestroy():
		pf("Gate\truns with rcp destroy and a typed confirmation\n")
	default:
		pf("Gate\tevery change runs without approval\n")
	}
	if out != "" {
		pf("Plan\tsaved to %s; run it with %s\n", out, command)
	} else {
		pf("Plan\tnot saved; use -out to save it for %s\n", command)
	}
	return tw.Flush()
}

// writePhase prints one phase: its changed resources as an aligned table,
// each followed by its attribute changes, and a count of unchanged ones.
func writePhase(w io.Writer, p *plan.Plan, ph plan.Phase) {
	_, _ = fmt.Fprintf(w, "Phase %d  %s  (%s)\n", ph.Number, ph.Name, ph.Backend)
	var rows []plan.Change
	unchanged := 0
	for _, id := range ph.Changes {
		c, _ := p.Change(id)
		if c.Action == plan.ActionNone {
			unchanged++
			continue
		}
		rows = append(rows, c)
	}
	idW, adW, acW := 0, 0, 0
	label := func(c plan.Change) string { return actionSymbol[c.Action] + " " + c.ID }
	adapterOf := func(c plan.Change) string {
		if c.PrevAdapter != "" {
			return c.PrevAdapter + " → " + c.Adapter
		}
		return c.Adapter
	}
	for _, c := range rows {
		idW = max(idW, utf8.RuneCountInString(label(c)))
		adW = max(adW, utf8.RuneCountInString(adapterOf(c)))
		acW = max(acW, len(c.Action))
	}
	for _, c := range rows {
		_, _ = fmt.Fprintf(w, "  %s  %s  %s  %s\n",
			pad(label(c), idW), pad(adapterOf(c), adW), pad(string(c.Action), acW), c.Class)
		for _, d := range c.Diffs {
			_, _ = fmt.Fprintf(w, "      %s: %s → %s  (%s)\n", d.Name, shown(d.Before), shown(d.After), d.Class)
		}
	}
	if unchanged > 0 {
		_, _ = fmt.Fprintf(w, "  (%d unchanged)\n", unchanged)
	}
	_, _ = fmt.Fprintln(w)
}

func pad(s string, width int) string {
	return s + strings.Repeat(" ", max(0, width-utf8.RuneCountInString(s)))
}

func shown(v string) string {
	if v == "" {
		return "(none)"
	}
	return v
}
