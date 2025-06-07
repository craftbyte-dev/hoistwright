package cli

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/craftbyte-dev/hoistwright/building"
	"github.com/craftbyte-dev/hoistwright/drive"
	"github.com/craftbyte-dev/hoistwright/units"
)

func init() {
	register("compare", command{
		summary: "set two building files side by side, group by group",
		usage:   "hoistwright compare [--json] [--units si|us] <before.json> <after.json>",
		run:     runCompare,
	})
}

// measures are the figures compared for each group, in the order they print.
type measures struct {
	cars                   int
	load, speed            float64
	rtt, interval, hc, awt float64
	running                float64
}

func measure(b *building.Building, g *building.Group) (measures, error) {
	gr, err := upPeak(b, g, 0, 0)
	if err != nil {
		return measures{}, err
	}
	m := b.MachineOf(g)
	ds, err := drive.Size(m.Drive(g))
	if err != nil {
		return measures{}, err
	}
	r := gr.result
	return measures{cars: g.Cars, load: g.Car.Load, speed: g.Drive.Speed, rtt: r.RTT, interval: r.Interval,
		hc: r.Percent(gr.population), awt: gr.times.Waiting, running: ds.Running}, nil
}

// change writes the difference between two figures, with a sign.
func change(a, b float64, decimals int, unit string) string {
	d := b - a
	if strings.Trim(number(d, decimals), "-0.") == "" {
		return "same"
	}
	sign := "+"
	if d < 0 {
		sign = ""
	}
	return sign + number(d, decimals) + unit
}

// shift writes the change in a quantity in the system's unit for it.
func shift(sys units.System, a, b float64, kind units.Kind) string {
	unit := sys.Unit(kind)
	return change(units.In(a, kind, unit), units.In(b, kind, unit), sys.Decimals(kind), " "+unit)
}

func runCompare(e env, args []string) error {
	fs := flags("compare")
	override := unitsFlag(fs)
	asJSON := fs.Bool("json", false, "write the comparison as JSON, in SI units")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(files) != 2 {
		return usagef("give two building files, not %d", len(files))
	}
	if err := checkUnits(*override); err != nil {
		return err
	}
	a, sys, err := load(files[0], *override)
	if err != nil {
		return err
	}
	b, _, err := load(files[1], *override)
	if err != nil {
		return err
	}
	if *override == "" {
		sys = a.Units
	}
	var docs []map[string]any
	matched := 0
	for i := range a.Groups {
		ga := &a.Groups[i]
		gb := (*building.Group)(nil)
		for k := range b.Groups {
			if strings.EqualFold(b.Groups[k].Name, ga.Name) {
				gb = &b.Groups[k]
			}
		}
		if gb == nil {
			if !*asJSON {
				fmt.Fprintf(e.stdout, "group %s is only in %s\n\n", ga.Name, filepath.Base(files[0]))
			}
			continue
		}
		matched++
		ma, err := measure(a, ga)
		if err != nil {
			return fmt.Errorf("%s group %s: %w", files[0], ga.Name, err)
		}
		mb, err := measure(b, gb)
		if err != nil {
			return fmt.Errorf("%s group %s: %w", files[1], gb.Name, err)
		}
		if *asJSON {
			docs = append(docs, map[string]any{"group": ga.Name,
				"before": map[string]any{"cars": ma.cars, "load_kg": ma.load, "speed_m_s": ma.speed, "rtt_s": round(ma.rtt, 2),
					"interval_s": round(ma.interval, 2), "handling_percent": round(ma.hc, 2), "waiting_s": round(ma.awt, 1),
					"running_w": round(ma.running, 0)},
				"after": map[string]any{"cars": mb.cars, "load_kg": mb.load, "speed_m_s": mb.speed, "rtt_s": round(mb.rtt, 2),
					"interval_s": round(mb.interval, 2), "handling_percent": round(mb.hc, 2), "waiting_s": round(mb.awt, 1),
					"running_w": round(mb.running, 0)}})
			continue
		}
		fmt.Fprintf(e.stdout, "group %s\n", ga.Name)
		t := newTable(e.stdout, "", filepath.Base(files[0]), filepath.Base(files[1]), "change")
		t.row("cars", fmt.Sprint(ma.cars), fmt.Sprint(mb.cars), change(float64(ma.cars), float64(mb.cars), 0, ""))
		t.row("rated load", sys.Write(ma.load, units.Mass), sys.Write(mb.load, units.Mass),
			shift(sys, ma.load, mb.load, units.Mass))
		t.row("speed", sys.Write(ma.speed, units.Speed), sys.Write(mb.speed, units.Speed),
			shift(sys, ma.speed, mb.speed, units.Speed))
		t.row("round trip", seconds(ma.rtt), seconds(mb.rtt), change(ma.rtt, mb.rtt, 1, " s"))
		t.row("interval", seconds(ma.interval), seconds(mb.interval), change(ma.interval, mb.interval, 1, " s"))
		t.row("handling", number(ma.hc, 1)+"%", number(mb.hc, 1)+"%", change(ma.hc, mb.hc, 1, " points"))
		t.row("waiting", seconds(ma.awt), seconds(mb.awt), change(ma.awt, mb.awt, 1, " s"))
		t.row("running power", sys.Write(ma.running, units.Power), sys.Write(mb.running, units.Power),
			shift(sys, ma.running, mb.running, units.Power))
		t.flush()
		fmt.Fprintln(e.stdout)
	}
	for k := range b.Groups {
		found := false
		for i := range a.Groups {
			found = found || strings.EqualFold(a.Groups[i].Name, b.Groups[k].Name)
		}
		if !found && !*asJSON {
			fmt.Fprintf(e.stdout, "group %s is only in %s\n\n", b.Groups[k].Name, filepath.Base(files[1]))
		}
	}
	if *asJSON {
		return writeJSON(e, map[string]any{"before": files[0], "after": files[1], "groups": docs})
	}
	if matched == 0 {
		fmt.Fprintln(e.stdout, "the two files share no group by name")
	}
	return nil
}
