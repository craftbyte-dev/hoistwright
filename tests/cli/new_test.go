package cli_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
	"github.com/craftbyte-dev/hoistwright/config"
)

func TestNewWritesAFileThatMeetsTheCriteria(t *testing.T) {
	out := filepath.Join(t.TempDir(), "start.json")
	r := run("new", "--floors", "12", "--name", "Start House", "--out", out)
	if r.code != cli.OK || !strings.Contains(r.out, "meeting office criteria") {
		t.Fatalf("%+v", r)
	}
	f, err := config.Load(out)
	if err != nil {
		t.Fatal(err)
	}
	if f.Building.Name != "Start House" || len(f.Building.Floors) != 13 || f.Criteria.Use != "office" {
		t.Fatalf("%+v", f.Building)
	}
	if r := run("check", out); r.code != cli.OK {
		t.Fatalf("the new file fails its own criteria: %+v", r)
	}
	if r := run("lint", out); r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
}

func TestNewInUSUnitsForFlats(t *testing.T) {
	r := run("new", "--floors", "8", "--use", "residential", "--units", "us", "--storey", "10 ft", "--ground", "12 ft")
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, `"units": "us"`, `"use": "residential"`, `"height": "10.0 ft"`, `"population": 20`, " lb", "fpm")
	path := buildingFile(t, r.out)
	if r := run("check", path); r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
}

func TestNewReportsTheNearestForAHugeTower(t *testing.T) {
	out := filepath.Join(t.TempDir(), "huge.json")
	r := run("new", "--floors", "60", "--population", "120", "--out", out)
	if r.code != cli.OK || !strings.Contains(r.out, "the nearest to office criteria") {
		t.Fatalf("%+v", r)
	}
}

func TestNewMistakes(t *testing.T) {
	for _, args := range [][]string{
		{"new"},
		{"new", "--floors", "200"},
		{"new", "--floors", "5", "--use", "castle"},
		{"new", "--floors", "5", "--units", "cubits"},
		{"new", "--floors", "5", "--storey", "tall"},
		{"new", "--floors", "5", "--ground", "-1 m"},
		{"new", "--floors", "5", "--population", "-3"},
		{"new", "--floors", "5", "file.json"},
	} {
		if r := run(args...); r.code != cli.Usage {
			t.Fatalf("%v: %+v", args, r)
		}
	}
}
