package cli

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/hoistwright/ropes"
	"github.com/craftbyte-dev/hoistwright/units"
)

func init() {
	register("ropes", command{
		summary: "the safety factor each group's ropes need by EN 81-50 and the one they have; exit 3 when short",
		usage:   "hoistwright ropes [--group NAME] [--json] [--units si|us] <building.json>",
		run:     runRopes,
	})
}

func runRopes(e env, args []string) error {
	fs := flags("ropes")
	override := unitsFlag(fs)
	group := fs.String("group", "", "check only this group")
	asJSON := fs.Bool("json", false, "write the results as JSON")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	if err := checkUnits(*override); err != nil {
		return err
	}
	b, sys, err := load(path, *override)
	if err != nil {
		return err
	}
	groups, err := groupsOf(b, *group)
	if err != nil {
		return err
	}
	short := false
	var docs []map[string]any
	for i, g := range groups {
		m := b.MachineOf(g)
		s := m.Suspension(g)
		r, err := ropes.Factor(s)
		if err != nil {
			return fmt.Errorf("group %s: %w", g.Name, err)
		}
		fewest, err := ropes.FewestRopes(s)
		if err != nil {
			return err
		}
		short = short || !r.OK
		groove := ropes.GrooveEquivalent(s.Groove)
		if *asJSON {
			docs = append(docs, map[string]any{"group": g.Name, "ropes": s.Ropes, "diameter_mm": round(s.Diameter*1000, 2),
				"sheave_ratio": round(r.Ratio, 2), "equivalent_pulleys": round(r.Equivalent, 2),
				"formula": round(r.Formula, 2), "least": r.Least, "required": round(r.Required, 2),
				"tension_n": round(r.Tension, 1), "actual": round(r.Actual, 2), "ok": r.OK, "fewest_ropes": fewest,
				"assumed": m.Assumed})
			continue
		}
		if i > 0 {
			fmt.Fprintln(e.stdout)
		}
		fmt.Fprintf(e.stdout, "group %s: %d ropes of %s, %d to 1, breaking %s each, on a %s sheave\n", g.Name, s.Ropes,
			ropeSize(sys, s.Diameter), s.Roping, sys.Write(s.BreakingLoad, units.Force), ropeSize(sys, s.Sheave))
		verdict := "at least 40"
		if !r.RatioOK {
			verdict = "UNDER the 40 EN 81-20 asks"
		}
		fmt.Fprintf(e.stdout, "  sheave to rope Dt/dr %s, %s\n", number(r.Ratio, 1), verdict)
		fmt.Fprintf(e.stdout, "  equivalent pulleys %s: the groove %s, deflectors %s\n", number(r.Equivalent, 1),
			number(groove, 1), number(r.Equivalent-groove, 1))
		fmt.Fprintf(e.stdout, "  the formula asks %s, the floor for %d ropes is %s: the ropes need %s\n",
			number(r.Formula, 1), s.Ropes, number(r.Least, 0), number(r.Required, 1))
		fmt.Fprintf(e.stdout, "  the most loaded rope carries %s with the full car at the bottom: a factor of %s\n",
			sys.Write(r.Tension, units.Force), number(r.Actual, 1))
		switch {
		case r.OK && fewest < s.Ropes:
			fmt.Fprintf(e.stdout, "  passes; %d ropes would do\n", fewest)
		case r.OK:
			fmt.Fprintln(e.stdout, "  passes")
		case fewest > 0 && r.RatioOK:
			fmt.Fprintf(e.stdout, "  FAILS; %d ropes would pass\n", fewest)
		default:
			fmt.Fprintln(e.stdout, "  FAILS; larger ropes or a larger sheave are needed")
		}
		if len(m.Assumed) > 0 {
			fmt.Fprintf(e.stdout, "  assumed from usual practice: %s\n", strings.Join(m.Assumed, ", "))
		}
	}
	if *asJSON {
		if err := writeJSON(e, map[string]any{"name": b.Name, "groups": docs}); err != nil {
			return err
		}
	}
	if short {
		return errFindings
	}
	return nil
}
