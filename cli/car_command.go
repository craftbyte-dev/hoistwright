package cli

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/hoistwright/car"
	"github.com/craftbyte-dev/hoistwright/door"
	"github.com/craftbyte-dev/hoistwright/units"
)

func init() {
	register("car", command{
		summary: "the area and rated persons of a car by EN 81-20, and the standard sizes",
		usage:   "hoistwright car (--load L [--width W --depth D] | --list) [--json] [--units si|us]",
		run:     runCar,
	})
}

// BodyArea is the floor a standing passenger takes in a crowded car, m2: an ellipse of
// about 0.6 by 0.45 m.
const BodyArea = 0.21

func runCar(e env, args []string) error {
	fs := flags("car")
	override := unitsFlag(fs)
	loadText := fs.String("load", "", "the rated load, such as 1275 kg")
	width := fs.String("width", "", "the inside width; the largest area the load allows if not given")
	depth := fs.String("depth", "", "the inside depth")
	list := fs.Bool("list", false, "list the standard car sizes")
	asJSON := fs.Bool("json", false, "write the result as JSON, in SI units")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(files) > 0 {
		return usagef("the car command takes no file")
	}
	if err := checkUnits(*override); err != nil {
		return err
	}
	sys, _ := units.SystemNamed(*override)
	if *list {
		return writeStandards(e, sys, *asJSON)
	}
	if *loadText == "" {
		return usagef("give the rated load with --load, or --list")
	}
	var c car.Car
	if c.Load, err = units.Positive(*loadText, units.Mass); err != nil {
		return usagef("--load: %v", err)
	}
	if (*width == "") != (*depth == "") {
		return usagef("give both --width and --depth, or neither")
	}
	if *width != "" {
		if c.Width, err = units.Positive(*width, units.Length); err != nil {
			return usagef("--width: %v", err)
		}
		if c.Depth, err = units.Positive(*depth, units.Length); err != nil {
			return usagef("--depth: %v", err)
		}
	}
	most, err := car.MaxArea(c.Load)
	if err != nil {
		return err
	}
	area, err := c.Area()
	if err != nil {
		return err
	}
	rated, err := c.Persons()
	if err != nil {
		return err
	}
	byMass := int(math.Floor(c.Load/car.PersonMass + 1e-9))
	byArea := car.PersonsForArea(area)
	comfort := int(math.Floor(area/BodyArea + 1e-9))
	p, _ := door.Passengers(rated, door.DefaultLoading)
	std, hasStd := car.StandardFor(c.Load)
	if *asJSON {
		doc := map[string]any{"load_kg": round(c.Load, 1), "max_area_m2": round(most, 3),
			"area_m2": round(area, 3), "persons": rated, "persons_by_mass": byMass,
			"persons_by_area": byArea, "crowded_persons": comfort, "up_peak_passengers": round(p, 2)}
		if hasStd {
			doc["standard"] = map[string]any{"width_m": std.Width, "depth_m": std.Depth, "use": std.Use}
		}
		return writeJSON(e, doc)
	}
	fmt.Fprintf(e.stdout, "a %s car may have up to %s of floor by EN 81-20\n", sys.Write(c.Load, units.Mass),
		sys.Write(most, units.Area))
	if c.Width > 0 {
		fmt.Fprintf(e.stdout, "  this one is %s by %s, %s\n", sys.Write(c.Width, units.Length),
			sys.Write(c.Depth, units.Length), sys.Write(area, units.Area))
	}
	fmt.Fprintf(e.stdout, "  rated for %d persons: %d by its load at %s each, %d by its area\n", rated, byMass,
		sys.Write(car.PersonMass, units.Mass), byArea)
	fmt.Fprintf(e.stdout, "  crowded at %s a person it holds %d; in the up peak about %s board\n",
		sys.Write(BodyArea, units.Area), comfort, number(p, 1))
	if hasStd {
		fmt.Fprintf(e.stdout, "  the standard size is %s by %s, for %s\n", sys.Write(std.Width, units.Length),
			sys.Write(std.Depth, units.Length), std.Use)
	}
	return nil
}

func writeStandards(e env, sys units.System, asJSON bool) error {
	type row struct {
		Load    float64 `json:"load_kg"`
		Width   float64 `json:"width_m"`
		Depth   float64 `json:"depth_m"`
		Persons int     `json:"persons"`
		Use     string  `json:"use"`
	}
	var rows []row
	for _, s := range car.Standards {
		n, err := car.Car{Load: s.Load, Width: s.Width, Depth: s.Depth}.Persons()
		if err != nil {
			return err
		}
		rows = append(rows, row{s.Load, s.Width, s.Depth, n, s.Use})
	}
	if asJSON {
		return writeJSON(e, rows)
	}
	t := newTable(e.stdout, "load", "width", "depth", "area", "persons", "use")
	for _, r := range rows {
		t.row(sys.Write(r.Load, units.Mass), sys.Write(r.Width, units.Length), sys.Write(r.Depth, units.Length),
			sys.Write(r.Width*r.Depth, units.Area), fmt.Sprint(r.Persons), r.Use)
	}
	t.flush()
	return nil
}
