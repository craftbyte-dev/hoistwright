package cli

import (
	"fmt"

	"github.com/craftbyte-dev/hoistwright/building"
	"github.com/craftbyte-dev/hoistwright/config"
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
	return perGroup(e, "traction", args, tractionOf)
}

func tractionOf(e env, f *config.File, sys units.System, g *building.Group, asJSON bool) (map[string]any, bool, error) {
	b := &f.Building
	m := b.MachineOf(g)
	in := m.Install(g)
	cases, err := traction.Check(in)
	if err != nil {
		return nil, false, err
	}
	failed := false
	for _, c := range cases {
		failed = failed || !c.Holds
	}
	if asJSON {
		rows := make([]map[string]any, len(cases))
		for k, c := range cases {
			rows[k] = map[string]any{"case": c.Name, "mu": round(c.Mu, 4), "f": round(c.F, 4),
				"limit": round(c.Limit, 4), "ratio": round(c.Ratio, 4), "must_grip": c.MustGrip,
				"holds": c.Holds, "margin": round(c.Margin(), 4)}
		}
		return map[string]any{"counterweight_kg": round(in.Counterweight(), 1), "assumed": m.Assumed, "cases": rows}, failed, nil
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
	assumedLine(e, m.Assumed)
	return nil, failed, nil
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
