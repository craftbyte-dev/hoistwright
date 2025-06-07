package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func TestCompareAddingACar(t *testing.T) {
	five := strings.Replace(office, `"cars": 4`, `"cars": 5`, 1)
	r := run("compare", buildingFile(t, office), buildingFile(t, five))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "group A", "cars", "+1", "rated load", "same", "interval", " s", "handling", " points", "running power")
	var doc struct {
		Groups []struct {
			Before, After struct {
				Cars     int
				Interval float64 `json:"interval_s"`
				RTT      float64 `json:"rtt_s"`
			}
		}
	}
	if err := json.Unmarshal([]byte(run("compare", "--json", buildingFile(t, office), buildingFile(t, five)).out), &doc); err != nil {
		t.Fatal(err)
	}
	g := doc.Groups[0]
	if g.Before.Cars != 4 || g.After.Cars != 5 || g.After.Interval >= g.Before.Interval || g.After.RTT != g.Before.RTT {
		t.Fatalf("%+v", g)
	}
}

func TestCompareGroupsOnlyInOneFile(t *testing.T) {
	renamed := strings.Replace(office, `"name": "A"`, `"name": "B"`, 1)
	r := run("compare", buildingFile(t, office), buildingFile(t, renamed))
	contains(t, r, "group A is only in building.json", "group B is only in building.json", "share no group by name")
	if r := run("compare", buildingFile(t, office)); r.code != cli.Usage {
		t.Fatalf("%+v", r)
	}
	if r := run("compare", "--units", "x", buildingFile(t, office), buildingFile(t, office)); r.code != cli.Usage {
		t.Fatalf("%+v", r)
	}
	if r := run("compare", buildingFile(t, office), "/no/such.json"); r.code != cli.Failed {
		t.Fatalf("%+v", r)
	}
}

func TestCompareInUSUnits(t *testing.T) {
	faster := strings.Replace(tower, `"speed": "800 fpm"`, `"speed": "1000 fpm"`, 1)
	contains(t, run("compare", buildingFile(t, tower), buildingFile(t, faster)), "group High", "+200 fpm", "hp")
}
