package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
	"github.com/craftbyte-dev/hoistwright/version"
)

func TestOverviewAndVersion(t *testing.T) {
	r := run()
	if r.code != cli.Usage || !strings.Contains(r.err, "commands:") || !strings.Contains(r.err, "info") {
		t.Errorf("%+v", r)
	}
	for _, v := range []string{"version", "--version"} {
		if r := run(v); r.code != cli.OK || r.out != "hoistwright "+version.Number+"\n" {
			t.Errorf("%s: %+v", v, r)
		}
	}
	if r := run("help"); r.code != cli.OK || !strings.Contains(r.out, "info") {
		t.Errorf("%+v", r)
	}
	if r := run("frobnicate"); r.code != cli.Usage || !strings.Contains(r.err, `no command "frobnicate"`) {
		t.Errorf("%+v", r)
	}
}

func TestHelpForACommand(t *testing.T) {
	r := run("help", "info")
	if r.code != cli.OK || !strings.Contains(r.out, "usage: hoistwright info") || !strings.Contains(r.out, "--json") ||
		!strings.Contains(r.out, "--units") {
		t.Errorf("%+v", r)
	}
	if r := run("help", "nothing"); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	if r := run("info", "-h"); r.code != cli.OK || !strings.HasPrefix(r.out, "usage: hoistwright info") {
		t.Errorf("%+v", r)
	}
}

func TestUsageMistakes(t *testing.T) {
	path := buildingFile(t, office)
	cases := [][]string{
		{"info"},
		{"info", path, path},
		{"info", "--bogus", path},
		{"info", "--units", "cubits", path},
	}
	for _, args := range cases {
		if r := run(args...); r.code != cli.Usage || !strings.Contains(r.err, "usage:") {
			t.Errorf("%v: %+v", args, r)
		}
	}
	if r := run("info", "/no/such/building.json"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
	bad := buildingFile(t, `{"floors": []}`)
	if r := run("info", bad); r.code != cli.Failed || !strings.Contains(r.err, "floors: a building needs its floors") {
		t.Errorf("%+v", r)
	}
}

func TestInfo(t *testing.T) {
	r := run("info", buildingFile(t, office))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "Test House: 14 floors, 1 lift groups, 960 people",
		"group A: 4 cars of 1275 kg for 17 persons at 2.50 m/s",
		"-3.50 m", "44.10 m",
		"serves B1 to 12, 14 floors, loading at G",
		"drive 1.00 m/s2 and 1.50 m/s3, start delay 0.5 s",
		"centre opening doors of 1.10 m, opening 2.0 s and closing 2.8 s, 1.0 s a passenger")
	// the top floor is listed first, as a building is drawn
	if strings.Index(r.out, "  12 ") > strings.Index(r.out, "  B1 ") {
		t.Errorf("floors listed bottom first:\n%s", r.out)
	}
}

func TestInfoInUSUnitsAndWithTwoGroups(t *testing.T) {
	r := run("info", buildingFile(t, tower))
	contains(t, r, "group Low: 4 cars of 3500 lb", "at 500 fpm", "group High", "at 800 fpm", "18.0 ft",
		"drive 3.3 ft/s2 and 4.9 ft/s3", "doors of 3.6 ft")
	r = run("info", "--units", "si", buildingFile(t, tower))
	contains(t, r, "2.54 m/s", "5.49 m")
}

func TestInfoAsJSON(t *testing.T) {
	r := run("info", "--json", buildingFile(t, tower))
	var doc struct {
		Name       string
		Population float64
		Floors     []struct {
			Name     string
			Level    float64 `json:"level_m"`
			Entrance bool
		}
		Groups []struct {
			Name    string
			Cars    int
			Persons int
			Serves  []string
			Home    string
		}
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatalf("%v\n%s", err, r.out)
	}
	if doc.Name != "Two Group Tower" || doc.Population != 1800 || len(doc.Floors) != 21 || len(doc.Groups) != 2 {
		t.Fatalf("%+v", doc)
	}
	if doc.Groups[1].Home != "L" || len(doc.Groups[1].Serves) != 11 || doc.Groups[1].Persons != 21 {
		t.Fatalf("%+v", doc.Groups[1])
	}
	if !doc.Floors[0].Entrance || doc.Floors[1].Level != 5.486 {
		t.Fatalf("%+v", doc.Floors[:2])
	}
}

func TestAdvanceOpeningFromTheFile(t *testing.T) {
	early := strings.Replace(office, `"speed": "2.5 m/s"}`, `"speed": "2.5 m/s", "advanceOpening": "0.5 s"}`, 1)
	contains(t, run("info", buildingFile(t, early)), "doors begin to open 0.5 s before the car stops")
	var a, b struct {
		Groups []struct {
			RTT float64 `json:"rtt_s"`
		}
	}
	if err := json.Unmarshal([]byte(run("rtt", "--json", buildingFile(t, office)).out), &a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(run("rtt", "--json", buildingFile(t, early)).out), &b); err != nil {
		t.Fatal(err)
	}
	if b.Groups[0].RTT >= a.Groups[0].RTT {
		t.Fatalf("%v against %v", b.Groups[0].RTT, a.Groups[0].RTT)
	}
	bad := strings.Replace(office, `"speed": "2.5 m/s"}`, `"speed": "2.5 m/s", "advanceOpening": "9 s"}`, 1)
	if r := run("rtt", buildingFile(t, bad)); r.code != cli.Failed {
		t.Fatalf("%+v", r)
	}
}
