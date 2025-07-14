package cli

import (
	"flag"
	"fmt"
	"strings"

	"github.com/craftbyte-dev/hoistwright/building"
	"github.com/craftbyte-dev/hoistwright/config"
	"github.com/craftbyte-dev/hoistwright/units"
)

// groupWork is what a machinery command does for one group: write its text, or return its
// JSON document, and say whether it found the group wanting.
type groupWork func(e env, f *config.File, sys units.System, g *building.Group, asJSON bool) (doc map[string]any, wanting bool, err error)

// perGroup runs a command over every group of a building, or the one named: the options
// --group, --json and --units, a blank line between groups, one JSON document of them
// all, and exit 3 when any group was found wanting.
func perGroup(e env, name string, args []string, work groupWork) error {
	fs := flags(name)
	override := unitsFlag(fs)
	group := fs.String("group", "", "only this group")
	asJSON := fs.Bool("json", false, "write the results as JSON, in SI units")
	return perGroupWith(e, fs, override, group, asJSON, args, work, "")
}

func perGroupWith(e env, fs *flag.FlagSet, override, group *string, asJSON *bool, args []string, work groupWork,
	footer string) error {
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
	b := &f.Building
	groups, err := groupsOf(b, *group)
	if err != nil {
		return err
	}
	wanting := false
	var docs []map[string]any
	for i, g := range groups {
		if i > 0 && !*asJSON {
			fmt.Fprintln(e.stdout)
		}
		doc, short, err := work(e, f, sys, g, *asJSON)
		if err != nil {
			return fmt.Errorf("group %s: %w", g.Name, err)
		}
		wanting = wanting || short
		if doc != nil {
			doc["group"] = g.Name
			docs = append(docs, doc)
		}
	}
	if *asJSON {
		if err := writeJSON(e, map[string]any{"name": b.Name, "groups": docs}); err != nil {
			return err
		}
	} else if footer != "" {
		fmt.Fprintln(e.stdout, footer)
	}
	if wanting {
		return errFindings
	}
	return nil
}

// assumedLine says which machine figures came from usual practice.
func assumedLine(e env, assumed []string) {
	if len(assumed) > 0 {
		fmt.Fprintf(e.stdout, "  assumed from usual practice: %s\n", strings.Join(assumed, ", "))
	}
}
