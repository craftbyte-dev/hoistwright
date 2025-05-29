package cli

import (
	"fmt"
	"math"
	"strings"

	"github.com/craftbyte-dev/hoistwright/building"
	"github.com/craftbyte-dev/hoistwright/firefighting"
)

func init() {
	register("firefighting", command{
		summary: "check the firefighters lifts against EN 81-72; exit 3 when one falls short",
		usage:   "hoistwright firefighting [--group NAME] [--json] <building.json>",
		run:     runFirefighting,
	})
}

// firefighterOf is a group as the EN 81-72 check sees it, run from its access level.
func firefighterOf(b *building.Building, g *building.Group) (firefighting.Lift, string, error) {
	ff := building.Firefighting{}
	if g.Firefighting != nil {
		ff = *g.Firefighting
	}
	access := ff.Access
	if access == "" {
		home, err := b.HomeOf(g)
		if err != nil {
			return firefighting.Lift{}, "", err
		}
		access = b.Floors[home].Name
	}
	base := b.Floors[b.Index(access)].Level
	l := firefighting.Lift{Drive: g.Drive, StartDelay: g.StartDelay, Load: g.Car.Load, Width: g.Car.Width,
		Depth: g.Car.Depth, DoorWidth: g.Door.Width, Stretcher: ff.Stretcher, ServesAll: true}
	served := map[string]bool{}
	for _, f := range servedFloors(b, g) {
		served[f.Name] = true
		l.Run = math.Max(l.Run, math.Abs(f.Level-base))
	}
	for _, f := range b.Floors {
		if !served[f.Name] {
			l.ServesAll = false
			l.MissingFloors = append(l.MissingFloors, f.Name)
		}
	}
	return l, access, nil
}

func runFirefighting(e env, args []string) error {
	fs := flags("firefighting")
	group := fs.String("group", "", "check this group, marked as a firefighters lift or not")
	asJSON := fs.Bool("json", false, "write the findings as JSON")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	b, _, err := load(path, "")
	if err != nil {
		return err
	}
	var groups []*building.Group
	if *group != "" {
		g, err := groupNamed(b, *group)
		if err != nil {
			return err
		}
		groups = append(groups, g)
	} else {
		for i := range b.Groups {
			if b.Groups[i].Firefighting != nil {
				groups = append(groups, &b.Groups[i])
			}
		}
	}
	if len(groups) == 0 {
		return usagef("no group is marked as a firefighters lift: mark one in the file or name it with --group")
	}
	missed := false
	var docs []map[string]any
	for i, g := range groups {
		l, access, err := firefighterOf(b, g)
		if err != nil {
			return fmt.Errorf("group %s: %w", g.Name, err)
		}
		found, err := firefighting.Check(l)
		if err != nil {
			return fmt.Errorf("group %s: %w", g.Name, err)
		}
		for _, f := range found {
			missed = missed || !f.Met
		}
		reach := firefighting.FastestRun(l.Drive, l.StartDelay)
		if *asJSON {
			docs = append(docs, map[string]any{"group": g.Name, "access": access, "findings": found,
				"reach_in_a_minute_m": round(reach, 1)})
			continue
		}
		if i > 0 {
			fmt.Fprintln(e.stdout)
		}
		fmt.Fprintf(e.stdout, "group %s as a firefighters lift from %s\n", g.Name, access)
		for _, f := range found {
			mark := "ok  "
			if !f.Met {
				mark = "MISS"
			}
			fmt.Fprintf(e.stdout, "  %s %s: %s\n", mark, f.Need, strings.TrimSpace(f.Have))
		}
		fmt.Fprintf(e.stdout, "  at this speed the car reaches %.0f m from %s within the minute\n", reach, access)
	}
	if *asJSON {
		if err := writeJSON(e, map[string]any{"name": b.Name, "groups": docs}); err != nil {
			return err
		}
	}
	if missed {
		return errFindings
	}
	return nil
}
