package cli

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/hoistwright/building"
	"github.com/craftbyte-dev/hoistwright/rtt"
	"github.com/craftbyte-dev/hoistwright/units"
)

func init() {
	register("rtt", command{
		summary: "the up peak round trip time, interval and handling capacity of each group",
		usage: "hoistwright rtt [--group NAME] [--cars N] [--loading SHARE] [--peak up|down] [--demand PERCENT]\n" +
			"       [--mix IN,OUT,BETWEEN] [--trials N] [--json] [--units si|us] <building.json>",
		run: runRTT,
	})
}

// groupsOf is every group, or the one named.
func groupsOf(b *building.Building, name string) ([]*building.Group, error) {
	if name != "" {
		g, err := groupNamed(b, name)
		if err != nil {
			return nil, err
		}
		return []*building.Group{g}, nil
	}
	out := make([]*building.Group, len(b.Groups))
	for i := range b.Groups {
		out[i] = &b.Groups[i]
	}
	return out, nil
}

type groupResult struct {
	group      *building.Group
	home       string
	population float64
	rated      int
	result     rtt.Result
	times      rtt.Times
}

// upPeak works out a group's round trip with any overrides from the command line.
func upPeak(b *building.Building, g *building.Group, cars int, loading float64) (groupResult, error) {
	if cars > 0 {
		g.Cars = cars
	}
	if loading > 0 {
		g.Loading = loading
	}
	z, err := b.Zone(g)
	if err != nil {
		return groupResult{}, fmt.Errorf("group %s: %w", g.Name, err)
	}
	r, err := b.UpPeak(g)
	if err != nil {
		return groupResult{}, fmt.Errorf("group %s: %w", g.Name, err)
	}
	_, rated, _ := g.Passengers()
	home, _ := b.HomeOf(g)
	l, _ := g.Lift()
	tm, err := r.Times(rated, l.Transfer)
	if err != nil {
		return groupResult{}, fmt.Errorf("group %s: %w", g.Name, err)
	}
	return groupResult{group: g, home: b.Floors[home].Name, population: z.Population(), rated: rated,
		result: r, times: tm}, nil
}

func runRTT(e env, args []string) error {
	fs := flags("rtt")
	override := unitsFlag(fs)
	group := fs.String("group", "", "work out only this group")
	cars := fs.Int("cars", 0, "try this many cars in the group instead of the file's")
	loading := fs.Float64("loading", 0, "share of rated persons boarding, instead of 0.8")
	peak := fs.String("peak", "up", "up for the morning up peak, down for the evening down peak")
	demand := fs.Float64("demand", 12, "the down peak demand, percent of the population leaving in five minutes")
	mixText := fs.String("mix", "", "work out mixed traffic by drawing trips, in, out and between floors, such as 45,45,10")
	trials := fs.Int("trials", 20000, "how many trips to draw for --mix")
	asJSON := fs.Bool("json", false, "write the results as JSON, in SI units")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	if err := checkUnits(*override); err != nil {
		return err
	}
	if *cars < 0 || *cars > 16 {
		return usagef("--cars: %d is not a number of cars in a group (1 to 16)", *cars)
	}
	if *loading < 0 || *loading > 1 {
		return usagef("--loading: %v is not a share between 0 and 1", *loading)
	}
	if *peak != "up" && *peak != "down" {
		return usagef("--peak: %q is neither up nor down", *peak)
	}
	if !(*demand > 0) || *demand > 100 {
		return usagef("--demand: %v is not a percentage of the population", *demand)
	}
	b, sys, err := load(path, *override)
	if err != nil {
		return err
	}
	groups, err := groupsOf(b, *group)
	if err != nil {
		return err
	}
	if *peak == "down" {
		return runDownPeak(e, b, sys, groups, *cars, *demand, *asJSON)
	}
	if *mixText != "" {
		mix, err := readMix(*mixText)
		if err != nil {
			return usagef("--mix: %v", err)
		}
		if *trials < 100 || *trials > 1_000_000 {
			return usagef("--trials: %d is not 100 to 1000000", *trials)
		}
		return runMixed(e, b, sys, groups, mix, *cars, *loading, *trials, *asJSON)
	}
	var results []groupResult
	for _, g := range groups {
		r, err := upPeak(b, g, *cars, *loading)
		if err != nil {
			return err
		}
		results = append(results, r)
	}
	if *asJSON {
		docs := make([]map[string]any, len(results))
		for i, gr := range results {
			docs[i] = rttDoc(gr)
		}
		return writeJSON(e, map[string]any{"name": b.Name, "groups": docs})
	}
	for i, gr := range results {
		if i > 0 {
			fmt.Fprintln(e.stdout)
		}
		writeRTT(e, sys, gr)
	}
	return nil
}

func rttDoc(gr groupResult) map[string]any {
	r := gr.result
	return map[string]any{
		"group": gr.group.Name, "cars": r.Cars, "floors": r.Floors, "population": gr.population,
		"passengers": round(r.Passengers, 2), "stops": round(r.Stops, 3), "reversal": round(r.Reversal, 3),
		"reversal_height_m": round(r.Height, 2), "tv_s": round(r.FloorTime, 3),
		"tf1_s": round(r.FlightOne, 3), "ts_s": round(r.StopTime, 3), "rtt_s": round(r.RTT, 2),
		"interval_s": round(r.Interval, 2), "handling_5min": round(r.Handling, 1),
		"handling_percent": round(r.Percent(gr.population), 2),
		"load_factor":      round(gr.times.LoadFactor, 3), "waiting_s": round(gr.times.Waiting, 1),
		"travel_s": round(gr.times.Travel, 1), "journey_s": round(gr.times.Journey, 1),
		"grade": rtt.Grade(r.Interval),
	}
}

func writeRTT(e env, sys units.System, gr groupResult) {
	g, r := gr.group, gr.result
	fmt.Fprintf(e.stdout, "group %s: up peak, %d cars of %s at %s\n", g.Name, r.Cars,
		sys.Write(g.Car.Load, units.Mass), sys.Write(g.Drive.Speed, units.Speed))
	t := newTable(e.stdout, "term", "", "value")
	t.row("floors above "+gr.home, "N", fmt.Sprintf("%d, %s people", r.Floors, number(gr.population, 0)))
	t.row("passengers a trip", "P", fmt.Sprintf("%s of %d rated", number(r.Passengers, 1), gr.rated))
	t.row("probable stops", "S", number(r.Stops, 2))
	t.row("highest reversal floor", "H", fmt.Sprintf("%s, %s above %s", number(r.Reversal, 2),
		sys.Write(r.Height, units.Length), gr.home))
	t.row("one floor at rated speed", "tv", seconds2(r.FloorTime))
	t.row("flight over one floor", "tf(1)", seconds2(r.FlightOne))
	t.row("time a stop costs", "ts", seconds2(r.StopTime))
	t.row("round trip time", "RTT", seconds(r.RTT))
	t.row("interval", "INT", seconds(r.Interval))
	t.row("handling capacity", "HC", fmt.Sprintf("%s persons in 5 minutes, %s%% of the population",
		number(r.Handling, 1), number(r.Percent(gr.population), 1)))
	tm := gr.times
	t.row("average waiting time", "AWT", fmt.Sprintf("%s at a load factor of %s", seconds(tm.Waiting),
		number(tm.LoadFactor, 2)))
	t.row("average travel time", "ATT", seconds(tm.Travel))
	t.row("average journey time", "AJT", seconds(tm.Journey))
	t.flush()
	fmt.Fprintf(e.stdout, "  an interval of %s is %s for offices\n", seconds(r.Interval), rtt.Grade(r.Interval))
	if tm.Optimistic {
		fmt.Fprintln(e.stdout, "  the cars fill past 80 percent of their rating, where the waiting time estimate runs low")
	}
}

// seconds2 writes a short duration to two decimals.
func seconds2(v float64) string { return number(v, 2) + " s" }

func runDownPeak(e env, b *building.Building, sys units.System, groups []*building.Group, cars int,
	demand float64, asJSON bool) error {
	var docs []map[string]any
	for i, g := range groups {
		if cars > 0 {
			g.Cars = cars
		}
		z, err := b.Zone(g)
		if err != nil {
			return fmt.Errorf("group %s: %w", g.Name, err)
		}
		l, err := g.Lift()
		if err != nil {
			return err
		}
		_, rated, err := g.Passengers()
		if err != nil {
			return err
		}
		r, err := rtt.DownPeak(l, z, demand, float64(rated), g.Cars)
		if err != nil {
			return fmt.Errorf("group %s: %w", g.Name, err)
		}
		home, _ := b.HomeOf(g)
		if asJSON {
			doc := rttDoc(groupResult{group: g, population: z.Population(), rated: rated, result: r.Result})
			doc["demand_5min"] = round(r.Demand, 1)
			doc["saturated"] = r.Saturated
			docs = append(docs, doc)
			continue
		}
		if i > 0 {
			fmt.Fprintln(e.stdout)
		}
		fmt.Fprintf(e.stdout, "group %s: down peak, %d cars of %s at %s, %s%% of %s people leaving in 5 minutes\n",
			g.Name, r.Cars, sys.Write(g.Car.Load, units.Mass), sys.Write(g.Drive.Speed, units.Speed),
			number(demand, 1), number(z.Population(), 0))
		t := newTable(e.stdout, "term", "", "value")
		t.row("passengers a trip", "P", fmt.Sprintf("%s of %d rated", number(r.Passengers, 1), rated))
		t.row("probable stops", "S", number(r.Stops, 2))
		t.row("highest call floor", "H", fmt.Sprintf("%s, %s above %s", number(r.Reversal, 2),
			sys.Write(r.Height, units.Length), b.Floors[home].Name))
		t.row("round trip time", "RTT", seconds(r.RTT))
		t.row("interval", "INT", seconds(r.Interval))
		t.row("handling capacity", "HC", fmt.Sprintf("%s persons in 5 minutes against %s asked",
			number(r.Handling, 1), number(r.Demand, 1)))
		t.flush()
		if r.Saturated {
			fmt.Fprintln(e.stdout, "  the cars leave full and the queues grow: the group cannot carry this demand")
		}
	}
	if asJSON {
		return writeJSON(e, map[string]any{"name": b.Name, "peak": "down", "groups": docs})
	}
	return nil
}

// readMix reads three shares of journeys, in, out and between floors.
func readMix(text string) (rtt.Mix, error) {
	parts := strings.Split(text, ",")
	if len(parts) != 3 {
		return rtt.Mix{}, fmt.Errorf("%q is not three shares such as 45,45,10", text)
	}
	var v [3]float64
	for i, p := range parts {
		x, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil || x < 0 || math.IsInf(x, 0) {
			return rtt.Mix{}, fmt.Errorf("%q is not a share", p)
		}
		v[i] = x
	}
	if v[0]+v[1]+v[2] <= 0 {
		return rtt.Mix{}, fmt.Errorf("%q has no journeys", text)
	}
	return rtt.Mix{Incoming: v[0], Outgoing: v[1], Interfloor: v[2]}, nil
}

func runMixed(e env, b *building.Building, sys units.System, groups []*building.Group, mix rtt.Mix, cars int,
	loading float64, trials int, asJSON bool) error {
	var docs []map[string]any
	for i, g := range groups {
		if cars > 0 {
			g.Cars = cars
		}
		if loading > 0 {
			g.Loading = loading
		}
		l, err := g.Lift()
		if err != nil {
			return err
		}
		p, rated, err := g.Passengers()
		if err != nil {
			return err
		}
		var stops []rtt.Stop
		for _, f := range servedFloors(b, g) {
			st := rtt.Stop{Level: f.Level, Population: f.Population}
			if f.Entrance {
				st.Entrance = 1
			}
			stops = append(stops, st)
		}
		r, err := rtt.MonteCarlo(l, stops, mix, p, g.Cars, trials, 1)
		if err != nil {
			return fmt.Errorf("group %s: %w", g.Name, err)
		}
		if asJSON {
			docs = append(docs, map[string]any{"group": g.Name, "cars": r.Cars, "trials": r.Trials,
				"passengers": round(r.Passengers, 2), "rtt_s": round(r.RTT, 2), "spread_s": round(r.Spread, 2),
				"up_stops": round(r.UpStops, 2), "down_stops": round(r.DownStops, 2), "highest_m": round(r.Highest, 2),
				"interval_s": round(r.Interval, 2), "handling_5min": round(r.Handling, 1)})
			continue
		}
		if i > 0 {
			fmt.Fprintln(e.stdout)
		}
		fmt.Fprintf(e.stdout, "group %s: mixed traffic of %s in, %s out and %s between floors, %d trips drawn\n",
			g.Name, number(mix.Incoming, 0), number(mix.Outgoing, 0), number(mix.Interfloor, 0), r.Trials)
		t := newRows(e.stdout)
		t.row("passengers a trip", fmt.Sprintf("%s of %d rated", number(r.Passengers, 1), rated))
		t.row("stops", fmt.Sprintf("%s going up, %s coming down", number(r.UpStops, 2), number(r.DownStops, 2)))
		t.row("highest floor reached", sys.Write(r.Highest, units.Length)+" up on average")
		t.row("round trip time", fmt.Sprintf("%s, give or take %s", seconds(r.RTT), seconds(r.Spread)))
		t.row("interval", seconds(r.Interval))
		t.row("handling capacity", number(r.Handling, 1)+" persons in 5 minutes")
		t.flush()
	}
	if asJSON {
		return writeJSON(e, map[string]any{"name": b.Name, "mix": mix, "groups": docs})
	}
	return nil
}
