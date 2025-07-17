package cli

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/hoistwright/criteria"
)

func init() {
	register("check", command{
		summary: "grade each group against the building's standards of service; exit 3 when one falls short",
		usage:   "hoistwright check [--simulate TEMPLATE] [--seed N] [--json] <building.json>",
		run:     runCheck,
	})
}

func runCheck(e env, args []string) error {
	fs := flags("check")
	simulate := fs.String("simulate", "", "also simulate this template and grade the waiting, such as lunch")
	seed := fs.Int64("seed", 1, "the seed for the simulation")
	asJSON := fs.Bool("json", false, "write the findings as JSON")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	f, _, err := loadFile(path, "")
	if err != nil {
		return err
	}
	b := &f.Building
	c := f.Criteria
	type groupFindings struct {
		Group    string             `json:"group"`
		Findings []criteria.Finding `json:"findings"`
	}
	var all []groupFindings
	missed, measured := 0, 0
	var skipped []string
	for i := range b.Groups {
		g := &b.Groups[i]
		if !g.Graded() {
			skipped = append(skipped, fmt.Sprintf("%s, a %s lift", g.Name, g.Duty))
			continue
		}
		gr, err := upPeak(b, g, 0, 0)
		if err != nil {
			return err
		}
		found := c.UpPeak(gr.result, gr.population)
		if *simulate != "" {
			_, tpl, r, err := simulateGroup(f, g, simOptions{template: *simulate, seed: *seed, control: "eta", warmup: 300})
			if err != nil {
				return err
			}
			s := r.Summarise(300, tpl.Duration())
			found = append(found, c.Simulated(s.Waiting.Mean, s.Over60)...)
		}
		for _, x := range found {
			measured++
			if !x.Met {
				missed++
			}
		}
		all = append(all, groupFindings{g.Name, found})
	}
	if *asJSON {
		if err := writeJSON(e, map[string]any{"name": b.Name, "criteria": c, "groups": all, "missed": missed,
			"not_graded": skipped}); err != nil {
			return err
		}
	} else {
		fmt.Fprintf(e.stdout, "%s against %s criteria: at least %s%% in five minutes, an interval of at most %s\n",
			nameOf(b.Name), c.Use, number(c.Handling, 1), seconds(c.Interval))
		for _, gf := range all {
			fmt.Fprintf(e.stdout, "group %s\n", gf.Group)
			for _, x := range gf.Findings {
				mark := "ok  "
				if !x.Met {
					mark = "MISS"
				}
				fmt.Fprintf(e.stdout, "  %s %s\n", mark, x)
			}
		}
		if len(skipped) > 0 {
			fmt.Fprintf(e.stdout, "not graded: %s\n", strings.Join(skipped, "; "))
		}
		fmt.Fprintf(e.stdout, "%d of %d measures missed\n", missed, measured)
	}
	if missed > 0 {
		return errFindings
	}
	return nil
}

// nameOf is a building's name, or a stand in for one without.
func nameOf(name string) string {
	if name == "" {
		return "the building"
	}
	return name
}
