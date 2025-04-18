package cli

import (
	"fmt"

	"github.com/craftbyte-dev/hoistwright/config"
	"github.com/craftbyte-dev/hoistwright/sim"
)

func init() {
	register("traffic", command{
		summary: "the traffic templates, and what one asks of a group period by period",
		usage:   "hoistwright traffic (--list [building.json] | --template NAME [--group NAME] <building.json>) [--json]",
		run:     runTraffic,
	})
}

func runTraffic(e env, args []string) error {
	fs := flags("traffic")
	list := fs.Bool("list", false, "list the built in templates and the file's own")
	template := fs.String("template", "", "the template to lay out over the group's population")
	group := fs.String("group", "", "the group, when the building has more than one")
	asJSON := fs.Bool("json", false, "write the result as JSON")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(files) > 1 {
		return usagef("give one building file, not %d", len(files))
	}
	var f *config.File
	if len(files) == 1 {
		if f, _, err = loadFile(files[0], ""); err != nil {
			return err
		}
	}
	if *list {
		return listTemplates(e, f, *asJSON)
	}
	if *template == "" || f == nil {
		return usagef("give --list, or --template and a building file")
	}
	tpl, err := f.Template(*template)
	if err != nil {
		return usagef("--template: %v", err)
	}
	g, err := groupNamed(&f.Building, *group)
	if err != nil {
		return err
	}
	cfg, err := simConfig(&f.Building, g)
	if err != nil {
		return err
	}
	population := 0.0
	for _, fl := range cfg.Floors {
		population += fl.Population
	}
	type row struct {
		From       float64 `json:"from_min"`
		To         float64 `json:"to_min"`
		Rate       float64 `json:"rate_percent"`
		Per5       float64 `json:"arrivals_5min"`
		Expected   float64 `json:"expected"`
		Incoming   float64 `json:"incoming"`
		Outgoing   float64 `json:"outgoing"`
		Interfloor float64 `json:"interfloor"`
	}
	var rows []row
	start, total := 0.0, 0.0
	for _, p := range tpl.Periods {
		mix := p.Mix.Incoming + p.Mix.Outgoing + p.Mix.Interfloor
		per5 := p.Rate / 100 * population
		expected := per5 * p.Minutes / 5
		rows = append(rows, row{From: start, To: start + p.Minutes, Rate: p.Rate, Per5: round(per5, 1),
			Expected: round(expected, 1), Incoming: round(p.Mix.Incoming/mix, 3),
			Outgoing: round(p.Mix.Outgoing/mix, 3), Interfloor: round(p.Mix.Interfloor/mix, 3)})
		start += p.Minutes
		total += expected
	}
	if *asJSON {
		return writeJSON(e, map[string]any{"template": tpl.Name, "group": g.Name, "population": population,
			"expected": round(total, 1), "periods": rows})
	}
	fmt.Fprintf(e.stdout, "the %s template over group %s's %s people: %s\n", tpl.Name, g.Name, number(population, 0), tpl.About)
	t := newTable(e.stdout, "from", "to", "rate", "in 5 min", "expected", "in", "out", "between")
	for _, r := range rows {
		t.row(clock(r.From*60), clock(r.To*60), number(r.Rate, 1)+"%", number(r.Per5, 1), number(r.Expected, 0),
			number(100*r.Incoming, 0)+"%", number(100*r.Outgoing, 0)+"%", number(100*r.Interfloor, 0)+"%")
	}
	t.flush()
	fmt.Fprintf(e.stdout, "  about %s passengers over %s minutes\n", number(total, 0), number(tpl.Duration()/60, 0))
	return nil
}

func listTemplates(e env, f *config.File, asJSON bool) error {
	type row struct {
		Name    string  `json:"name"`
		Minutes float64 `json:"minutes"`
		Peak    float64 `json:"peak_percent"`
		About   string  `json:"about"`
		Source  string  `json:"source"`
	}
	var rows []row
	add := func(t sim.Template, source string) {
		peak := 0.0
		for _, p := range t.Periods {
			peak = max(peak, p.Rate)
		}
		rows = append(rows, row{t.Name, t.Duration() / 60, peak, t.About, source})
	}
	if f != nil {
		for _, t := range f.Templates {
			add(t, "file")
		}
	}
	for _, t := range sim.Templates {
		add(t, "built in")
	}
	if asJSON {
		return writeJSON(e, rows)
	}
	t := newTable(e.stdout, "template", "minutes", "peak", "from", "about")
	for _, r := range rows {
		t.row(r.Name, number(r.Minutes, 0), number(r.Peak, 1)+"%", r.Source, r.About)
	}
	t.flush()
	return nil
}
