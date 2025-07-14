package cli

import (
	"fmt"

	"github.com/craftbyte-dev/hoistwright/building"
	"github.com/craftbyte-dev/hoistwright/config"
	"github.com/craftbyte-dev/hoistwright/safety"
	"github.com/craftbyte-dev/hoistwright/units"
)

func init() {
	register("safety", command{
		summary: "the safety gear, governor tripping and buffers each group needs by EN 81-20",
		usage:   "hoistwright safety [--group NAME] [--json] [--units si|us] <building.json>",
		run:     runSafety,
	})
}

func runSafety(e env, args []string) error {
	return perGroup(e, "safety", args, safetyOf)
}

func safetyOf(e env, f *config.File, sys units.System, g *building.Group, asJSON bool) (map[string]any, bool, error) {
	b := &f.Building
	m := b.MachineOf(g)
	p, err := safety.For(g.Drive.Speed, m.Buffer, m.CaptiveRoller)
	if err != nil {
		return nil, false, err
	}
	if asJSON {
		return map[string]any{"speed_m_s": g.Drive.Speed, "gear": p.Gear.String(),
			"trip_min_m_s": round(p.TripMin, 3), "trip_max_m_s": round(p.TripMax, 3), "buffer": p.Buffer.String(),
			"stroke_m": round(p.Stroke, 4), "deceleration_g": round(p.Deceleration, 3)}, false, nil
	}
	fmt.Fprintf(e.stdout, "group %s at %s\n", g.Name, sys.Write(g.Drive.Speed, units.Speed))
	t := newRows(e.stdout)
	t.row("safety gear", p.Gear.String())
	t.row("governor trips", fmt.Sprintf("between %s and %s", sys.Write(p.TripMin, units.Speed),
		sys.Write(p.TripMax, units.Speed)))
	t.row("buffers", fmt.Sprintf("%s, at least %s of stroke, %s g on average", p.Buffer,
		ropeSize(sys, p.Stroke), number(p.Deceleration, 2)))
	t.row("going up", "a traction lift also needs protection against the car overspeeding upward")
	t.flush()
	return nil, false, nil
}
