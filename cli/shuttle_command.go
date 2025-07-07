package cli

import (
	"fmt"

	"github.com/craftbyte-dev/hoistwright/car"
	"github.com/craftbyte-dev/hoistwright/criteria"
	"github.com/craftbyte-dev/hoistwright/design"
	"github.com/craftbyte-dev/hoistwright/door"
	"github.com/craftbyte-dev/hoistwright/units"
)

func init() {
	register("shuttle", command{
		summary: "how many express shuttle cars carry the people above a sky lobby",
		usage:   "hoistwright shuttle --rise R --people N [--load L] [--speed V] [--decks 1|2] [--use USE] [--json] [--units si|us]",
		run:     runShuttle,
	})
}

func runShuttle(e env, args []string) error {
	fs := flags("shuttle")
	override := unitsFlag(fs)
	rise := fs.String("rise", "", "the height from the main entrance to the sky lobby")
	people := fs.Float64("people", 0, "people above the sky lobby")
	loadText := fs.String("load", "2000 kg", "the shuttle cars' rated load")
	speedText := fs.String("speed", "", "the rated speed; one that runs the rise in about 30 s if not given")
	decks := fs.Int("decks", 1, "1, or 2 for double deck cars")
	use := fs.String("use", "office", "the building's use, for its criteria")
	asJSON := fs.Bool("json", false, "write the result as JSON")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(files) > 0 {
		return usagef("the shuttle command takes no file")
	}
	if err := checkUnits(*override); err != nil {
		return err
	}
	sys, _ := units.SystemNamed(*override)
	if *rise == "" || *people <= 0 {
		return usagef("give the rise with --rise and the people above with --people")
	}
	r, err := units.Positive(*rise, units.Length)
	if err != nil {
		return usagef("--rise: %v", err)
	}
	load, err := units.Positive(*loadText, units.Mass)
	if err != nil {
		return usagef("--load: %v", err)
	}
	c, err := criteria.ForUse(*use)
	if err != nil {
		return usagef("--use: %v", err)
	}
	speed := design.Speeds[len(design.Speeds)-1]
	for _, v := range design.Speeds {
		if r/v <= 30 {
			speed = v
			break
		}
	}
	if *speedText != "" {
		if speed, err = units.Positive(*speedText, units.Speed); err != nil {
			return usagef("--speed: %v", err)
		}
	}
	persons, err := car.Car{Load: load}.Persons()
	if err != nil {
		return usagef("--load: %v", err)
	}
	l, err := design.Brief{Door: door.Centre, StartDelay: 0.5}.Lift(load, speed)
	if err != nil {
		return err
	}
	p := door.DefaultLoading * float64(persons)
	res, err := design.SizeShuttle(l, design.Shuttle{Rise: r, People: *people, Passengers: p, Decks: *decks}, c.Handling, c.Interval)
	if err != nil {
		return usagef("%v", err)
	}
	if *asJSON {
		return writeJSON(e, map[string]any{"rise_m": round(r, 2), "people": *people, "load_kg": load, "speed_m_s": speed,
			"decks": *decks, "passengers": round(p, 1), "rtt_s": round(res.RTT, 1), "cars": res.Cars,
			"interval_s": round(res.Interval, 1), "handling_percent": round(res.Percent, 2)})
	}
	deck := "single deck"
	if *decks == 2 {
		deck = "double deck"
	}
	fmt.Fprintf(e.stdout, "%s shuttles of %s at %s over %s, for %s people above, %s criteria\n", deck,
		sys.Write(load, units.Mass), sys.Write(speed, units.Speed), sys.Write(r, units.Length), number(*people, 0), c.Use)
	t := newRows(e.stdout)
	t.row("a trip", fmt.Sprintf("%s up with %s aboard each deck and back empty", seconds(res.RTT), number(p, 1)))
	t.row("cars", fmt.Sprintf("%d, leaving every %s", res.Cars, seconds(res.Interval)))
	t.row("handling", fmt.Sprintf("%s persons in 5 minutes, %s%% of those above", number(res.Handling, 0), number(res.Percent, 1)))
	t.flush()
	return nil
}
