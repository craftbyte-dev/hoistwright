package sim_test

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/sim"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v (within %v)", got, want, tol)
	}
}

// office is a lobby and twelve floors of 80 people.
func office() []sim.Floor {
	floors := []sim.Floor{{Name: "G", Level: 0, Entrance: 1}}
	for i := 1; i <= 12; i++ {
		floors = append(floors, sim.Floor{Name: strconv.Itoa(i), Level: 0.4 + 3.6*float64(i), Population: 80})
	}
	return floors
}

func TestAnUpPeakArrivesAtTheLobby(t *testing.T) {
	tpl, err := sim.TemplateNamed("uppeak")
	if err != nil {
		t.Fatal(err)
	}
	ps, err := sim.Generate(office(), tpl, 1)
	if err != nil {
		t.Fatal(err)
	}
	// 12 percent of 960 in five minutes for an hour is 1382 on average; a Poisson count
	// of that mean lies within 4 standard deviations, about 150
	if n := float64(len(ps)); math.Abs(n-1382.4) > 150 {
		t.Fatalf("%v passengers", n)
	}
	perFloor := make([]int, 13)
	prev := 0.0
	for _, p := range ps {
		if p.From != 0 || p.To == 0 || !p.Up() {
			t.Fatalf("an up peak journey %+v", p)
		}
		if p.Arrive < prev || p.Arrive >= 3600 {
			t.Fatalf("arrivals out of order: %v after %v", p.Arrive, prev)
		}
		if p.Board != -1 || p.Alight != -1 || p.Entered != -1 || p.Car != -1 {
			t.Fatalf("passenger already served: %+v", p)
		}
		prev = p.Arrive
		perFloor[p.To]++
	}
	// equal populations draw about equal shares
	for f := 1; f <= 12; f++ {
		if perFloor[f] < 60 || perFloor[f] > 175 {
			t.Fatalf("floor %d drew %d of %d", f, perFloor[f], len(ps))
		}
	}
}

func TestTheMixOfALunchHour(t *testing.T) {
	tpl, _ := sim.TemplateNamed("Lunch")
	ps, err := sim.Generate(office(), tpl, 7)
	if err != nil {
		t.Fatal(err)
	}
	in, out, between := 0, 0, 0
	for _, p := range ps {
		switch {
		case p.From == 0:
			in++
		case p.To == 0:
			out++
		default:
			between++
		}
		if p.From == p.To {
			t.Fatalf("a journey to nowhere %+v", p)
		}
	}
	n := float64(len(ps))
	near(t, float64(in)/n, 0.45, 0.05)
	near(t, float64(out)/n, 0.45, 0.05)
	near(t, float64(between)/n, 0.10, 0.04)
}

func TestTheSameSeedGivesTheSamePassengers(t *testing.T) {
	tpl, _ := sim.TemplateNamed("morning")
	a, _ := sim.Generate(office(), tpl, 42)
	b, _ := sim.Generate(office(), tpl, 42)
	c, _ := sim.Generate(office(), tpl, 43)
	if len(a) != len(b) {
		t.Fatal("a repeated run differs")
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("passenger %d differs", i)
		}
	}
	if len(a) == len(c) && a[0] == c[0] {
		t.Fatal("another seed gave the same passengers")
	}
}

func TestAPopulousFloorDrawsMore(t *testing.T) {
	floors := office()
	floors[1].Population = 800
	tpl := sim.Template{Name: "t", Periods: []sim.Period{{Minutes: 60, Rate: 10, Mix: sim.Mix{Incoming: 1}}}}
	ps, _ := sim.Generate(floors, tpl, 3)
	busy := 0
	for _, p := range ps {
		if p.To == 1 {
			busy++
		}
	}
	// 800 of 1680 people live there
	near(t, float64(busy)/float64(len(ps)), 800.0/1680, 0.04)
}

func TestJourneysTheFloorsCannotMakeAreLeftOut(t *testing.T) {
	floors := office()
	floors[0].Entrance = 0 // no way in or out
	tpl, _ := sim.TemplateNamed("lunch")
	ps, err := sim.Generate(floors, tpl, 5)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range ps {
		if p.From == 0 || p.To == 0 {
			t.Fatalf("a journey through a floor with no entrance and no people: %+v", p)
		}
	}
	// only the interfloor tenth remains
	if len(ps) == 0 || len(ps) > 200 {
		t.Fatalf("%d passengers", len(ps))
	}
}

func TestTemplatesAndTheirChecks(t *testing.T) {
	for _, tpl := range sim.Templates {
		if err := tpl.Check(); err != nil {
			t.Fatal(err)
		}
		if tpl.About == "" || tpl.Duration() <= 0 {
			t.Fatalf("%+v", tpl)
		}
	}
	morning, _ := sim.TemplateNamed("morning")
	near(t, morning.Duration(), 3600, 0)
	morning.Periods[0].Rate = 99
	if again, _ := sim.TemplateNamed("morning"); again.Periods[0].Rate == 99 {
		t.Fatal("changing a template changed the table")
	}
	if _, err := sim.TemplateNamed("weekend"); err == nil || !strings.Contains(err.Error(), "uppeak, morning") {
		t.Fatalf("got %v", err)
	}
	bad := []sim.Template{
		{Name: "empty"},
		{Name: "long", Periods: []sim.Period{{Minutes: 0, Rate: 5, Mix: sim.Mix{Incoming: 1}}}},
		{Name: "rate", Periods: []sim.Period{{Minutes: 5, Rate: 101, Mix: sim.Mix{Incoming: 1}}}},
		{Name: "mix", Periods: []sim.Period{{Minutes: 5, Rate: 5}}},
		{Name: "minus", Periods: []sim.Period{{Minutes: 5, Rate: 5, Mix: sim.Mix{Incoming: 2, Outgoing: -1}}}},
	}
	for _, tpl := range bad {
		if _, err := sim.Generate(office(), tpl, 1); err == nil {
			t.Fatalf("%+v was run", tpl)
		}
	}
	if _, err := sim.Generate(office()[:1], morning, 1); err == nil {
		t.Fatal("one floor was simulated")
	}
	empty := office()
	for i := range empty {
		empty[i].Population = 0
	}
	if _, err := sim.Generate(empty, morning, 1); err == nil {
		t.Fatal("an empty building was simulated")
	}
}

func TestPassengerTimes(t *testing.T) {
	p := sim.Passenger{Arrive: 10, Board: 32, Alight: 70, From: 3, To: 1}
	near(t, p.Waiting(), 22, 0)
	near(t, p.Transit(), 38, 0)
	near(t, p.Journey(), 60, 0)
	if p.Up() {
		t.Fatal("a journey down reads as up")
	}
}
