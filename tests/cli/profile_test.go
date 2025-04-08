package cli_test

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func TestProfileFromOptions(t *testing.T) {
	r := run("profile", "--distance", "40 m", "--speed", "2.5 m/s", "--accel", "1 m/s2", "--jerk", "1.5 m/s3")
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	// 40/2.5 + 2.5/1 + 1/1.5 s
	contains(t, r, "a run of 40.00 m: 19.17 s, peaking at 2.50 m/s and 1.00 m/s2",
		"each end: jerk 0.67 s, hold 1.83 s, jerk 0.67 s; cruise 12.83 s",
		"0.00 s", "19.17 s", "40.00 m")
}

func TestProfileDefaultsAndUSUnits(t *testing.T) {
	r := run("profile", "--distance", "100 ft", "--speed", "350 fpm", "--units", "us")
	contains(t, r, "a run of 100.0 ft", "peaking at 350 fpm and 3.3 ft/s2")
}

func TestProfileBetweenFloorsAsJSON(t *testing.T) {
	r := run("profile", "--from", "G", "--to", "1", "--step", "0.1", "--json", buildingFile(t, office))
	var doc struct {
		Distance float64 `json:"distance_m"`
		Time     float64 `json:"time_s"`
		Peak     float64 `json:"peak_m_s"`
		Cruise   float64 `json:"cruise_s"`
		Samples  []struct {
			T     float64 `json:"t_s"`
			Pos   float64 `json:"position_m"`
			Speed float64 `json:"speed_m_s"`
		}
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatalf("%v\n%s", err, r.out)
	}
	if doc.Distance != 4.5 || doc.Cruise != 0 || doc.Peak >= 2.5 {
		t.Fatalf("%+v", doc)
	}
	last := doc.Samples[len(doc.Samples)-1]
	if last.T != doc.Time || math.Abs(last.Pos-4.5) > 1e-3 || last.Speed != 0 {
		t.Fatalf("last sample %+v", last)
	}
	if n := len(doc.Samples); n < 40 || n > 60 {
		t.Fatalf("%d samples at 0.1 s over %v s", n, doc.Time)
	}
	// a run down gives the same profile
	down := run("profile", "--from", "1", "--to", "G", buildingFile(t, office))
	contains(t, down, "group A from 1 to G", "4.50 m")
}

func TestProfileMistakes(t *testing.T) {
	path := buildingFile(t, office)
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"profile"}, "give --distance and --speed"},
		{[]string{"profile", "--distance", "40 m"}, "give --distance and --speed"},
		{[]string{"profile", "--distance", "forty", "--speed", "2 m/s"}, "--distance:"},
		{[]string{"profile", "--distance", "40 m", "--speed", "0 m/s"}, "--speed:"},
		{[]string{"profile", "--distance", "40 m", "--speed", "2 m/s", "--accel", "-1 m/s2"}, "--accel:"},
		{[]string{"profile", "--distance", "40 m", "--speed", "2 m/s", "--jerk", "1 m/s2"}, "--jerk:"},
		{[]string{"profile", "--distance", "40 m", "--speed", "2 m/s", "--step", "0"}, "--step:"},
		{[]string{"profile", "--distance", "40 m", path}, "not --distance or --speed"},
		{[]string{"profile", path}, "give the floors with --from and --to"},
		{[]string{"profile", "--from", "G", "--to", "roof", path}, `does not serve both "G" and "roof"`},
		{[]string{"profile", path, path}, "give one building file, not 2"},
		{[]string{"profile", "--units", "x", "--distance", "4 m", "--speed", "1 m/s"}, "--units"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: %+v, want %q", c.args, r, c.want)
		}
	}
}

func TestProfileDrawsAnSVG(t *testing.T) {
	out := filepath.Join(t.TempDir(), "run.svg")
	r := run("profile", "--from", "G", "--to", "12", "--svg", out, buildingFile(t, office))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<svg", "group A from G to 12", "speed, m/s", "</svg>"} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("drawing lacks %q", want)
		}
	}
	us := filepath.Join(t.TempDir(), "us.svg")
	run("profile", "--distance", "100 ft", "--speed", "500 fpm", "--units", "us", "--svg", us)
	data, _ = os.ReadFile(us)
	if !strings.Contains(string(data), "speed, fpm") || !strings.Contains(string(data), "acceleration, ft/s2") {
		t.Fatal("US drawing not labelled in US units")
	}
	bad := run("profile", "--distance", "10 m", "--speed", "1 m/s", "--svg", filepath.Join(t.TempDir(), "no", "such", "dir.svg"))
	if bad.code != cli.Failed || !strings.Contains(bad.err, "could not write") {
		t.Fatalf("%+v", bad)
	}
}
