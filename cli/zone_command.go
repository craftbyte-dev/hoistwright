package cli

import (
	"fmt"

	"github.com/craftbyte-dev/hoistwright/building"
	"github.com/craftbyte-dev/hoistwright/design"
	"github.com/craftbyte-dev/hoistwright/units"
)

func init() {
	register("zone", command{
		summary: "split the floors a group serves into stacked zones with the fewest cars",
		usage:   "hoistwright zone [--group NAME] [--zones N] [--max-cars N] [--json] [--units si|us] <building.json>",
		run:     runZone,
	})
}

// floorsAbove names the floors a group serves above its home floor, lowest first, as its
// zone lists them.
func floorsAbove(b *building.Building, g *building.Group) []string {
	home, _ := b.HomeOf(g)
	var out []string
	for _, f := range servedFloors(b, g) {
		if b.Index(f.Name) > home {
			out = append(out, f.Name)
		}
	}
	return out
}

func runZone(e env, args []string) error {
	fs := flags("zone")
	override := unitsFlag(fs)
	group := fs.String("group", "", "the group whose floors are split, when the building has more than one")
	zones := fs.Int("zones", 0, "split into this many zones; 1 to 3 in turn if not given")
	maxCars := fs.Int("max-cars", 8, "the most cars each zone's group may have")
	asJSON := fs.Bool("json", false, "write the zonings as JSON, in SI units")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	if err := checkUnits(*override); err != nil {
		return err
	}
	if *zones < 0 || *zones > 4 {
		return usagef("--zones: %d is not 1 to 4", *zones)
	}
	if *maxCars < 1 || *maxCars > 16 {
		return usagef("--max-cars: %d is not a number of cars in a group (1 to 16)", *maxCars)
	}
	f, sys, err := loadFile(path, *override)
	if err != nil {
		return err
	}
	b := &f.Building
	g, err := groupNamed(b, *group)
	if err != nil {
		return err
	}
	floors, err := b.Zone(g)
	if err != nil {
		return err
	}
	names := floorsAbove(b, g)
	home, _ := b.HomeOf(g)
	brief := design.Brief{Door: g.Door.Kind, StartDelay: g.StartDelay, Loading: g.Loading, MaxCars: *maxCars, Jerk: g.Drive.Jerk}
	counts := []int{1, 2, 3}
	if *zones > 0 {
		counts = []int{*zones}
	}
	var docs []map[string]any
	if !*asJSON {
		fmt.Fprintf(e.stdout, "%s: %d floors above %s, %s people, %s criteria of %s%% and %s\n", nameOf(b.Name),
			len(floors), b.Floors[home].Name, number(floors.Population(), 0), f.Criteria.Use,
			number(f.Criteria.Handling, 1), seconds(f.Criteria.Interval))
	}
	found := false
	for _, n := range counts {
		if n > len(floors) {
			continue
		}
		zoning, err := design.Zone(brief, floors, n, f.Criteria)
		if err != nil {
			if *asJSON {
				docs = append(docs, map[string]any{"zones": n, "met": false})
			} else {
				fmt.Fprintf(e.stdout, "  %d zones: no split meets the criteria with up to %d cars a group\n", n, *maxCars)
			}
			continue
		}
		found = true
		start := 0
		var rows []map[string]any
		if !*asJSON {
			fmt.Fprintf(e.stdout, "  %d zones: %d cars\n", n, zoning.Cars)
		}
		for k, z := range zoning.Zones {
			lo, hi := names[start], names[start+len(z)-1]
			start += len(z)
			o := zoning.Groups[k]
			if *asJSON {
				rows = append(rows, map[string]any{"from": lo, "to": hi, "floors": len(z), "population": z.Population(),
					"cars": o.Cars, "load_kg": o.Load, "speed_m_s": o.Speed, "interval_s": round(o.Result.Interval, 1),
					"handling_percent": round(o.Percent, 2)})
				continue
			}
			if o.Cars == 0 {
				fmt.Fprintf(e.stdout, "    %s to %s: nobody there, no group needed\n", lo, hi)
				continue
			}
			fmt.Fprintf(e.stdout, "    %s to %s: %d cars of %s at %s, interval %s, %s%%, express %s\n", lo, hi, o.Cars,
				sys.Write(o.Load, units.Mass), sys.Write(o.Speed, units.Speed), seconds(o.Result.Interval),
				number(o.Percent, 1), sys.Write(z.Express(), units.Length))
		}
		if *asJSON {
			docs = append(docs, map[string]any{"zones": n, "met": true, "cars": zoning.Cars, "split": rows})
		}
	}
	if *asJSON {
		if err := writeJSON(e, map[string]any{"name": b.Name, "group": g.Name, "zonings": docs}); err != nil {
			return err
		}
	}
	if !found {
		return errFindings
	}
	return nil
}
