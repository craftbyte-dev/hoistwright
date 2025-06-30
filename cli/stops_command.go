package cli

import (
	"fmt"

	"github.com/craftbyte-dev/hoistwright/rtt"
)

func init() {
	register("stops", command{
		summary: "a table of probable stops and the highest reversal floor against passengers a trip",
		usage: "hoistwright stops --floors N [--most P] [--json]\n" +
			"       hoistwright stops [--group NAME] [--most P] [--json] <building.json>",
		run: runStops,
	})
}

func runStops(e env, args []string) error {
	fs := flags("stops")
	floors := fs.Int("floors", 0, "floors of equal population above the main entrance")
	group := fs.String("group", "", "the group whose floors are counted, when the building has more than one")
	most := fs.Int("most", 20, "the most passengers a trip to list")
	asJSON := fs.Bool("json", false, "write the table as JSON")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if *most < 1 || *most > 60 {
		return usagef("--most: %d is not 1 to 60", *most)
	}
	var shares []float64
	title := ""
	switch {
	case len(files) == 0 && *floors > 0:
		if *floors > 200 {
			return usagef("--floors: %d is not 1 to 200", *floors)
		}
		for i := 0; i < *floors; i++ {
			shares = append(shares, 1)
		}
		title = fmt.Sprintf("%d floors of equal population", *floors)
	case len(files) == 1 && *floors == 0:
		b, _, err := load(files[0], "")
		if err != nil {
			return err
		}
		g, err := groupNamed(b, *group)
		if err != nil {
			return err
		}
		z, err := b.Zone(g)
		if err != nil {
			return err
		}
		for _, f := range z {
			shares = append(shares, f.Population)
		}
		title = fmt.Sprintf("group %s: %d floors above its home floor, weighted by population", g.Name, len(z))
	default:
		return usagef("give --floors, or one building file")
	}
	type row struct {
		Passengers int     `json:"passengers"`
		Stops      float64 `json:"stops"`
		Reversal   float64 `json:"reversal"`
	}
	var rows []row
	for p := 1; p <= *most; p++ {
		s, err := rtt.Stops(shares, float64(p))
		if err != nil {
			return err
		}
		h, err := rtt.ReversalFloor(shares, float64(p))
		if err != nil {
			return err
		}
		rows = append(rows, row{p, round(s, 3), round(h, 3)})
	}
	if *asJSON {
		return writeJSON(e, map[string]any{"floors": len(shares), "rows": rows})
	}
	fmt.Fprintln(e.stdout, title)
	t := newTable(e.stdout, "passengers", "stops S", "reversal H")
	for _, r := range rows {
		t.row(fmt.Sprint(r.Passengers), number(r.Stops, 2), number(r.Reversal, 2))
	}
	t.flush()
	return nil
}
