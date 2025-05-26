package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func TestHoistwayForAnOffice(t *testing.T) {
	r := run("hoistway", buildingFile(t, office))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "group A: 4 cars of 2.00 m by 1.40 m inside, 2.30 m high, at 2.50 m/s",
		"pit", "below the lowest landing", "headroom", "each shaft", "2.65 m wide by 1.85 m deep",
		"the well", "11.20 m by 1.85 m", "the maker's drawings govern")
	var doc struct {
		Groups []struct {
			Pit       float64 `json:"pit_m"`
			Headroom  float64 `json:"headroom_m"`
			Footprint float64 `json:"footprint_m2"`
		}
	}
	if err := json.Unmarshal([]byte(run("hoistway", "--json", "--car-height", "2.6 m", buildingFile(t, office)).out), &doc); err != nil {
		t.Fatal(err)
	}
	g := doc.Groups[0]
	if g.Pit < 1.6 || g.Headroom < 4.5 || g.Footprint != 20.72 {
		t.Fatalf("%+v", g)
	}
}

func TestHoistwayForACarOfNoStandardSize(t *testing.T) {
	odd := strings.Replace(office, `"load": "1275 kg"`, `"load": "1150 kg"`, 1)
	contains(t, run("hoistway", buildingFile(t, odd)), "1.40 m inside")
	sized := strings.Replace(office, `"load": "1275 kg"`, `"load": "1275 kg", "width": "1.1 m", "depth": "2.1 m"`, 1)
	contains(t, run("hoistway", buildingFile(t, sized)), "1.10 m by 2.10 m inside", "1.75 m wide by 2.55 m deep")
}

func TestHoistwayMistakes(t *testing.T) {
	if r := run("hoistway", "--car-height", "tall", buildingFile(t, office)); r.code != cli.Usage {
		t.Fatalf("%+v", r)
	}
	contains(t, run("hoistway", buildingFile(t, tower)), "group Low", "group High", " ft ")
}
