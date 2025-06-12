package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/craftbyte-dev/hoistwright/criteria"
	"github.com/craftbyte-dev/hoistwright/design"
	"github.com/craftbyte-dev/hoistwright/door"
	"github.com/craftbyte-dev/hoistwright/rtt"
	"github.com/craftbyte-dev/hoistwright/units"
)

func init() {
	register("new", command{
		summary: "write a starting building file with a group sized to meet the criteria",
		usage: "hoistwright new --floors N [--name NAME] [--use USE] [--units si|us] [--ground H] [--storey H]\n" +
			"       [--population N] [--out FILE]",
		run: runNew,
	})
}

func runNew(e env, args []string) error {
	fs := flags("new")
	name := fs.String("name", "New Building", "the building's name")
	use := fs.String("use", "office", "what the building is for: "+strings.Join(criteria.Uses(), ", "))
	unitsName := fs.String("units", "si", "write the file in si or us units")
	floors := fs.Int("floors", 0, "floors above the ground floor entrance")
	ground := fs.String("ground", "", "the ground floor's storey height; 4.5 m or 15 ft if not given")
	storey := fs.String("storey", "", "the height of each floor above; 3.6 m or 12 ft if not given")
	population := fs.Float64("population", 0, "people on each floor above; the usual for the use if not given")
	out := fs.String("out", "", "write the file here rather than to the screen")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(files) > 0 {
		return usagef("the new command takes no file; give --out")
	}
	sys, err := units.SystemNamed(*unitsName)
	if err != nil {
		return usagef("--units: %v", err)
	}
	c, err := criteria.ForUse(*use)
	if err != nil {
		return usagef("--use: %v", err)
	}
	if *floors < 1 || *floors > 120 {
		return usagef("--floors: %d is not 1 to 120", *floors)
	}
	groundH, storeyH := 4.5, 3.6
	if *ground != "" {
		if groundH, err = units.Positive(*ground, units.Length); err != nil {
			return usagef("--ground: %v", err)
		}
	}
	if *storey != "" {
		if storeyH, err = units.Positive(*storey, units.Length); err != nil {
			return usagef("--storey: %v", err)
		}
	}
	if *population < 0 {
		return usagef("--population: %v is below zero", *population)
	}
	if *population == 0 {
		*population = map[string]float64{"office": 80, "hotel": 40, "residential": 20, "hospital": 60, "school": 120}[c.Use]
	}
	z := rtt.Even(*floors, groundH, storeyH, *population)
	opts, err := design.Search(design.Brief{Door: door.Centre, StartDelay: 0.5}, z, c)
	if err != nil {
		return err
	}
	best, ok := design.Best(opts)
	if !ok {
		best = design.Nearest(opts, c)
	}
	length := func(v float64) string { return sys.Write(v, units.Length) }
	doc := map[string]any{
		"name":     *name,
		"units":    sys.Name,
		"criteria": map[string]any{"use": c.Use},
		"floors": []map[string]any{
			{"name": "G", "level": length(0), "entrance": true},
			{"run": fmt.Sprintf("1-%d", *floors), "level": length(groundH), "height": length(storeyH), "population": *population},
		},
		"groups": []map[string]any{{
			"name": "A", "cars": best.Cars, "serves": []string{"all"},
			"load": sys.Write(best.Load, units.Mass), "speed": sys.Write(best.Speed, units.Speed),
		}},
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	text := string(data) + "\n"
	if *out == "" {
		fmt.Fprint(e.stdout, text)
		return nil
	}
	if err := writeFile(*out, text); err != nil {
		return err
	}
	verdict := "meeting"
	if !ok {
		verdict = "the nearest to"
	}
	fmt.Fprintf(e.stdout, "wrote %s: %d floors and a group of %d cars of %s at %s, %s %s criteria\n", *out, *floors+1,
		best.Cars, sys.Write(best.Load, units.Mass), sys.Write(best.Speed, units.Speed), verdict, c.Use)
	return nil
}
