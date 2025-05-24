package cli

import (
	"fmt"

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
	fs := flags("safety")
	override := unitsFlag(fs)
	group := fs.String("group", "", "only this group")
	asJSON := fs.Bool("json", false, "write the protection as JSON, in SI units")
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
	var docs []map[string]any
	for i, g := range groups {
		m := b.MachineOf(g)
		p, err := safety.For(g.Drive.Speed, m.Buffer, m.CaptiveRoller)
		if err != nil {
			return fmt.Errorf("group %s: %w", g.Name, err)
		}
		if *asJSON {
			docs = append(docs, map[string]any{"group": g.Name, "speed_m_s": g.Drive.Speed, "gear": p.Gear.String(),
				"trip_min_m_s": round(p.TripMin, 3), "trip_max_m_s": round(p.TripMax, 3), "buffer": p.Buffer.String(),
				"stroke_m": round(p.Stroke, 4), "deceleration_g": round(p.Deceleration, 3)})
			continue
		}
		if i > 0 {
			fmt.Fprintln(e.stdout)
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
	}
	if *asJSON {
		return writeJSON(e, map[string]any{"name": b.Name, "groups": docs})
	}
	return nil
}
