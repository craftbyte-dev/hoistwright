package cli

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/hoistwright/building"
	"github.com/craftbyte-dev/hoistwright/config"
	"github.com/craftbyte-dev/hoistwright/drive"
	"github.com/craftbyte-dev/hoistwright/sim"
	"github.com/craftbyte-dev/hoistwright/svg"
	"github.com/craftbyte-dev/hoistwright/units"
)

func init() {
	register("simulate", command{
		summary: "simulate a group through a traffic template, passenger by passenger",
		usage: "hoistwright simulate [--group NAME] [--template NAME] [--seed N] [--cars N] [--control eta|nearest|destination]\n" +
			"       [--warmup MINUTES] [--park SECONDS] [--energy] [--runs N] [--bins] [--svg FILE] [--window MINUTES] [--hist FILE] [--json] <building.json>",
		run: runSimulate,
	})
}

// simConfig is a group as the simulation sees it: the floors it serves with levels from
// the lowest, and each entrance taking an equal share of those coming and going.
func simConfig(b *building.Building, g *building.Group) (sim.Config, error) {
	l, err := g.Lift()
	if err != nil {
		return sim.Config{}, err
	}
	_, rated, err := g.Passengers()
	if err != nil {
		return sim.Config{}, err
	}
	homeIndex, err := b.HomeOf(g)
	if err != nil {
		return sim.Config{}, err
	}
	cfg := sim.Config{
		Car: sim.Car{Capacity: rated, Drive: g.Drive, DoorOpen: l.DoorOpen, DoorClose: l.DoorClose,
			StartDelay: l.StartDelay, Transfer: l.Transfer, AdvanceOpening: l.AdvanceOpening},
		Cars: g.Cars,
	}
	for _, f := range servedFloors(b, g) {
		sf := sim.Floor{Name: f.Name, Level: f.Level, Population: f.Population}
		if f.Entrance {
			sf.Entrance = 1
		}
		if f.Name == b.Floors[homeIndex].Name {
			cfg.Home = len(cfg.Floors)
		}
		cfg.Floors = append(cfg.Floors, sf)
	}
	return cfg, nil
}

type simOptions struct {
	template string
	seed     int64
	cars     int
	control  string
	warmup   float64
	trace    bool
	park     float64
	energy   bool
}

// simulateGroup runs one group through a template.
func simulateGroup(f *config.File, g *building.Group, o simOptions) (sim.Config, sim.Template, sim.Result, error) {
	b := &f.Building
	tpl, err := f.Template(o.template)
	if err != nil {
		return sim.Config{}, tpl, sim.Result{}, usagef("--template: %v", err)
	}
	cfg, err := simConfig(b, g)
	if err != nil {
		return cfg, tpl, sim.Result{}, err
	}
	if o.cars > 0 {
		cfg.Cars = o.cars
	}
	if cfg.Control, err = sim.ControlNamed(o.control); err != nil {
		return cfg, tpl, sim.Result{}, usagef("--control: %v", err)
	}
	cfg.Trace = o.trace
	cfg.Park = o.park
	if o.energy {
		m := b.MachineOf(g)
		ds, err := drive.Size(m.Drive(g))
		if err != nil {
			return cfg, tpl, sim.Result{}, err
		}
		l := m.Energy(g, ds.MovingMass)
		cfg.Energy = &l
	}
	ps, err := sim.Generate(cfg.Floors, tpl, o.seed)
	if err != nil {
		return cfg, tpl, sim.Result{}, fmt.Errorf("group %s: %w", g.Name, err)
	}
	r, err := sim.Run(cfg, ps)
	if err != nil {
		return cfg, tpl, sim.Result{}, fmt.Errorf("group %s: %w", g.Name, err)
	}
	return cfg, tpl, r, nil
}

func runSimulate(e env, args []string) error {
	fs := flags("simulate")
	group := fs.String("group", "", "the group, when the building has more than one")
	template := fs.String("template", "uppeak", "the traffic template: one of the file's, or uppeak, morning, lunch, evening or interfloor")
	seed := fs.Int64("seed", 1, "the seed for the random arrivals; the same seed repeats a run")
	cars := fs.Int("cars", 0, "try this many cars instead of the file's")
	control := fs.String("control", "eta", "the group control: eta, nearest or destination")
	warmup := fs.Float64("warmup", 5, "minutes at the start left out of the figures while the cars spread out")
	bins := fs.Bool("bins", false, "also show each five minutes")
	asJSON := fs.Bool("json", false, "write the summary as JSON")
	drawing := fs.String("svg", "", "draw the cars through a window of the run into this SVG file")
	window := fs.Float64("window", 10, "minutes the drawing covers from the end of the warm up")
	hist := fs.String("hist", "", "draw how long people waited into this SVG file")
	park := fs.Float64("park", 0, "send idle cars home after this many seconds")
	costed := fs.Bool("energy", false, "also cost each run's energy from the group's machine")
	runs := fs.Int("runs", 1, "repeat with this many seeds, from --seed up, and show how the figures spread")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	if !(*window > 0) || *window > 120 {
		return usagef("--window: %v minutes is not a window of up to two hours", *window)
	}
	if *cars < 0 || *cars > 16 {
		return usagef("--cars: %d is not a number of cars in a group (1 to 16)", *cars)
	}
	if *runs < 1 || *runs > 100 {
		return usagef("--runs: %d is not 1 to 100", *runs)
	}
	if *park < 0 || *park > 3600 {
		return usagef("--park: %v s is not 0 to 3600", *park)
	}
	if *warmup < 0 {
		return usagef("--warmup: %v minutes is below zero", *warmup)
	}
	f, sys, err := loadFile(path, "")
	if err != nil {
		return err
	}
	g, err := groupNamed(&f.Building, *group)
	if err != nil {
		return err
	}
	o := simOptions{template: *template, seed: *seed, cars: *cars, control: *control, warmup: *warmup * 60,
		trace: *drawing != "", park: *park, energy: *costed}
	cfg, tpl, r, err := simulateGroup(f, g, o)
	if err != nil {
		return err
	}
	if o.warmup >= tpl.Duration() {
		return usagef("--warmup: %v minutes leaves nothing of a %v minute template", *warmup, tpl.Duration()/60)
	}
	s := r.Summarise(o.warmup, tpl.Duration())
	if *runs > 1 {
		return repeatRuns(e, f, g, o, s, *runs, *asJSON)
	}
	if *drawing != "" {
		title := fmt.Sprintf("group %s, %d cars, %s control: %s from %s", g.Name, cfg.Cars, cfg.Control, tpl.Name,
			clock(o.warmup))
		chart := svg.SpaceTime(r.Trace, cfg.Floors, o.warmup, o.warmup+*window*60, title)
		if err := writeFile(*drawing, chart); err != nil {
			return err
		}
	}
	if *hist != "" {
		title := fmt.Sprintf("group %s, %d cars, %s control: waiting in the %s template", g.Name, cfg.Cars,
			cfg.Control, tpl.Name)
		if err := writeFile(*hist, svg.Histogram(r.Waits(o.warmup, tpl.Duration()), 5, title, "waiting, s")); err != nil {
			return err
		}
	}
	if *asJSON {
		return writeJSON(e, simDoc(g, cfg, tpl, o, s))
	}
	title := fmt.Sprintf("group %s: the %s template with %d cars under %s control, seed %d", g.Name, tpl.Name,
		cfg.Cars, cfg.Control, o.seed)
	writeSummary(e, sys, title, s, *bins)
	return nil
}

func distDoc(d sim.Dist) map[string]any {
	return map[string]any{"mean_s": round(d.Mean, 1), "p50_s": round(d.P50, 1), "p90_s": round(d.P90, 1),
		"p95_s": round(d.P95, 1), "max_s": round(d.Max, 1)}
}

func simDoc(g *building.Group, cfg sim.Config, tpl sim.Template, o simOptions, s sim.Summary) map[string]any {
	bins := make([]map[string]any, len(s.Bins))
	for i, b := range s.Bins {
		bins[i] = map[string]any{"start_s": b.Start, "arrivals": b.Arrivals, "waiting": distDoc(b.Waiting)}
	}
	return map[string]any{
		"group": g.Name, "template": tpl.Name, "seed": o.seed, "cars": cfg.Cars, "control": cfg.Control.String(),
		"from_s": s.From, "to_s": s.To, "passengers": s.Passengers, "delivered": s.Delivered,
		"unserved": s.Unserved, "waiting": distDoc(s.Waiting), "transit": distDoc(s.Transit),
		"journey": distDoc(s.Journey), "over_30s": round(s.Over30, 4), "over_60s": round(s.Over60, 4),
		"stops": s.Stops, "runs": s.Runs, "distance_m": round(s.Distance, 1), "bins": bins,
		"energy_kwh": round(s.Energy/3.6e6, 3),
		"waiting_in": distDoc(s.Incoming), "waiting_out": distDoc(s.Outgoing), "waiting_between": distDoc(s.Interfloor),
	}
}

func distLine(d sim.Dist) string {
	return fmt.Sprintf("mean %s, half within %s, 90%% within %s, 95%% within %s, longest %s",
		seconds(d.Mean), seconds(d.P50), seconds(d.P90), seconds(d.P95), seconds(d.Max))
}

// clock writes seconds from the start of a template as minutes and seconds.
func clock(s float64) string {
	m := int(s) / 60
	return fmt.Sprintf("%02d:%02d", m, int(s)-60*m)
}

func writeSummary(e env, sys units.System, title string, s sim.Summary, bins bool) {
	fmt.Fprintln(e.stdout, title)
	delivered := "all delivered"
	if s.Unserved > 0 {
		delivered = fmt.Sprintf("%d still waiting or riding at the end", s.Unserved)
	}
	fmt.Fprintf(e.stdout, "  %d passengers arriving from %s to %s, %s\n", s.Passengers, clock(s.From), clock(s.To), delivered)
	t := newRows(e.stdout)
	t.row("waiting", distLine(s.Waiting))
	t.row("in the car", distLine(s.Transit))
	t.row("journey", distLine(s.Journey))
	t.flush()
	fmt.Fprintf(e.stdout, "  %s%% waited over 30 s and %s%% over 60 s\n", number(100*s.Over30, 1), number(100*s.Over60, 1))
	var kinds []string
	for _, k := range []struct {
		name string
		d    sim.Dist
	}{{"in", s.Incoming}, {"out", s.Outgoing}, {"between floors", s.Interfloor}} {
		if k.d.N > 0 {
			kinds = append(kinds, fmt.Sprintf("%d %s waited %s", k.d.N, k.name, seconds(k.d.Mean)))
		}
	}
	if len(kinds) > 1 {
		fmt.Fprintf(e.stdout, "  by journey: %s\n", strings.Join(kinds, ", "))
	}
	fmt.Fprintf(e.stdout, "  the cars made %d stops on %d runs over %s\n", s.Stops, s.Runs, sys.Write(s.Distance, units.Length))
	if s.Energy != 0 {
		per := 0.0
		if s.Delivered > 0 {
			per = s.Energy / 3600 / float64(s.Delivered)
		}
		fmt.Fprintf(e.stdout, "  the runs took %s kWh, %s Wh a passenger\n", number(s.Energy/3.6e6, 2), number(per, 1))
	}
	if bins {
		b := newTable(e.stdout, "from", "arrivals", "mean wait", "90% wait")
		for _, bin := range s.Bins {
			b.row(clock(bin.Start), fmt.Sprint(bin.Arrivals), seconds(bin.Waiting.Mean), seconds(bin.Waiting.P90))
		}
		b.flush()
	}
}

// repeatRuns simulates again with each following seed and writes how the mean and the
// 90th percentile of waiting spread over the runs: one seed is one possible morning, and
// a design should hold over many.
func repeatRuns(e env, f *config.File, g *building.Group, o simOptions, first sim.Summary, runs int, asJSON bool) error {
	means, p90s := []float64{first.Waiting.Mean}, []float64{first.Waiting.P90}
	for k := 1; k < runs; k++ {
		next := o
		next.seed = o.seed + int64(k)
		_, tpl, r, err := simulateGroup(f, g, next)
		if err != nil {
			return err
		}
		s := r.Summarise(o.warmup, tpl.Duration())
		means = append(means, s.Waiting.Mean)
		p90s = append(p90s, s.Waiting.P90)
	}
	m, p := sim.Summarise(means), sim.Summarise(p90s)
	if asJSON {
		rounded := make([]float64, len(means))
		for i, v := range means {
			rounded[i] = round(v, 1)
		}
		return writeJSON(e, map[string]any{"group": g.Name, "template": o.template, "runs": runs, "first_seed": o.seed,
			"mean_waits_s": rounded, "mean_of_means_s": round(m.Mean, 1), "worst_mean_s": round(m.Max, 1),
			"mean_p90_s": round(p.Mean, 1), "worst_p90_s": round(p.Max, 1)})
	}
	lo := means[0]
	for _, v := range means {
		lo = min(lo, v)
	}
	fmt.Fprintf(e.stdout, "group %s: the %s template over %d runs, seeds %d to %d\n", g.Name, o.template, runs, o.seed,
		o.seed+int64(runs)-1)
	t := newRows(e.stdout)
	t.row("mean wait", fmt.Sprintf("%s on average, from %s to %s", seconds(m.Mean), seconds(lo), seconds(m.Max)))
	t.row("90% within", fmt.Sprintf("%s on average, %s at worst", seconds(p.Mean), seconds(p.Max)))
	t.flush()
	return nil
}
