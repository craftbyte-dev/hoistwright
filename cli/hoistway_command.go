package cli

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/hoistwright/building"
	"github.com/craftbyte-dev/hoistwright/car"
	"github.com/craftbyte-dev/hoistwright/config"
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
	work := func(e env, f *config.File, sys units.System, g *building.Group, asJSON bool) (map[string]any, bool, error) {
		h, err := units.Positive(*height, units.Length)
		if err != nil {
			return nil, false, usagef("--car-height: %v", err)
		}
		return hoistwayOf(e, &f.Building, sys, g, h, asJSON)
	}
	return perGroupWith(e, fs, override, group, asJSON, args, work,
		"these are estimates for early planning; the maker's drawings govern")
}

func hoistwayOf(e env, b *building.Building, sys units.System, g *building.Group, h float64, asJSON bool) (map[string]any, bool, error) {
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
		return nil, false, err
	}
	w, d := hoistway.Well(s, g.Cars)
	if asJSON {
		return map[string]any{"pit_m": round(s.Pit, 3), "headroom_m": round(s.Headroom, 3),
			"shaft_width_m": round(s.Width, 3), "shaft_depth_m": round(s.Depth, 3), "well_width_m": round(w, 3),
			"well_depth_m": round(d, 3), "footprint_m2": round(hoistway.Footprint(s, g.Cars), 2)}, false, nil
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
	return nil, false, nil
}
