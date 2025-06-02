package cli

import (
	"fmt"

	"github.com/craftbyte-dev/hoistwright/svg"
	"github.com/craftbyte-dev/hoistwright/units"
)

func init() {
	register("section", command{
		summary: "draw the building's floors and the floors each group stops at as SVG",
		usage:   "hoistwright section --out FILE <building.json>",
		run:     runSection,
	})
}

func runSection(e env, args []string) error {
	fs := flags("section")
	out := fs.String("out", "", "the SVG file to draw into")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	if *out == "" {
		return usagef("give the drawing's file with --out")
	}
	b, sys, err := load(path, "")
	if err != nil {
		return err
	}
	levels := make([]svg.Level, len(b.Floors))
	for i, f := range b.Floors {
		levels[i] = svg.Level{Name: f.Name, Height: f.Level}
	}
	var shafts []svg.Shaft
	for i := range b.Groups {
		g := &b.Groups[i]
		stops := make([]bool, len(b.Floors))
		for _, name := range g.Serves {
			stops[b.Index(name)] = true
		}
		label := fmt.Sprintf("%d x %s, %s", g.Cars, sys.Write(g.Car.Load, units.Mass), sys.Write(g.Drive.Speed, units.Speed))
		shafts = append(shafts, svg.Shaft{Name: g.Name, Label: label, Stops: stops})
	}
	if err := writeFile(*out, svg.Section(levels, shafts, nameOf(b.Name))); err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "drew %d floors and %d groups to %s\n", len(levels), len(shafts), *out)
	return nil
}
