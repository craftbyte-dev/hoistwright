package sim_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/sim"
)

func read(t *testing.T, text string) []sim.Passenger {
	t.Helper()
	ps, err := sim.ReadPassengers(strings.NewReader(text), office())
	if err != nil {
		t.Fatal(err)
	}
	return ps
}

func TestReadJourneysInSeconds(t *testing.T) {
	ps := read(t, "time,from,to\n0,G,4\n12.5,g,12\n3,12,G\n")
	if len(ps) != 3 {
		t.Fatalf("%+v", ps)
	}
	// in order of time
	if ps[1].Arrive != 3 || ps[1].From != 12 || ps[1].To != 0 || ps[2].To != 12 {
		t.Fatalf("%+v", ps)
	}
	for i, p := range ps {
		if p.ID != i || p.Board != -1 || p.Alight != -1 || p.Entered != -1 || p.Car != -1 {
			t.Fatalf("%+v", p)
		}
	}
}

func TestReadClockTimesFromTheFirst(t *testing.T) {
	ps := read(t, "badge,to,time,from\n17,4,08:15:30,G\n4,G,08:16,12\n9,5,08:15:32.5,G\n")
	if ps[0].Arrive != 0 || ps[1].Arrive != 2.5 || ps[2].Arrive != 30 {
		t.Fatalf("%+v", ps)
	}
}

func TestReadSkipsBlankLinesAndAByteOrderMark(t *testing.T) {
	ps := read(t, "\ufeffTime, From, To\n\n5, G, 1\n\n")
	if len(ps) != 1 || ps[0].To != 1 {
		t.Fatalf("%+v", ps)
	}
}

func TestReadMistakesNameTheLine(t *testing.T) {
	cases := []struct {
		text string
		want string
	}{
		{"", "the file is empty"},
		{"time,from\n", "line 1: the header needs a to column"},
		{"time,from,to\n", "the file has no journeys"},
		{"time,from,to\n,G,1\n", "line 2: time is empty"},
		{"time,from,to\nsoon,G,1\n", `line 2: time "soon" is not a number of seconds`},
		{"time,from,to\n-4,G,1\n", "is not a number of seconds"},
		{"time,from,to\n25:00,G,1\n", "is not a clock time"},
		{"time,from,to\n08:61,G,1\n", "is not a clock time"},
		{"time,from,to\n8:1:2:3,G,1\n", "is not a clock time"},
		{"time,from,to\n8.5:10,G,1\n", "is not a clock time"},
		{"time,from,to\n1,G,1\n2,roof,1\n", `line 3: from "roof" is not a floor`},
		{"time,from,to\n1,G,cellar\n", `line 2: to "cellar" is not a floor`},
		{"time,from,to\n1,G,g\n", "line 2: a journey from G to itself"},
		{"time,from,to\n1,G,1\n08:00,G,1\n", "line 3: mixes clock times with seconds"},
		{"time,from,to\n1,G\n", `to "" is not a floor`},
		{"time,from,to\n\"1,G,1\n", "extraneous or missing"},
	}
	for _, c := range cases {
		_, err := sim.ReadPassengers(strings.NewReader(c.text), office())
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%q\ngot %v\nwant %q", c.text, err, c.want)
		}
	}
}

func TestReadJourneysCanBeRun(t *testing.T) {
	ps := read(t, "time,from,to\n0,G,4\n1,G,12\n2,12,G\n40,5,1\n")
	r, err := sim.Run(group(2), ps)
	if err != nil {
		t.Fatal(err)
	}
	if r.Delivered() != 4 {
		t.Fatalf("%d delivered", r.Delivered())
	}
}
