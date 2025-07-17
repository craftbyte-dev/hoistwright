package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/craftbyte-dev/hoistwright/building"
	"github.com/craftbyte-dev/hoistwright/car"
	"github.com/craftbyte-dev/hoistwright/config"
	"github.com/craftbyte-dev/hoistwright/drive"
	"github.com/craftbyte-dev/hoistwright/energy"
	"github.com/craftbyte-dev/hoistwright/hoistway"
	"github.com/craftbyte-dev/hoistwright/ropes"
	"github.com/craftbyte-dev/hoistwright/rtt"
	"github.com/craftbyte-dev/hoistwright/safety"
	"github.com/craftbyte-dev/hoistwright/traction"
	"github.com/craftbyte-dev/hoistwright/units"
	"github.com/craftbyte-dev/hoistwright/version"
)

func init() {
	register("report", command{
		summary: "write a design report of every group in Markdown",
		usage:   "hoistwright report [--out FILE] [--summary] [--simulate TEMPLATE] [--seed N] [--units si|us] <building.json>",
		run:     runReport,
	})
}

func runReport(e env, args []string) error {
	fs := flags("report")
	override := unitsFlag(fs)
	out := fs.String("out", "", "write the report to this file rather than the screen")
	simulate := fs.String("simulate", "", "also simulate this template for each group, such as lunch")
	seed := fs.Int64("seed", 1, "the seed for the simulation")
	summary := fs.Bool("summary", false, "write only the summary table")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	if err := checkUnits(*override); err != nil {
		return err
	}
	f, sys, err := loadFile(path, *override)
	if err != nil {
		return err
	}
	var b strings.Builder
	if *summary {
		if *simulate != "" {
			return usagef("the summary has no simulation: give --summary or --simulate")
		}
		err = reportSummary(&b, f, sys)
	} else {
		err = writeReport(&b, f, sys, *simulate, *seed)
	}
	if err != nil {
		return err
	}
	if *out == "" {
		_, err := io.WriteString(e.stdout, b.String())
		return err
	}
	if err := writeFile(*out, b.String()); err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "wrote the report to %s\n", *out)
	return nil
}

// mdTable writes a Markdown table.
func mdTable(w io.Writer, header []string, rows [][]string) {
	fmt.Fprintf(w, "| %s |\n", strings.Join(header, " | "))
	seps := make([]string, len(header))
	for i := range seps {
		seps[i] = "---"
	}
	fmt.Fprintf(w, "| %s |\n", strings.Join(seps, " | "))
	for _, r := range rows {
		fmt.Fprintf(w, "| %s |\n", strings.Join(r, " | "))
	}
	fmt.Fprintln(w)
}

func writeReport(w io.Writer, f *config.File, sys units.System, simulate string, seed int64) error {
	b := &f.Building
	people := 0.0
	for _, fl := range b.Floors {
		people += fl.Population
	}
	fmt.Fprintf(w, "# %s: lift design report\n\n", nameOf(b.Name))
	fmt.Fprintf(w, "Worked out by hoistwright %s. %d floors from %s to %s, %s people, %d lift groups, designed to %s criteria: at least %s%% of the population in five minutes at an interval of at most %s.\n\n",
		version.Number, len(b.Floors), b.Floors[0].Name, b.Floors[len(b.Floors)-1].Name, number(people, 0), len(b.Groups),
		f.Criteria.Use, number(f.Criteria.Handling, 1), seconds(f.Criteria.Interval))
	if err := reportSummary(w, f, sys); err != nil {
		return err
	}
	for i := range b.Groups {
		if err := reportGroup(w, f, &b.Groups[i], sys, simulate, seed); err != nil {
			return err
		}
	}
	fmt.Fprintln(w, "Figures marked as assumed come from usual practice and should be replaced by the maker's as the design firms up.")
	return nil
}

func reportGroup(w io.Writer, f *config.File, g *building.Group, sys units.System, simulate string, seed int64) error {
	b := &f.Building
	gr, err := upPeak(b, g, 0, 0)
	if err != nil {
		return err
	}
	r := gr.result
	fmt.Fprintf(w, "## Group %s\n\n", g.Name)
	fmt.Fprintf(w, "%d cars of %s for %d persons at %s, serving %s (%d floors) from %s.\n\n", g.Cars,
		sys.Write(g.Car.Load, units.Mass), gr.rated, sys.Write(g.Drive.Speed, units.Speed), span(b, g), len(g.Serves), gr.home)
	fmt.Fprintln(w, "### Up peak")
	fmt.Fprintln(w)
	mdTable(w, []string{"term", "value"}, [][]string{
		{"passengers a trip, P", number(r.Passengers, 1)},
		{"probable stops, S", number(r.Stops, 2)},
		{"highest reversal floor, H", fmt.Sprintf("%s (%s)", number(r.Reversal, 2), sys.Write(r.Height, units.Length))},
		{"round trip time", seconds(r.RTT)},
		{"interval", fmt.Sprintf("%s, %s for offices", seconds(r.Interval), rtt.Grade(r.Interval))},
		{"handling capacity", fmt.Sprintf("%s persons in 5 minutes, %s%%", number(r.Handling, 1), number(r.Percent(gr.population), 1))},
		{"average waiting time", seconds(gr.times.Waiting)},
		{"average journey time", seconds(gr.times.Journey)},
	})
	found := f.Criteria.UpPeak(r, gr.population)
	if simulate != "" {
		_, tpl, res, err := simulateGroup(f, g, simOptions{template: simulate, seed: seed, control: "eta", warmup: 300})
		if err != nil {
			return err
		}
		s := res.Summarise(300, tpl.Duration())
		fmt.Fprintf(w, "Simulated through the %s template, seed %d: %d passengers waited %s on average, 90%% within %s, and %s%% waited over a minute.\n\n",
			tpl.Name, seed, s.Delivered, seconds(s.Waiting.Mean), seconds(s.Waiting.P90), number(100*s.Over60, 1))
		found = append(found, f.Criteria.Simulated(s.Waiting.Mean, s.Over60)...)
	}
	for _, x := range found {
		mark := "meets"
		if !x.Met {
			mark = "**misses**"
		}
		fmt.Fprintf(w, "- %s: %s, %s its target of %s\n", x.Measure, number(x.Value, 1)+x.Unit, mark, number(x.Target, 1)+x.Unit)
	}
	fmt.Fprintln(w)
	return reportMachine(w, b, g, sys)
}

func reportMachine(w io.Writer, b *building.Building, g *building.Group, sys units.System) error {
	m := b.MachineOf(g)
	fmt.Fprintln(w, "### Machine")
	fmt.Fprintln(w)
	cases, err := traction.Check(m.Install(g))
	if err != nil {
		return err
	}
	var rows [][]string
	for _, c := range cases {
		verdict := "holds"
		if !c.MustGrip {
			verdict = "slips"
		}
		if !c.Holds {
			verdict = "**fails**"
		}
		rows = append(rows, []string{c.Name, number(c.Ratio, 3), number(c.Limit, 3), verdict})
	}
	mdTable(w, []string{"traction case", "T1/T2", "e^(f alpha)", "result"}, rows)
	rf, err := ropes.Factor(m.Suspension(g))
	if err != nil {
		return err
	}
	verdict := "enough"
	if !rf.OK {
		verdict = "**not enough**"
	}
	fmt.Fprintf(w, "%d ropes of %s on a %s sheave: the ropes need a safety factor of %s and have %s, %s.\n\n",
		m.Ropes, ropeSize(sys, m.RopeDiameter), ropeSize(sys, m.Sheave), number(rf.Required, 1), number(rf.Actual, 1), verdict)
	ds, err := drive.Size(m.Drive(g))
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "The machine draws %s running and %s accelerating; the next standard motor is %s. Its sheave turns at %s rpm.\n\n",
		sys.Write(ds.Running, units.Power), sys.Write(ds.Peak, units.Power), sys.Write(ds.Motor, units.Power), number(ds.SheaveRPM, 0))
	p, err := safety.For(g.Drive.Speed, m.Buffer, m.CaptiveRoller)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "Safety: %s safety gear, a governor tripping between %s and %s, %s buffers of at least %s stroke.\n\n",
		p.Gear, sys.Write(p.TripMin, units.Speed), sys.Write(p.TripMax, units.Speed), p.Buffer, ropeSize(sys, p.Stroke))
	c := g.Car
	if c.Width == 0 {
		if std, ok := car.StandardFor(c.Load); ok {
			c.Width, c.Depth = std.Width, std.Depth
		}
	}
	if c.Width > 0 {
		s, err := hoistway.Estimate(g.Drive.Speed, c.Width, c.Depth, 2.3, m.Buffer)
		if err != nil {
			return err
		}
		ww, wd := hoistway.Well(s, g.Cars)
		fmt.Fprintf(w, "Shaft: a pit of about %s, headroom of about %s, and a well of %s by %s.\n\n",
			sys.Write(s.Pit, units.Length), sys.Write(s.Headroom, units.Length), sys.Write(ww, units.Length), sys.Write(wd, units.Length))
	}
	l := m.Energy(g, ds.MovingMass)
	cat, _ := energy.CategoryNumber(4)
	d, err := l.Daily(cat)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "Energy: running class %s, idle class %s, about %s kWh a car a day in usage category %d.\n\n",
		energy.Class(l.Specific(), energy.RunningBounds), energy.Class(l.Idle, energy.IdleBounds), number(d.Total/3.6e6, 1), cat.Number)
	if len(m.Assumed) > 0 {
		fmt.Fprintf(w, "Assumed: %s.\n\n", strings.Join(m.Assumed, ", "))
	}
	return nil
}

// verdict writes yes or no for a table cell, with no in bold.
func verdict(ok bool) string {
	if ok {
		return "yes"
	}
	return "**no**"
}

// reportSummary opens the report with a row for each group.
func reportSummary(w io.Writer, f *config.File, sys units.System) error {
	b := &f.Building
	var rows [][]string
	for i := range b.Groups {
		g := &b.Groups[i]
		gr, err := upPeak(b, g, 0, 0)
		if err != nil {
			return err
		}
		m := b.MachineOf(g)
		cases, err := traction.Check(m.Install(g))
		if err != nil {
			return err
		}
		grips := true
		for _, c := range cases {
			grips = grips && c.Holds
		}
		rf, err := ropes.Factor(m.Suspension(g))
		if err != nil {
			return err
		}
		ds, err := drive.Size(m.Drive(g))
		if err != nil {
			return err
		}
		running := energy.Class(m.Energy(g, ds.MovingMass).Specific(), energy.RunningBounds)
		meets := true
		for _, x := range f.Criteria.UpPeak(gr.result, gr.population) {
			meets = meets && x.Met
		}
		graded := verdict(meets)
		if !g.Graded() {
			graded = "not graded, a " + g.Duty + " lift"
		}
		rows = append(rows, []string{g.Name, fmt.Sprintf("%d x %s at %s", g.Cars, sys.Write(g.Car.Load, units.Mass),
			sys.Write(g.Drive.Speed, units.Speed)), seconds(gr.result.Interval), number(gr.result.Percent(gr.population), 1) + "%",
			graded, verdict(grips), verdict(rf.OK), sys.Write(ds.Motor, units.Power), running})
	}
	fmt.Fprintln(w, "## Summary")
	fmt.Fprintln(w)
	mdTable(w, []string{"group", "cars", "interval", "handling", "meets the criteria", "traction", "ropes", "motor",
		"energy class"}, rows)
	return nil
}
