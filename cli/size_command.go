package cli

import (
	"fmt"

	"github.com/craftbyte-dev/hoistwright/design"
	"github.com/craftbyte-dev/hoistwright/units"
)

func init() {
	register("size", command{
		summary: "search car counts, sizes and speeds for each group that meet the criteria; exit 3 if none does",
		usage:   "hoistwright size [--group NAME] [--max-cars N] [--top N] [--json] [--units si|us] <building.json>",
		run:     runSize,
	})
}

func runSize(e env, args []string) error {
	fs := flags("size")
	override := unitsFlag(fs)
	group := fs.String("group", "", "size only this group")
	maxCars := fs.Int("max-cars", 8, "the most cars a group may have")
	top := fs.Int("top", 5, "how many of the groups that meet the criteria to list")
	asJSON := fs.Bool("json", false, "write the options as JSON, in SI units")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	if err := checkUnits(*override); err != nil {
		return err
	}
	if *maxCars < 1 || *maxCars > 16 {
		return usagef("--max-cars: %d is not a number of cars in a group (1 to 16)", *maxCars)
	}
	if *top < 1 {
		return usagef("--top: list at least one option, not %d", *top)
	}
	f, sys, err := loadFile(path, *override)
	if err != nil {
		return err
	}
	b := &f.Building
	groups, err := groupsOf(b, *group)
	if err != nil {
		return err
	}
	short := false
	var docs []map[string]any
	sized := 0
	for i, g := range groups {
		if !g.Graded() {
			if !*asJSON {
				if i > 0 {
					fmt.Fprintln(e.stdout)
				}
				fmt.Fprintf(e.stdout, "group %s: a %s lift, not sized for the building's traffic\n", g.Name, g.Duty)
			}
			continue
		}
		sized++
		z, err := b.Zone(g)
		if err != nil {
			return fmt.Errorf("group %s: %w", g.Name, err)
		}
		brief := design.Brief{Door: g.Door.Kind, StartDelay: g.StartDelay, Loading: g.Loading, MaxCars: *maxCars,
			Jerk: g.Drive.Jerk}
		opts, err := design.Search(brief, z, f.Criteria)
		if err != nil {
			return fmt.Errorf("group %s: %w", g.Name, err)
		}
		var shown []design.Option
		for _, o := range opts {
			if o.Met && len(shown) < *top {
				shown = append(shown, o)
			}
		}
		if len(shown) == 0 {
			short = true
			shown = []design.Option{design.Nearest(opts, f.Criteria)}
		}
		if *asJSON {
			rows := make([]map[string]any, len(shown))
			for k, o := range shown {
				rows[k] = map[string]any{"cars": o.Cars, "load_kg": o.Load, "speed_m_s": o.Speed, "persons": o.Persons,
					"rtt_s": round(o.Result.RTT, 1), "interval_s": round(o.Result.Interval, 1),
					"handling_percent": round(o.Percent, 2), "met": o.Met}
			}
			docs = append(docs, map[string]any{"group": g.Name, "population": z.Population(), "options": rows,
				"current": map[string]any{"cars": g.Cars, "load_kg": round(g.Car.Load, 1), "speed_m_s": round(g.Drive.Speed, 3)}})
			continue
		}
		if i > 0 {
			fmt.Fprintln(e.stdout)
		}
		fmt.Fprintf(e.stdout, "group %s: %s people over %d floors, %s criteria of %s%% and %s\n", g.Name,
			number(z.Population(), 0), len(z), f.Criteria.Use, number(f.Criteria.Handling, 1), seconds(f.Criteria.Interval))
		if !shown[0].Met {
			fmt.Fprintf(e.stdout, "  no group of up to %d cars meets them; the nearest is\n", *maxCars)
		}
		t := newTable(e.stdout, "cars", "load", "persons", "speed", "round trip", "interval", "handling")
		for _, o := range shown {
			t.row(fmt.Sprint(o.Cars), sys.Write(o.Load, units.Mass), fmt.Sprint(o.Persons), sys.Write(o.Speed, units.Speed),
				seconds(o.Result.RTT), seconds(o.Result.Interval), number(o.Percent, 1)+"%")
		}
		t.flush()
		fmt.Fprintf(e.stdout, "  the file has %d cars of %s at %s\n", g.Cars, sys.Write(g.Car.Load, units.Mass),
			sys.Write(g.Drive.Speed, units.Speed))
	}
	if *asJSON {
		if err := writeJSON(e, map[string]any{"name": b.Name, "criteria": f.Criteria, "groups": docs}); err != nil {
			return err
		}
	}
	if sized == 0 {
		return usagef("no passenger group to size")
	}
	if short {
		return errFindings
	}
	return nil
}
