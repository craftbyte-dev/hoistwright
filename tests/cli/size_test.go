package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func TestSizeAnOffice(t *testing.T) {
	r := run("size", buildingFile(t, office))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "group A: 960 people over 12 floors, office criteria of 12.0% and 30.0 s",
		"cars", "load", "persons", "speed", "round trip", "interval", "handling",
		"the file has 4 cars of 1275 kg at 2.50 m/s")
	var doc struct {
		Groups []struct {
			Options []struct {
				Cars     int
				Interval float64 `json:"interval_s"`
				Handling float64 `json:"handling_percent"`
				Met      bool
			}
		}
	}
	if err := json.Unmarshal([]byte(run("size", "--json", "--top", "3", buildingFile(t, office)).out), &doc); err != nil {
		t.Fatal(err)
	}
	opts := doc.Groups[0].Options
	if len(opts) != 3 {
		t.Fatalf("%+v", opts)
	}
	for i, o := range opts {
		if !o.Met || o.Interval > 30 || o.Handling < 12 {
			t.Fatalf("%+v", o)
		}
		if i > 0 && o.Cars < opts[i-1].Cars {
			t.Fatalf("options out of order: %+v", opts)
		}
	}
}

func TestSizeReportsTheNearestMiss(t *testing.T) {
	r := run("size", "--max-cars", "2", buildingFile(t, office))
	if r.code != cli.Findings {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "no group of up to 2 cars meets them; the nearest is")
}

func TestSizeInUSUnitsForEachGroup(t *testing.T) {
	r := run("size", "--top", "1", buildingFile(t, tower))
	contains(t, r, "group Low", "group High", " lb ", "fpm")
	if strings.Count(r.out, "the file has 4 cars") != 2 {
		t.Fatalf("%s", r.out)
	}
}

func TestSizeMistakes(t *testing.T) {
	path := buildingFile(t, office)
	for _, args := range [][]string{
		{"size", "--max-cars", "0", path},
		{"size", "--top", "0", path},
		{"size", "--group", "Z", path},
		{"size", "--units", "x", path},
	} {
		if r := run(args...); r.code != cli.Usage {
			t.Fatalf("%v: %+v", args, r)
		}
	}
}

func TestSizeLeavesServiceLiftsAlone(t *testing.T) {
	service := strings.Replace(tower, `{"name": "High", "cars": 4,`, `{"name": "High", "duty": "goods", "cars": 4,`, 1)
	r := run("size", "--top", "1", buildingFile(t, service))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "group Low:", "group High: a goods lift, not sized for the building's traffic")
	var doc struct {
		Groups []struct{ Group string }
	}
	if err := json.Unmarshal([]byte(run("size", "--json", "--top", "1", buildingFile(t, service)).out), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Groups) != 1 || doc.Groups[0].Group != "Low" {
		t.Fatalf("%+v", doc)
	}
	only := strings.Replace(office, `"cars": 4,`, `"cars": 4, "duty": "service",`, 1)
	if r := run("size", buildingFile(t, only)); r.code != cli.Usage || !strings.Contains(r.err, "no passenger group") {
		t.Fatalf("%+v", r)
	}
}

func TestTheHotelServiceLiftIsNotGraded(t *testing.T) {
	r := run("check", "../../examples/harbour-hotel.json")
	contains(t, r, "not graded: Service, a service lift", "of 2 measures missed")
}
