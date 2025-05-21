package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

// machined is the office with its machine written out.
var machined = strings.Replace(office, `"speed": "2.5 m/s"}`, `"speed": "2.5 m/s",
  "machine": {"carMass": "1600 kg", "balance": 0.5, "roping": 2, "ropes": 6, "ropeDiameter": "10 mm",
    "ropeMass": "0.35 kg/m", "compensation": "2.1 kg/m", "cable": "1.2 kg/m", "sheave": "400 mm",
    "groove": {"kind": "u", "undercut": 95, "angle": 30}, "wrap": 180, "braking": "0.5 m/s2",
    "breakingLoad": "52 kN", "idle": "150 W", "efficiency": 0.85}}`, 1)

func TestTractionOfAMachineInFull(t *testing.T) {
	r := run("traction", buildingFile(t, machined))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "group A: car 1600 kg, load 1275 kg, counterweight 2238 kg at 50% balance",
		"6 ropes of 10.0 mm at 0.35 kg/m, 2 to 1, over 47.60 m of travel; semicircular, 95 degree undercut, groove, 180 degree wrap",
		"car loading at 125 percent", "emergency braking", "car stalled", "grip", "slip", "holds", "slips")
	if strings.Contains(r.out, "assumed") {
		t.Fatalf("nothing should be assumed:\n%s", r.out)
	}
}

func TestTractionAssumesWhatTheFileLeavesOut(t *testing.T) {
	r := run("traction", buildingFile(t, office))
	contains(t, r, "assumed from usual practice: car mass, balance, roping, rope diameter, ropes, rope mass")
	var doc struct {
		Groups []struct {
			Assumed []string
			Cases   []struct {
				Case  string
				Holds bool
				Ratio float64
				Limit float64
			}
		}
	}
	if err := json.Unmarshal([]byte(run("traction", "--json", buildingFile(t, office)).out), &doc); err != nil {
		t.Fatal(err)
	}
	g := doc.Groups[0]
	if len(g.Cases) != 3 || len(g.Assumed) < 8 {
		t.Fatalf("%+v", g)
	}
	found := false
	for _, a := range g.Assumed {
		found = found || a == "compensation"
	}
	if !found {
		t.Fatalf("47.6 m of travel should assume a chain: %v", g.Assumed)
	}
}

func TestTractionFindsAGrooveTooSharp(t *testing.T) {
	sharp := strings.Replace(machined, `"groove": {"kind": "u", "undercut": 95, "angle": 30}`,
		`"groove": {"kind": "v", "angle": 30}`, 1)
	sharp = strings.Replace(sharp, `"carMass": "1600 kg"`, `"carMass": "500 kg"`, 1)
	sharp = strings.Replace(sharp, `"compensation": "2.1 kg/m"`, `"compensation": "0 kg/m"`, 1)
	sharp = strings.Replace(sharp, `"roping": 2, "ropes": 6`, `"roping": 1, "ropes": 10`, 1)
	sharp = strings.Replace(sharp, `"ropeMass": "0.35 kg/m"`, `"ropeMass": "1.2 kg/m"`, 1)
	r := run("traction", buildingFile(t, sharp))
	if r.code != cli.Findings || !strings.Contains(r.out, "FAILS") || !strings.Contains(r.out, "hardened vee 30 degree") {
		t.Fatalf("%+v", r)
	}
}

func TestMachineMistakesNameTheirKey(t *testing.T) {
	cases := []struct {
		machine string
		want    string
	}{
		{`{"carMass": "heavy"}`, "groups[0].machine.carMass:"},
		{`{"balance": 0.9}`, "groups[0].machine.balance: 0.9"},
		{`{"roping": 4}`, "groups[0].machine.roping: 4"},
		{`{"ropes": 1}`, "groups[0].machine.ropes: 1"},
		{`{"wrap": 400}`, "groups[0].machine.wrap: 400"},
		{`{"efficiency": 2}`, "groups[0].machine.efficiency: 2"},
		{`{"simplePulleys": 8, "reversePulleys": 4}`, "8 simple and 4 reverse pulleys"},
		{`{"compensation": "x"}`, "groups[0].machine.compensation:"},
		{`{"ropeMass": "3 kg"}`, "groups[0].machine.ropeMass:"},
		{`{"groove": {"kind": "w"}}`, "groups[0].machine.groove.kind:"},
		{`{"groove": {"kind": "v", "angle": 10}}`, "groups[0].machine.groove: a vee groove of 10"},
	}
	for _, c := range cases {
		text := strings.Replace(office, `"speed": "2.5 m/s"}`, `"speed": "2.5 m/s", "machine": `+c.machine+`}`, 1)
		r := run("traction", buildingFile(t, text))
		if r.code != cli.Failed || !strings.Contains(r.err, c.want) {
			t.Fatalf("%s: %+v, want %q", c.machine, r, c.want)
		}
	}
}
