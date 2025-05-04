package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

// slab is a 30 storey office served by one group, too tall for one zone.
const slab = `{
  "name": "Slab Tower",
  "floors": [
    {"name": "G", "level": "0 m", "entrance": true},
    {"run": "1-30", "level": "4.5 m", "height": "3.6 m", "population": 80}
  ],
  "groups": [{"name": "All", "cars": 8, "serves": ["all"], "load": "1600 kg", "speed": "4 m/s"}]
}`

func TestZoneATallSlab(t *testing.T) {
	r := run("zone", buildingFile(t, slab))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "Slab Tower: 30 floors above G, 2400 people, office criteria of 12.0% and 30.0 s",
		"1 zones: no split meets the criteria", "2 zones:", "3 zones:", "1 to ", " to 30: ", "express")
	var doc struct {
		Zonings []struct {
			Zones int
			Met   bool
			Cars  int
			Split []struct {
				From, To string
				Floors   int
				Cars     int
			}
		}
	}
	if err := json.Unmarshal([]byte(run("zone", "--json", "--zones", "2", buildingFile(t, slab)).out), &doc); err != nil {
		t.Fatal(err)
	}
	z := doc.Zonings[0]
	if len(doc.Zonings) != 1 || !z.Met || len(z.Split) != 2 || z.Split[0].From != "1" || z.Split[1].To != "30" {
		t.Fatalf("%+v", doc)
	}
	if z.Split[0].Floors+z.Split[1].Floors != 30 || z.Split[0].Cars+z.Split[1].Cars != z.Cars {
		t.Fatalf("%+v", z)
	}
}

func TestZoneFindsNothingWithTooFewCars(t *testing.T) {
	r := run("zone", "--zones", "1", "--max-cars", "2", buildingFile(t, slab))
	if r.code != cli.Findings || !strings.Contains(r.out, "1 zones: no split meets") {
		t.Fatalf("%+v", r)
	}
}

func TestZoneMistakes(t *testing.T) {
	path := buildingFile(t, slab)
	for _, args := range [][]string{
		{"zone", "--zones", "6", path},
		{"zone", "--max-cars", "40", path},
		{"zone", "--units", "x", path},
		{"zone", buildingFile(t, tower)},
	} {
		if r := run(args...); r.code != cli.Usage {
			t.Fatalf("%v: %+v", args, r)
		}
	}
}
