package cli

import (
	"fmt"

	"github.com/craftbyte-dev/hoistwright/units"
)

func init() {
	register("info", command{
		summary: "the building: floors, populations and the lift groups",
		usage:   "hoistwright info [--json] [--units si|us] <building.json>",
		run:     runInfo,
	})
}

func runInfo(e env, args []string) error {
	fs := flags("info")
	override := unitsFlag(fs)
	asJSON := fs.Bool("json", false, "write the building as JSON, in SI units")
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
	people := 0.0
	for _, f := range b.Floors {
		people += f.Population
	}
	if *asJSON {
		floors := make([]map[string]any, len(b.Floors))
		for i, f := range b.Floors {
			floors[i] = map[string]any{"name": f.Name, "level_m": round(f.Level, 3),
				"population": f.Population, "entrance": f.Entrance}
		}
		groups := make([]map[string]any, len(b.Groups))
		for i := range b.Groups {
			g := &b.Groups[i]
			_, rated, _ := g.Passengers()
			home, _ := b.HomeOf(g)
			groups[i] = map[string]any{"name": g.Name, "cars": g.Cars, "load_kg": round(g.Car.Load, 1),
				"persons": rated, "speed_m_s": round(g.Drive.Speed, 3), "serves": g.Serves,
				"home": b.Floors[home].Name}
		}
		return writeJSON(e, map[string]any{"name": b.Name, "population": people,
			"floors": floors, "groups": groups})
	}
	name := b.Name
	if name == "" {
		name = "(unnamed building)"
	}
	fmt.Fprintf(e.stdout, "%s: %d floors, %d lift groups, %s people\n\n", name, len(b.Floors),
		len(b.Groups), number(people, 0))
	t := newTable(e.stdout, "floor", "level", "population", "entrance")
	for i := len(b.Floors) - 1; i >= 0; i-- {
		f := b.Floors[i]
		entrance := ""
		if f.Entrance {
			entrance = "yes"
		}
		t.row(f.Name, sys.Write(f.Level, units.Length), number(f.Population, 0), entrance)
	}
	t.flush()
	for i := range b.Groups {
		g := &b.Groups[i]
		_, rated, err := g.Passengers()
		if err != nil {
			return err
		}
		home, _ := b.HomeOf(g)
		l, err := g.Lift()
		if err != nil {
			return err
		}
		fmt.Fprintf(e.stdout, "\ngroup %s: %d cars of %s for %d persons at %s\n", g.Name, g.Cars,
			sys.Write(g.Car.Load, units.Mass), rated, sys.Write(g.Drive.Speed, units.Speed))
		fmt.Fprintf(e.stdout, "  serves %s, %d floors, loading at %s\n", span(b, g), len(g.Serves),
			b.Floors[home].Name)
		fmt.Fprintf(e.stdout, "  drive %s and %s, start delay %s\n",
			sys.Write(g.Drive.Accel, units.Acceleration), sys.Write(g.Drive.Jerk, units.Jerk),
			seconds(g.StartDelay))
		if g.AdvanceOpening > 0 {
			fmt.Fprintf(e.stdout, "  doors begin to open %s before the car stops\n", seconds(g.AdvanceOpening))
		}
		fmt.Fprintf(e.stdout, "  %s opening doors of %s, opening %s and closing %s, %s a passenger\n",
			g.Door.Kind, sys.Write(g.Door.Width, units.Length), seconds(l.DoorOpen), seconds(l.DoorClose),
			seconds(l.Transfer))
	}
	return nil
}
