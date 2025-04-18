package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

// hotel has its own evening template besides the built in ones.
const hotel = `{
  "name": "Harbour Hotel",
  "floors": [
    {"name": "G", "level": "0 m", "entrance": true},
    {"run": "1-10", "level": "5 m", "height": "3.2 m", "population": 60}
  ],
  "groups": [{"cars": 3, "serves": ["all"], "load": "1000 kg", "speed": "1.6 m/s"}],
  "templates": [
    {"name": "check out", "about": "guests leaving with luggage after breakfast",
     "periods": [{"minutes": 30, "rate": 6, "incoming": 10, "outgoing": 80, "interfloor": 10},
                 {"minutes": 30, "rate": 9, "incoming": 10, "outgoing": 85, "interfloor": 5}]}
  ]
}`

func TestTrafficListsTheTemplates(t *testing.T) {
	r := run("traffic", "--list")
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "uppeak", "morning", "lunch", "evening", "interfloor", "built in", "13.0%")
	r = run("traffic", "--list", buildingFile(t, hotel))
	contains(t, r, "check out", "file", "guests leaving")
	if strings.Index(r.out, "check out") > strings.Index(r.out, "uppeak") {
		t.Fatalf("the file's templates should come first:\n%s", r.out)
	}
	var rows []struct {
		Name   string
		Source string
		Peak   float64 `json:"peak_percent"`
	}
	if err := json.Unmarshal([]byte(run("traffic", "--list", "--json", buildingFile(t, hotel)).out), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 6 || rows[0].Name != "check out" || rows[0].Peak != 9 || rows[0].Source != "file" {
		t.Fatalf("%+v", rows)
	}
}

func TestTrafficLaysATemplateOverAGroup(t *testing.T) {
	r := run("traffic", "--template", "lunch", buildingFile(t, office))
	contains(t, r, "the lunch template over group A's 960 people", "00:00", "10:00", "50:00", "60:00",
		"8.0%", "105.6", "45%", "10%", "about 1152 passengers over 60 minutes")
	var doc struct {
		Expected float64
		Periods  []struct {
			Per5     float64 `json:"arrivals_5min"`
			Incoming float64
		}
	}
	if err := json.Unmarshal([]byte(run("traffic", "--template", "check out", "--json", buildingFile(t, hotel)).out), &doc); err != nil {
		t.Fatal(err)
	}
	// 600 guests: 6 percent for 30 minutes and 9 for 30
	if doc.Expected != 36*6+54*6 || len(doc.Periods) != 2 || doc.Periods[1].Per5 != 54 || doc.Periods[0].Incoming != 0.1 {
		t.Fatalf("%+v", doc)
	}
}

func TestSimulateTheFilesOwnTemplate(t *testing.T) {
	doc := simulateJSON(t, "--template", "check out", buildingFile(t, hotel))
	if doc.Template != "check out" || doc.Delivered == 0 || doc.Unserved != 0 {
		t.Fatalf("%+v", doc)
	}
}

func TestTrafficMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"traffic"}, "give --list, or --template"},
		{[]string{"traffic", "--template", "lunch"}, "give --list, or --template"},
		{[]string{"traffic", "--template", "brunch", buildingFile(t, hotel)}, `no traffic template "brunch"`},
		{[]string{"traffic", "--template", "brunch", buildingFile(t, hotel)}, "nor in the file (check out)"},
		{[]string{"traffic", "--list", "a.json", "b.json"}, "give one building file, not 2"},
		{[]string{"traffic", "--template", "lunch", buildingFile(t, tower)}, "pick one with --group"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: %+v, want %q", c.args, r, c.want)
		}
	}
	bad := strings.Replace(hotel, `"minutes": 30, "rate": 6`, `"minutes": 30, "rate": 160`, 1)
	if r := run("traffic", "--list", buildingFile(t, bad)); r.code != cli.Failed || !strings.Contains(r.err, "templates[0]:") {
		t.Fatalf("%+v", r)
	}
}
