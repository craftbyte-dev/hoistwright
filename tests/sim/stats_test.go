package sim_test

import (
	"testing"

	"github.com/craftbyte-dev/hoistwright/sim"
)

func TestPercentiles(t *testing.T) {
	sorted := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	near(t, sim.Percentile(sorted, 0.5), 5.5, 1e-12)
	near(t, sim.Percentile(sorted, 0.9), 9.1, 1e-12)
	near(t, sim.Percentile(sorted, 0), 1, 0)
	near(t, sim.Percentile(sorted, 1), 10, 0)
	near(t, sim.Percentile(sorted, 7), 10, 0)
	near(t, sim.Percentile(sorted, -1), 1, 0)
	near(t, sim.Percentile([]float64{4}, 0.9), 4, 0)
	near(t, sim.Percentile(nil, 0.5), 0, 0)
}

func TestSummariseLeavesTheInputAlone(t *testing.T) {
	values := []float64{9, 1, 5}
	d := sim.Summarise(values)
	if d.N != 3 || d.Mean != 5 || d.P50 != 5 || d.Max != 9 {
		t.Fatalf("%+v", d)
	}
	if values[0] != 9 {
		t.Fatal("Summarise sorted its input")
	}
	if empty := sim.Summarise(nil); empty.N != 0 || empty.Mean != 0 {
		t.Fatalf("%+v", empty)
	}
}

func TestASummaryOfKnownPassengers(t *testing.T) {
	r := sim.Result{
		Passengers: []sim.Passenger{
			{Arrive: 10, Board: 20, Alight: 50},    // waits 10
			{Arrive: 100, Board: 140, Alight: 170}, // waits 40
			{Arrive: 200, Board: 290, Alight: 320}, // waits 90
			{Arrive: 400, Board: 405, Alight: 430}, // waits 5, in the second bin
			{Arrive: 500, Board: -1, Alight: -1},   // never served
			{Arrive: 2, Board: 3, Alight: 9},       // before the window
		},
		Cars: []sim.CarStats{{Stops: 4, Runs: 3, Distance: 30}, {Stops: 2, Runs: 2, Distance: 12.5}},
		End:  900,
	}
	s := r.Summarise(5, 0)
	if s.Passengers != 5 || s.Delivered != 4 || s.Unserved != 1 {
		t.Fatalf("%+v", s)
	}
	near(t, s.Waiting.Mean, (10+40+90+5)/4.0, 1e-12)
	near(t, s.Waiting.Max, 90, 0)
	near(t, s.Over30, 0.5, 1e-12)
	near(t, s.Over60, 0.25, 1e-12)
	near(t, s.Journey.Mean, (40+70+120+30)/4.0, 1e-12)
	near(t, s.Transit.Mean, (30+30+30+25)/4.0, 1e-12)
	if len(s.Bins) != 2 || s.Bins[0].Arrivals != 3 || s.Bins[1].Arrivals != 2 || s.Bins[1].Start != 300 {
		t.Fatalf("%+v", s.Bins)
	}
	near(t, s.Bins[1].Waiting.Mean, 5, 0)
	near(t, s.To, 900, 0)
	if s.Stops != 6 || s.Runs != 5 || s.Distance != 42.5 {
		t.Fatalf("%+v", s)
	}
	part := r.Summarise(0, 150)
	if part.Passengers != 3 || part.To != 150 {
		t.Fatalf("%+v", part)
	}
}

func TestAnUpPeakSummary(t *testing.T) {
	r := simulate(t, group(4), "uppeak", 2)
	s := r.Summarise(600, 3000)
	if s.Unserved != 0 || s.Delivered != s.Passengers || s.Passengers < 800 {
		t.Fatalf("%+v", s)
	}
	if !(s.Waiting.P50 <= s.Waiting.P90 && s.Waiting.P90 <= s.Waiting.P95 && s.Waiting.P95 <= s.Waiting.Max) {
		t.Fatalf("%+v", s.Waiting)
	}
	if s.Journey.Mean < s.Waiting.Mean+s.Transit.Mean-1e-9 || s.Journey.Mean > s.Waiting.Mean+s.Transit.Mean+1e-9 {
		t.Fatalf("journey %v against %v + %v", s.Journey.Mean, s.Waiting.Mean, s.Transit.Mean)
	}
	if len(s.Bins) != 8 {
		t.Fatalf("%d bins over 40 minutes", len(s.Bins))
	}
}

func TestWaitsAreTheCollectedPassengersInTheWindow(t *testing.T) {
	r := sim.Result{Passengers: []sim.Passenger{
		{Arrive: 1, Board: 4}, {Arrive: 10, Board: 25}, {Arrive: 20, Board: -1}, {Arrive: 400, Board: 402},
	}}
	if got := r.Waits(0, 0); len(got) != 3 || got[0] != 3 || got[2] != 2 {
		t.Fatalf("%v", got)
	}
	if got := r.Waits(5, 300); len(got) != 1 || got[0] != 15 {
		t.Fatalf("%v", got)
	}
}

func TestWaitingByKindOfJourney(t *testing.T) {
	floors := []sim.Floor{{Name: "G", Entrance: 1}, {Name: "1", Level: 4, Population: 10}, {Name: "2", Level: 8, Population: 10}}
	in := sim.Passenger{From: 0, To: 2}
	out := sim.Passenger{From: 1, To: 0}
	between := sim.Passenger{From: 2, To: 1}
	if sim.KindOf(in, floors) != sim.In || sim.KindOf(out, floors) != sim.Out || sim.KindOf(between, floors) != sim.Between {
		t.Fatal("kinds of journey")
	}
	if sim.In.String() != "in" || sim.Between.String() != "between" {
		t.Fatal("kind names")
	}
	r := simulate(t, group(4), "lunch", 6)
	s := r.Summarise(300, 3600)
	if s.Incoming.N+s.Outgoing.N+s.Interfloor.N != s.Delivered || s.Incoming.N == 0 || s.Outgoing.N == 0 || s.Interfloor.N == 0 {
		t.Fatalf("%d + %d + %d of %d", s.Incoming.N, s.Outgoing.N, s.Interfloor.N, s.Delivered)
	}
	// with no floors known every journey counts as between floors
	bare := sim.Result{Passengers: []sim.Passenger{{From: 0, To: 1, Board: 1, Alight: 5}}}
	if got := bare.Summarise(0, 0); got.Interfloor.N != 1 {
		t.Fatalf("%+v", got)
	}
}
