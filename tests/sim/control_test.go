package sim_test

import (
	"testing"

	"github.com/craftbyte-dev/hoistwright/sim"
)

func meanWait(r sim.Result) float64 {
	total := 0.0
	for _, p := range r.Passengers {
		total += p.Waiting()
	}
	return total / float64(len(r.Passengers))
}

func TestControlNames(t *testing.T) {
	for name, want := range map[string]sim.Control{"eta": sim.ETA, " ETA ": sim.ETA, "nearest": sim.Nearest} {
		got, err := sim.ControlNamed(name)
		if err != nil || got != want {
			t.Fatalf("%q: %v %v", name, got, err)
		}
	}
	if _, err := sim.ControlNamed("fuzzy"); err == nil {
		t.Fatal("fuzzy control read")
	}
	if sim.ETA.String() != "eta" || sim.Nearest.String() != "nearest" {
		t.Fatal("control names")
	}
}

func TestAnIdleCarAnswersBeforeABusyOne(t *testing.T) {
	cfg := group(2)
	// car 0 takes a passenger to the top; a call from floor 2 comes while it is loading
	ps := []sim.Passenger{
		{ID: 0, Arrive: 0, From: 0, To: 12},
		{ID: 1, Arrive: 0.5, From: 0, To: 11},
		{ID: 2, Arrive: 1, From: 2, To: 0},
	}
	r, err := sim.Run(cfg, ps)
	if err != nil {
		t.Fatal(err)
	}
	first, down := r.Passengers[0], r.Passengers[2]
	if down.Car == first.Car {
		t.Fatalf("the loaded car took the call down: %+v", r.Passengers)
	}
	// the second car comes straight up two floors
	near(t, down.Board, 1+0.5+drive.Time(cfg.Floors[2].Level), 1e-9)
}

func TestACarOnItsWayTakesACallAhead(t *testing.T) {
	cfg := group(2)
	ps := []sim.Passenger{
		{ID: 0, Arrive: 0, From: 0, To: 12},
		// a call up from 10 while car 0 is running up past it; car 1 waits at the lobby
		{ID: 1, Arrive: 12, From: 10, To: 12},
	}
	r, err := sim.Run(cfg, ps)
	if err != nil {
		t.Fatal(err)
	}
	if r.Passengers[1].Car != r.Passengers[0].Car {
		t.Fatalf("the idle car ran 10 floors for a call the moving car reaches first: %+v", r.Passengers)
	}
	// the car stops at 10 as if it had been sent there from the lobby
	start := r.Passengers[0].Board + 2.0 + 1.0 + 2.8
	near(t, r.Passengers[1].Board, start+0.5+drive.Time(cfg.Floors[10].Level), 1e-9)
}

func TestACallTooLateToStopForWaitsItsTurn(t *testing.T) {
	cfg := group(1)
	ps := []sim.Passenger{
		{ID: 0, Arrive: 0, From: 0, To: 12},
		// the car is braking for 12 by now and passes 11
		{ID: 1, Arrive: 26, From: 11, To: 12},
	}
	r, err := sim.Run(cfg, ps)
	if err != nil {
		t.Fatal(err)
	}
	a, b := r.Passengers[0], r.Passengers[1]
	if b.Board < a.Alight {
		t.Fatalf("the car stopped short of 12 too late to brake: %+v", r.Passengers)
	}
	if r.Delivered() != 2 {
		t.Fatal("not everyone delivered")
	}
}

func TestStoppingShortKeepsTheDistanceHonest(t *testing.T) {
	cfg := group(1)
	ps := []sim.Passenger{{ID: 0, Arrive: 0, From: 0, To: 12}, {ID: 1, Arrive: 9, From: 6, To: 12}}
	r, err := sim.Run(cfg, ps)
	if err != nil {
		t.Fatal(err)
	}
	// up to 6, on to 12, and nothing else
	near(t, r.Cars[0].Distance, cfg.Floors[12].Level, 1e-9)
	if r.Cars[0].Runs != 2 || r.Cars[0].Stops != 3 {
		t.Fatalf("%+v", r.Cars[0])
	}
}

func TestETAWaitsNoLongerThanNearest(t *testing.T) {
	for _, tpl := range []string{"lunch", "morning", "evening"} {
		eta := group(4)
		near := group(4)
		near.Control = sim.Nearest
		a := meanWait(simulate(t, eta, tpl, 9))
		b := meanWait(simulate(t, near, tpl, 9))
		if a > b*1.05 {
			t.Fatalf("%s: eta waits %.1f s against %.1f s for nearest", tpl, a, b)
		}
	}
}

func TestBothControlsDeliverEveryone(t *testing.T) {
	for _, c := range []sim.Control{sim.ETA, sim.Nearest} {
		cfg := group(3)
		cfg.Control = c
		r := simulate(t, cfg, "interfloor", 4)
		if r.Delivered() != len(r.Passengers) {
			t.Fatalf("%v: %d of %d", c, r.Delivered(), len(r.Passengers))
		}
	}
}
