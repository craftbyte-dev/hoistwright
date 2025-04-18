package cli

// How values are written: in the units the building file asks for, never as -0, in
// tables lined up by column.

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/craftbyte-dev/hoistwright/building"
	"github.com/craftbyte-dev/hoistwright/config"
	"github.com/craftbyte-dev/hoistwright/units"
)

// topics are the reference pages help can show besides commands, and examples a command
// line for each command.
var (
	topics   = map[string]func(io.Writer){}
	examples = map[string]string{}
)

// unitsFlag adds the --units option that overrides the file's own units.
func unitsFlag(fs *flag.FlagSet) *string {
	return fs.String("units", "", "write results in si or us units, whatever the file uses")
}

// load reads a building file and the system its results are written in.
func load(path, override string) (*building.Building, units.System, error) {
	f, sys, err := loadFile(path, override)
	if err != nil {
		return nil, sys, err
	}
	return &f.Building, sys, nil
}

// loadFile reads a building file whole, with its templates.
func loadFile(path, override string) (*config.File, units.System, error) {
	f, err := config.Load(path)
	if err != nil {
		return nil, units.System{}, err
	}
	sys := f.Building.Units
	if override != "" {
		if sys, err = units.SystemNamed(override); err != nil {
			return nil, units.System{}, usagef("--units: %v", err)
		}
	}
	return &f, sys, nil
}

// checkUnits refuses a --units value before any file is read.
func checkUnits(override string) error {
	if override == "" {
		return nil
	}
	if _, err := units.SystemNamed(override); err != nil {
		return usagef("--units: %v", err)
	}
	return nil
}

// number writes a plain number to the given decimals, never as -0.
func number(v float64, decimals int) string { return units.Number(v, decimals) }

// seconds writes a duration in seconds to one decimal.
func seconds(v float64) string { return number(v, 1) + " s" }

// round rounds a value for JSON output.
func round(v float64, decimals int) float64 {
	p := math.Pow(10, float64(decimals))
	r := math.Round(v*p) / p
	if r == 0 {
		return 0
	}
	return r
}

// table lines up rows of cells under a header.
type table struct {
	w *tabwriter.Writer
}

func newTable(out io.Writer, header ...string) *table {
	t := &table{w: tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)}
	t.row(header...)
	return t
}

// newRows lines up rows of cells with no header.
func newRows(out io.Writer) *table {
	return &table{w: tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)}
}

func (t *table) row(cells ...string) {
	fmt.Fprintln(t.w, "  "+strings.Join(cells, "\t"))
}

func (t *table) flush() { t.w.Flush() }

// writeJSON writes a document indented, as every --json option does.
func writeJSON(e env, doc any) error {
	enc := json.NewEncoder(e.stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(doc)
}

// span names the lowest and highest floors a group serves.
func span(b *building.Building, g *building.Group) string {
	lo, hi := len(b.Floors), -1
	for _, name := range g.Serves {
		i := b.Index(name)
		lo, hi = min(lo, i), max(hi, i)
	}
	return b.Floors[lo].Name + " to " + b.Floors[hi].Name
}

// groupNamed picks a group by name, or the only one.
func groupNamed(b *building.Building, name string) (*building.Group, error) {
	if name == "" {
		if len(b.Groups) == 1 {
			return &b.Groups[0], nil
		}
		names := make([]string, len(b.Groups))
		for i, g := range b.Groups {
			names[i] = g.Name
		}
		return nil, usagef("the building has %d groups: pick one with --group (%s)", len(b.Groups), strings.Join(names, ", "))
	}
	for i := range b.Groups {
		if strings.EqualFold(b.Groups[i].Name, name) {
			return &b.Groups[i], nil
		}
	}
	return nil, usagef("no group %q in the building", name)
}

// writeFile writes a drawing or report a command was asked to save.
func writeFile(path, content string) error {
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("could not write %s: %w", path, err)
	}
	return nil
}
