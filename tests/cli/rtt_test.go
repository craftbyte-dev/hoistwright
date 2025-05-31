package cli_test

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
	"github.com/craftbyte-dev/hoistwright/config"
	"github.com/craftbyte-dev/hoistwright/units"
)

func TestRTTShowsItsWorking(t *testing.T) {
	path := buildingFile(t, office)
	r := run("rtt", path)
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	f, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	want, err := f.Building.UpPeak(&f.Building.Groups[0])
	if err != nil {
		t.Fatal(err)
	}
	contains(t, r, "group A: up peak, 4 cars of 1275 kg at 2.50 m/s",
		"floors above G", "12, 960 people", "13.6 of 17 rated",
		"round trip time", "RTT", number(want.RTT, 1)+" s",
		"interval", number(want.Interval, 1)+" s",
		number(want.Handling, 1)+" persons in 5 minutes",
		"average waiting time", "at a load factor of 0.80", "average travel time", "average journey time",
		"for offices")
	if strings.Contains(r.out, "past 80 percent") {
		t.Fatalf("a car at 80 percent flagged:\n%s", r.out)
	}
	full := run("rtt", "--loading", "0.95", path)
	contains(t, full, "at a load factor of 0.95", "the cars fill past 80 percent")
}

func TestRTTGradesTheInterval(t *testing.T) {
	var doc struct {
		Groups []struct {
			Interval float64 `json:"interval_s"`
			Grade    string
			Waiting  float64 `json:"waiting_s"`
			Journey  float64 `json:"journey_s"`
		}
	}
	if err := json.Unmarshal([]byte(run("rtt", "--json", "--cars", "2", buildingFile(t, office)).out), &doc); err != nil {
		t.Fatal(err)
	}
	g := doc.Groups[0]
	// two cars give an interval over a minute
	if g.Interval < 60 || g.Grade != "unsatisfactory" || g.Journey <= g.Waiting {
		t.Fatalf("%+v", g)
	}
}

// number writes a figure as the command line does.
func number(v float64, decimals int) string { return units.Number(v, decimals) }

func TestRTTOverridesTheCarsAndLoading(t *testing.T) {
	path := buildingFile(t, office)
	var base, more struct {
		Groups []struct {
			Cars       int
			Passengers float64
			RTT        float64 `json:"rtt_s"`
			Interval   float64 `json:"interval_s"`
			Handling   float64 `json:"handling_5min"`
			Percent    float64 `json:"handling_percent"`
		}
	}
	if err := json.Unmarshal([]byte(run("rtt", "--json", path).out), &base); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(run("rtt", "--json", "--cars", "6", "--loading", "0.5", path).out), &more); err != nil {
		t.Fatal(err)
	}
	b, m := base.Groups[0], more.Groups[0]
	if b.Cars != 4 || m.Cars != 6 || m.Passengers != 8.5 {
		t.Fatalf("%+v %+v", b, m)
	}
	if m.RTT >= b.RTT || m.Interval >= b.Interval {
		t.Fatalf("fewer passengers and more cars: %+v against %+v", m, b)
	}
	if math.Abs(b.Percent-100*b.Handling/960) > 0.01 {
		t.Fatalf("%+v", b)
	}
}

func TestRTTForEachGroupOrOne(t *testing.T) {
	path := buildingFile(t, tower)
	r := run("rtt", path)
	contains(t, r, "group Low: up peak", "group High: up peak", "floors above L", "900 people", "above L")
	if !strings.Contains(r.out, " ft above L") {
		t.Fatalf("US file not written in feet:\n%s", r.out)
	}
	r = run("rtt", "--group", "high", path)
	if strings.Contains(r.out, "group Low") || !strings.Contains(r.out, "group High") {
		t.Fatalf("%+v", r)
	}
	if r := run("rtt", "--group", "middle", path); r.code != cli.Usage || !strings.Contains(r.err, `no group "middle"`) {
		t.Fatalf("%+v", r)
	}
}

func TestRTTUsageMistakes(t *testing.T) {
	path := buildingFile(t, office)
	for _, args := range [][]string{
		{"rtt", "--cars", "-1", path},
		{"rtt", "--cars", "40", path},
		{"rtt", "--loading", "1.5", path},
		{"rtt", "--units", "x", path},
	} {
		if r := run(args...); r.code != cli.Usage {
			t.Fatalf("%v: %+v", args, r)
		}
	}
}

func TestRTTInTheDownPeak(t *testing.T) {
	path := buildingFile(t, office)
	r := run("rtt", "--peak", "down", "--demand", "10", path)
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "group A: down peak, 4 cars of 1275 kg at 2.50 m/s, 10.0% of 960 people leaving in 5 minutes",
		"highest call floor", "against 96.0 asked")
	if strings.Contains(r.out, "cannot carry") {
		t.Fatalf("a light peak saturated:\n%s", r.out)
	}
	heavy := run("rtt", "--peak", "down", "--demand", "45", "--cars", "2", path)
	contains(t, heavy, "the group cannot carry this demand")
	var doc struct {
		Peak   string
		Groups []struct {
			Demand    float64 `json:"demand_5min"`
			Saturated bool
			Handling  float64 `json:"handling_5min"`
		}
	}
	if err := json.Unmarshal([]byte(run("rtt", "--peak", "down", "--json", path).out), &doc); err != nil {
		t.Fatal(err)
	}
	g := doc.Groups[0]
	if doc.Peak != "down" || g.Demand != 115.2 || g.Saturated || math.Abs(g.Handling-g.Demand) > 0.03*g.Demand {
		t.Fatalf("%+v", doc)
	}
	for _, args := range [][]string{
		{"rtt", "--peak", "sideways", path},
		{"rtt", "--peak", "down", "--demand", "0", path},
	} {
		if r := run(args...); r.code != cli.Usage {
			t.Fatalf("%v: %+v", args, r)
		}
	}
}

func TestRTTForMixedTraffic(t *testing.T) {
	path := buildingFile(t, office)
	r := run("rtt", "--mix", "45,45,10", "--trials", "5000", path)
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "group A: mixed traffic of 45 in, 45 out and 10 between floors, 5000 trips drawn",
		"passengers a trip", "13.6 of 17 rated", "going up", "coming down", "give or take", "persons in 5 minutes")
	var doc struct {
		Groups []struct {
			Up   float64 `json:"up_stops"`
			Down float64 `json:"down_stops"`
			RTT  float64 `json:"rtt_s"`
		}
	}
	if err := json.Unmarshal([]byte(run("rtt", "--mix", "1,0,0", "--trials", "5000", "--json", path).out), &doc); err != nil {
		t.Fatal(err)
	}
	if g := doc.Groups[0]; g.Down != 0 || g.Up < 8 || g.RTT < 100 {
		t.Fatalf("%+v", g)
	}
	for _, args := range [][]string{
		{"rtt", "--mix", "45,45", path},
		{"rtt", "--mix", "a,b,c", path},
		{"rtt", "--mix", "0,0,0", path},
		{"rtt", "--mix", "1,0,0", "--trials", "5", path},
	} {
		if r := run(args...); r.code != cli.Usage {
			t.Fatalf("%v: %+v", args, r)
		}
	}
}
