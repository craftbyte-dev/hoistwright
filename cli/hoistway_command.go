package cli

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/hoistwright/car"
	"github.com/craftbyte-dev/hoistwright/hoistway"
	"github.com/craftbyte-dev/hoistwright/units"
)

func init() {
	register("hoistway", command{
		summary: "estimate each group's pit, headroom and the plan of its well",
		usage:   "hoistwright hoistway [--group NAME] [--car-height H] [--json] [--units si|us] <building.json>",
		run:     runHoistway,
	})
}

func runHoistway(e env, args []string) error {
	fs := flags("hoistway")
	override := unitsFlag(fs)
	group := fs.String("group", "", "only this group")
	height := fs.String("car-height", "2.3 m", "the car's inside height")
	asJSON := fs.Bool("json", false, "write the estimate as JSON, in SI units")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	if err := checkUnits(*override); err != nil {
		return err
	}
	h, err := units.Positive(*height, units.Length)
	if err != nil {
		return usagef("--car-height: %v", err)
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
		c := g.Car
		if c.Width == 0 {
			if std, ok := car.StandardFor(c.Load); ok {
				c.Width, c.Depth = std.Width, std.Depth
			} else {
				area, _ := car.MaxArea(c.Load)
				c.Depth = 1.4
				c.Width = math.Round(area/c.Depth*20) / 20
			}
		}
		m := b.MachineOf(g)
		s, err := hoistway.Estimate(g.Drive.Speed, c.Width, c.Depth, h, m.Buffer)
		if err != nil {
			return fmt.Errorf("group %s: %w", g.Name, err)
		}
		w, d := hoistway.Well(s, g.Cars)
		if *asJSON {
			docs = append(docs, map[string]any{"group": g.Name, "pit_m": round(s.Pit, 3), "headroom_m": round(s.Headroom, 3),
				"shaft_width_m": round(s.Width, 3), "shaft_depth_m": round(s.Depth, 3), "well_width_m": round(w, 3),
				"well_depth_m": round(d, 3), "footprint_m2": round(hoistway.Footprint(s, g.Cars), 2)})
			continue
		}
		if i > 0 {
			fmt.Fprintln(e.stdout)
		}
		fmt.Fprintf(e.stdout, "group %s: %d cars of %s by %s inside, %s high, at %s\n", g.Name, g.Cars,
			sys.Write(c.Width, units.Length), sys.Write(c.Depth, units.Length), sys.Write(h, units.Length),
			sys.Write(g.Drive.Speed, units.Speed))
		t := newRows(e.stdout)
		t.row("pit", sys.Write(s.Pit, units.Length)+" below the lowest landing")
		t.row("headroom", sys.Write(s.Headroom, units.Length)+" above the highest landing")
		t.row("each shaft", fmt.Sprintf("%s wide by %s deep", sys.Write(s.Width, units.Length), sys.Write(s.Depth, units.Length)))
		t.row("the well", fmt.Sprintf("%s by %s, %s on every floor", sys.Write(w, units.Length), sys.Write(d, units.Length),
			sys.Write(hoistway.Footprint(s, g.Cars), units.Area)))
		t.flush()
	}
	if *asJSON {
		return writeJSON(e, map[string]any{"name": b.Name, "groups": docs})
	}
	fmt.Fprintln(e.stdout, "these are estimates for early planning; the maker's drawings govern")
	return nil
}
