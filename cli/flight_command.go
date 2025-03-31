package cli

import (
	"fmt"
	"math"
	"strings"

	"github.com/craftbyte-dev/hoistwright/building"
	"github.com/craftbyte-dev/hoistwright/units"
)

func init() {
	register("flight", command{
		summary: "flight times from one floor to each other floor a group serves",
		usage:   "hoistwright flight [--group NAME] [--from FLOOR] [--matrix] [--json] [--units si|us] <building.json>",
		run:     runFlight,
	})
}

// servedFloors lists the floors a group serves, from the bottom up.
func servedFloors(b *building.Building, g *building.Group) []building.Floor {
	var out []building.Floor
	for _, f := range b.Floors {
		for _, name := range g.Serves {
			if strings.EqualFold(name, f.Name) {
				out = append(out, f)
				break
			}
		}
	}
	return out
}

func runFlight(e env, args []string) error {
	fs := flags("flight")
	override := unitsFlag(fs)
	group := fs.String("group", "", "the group, when the building has more than one")
	from := fs.String("from", "", "the floor the runs start from; the group's home floor if not given")
	matrix := fs.Bool("matrix", false, "write the flight time between every pair of floors instead")
	asJSON := fs.Bool("json", false, "write the flight times as JSON, in SI units")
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
	g, err := groupNamed(b, *group)
	if err != nil {
		return err
	}
	floors := servedFloors(b, g)
	if *matrix {
		return writeMatrix(e, g, floors, *asJSON)
	}
	start := -1
	if *from == "" {
		home, _ := b.HomeOf(g)
		*from = b.Floors[home].Name
	}
	for i, f := range floors {
		if strings.EqualFold(f.Name, *from) {
			start = i
		}
	}
	if start < 0 {
		return usagef("--from: group %s does not serve a floor %q", g.Name, *from)
	}
	origin := floors[start]
	type row struct {
		To       string  `json:"to"`
		Distance float64 `json:"distance_m"`
		Run      float64 `json:"run_s"`
		Flight   float64 `json:"flight_s"`
		Peak     float64 `json:"peak_m_s"`
	}
	var rows []row
	for i, f := range floors {
		if i == start {
			continue
		}
		d := f.Level - origin.Level
		p, err := g.Drive.Run(d)
		if err != nil {
			return err
		}
		rows = append(rows, row{To: f.Name, Distance: round(d, 3), Run: round(p.Total, 2),
			Flight: round(p.Total+g.StartDelay, 2), Peak: round(p.Peak, 3)})
	}
	full := g.Drive.FullSpeedDistance()
	if *asJSON {
		return writeJSON(e, map[string]any{"group": g.Name, "from": origin.Name,
			"full_speed_distance_m": round(full, 3), "start_delay_s": g.StartDelay, "runs": rows})
	}
	fmt.Fprintf(e.stdout, "group %s: flights from %s at %s, %s and %s, start delay %s\n", g.Name, origin.Name,
		sys.Write(g.Drive.Speed, units.Speed), sys.Write(g.Drive.Accel, units.Acceleration),
		sys.Write(g.Drive.Jerk, units.Jerk), seconds(g.StartDelay))
	t := newTable(e.stdout, "to", "distance", "run", "flight", "peak speed")
	for i := len(rows) - 1; i >= 0; i-- {
		r := rows[i]
		t.row(r.To, sys.Write(math.Abs(r.Distance), units.Length), seconds2(r.Run), seconds2(r.Flight),
			sys.Write(r.Peak, units.Speed))
	}
	t.flush()
	fmt.Fprintf(e.stdout, "  the car reaches its rated speed on runs of %s and more\n", sys.Write(full, units.Length))
	return nil
}

// writeMatrix writes the flight time, start delay included, between every pair of floors.
func writeMatrix(e env, g *building.Group, floors []building.Floor, asJSON bool) error {
	n := len(floors)
	times := make([][]float64, n)
	names := make([]string, n)
	for i, a := range floors {
		names[i] = a.Name
		times[i] = make([]float64, n)
		for j, b := range floors {
			if i != j {
				times[i][j] = round(g.Drive.Time(b.Level-a.Level)+g.StartDelay, 2)
			}
		}
	}
	if asJSON {
		return writeJSON(e, map[string]any{"group": g.Name, "floors": names, "flight_s": times})
	}
	fmt.Fprintf(e.stdout, "group %s: flight times in seconds, start delay included, from each row to each column\n", g.Name)
	header := append([]string{"from"}, names...)
	t := newTable(e.stdout, header...)
	for i := range floors {
		cells := []string{names[i]}
		for j := range floors {
			if i == j {
				cells = append(cells, "-")
			} else {
				cells = append(cells, number(times[i][j], 1))
			}
		}
		t.row(cells...)
	}
	t.flush()
	return nil
}
