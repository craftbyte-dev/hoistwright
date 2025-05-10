package cli

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/hoistwright/traction"
	"github.com/craftbyte-dev/hoistwright/units"
)

func init() {
	register("traction", command{
		summary: "check each group's ropes grip and slip on the sheave as EN 81-50 asks; exit 3 when one does not",
		usage:   "hoistwright traction [--group NAME] [--json] [--units si|us] <building.json>",
		run:     runTraction,
	})
}

func runTraction(e env, args []string) error {
	fs := flags("traction")
	override := unitsFlag(fs)
	group := fs.String("group", "", "check only this group")
	asJSON := fs.Bool("json", false, "write the cases as JSON")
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
	failed := false
	var docs []map[string]any
	for i, g := range groups {
		m := b.MachineOf(g)
		in := m.Install(g)
		cases, err := traction.Check(in)
		if err != nil {
			return fmt.Errorf("group %s: %w", g.Name, err)
		}
		for _, c := range cases {
			failed = failed || !c.Holds
		}
		if *asJSON {
			rows := make([]map[string]any, len(cases))
			for k, c := range cases {
				rows[k] = map[string]any{"case": c.Name, "mu": round(c.Mu, 4), "f": round(c.F, 4),
					"limit": round(c.Limit, 4), "ratio": round(c.Ratio, 4), "must_grip": c.MustGrip,
					"holds": c.Holds, "margin": round(c.Margin(), 4)}
			}
			docs = append(docs, map[string]any{"group": g.Name, "counterweight_kg": round(in.Counterweight(), 1),
				"assumed": m.Assumed, "cases": rows})
			continue
		}
		if i > 0 {
			fmt.Fprintln(e.stdout)
		}
		fmt.Fprintf(e.stdout, "group %s: car %s, load %s, counterweight %s at %s balance\n", g.Name,
			sys.Write(in.CarMass, units.Mass), sys.Write(in.Load, units.Mass), sys.Write(in.Counterweight(), units.Mass),
			number(100*in.Balance, 0)+"%")
		fmt.Fprintf(e.stdout, "  %d ropes of %s at %s, %d to 1, over %s of travel; %s groove, %s degree wrap\n",
			in.Ropes, ropeSize(sys, m.RopeDiameter), sys.Write(in.RopeMass, units.LinearMass), in.Roping,
			sys.Write(in.Travel, units.Length), grooveText(in.Groove), number(in.Wrap, 0))
		t := newTable(e.stdout, "case", "mu", "f", "e^(f alpha)", "T1/T2", "needs", "margin", "")
		for _, c := range cases {
			needs, verdict := "grip", "holds"
			if !c.MustGrip {
				needs = "slip"
				verdict = "slips"
			}
			if !c.Holds {
				verdict = "FAILS"
			}
			t.row(c.Name, number(c.Mu, 3), number(c.F, 3), number(c.Limit, 3), number(c.Ratio, 3), needs,
				number(100*c.Margin(), 1)+"%", verdict)
		}
		t.flush()
		if len(m.Assumed) > 0 {
			fmt.Fprintf(e.stdout, "  assumed from usual practice: %s\n", strings.Join(m.Assumed, ", "))
		}
	}
	if *asJSON {
		if err := writeJSON(e, map[string]any{"name": b.Name, "groups": docs}); err != nil {
			return err
		}
	}
	if failed {
		return errFindings
	}
	return nil
}

func grooveText(g traction.Groove) string {
	if g.Kind == traction.V {
		return fmt.Sprintf("hardened vee %s degree", number(g.Angle, 0))
	}
	if g.Undercut == 0 {
		return "semicircular"
	}
	return fmt.Sprintf("semicircular, %s degree undercut,", number(g.Undercut, 0))
}

// ropeSize writes a rope or wire diameter in millimetres, or inches in US units.
func ropeSize(sys units.System, d float64) string {
	if sys.Name == "us" {
		return units.Format(d, units.Length, "in", 3)
	}
	return units.Format(d, units.Length, "mm", 1)
}
