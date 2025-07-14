package cli

import (
	"fmt"

	"github.com/craftbyte-dev/hoistwright/building"
	"github.com/craftbyte-dev/hoistwright/config"
	"github.com/craftbyte-dev/hoistwright/drive"
	"github.com/craftbyte-dev/hoistwright/energy"
	"github.com/craftbyte-dev/hoistwright/units"
)

func init() {
	register("energy", command{
		summary: "the energy each group's lifts use, graded by the ISO 25745-2 classes",
		usage:   "hoistwright energy [--group NAME] [--category 1-6] [--json] [--units si|us] <building.json>",
		run:     runEnergy,
	})
}

// categoryFor is the usual usage category for a kind of building.
func categoryFor(use string) int {
	switch use {
	case "residential":
		return 2
	case "school":
		return 3
	case "hospital":
		return 5
	}
	return 4
}

func runEnergy(e env, args []string) error {
	fs := flags("energy")
	override := unitsFlag(fs)
	group := fs.String("group", "", "estimate only this group")
	category := fs.Int("category", 0, "the ISO 25745-2 usage category, 1 to 6; the usual one for the building's use if not given")
	asJSON := fs.Bool("json", false, "write the estimate as JSON")
	work := func(e env, f *config.File, sys units.System, g *building.Group, asJSON bool) (map[string]any, bool, error) {
		if *category < 0 || *category > 6 {
			return nil, false, usagef("--category: %d is not 1 to 6", *category)
		}
		n := *category
		if n == 0 {
			n = categoryFor(f.Criteria.Use)
		}
		cat, _ := energy.CategoryNumber(n)
		return energyOf(e, &f.Building, g, cat, asJSON)
	}
	return perGroupWith(e, fs, override, group, asJSON, args, work, "")
}

func energyOf(e env, b *building.Building, g *building.Group, cat energy.Category, asJSON bool) (map[string]any, bool, error) {
	m := b.MachineOf(g)
	s, err := drive.Size(m.Drive(g))
	if err != nil {
		return nil, false, err
	}
	l := m.Energy(g, s.MovingMass)
	d, err := l.Daily(cat)
	if err != nil {
		return nil, false, err
	}
	spec := l.Specific()
	running, idle := energy.Class(spec, energy.RunningBounds), energy.Class(l.Idle, energy.IdleBounds)
	kwh := func(j float64) float64 { return j / 3.6e6 }
	if asJSON {
		return map[string]any{"cars": g.Cars, "regenerative": l.Regenerative,
			"cycle_wh": round(l.Cycle()/3600, 2), "specific_mwh_kg_m": round(spec, 3), "running_class": running,
			"idle_w": l.Idle, "idle_class": idle, "category": cat.Number, "trip_wh": round(d.Trip/3600, 2),
			"day_kwh": round(kwh(d.Total), 2), "year_kwh_group": round(kwh(d.Total)*365*float64(g.Cars), 0),
			"assumed": m.Assumed}, false, nil
	}
	kind := "a drive that burns its braking energy"
	if l.Regenerative {
		kind = "a regenerative drive"
	}
	fmt.Fprintf(e.stdout, "group %s: each car on %s, %s%% efficient, standing at %s\n", g.Name, kind,
		number(100*l.Efficiency, 0), number(l.Idle, 0)+" W")
	t := newRows(e.stdout)
	t.row("reference cycle", fmt.Sprintf("%s Wh, %s mWh/(kg m): running class %s", number(l.Cycle()/3600, 1),
		number(spec, 2), running))
	t.row("standing", "idle class "+idle)
	t.row("usage", fmt.Sprintf("category %d, %s: %s trips a day of %s Wh", cat.Number, cat.About,
		number(cat.Trips, 0), number(d.Trip/3600, 1)))
	t.row("a day", fmt.Sprintf("%s kWh running and %s kWh standing, %s kWh in all", number(kwh(d.Running), 1),
		number(kwh(d.Standing), 1), number(kwh(d.Total), 1)))
	t.row("a year", fmt.Sprintf("%s kWh a car, %s kWh for the %d cars", number(kwh(d.Total)*365, 0),
		number(kwh(d.Total)*365*float64(g.Cars), 0), g.Cars))
	t.flush()
	assumedLine(e, m.Assumed)
	return nil, false, nil
}
