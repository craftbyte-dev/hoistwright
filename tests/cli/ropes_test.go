package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func TestRopesOfAMachineInFull(t *testing.T) {
	r := run("ropes", buildingFile(t, machined))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "group A: 6 ropes of 10.0 mm, 2 to 1, breaking 52.00 kN each, on a 400.0 mm sheave",
		"sheave to rope Dt/dr 40.0, at least 40", "equivalent pulleys 6.7: the groove 6.7, deflectors 0.0",
		"the floor for 6 ropes is 12", "with the full car at the bottom", "passes")
}

func TestRopesFailOnASmallSheave(t *testing.T) {
	small := strings.Replace(machined, `"sheave": "400 mm"`, `"sheave": "320 mm"`, 1)
	r := run("ropes", buildingFile(t, small))
	if r.code != cli.Findings {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "Dt/dr 32.0, UNDER the 40 EN 81-20 asks", "FAILS; larger ropes or a larger sheave are needed")
}

func TestRopesSuggestMoreWhenTooFew(t *testing.T) {
	weak := strings.Replace(machined, `"breakingLoad": "52 kN"`, `"breakingLoad": "36 kN"`, 1)
	r := run("ropes", buildingFile(t, weak))
	if r.code != cli.Findings || !strings.Contains(r.out, "ropes would pass") {
		t.Fatalf("%+v", r)
	}
	var doc struct {
		Groups []struct {
			OK       bool
			Fewest   int `json:"fewest_ropes"`
			Required float64
			Actual   float64
		}
	}
	if err := json.Unmarshal([]byte(run("ropes", "--json", buildingFile(t, weak)).out), &doc); err != nil {
		t.Fatal(err)
	}
	g := doc.Groups[0]
	if g.OK || g.Fewest <= 6 || g.Actual >= g.Required {
		t.Fatalf("%+v", g)
	}
}

func TestRopesInUSUnitsWithAssumptions(t *testing.T) {
	r := run("ropes", buildingFile(t, tower))
	contains(t, r, "group Low", "group High", "0.394 in", "lbf", "assumed from usual practice")
}
