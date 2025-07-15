package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func TestCarAtItsLargestArea(t *testing.T) {
	r := run("car", "--load", "1275 kg")
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "a 1275 kg car may have up to 2.95 m2 of floor by EN 81-20",
		"rated for 17 persons: 17 by its load at 75 kg each, 18 by its area",
		"crowded at 0.21 m2 a person it holds 14; in the up peak about 13.6 board",
		"the standard size is 2.00 m by 1.40 m, for offices")
}

func TestANarrowCarIsRatedByArea(t *testing.T) {
	r := run("car", "--load", "1275 kg", "--width", "1.1 m", "--depth", "2.1 m")
	contains(t, r, "this one is 1.10 m by 2.10 m, 2.31 m2", "rated for 14 persons: 17 by its load at 75 kg each, 14 by its area")
	if r := run("car", "--load", "630 kg", "--width", "1.4 m", "--depth", "1.4 m"); r.code != cli.Failed ||
		!strings.Contains(r.err, "larger than the 1.66 m2") {
		t.Fatalf("%+v", r)
	}
}

func TestCarInUSUnitsAndAsJSON(t *testing.T) {
	r := run("car", "--load", "3500 lb", "--units", "us")
	contains(t, r, "a 3500 lb car may have up to", "ft2 of floor", "rated for 21 persons", "at 165 lb each")
	var doc struct {
		Persons  int     `json:"persons"`
		Area     float64 `json:"area_m2"`
		Standard *struct {
			Width float64 `json:"width_m"`
		}
	}
	if err := json.Unmarshal([]byte(run("car", "--load", "1600 kg", "--json").out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Persons != 21 || doc.Area != 3.56 || doc.Standard == nil || doc.Standard.Width != 2.1 {
		t.Fatalf("%+v", doc)
	}
	var odd struct{ Standard *struct{} }
	if err := json.Unmarshal([]byte(run("car", "--load", "1111 kg", "--json").out), &odd); err != nil {
		t.Fatal(err)
	}
	if odd.Standard != nil {
		t.Fatal("a standard size for 1111 kg")
	}
}

func TestCarList(t *testing.T) {
	r := run("car", "--list")
	contains(t, r, "load", "persons", "630 kg", "2500 kg", "takes a wheelchair")
	var rows []struct {
		Load    float64 `json:"load_kg"`
		Persons int
	}
	if err := json.Unmarshal([]byte(run("car", "--list", "--json").out), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 10 || rows[0].Load != 450 || rows[0].Persons != 6 {
		t.Fatalf("%+v", rows)
	}
}

func TestCarMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"car"}, "give the rated load with --load, or --list"},
		{[]string{"car", "--load", "heavy"}, "--load:"},
		{[]string{"car", "--load", "1000 kg", "--width", "1 m"}, "give both --width and --depth"},
		{[]string{"car", "--load", "1000 kg", "--width", "0 m", "--depth", "1 m"}, "--width:"},
		{[]string{"car", "--load", "1000 kg", "--width", "1 m", "--depth", "x"}, "--depth:"},
		{[]string{"car", "--load", "1000 kg", "building.json"}, "takes no file"},
		{[]string{"car", "--list", "--units", "x"}, "--units"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: %+v, want %q", c.args, r, c.want)
		}
	}
	if r := run("car", "--load", "40 kg"); r.code != cli.Failed {
		t.Fatalf("%+v", r)
	}
}
