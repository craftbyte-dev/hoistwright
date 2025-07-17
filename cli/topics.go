package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/craftbyte-dev/hoistwright/criteria"
	"github.com/craftbyte-dev/hoistwright/units"
)

// The reference pages help shows besides the commands.
func init() {
	topics["units"] = helpUnits
	topics["files"] = helpFiles
	topics["uses"] = helpUses
}

func helpUnits(w io.Writer) {
	fmt.Fprintln(w, "Every quantity in a building file or an option carries its unit, metric or US, in any mix:")
	t := newTable(w, "quantity", "units")
	kinds := []units.Kind{units.Length, units.Speed, units.Acceleration, units.Jerk, units.Mass, units.Duration,
		units.Area, units.Power, units.Energy, units.Force, units.LinearMass}
	for _, k := range kinds {
		t.row(k.String(), strings.Join(units.Names(k), ", "))
	}
	t.flush()
	fmt.Fprintln(w, "Results are written in the file's units, si or us; --units writes them in the other.")
}

func helpFiles(w io.Writer) {
	fmt.Fprint(w, `A building file is JSON with these parts; hoistwright schema writes a JSON Schema of it.

  name        the building's name
  units       si or us, how results are written
  floors      from the bottom up: {"name", "level", "population", "entrance"}, or a run of
              equal floors {"run": "1-12", "level", "height", "population"}
  groups      the lift groups: {"name", "cars", "serves", "load", "speed"} and optionally
              the car's width and depth, acceleration, jerk, door, startDelay, transfer,
              advanceOpening, loading, home, duty, machine and firefighting
  criteria    {"use"} and any of handling, interval, waiting, over60 and minLoad
  templates   the building's own traffic templates: {"name", "about", "periods"}

A group's serves may name floors, runs such as 1-12, or all. Whatever a group leaves out is
taken from usual practice, and the commands that use it say so.
`)
}

func helpUses(w io.Writer) {
	fmt.Fprintln(w, "The standards of service each kind of building is checked against unless its file says otherwise:")
	t := newTable(w, "use", "handling", "interval", "simulated wait", "over a minute", "smallest car")
	for _, u := range criteria.Uses() {
		c := criteria.ByUse[u]
		t.row(u, number(c.Handling, 0)+"%", seconds(c.Interval), seconds(c.Waiting), number(100*c.Over60, 0)+"%",
			number(c.MinLoad, 0)+" kg")
	}
	t.flush()
}
