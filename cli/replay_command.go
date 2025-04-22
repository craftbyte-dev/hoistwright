package cli

import (
	"fmt"
	"os"

	"github.com/craftbyte-dev/hoistwright/sim"
	"github.com/craftbyte-dev/hoistwright/svg"
)

func init() {
	register("replay", command{
		summary: "run a group through journeys read from a CSV file, such as a traffic survey",
		usage:   "hoistwright replay [--group NAME] [--cars N] [--control eta|nearest|destination] [--bins] [--hist FILE] [--json] <building.json> <journeys.csv>",
		run:     runReplay,
	})
}

func runReplay(e env, args []string) error {
	fs := flags("replay")
	group := fs.String("group", "", "the group, when the building has more than one")
	cars := fs.Int("cars", 0, "try this many cars instead of the file's")
	control := fs.String("control", "eta", "the group control: eta, nearest or destination")
	bins := fs.Bool("bins", false, "also show each five minutes")
	asJSON := fs.Bool("json", false, "write the summary as JSON")
	hist := fs.String("hist", "", "draw how long people waited into this SVG file")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(files) != 2 {
		return usagef("give a building file and a journeys file, not %d files", len(files))
	}
	if *cars < 0 || *cars > 16 {
		return usagef("--cars: %d is not a number of cars in a group (1 to 16)", *cars)
	}
	f, sys, err := loadFile(files[0], "")
	if err != nil {
		return err
	}
	g, err := groupNamed(&f.Building, *group)
	if err != nil {
		return err
	}
	cfg, err := simConfig(&f.Building, g)
	if err != nil {
		return err
	}
	if *cars > 0 {
		cfg.Cars = *cars
	}
	if cfg.Control, err = sim.ControlNamed(*control); err != nil {
		return usagef("--control: %v", err)
	}
	in, err := os.Open(files[1])
	if err != nil {
		return err
	}
	defer in.Close()
	ps, err := sim.ReadPassengers(in, cfg.Floors)
	if err != nil {
		return fmt.Errorf("%s: %w", files[1], err)
	}
	r, err := sim.Run(cfg, ps)
	if err != nil {
		return err
	}
	s := r.Summarise(0, 0)
	if *hist != "" {
		title := fmt.Sprintf("group %s, %d cars, %s control: waiting in %s", g.Name, cfg.Cars, cfg.Control, files[1])
		if err := writeFile(*hist, svg.Histogram(r.Waits(0, 0), 5, title, "waiting, s")); err != nil {
			return err
		}
	}
	if *asJSON {
		doc := simDoc(g, cfg, sim.Template{Name: files[1]}, simOptions{}, s)
		delete(doc, "seed")
		delete(doc, "template")
		doc["journeys"] = files[1]
		return writeJSON(e, doc)
	}
	title := fmt.Sprintf("group %s: %d journeys from %s with %d cars under %s control", g.Name, len(ps), files[1],
		cfg.Cars, cfg.Control)
	writeSummary(e, sys, title, s, *bins)
	return nil
}
