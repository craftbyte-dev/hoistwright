package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func TestDriveOfAMachineInFull(t *testing.T) {
	r := run("drive", buildingFile(t, machined))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	// at half balance the full car up and the empty car down pull alike
	contains(t, r, "group A: each machine moves 1275 kg at 2.50 m/s and 1.00 m/s2, 85% efficient",
		"out of balance", "6.25 kN with the full car going up", "running power", "18.4 kW; the next standard motor is 18.5 kW",
		"peak power", "given back", "400.0 mm at 239 rpm, the motor at 239 rpm, gearless",
		"torque at the sheave", "moving mass", "a tenth for the turning parts")
	if strings.Contains(r.out, "assumed") {
		t.Fatalf("nothing should be assumed:\n%s", r.out)
	}
}

func TestDriveGearedInUSUnits(t *testing.T) {
	geared := strings.Replace(machined, `"efficiency": 0.85}`, `"efficiency": 0.7, "gear": 32}`, 1)
	r := run("drive", "--units", "us", buildingFile(t, geared))
	contains(t, r, "fpm", "hp", "lbf", "through a 32.0 to 1 gear", "70% efficient")
	var doc struct {
		Groups []struct {
			Sheave float64 `json:"sheave_rpm"`
			Motor  float64 `json:"motor_rpm"`
			Watts  float64 `json:"motor_w"`
		}
	}
	if err := json.Unmarshal([]byte(run("drive", "--json", buildingFile(t, geared)).out), &doc); err != nil {
		t.Fatal(err)
	}
	g := doc.Groups[0]
	if g.Motor < 31*g.Sheave || g.Motor > 33*g.Sheave || g.Watts < 18500 {
		t.Fatalf("%+v", g)
	}
	if r := run("drive", buildingFile(t, strings.Replace(machined, `"efficiency": 0.85}`, `"gear": 400}`, 1))); r.code != cli.Failed {
		t.Fatalf("%+v", r)
	}
}

func TestDriveForEachGroupWithAssumptions(t *testing.T) {
	r := run("drive", buildingFile(t, tower))
	contains(t, r, "group Low", "group High", "assumed from usual practice: car mass")
}
