package cli

import (
	"fmt"

	"github.com/craftbyte-dev/hoistwright/building"
	"github.com/craftbyte-dev/hoistwright/design"
	"github.com/craftbyte-dev/hoistwright/rtt"
	"github.com/craftbyte-dev/hoistwright/units"
)

func init() {
	register("sensitivity", command{
		summary: "how the interval and handling capacity move with each design choice",
		usage:   "hoistwright sensitivity [--group NAME] [--json] [--units si|us] <building.json>",
		run:     runSensitivity,
	})
}

// variant is one change to a group and what it gives.
type variant struct {
	Choice   string  `json:"choice"`
	Value    string  `json:"value"`
	RTT      float64 `json:"rtt_s"`
	Interval float64 `json:"interval_s"`
	Handling float64 `json:"handling_percent"`
}

// neighbours are the standard speeds either side of a speed.
func neighbours(v float64) []float64 {
	var out []float64
	for i, s := range design.Speeds {
		if s >= v-1e-9 {
			if i > 0 {
				out = append(out, design.Speeds[i-1])
			}
			for _, t := range design.Speeds[i:] {
				if t > v+1e-9 {
					out = append(out, t)
					break
				}
			}
			return out
		}
	}
	return []float64{design.Speeds[len(design.Speeds)-1]}
}

func variants(b *building.Building, g *building.Group, sys units.System) ([]variant, error) {
	z, err := b.Zone(g)
	if err != nil {
		return nil, err
	}
	base, err := g.Lift()
	if err != nil {
		return nil, err
	}
	p, rated, err := g.Passengers()
	if err != nil {
		return nil, err
	}
	var out []variant
	try := func(choice, value string, l rtt.Lift, p float64, cars int) error {
		r, err := rtt.UpPeak(l, z, p, cars)
		if err != nil {
			return err
		}
		out = append(out, variant{choice, value, round(r.RTT, 1), round(r.Interval, 1), round(r.Percent(z.Population()), 2)})
		return nil
	}
	if err := try("as designed", "", base, p, g.Cars); err != nil {
		return nil, err
	}
	for _, n := range []int{g.Cars - 1, g.Cars + 1} {
		if n >= 1 && n <= 16 {
			if err := try("cars", fmt.Sprint(n), base, p, n); err != nil {
				return nil, err
			}
		}
	}
	for _, v := range neighbours(g.Drive.Speed) {
		l := base
		l.Drive.Speed = v
		if err := try("speed", sys.Write(v, units.Speed), l, p, g.Cars); err != nil {
			return nil, err
		}
	}
	for _, d := range []float64{-0.5, 0.5} {
		l := base
		l.DoorOpen, l.DoorClose = max(0.5, l.DoorOpen+d), max(0.5, l.DoorClose+d)
		if err := try("door times", fmt.Sprintf("%+.1f s each", d), l, p, g.Cars); err != nil {
			return nil, err
		}
	}
	for _, d := range []float64{-0.2, 0.2} {
		l := base
		l.Transfer = max(0.5, l.Transfer+d)
		if err := try("transfer", seconds(l.Transfer), l, p, g.Cars); err != nil {
			return nil, err
		}
	}
	for _, f := range []float64{0.6, 0.9} {
		if err := try("loading", fmt.Sprintf("%.0f%%, %s aboard", 100*f, number(f*float64(rated), 1)), base,
			f*float64(rated), g.Cars); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func runSensitivity(e env, args []string) error {
	fs := flags("sensitivity")
	override := unitsFlag(fs)
	group := fs.String("group", "", "only this group")
	asJSON := fs.Bool("json", false, "write the variants as JSON")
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
	doc := map[string][]variant{}
	for i, g := range groups {
		vs, err := variants(b, g, sys)
		if err != nil {
			return fmt.Errorf("group %s: %w", g.Name, err)
		}
		if *asJSON {
			doc[g.Name] = vs
			continue
		}
		if i > 0 {
			fmt.Fprintln(e.stdout)
		}
		fmt.Fprintf(e.stdout, "group %s\n", g.Name)
		t := newTable(e.stdout, "choice", "value", "round trip", "interval", "handling")
		for _, v := range vs {
			t.row(v.Choice, v.Value, seconds(v.RTT), seconds(v.Interval), number(v.Handling, 1)+"%")
		}
		t.flush()
	}
	if *asJSON {
		return writeJSON(e, doc)
	}
	return nil
}
