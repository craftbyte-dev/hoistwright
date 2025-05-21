package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func TestEnergyOfAnOffice(t *testing.T) {
	r := run("energy", buildingFile(t, office))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "group A: each car on a drive that burns its braking energy, 85% efficient, standing at 150 W",
		"reference cycle", "mWh/(kg m): running class", "idle class C",
		"category 4, high: a medium office, a hotel: 750 trips a day", "a day", "a year", "for the 4 cars",
		"assumed from usual practice")
}

func TestARegenerativeDriveUsesLess(t *testing.T) {
	regen := strings.Replace(machined, `"efficiency": 0.85}`, `"efficiency": 0.85, "regenerative": true, "idle": "80 W"}`, 1)
	type doc struct {
		Groups []struct {
			Regenerative bool
			Specific     float64 `json:"specific_mwh_kg_m"`
			Running      string  `json:"running_class"`
			Idle         string  `json:"idle_class"`
			Day          float64 `json:"day_kwh"`
			Category     int
		}
	}
	var a, b doc
	if err := json.Unmarshal([]byte(run("energy", "--json", buildingFile(t, machined)).out), &a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(run("energy", "--json", buildingFile(t, regen)).out), &b); err != nil {
		t.Fatal(err)
	}
	ga, gb := a.Groups[0], b.Groups[0]
	if !gb.Regenerative || gb.Specific >= ga.Specific || gb.Day >= ga.Day || gb.Idle != "B" {
		t.Fatalf("plain %+v, regenerative %+v", ga, gb)
	}
	contains(t, run("energy", buildingFile(t, regen)), "a regenerative drive", "standing at 80 W")
}

func TestEnergyCategories(t *testing.T) {
	flats := strings.Replace(office, `"groups": [`, `"criteria": {"use": "residential"}, "groups": [`, 1)
	contains(t, run("energy", buildingFile(t, flats)), "category 2, low")
	contains(t, run("energy", "--category", "6", buildingFile(t, office)), "category 6, extremely high", "2500 trips")
	if r := run("energy", "--category", "9", buildingFile(t, office)); r.code != cli.Usage {
		t.Fatalf("%+v", r)
	}
	if r := run("energy", buildingFile(t, strings.Replace(machined, `"efficiency": 0.85}`, `"idle": "x"}`, 1))); r.code != cli.Failed {
		t.Fatalf("%+v", r)
	}
}
