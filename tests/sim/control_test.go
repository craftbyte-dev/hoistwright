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
	for name, want := range map[string]sim.Control{"eta": sim.ETA, " ETA ": sim.ETA, "nearest": sim.Nearest,
		"destination": sim.Destination} {
		got, err := sim.ControlNamed(name)
		if err != nil || got != want {
			t.Fatalf("%q: %v %v", name, got, err)
		}
	}
	if _, err := sim.ControlNamed("fuzzy"); err == nil {
		t.Fatal("fuzzy control read")
	}
	if sim.ETA.String() != "eta" || sim.Nearest.String() != "nearest" || sim.Destination.String() != "destination" {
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

func TestETAWaitsLessThanNearestAwayFromTheUpPeak(t *testing.T) {
	for _, tpl := range []string{"lunch", "evening", "interfloor"} {
		a, b := 0.0, 0.0
		for seed := int64(1); seed <= 3; seed++ {
			eta := group(4)
			near := group(4)
			near.Control = sim.Nearest
			a += meanWait(simulate(t, eta, tpl, seed))
			b += meanWait(simulate(t, near, tpl, seed))
		}
		if a >= b {
			t.Fatalf("%s: eta waits %.1f s against %.1f s for nearest", tpl, a/3, b/3)
		}
	}
}

func TestDestinationControlCarriesAHeavyUpPeak(t *testing.T) {
	tpl, _ := sim.TemplateNamed("uppeak")
	tpl.Periods[0].Rate = 15 // past what four cars carry by collective control
	floors := office()
	ps, _ := sim.Generate(floors, tpl, 1)
	eta := group(4)
	dest := group(4)
	dest.Control = sim.Destination
	a, err := sim.Run(eta, ps)
	if err != nil {
		t.Fatal(err)
	}
	b, err := sim.Run(dest, ps)
	if err != nil {
		t.Fatal(err)
	}
	// grouping people by floor cuts the stops on each trip and the trips come round sooner
	if meanWait(b) > meanWait(a)/2 {
		t.Fatalf("destination control waits %.1f s against %.1f s", meanWait(b), meanWait(a))
	}
	if b.Summarise(0, 0).Transit.Mean >= a.Summarise(0, 0).Transit.Mean {
		t.Fatal("destination control did not shorten the ride")
	}
}

func TestDestinationControlGroupsPeopleBoundForOneFloor(t *testing.T) {
	cfg := group(3)
	cfg.Control = sim.Destination
	var ps []sim.Passenger
	for i := 0; i < 9; i++ {
		ps = append(ps, sim.Passenger{ID: i, Arrive: float64(i) * 0.4, From: 0, To: 4 + 4*(i%3)})
	}
	r, err := sim.Run(cfg, ps)
	if err != nil {
		t.Fatal(err)
	}
	cars := map[int]map[int]bool{}
	for _, p := range r.Passengers {
		if cars[p.To] == nil {
			cars[p.To] = map[int]bool{}
		}
		cars[p.To][p.Car] = true
	}
	for floor, set := range cars {
		if len(set) != 1 {
			t.Fatalf("people for floor %d went in %d cars: %+v", floor, len(set), r.Passengers)
		}
	}
	if r.Delivered() != 9 {
		t.Fatal("not everyone delivered")
	}
}

func TestDestinationControlRefillsAFullCar(t *testing.T) {
	cfg := group(2)
	cfg.Control = sim.Destination
	cfg.Car.Capacity = 2
	var ps []sim.Passenger
	for i := 0; i < 7; i++ {
		ps = append(ps, sim.Passenger{ID: i, Arrive: 0.1 * float64(i), From: 0, To: 6})
	}
	r, err := sim.Run(cfg, ps)
	if err != nil {
		t.Fatal(err)
	}
	if r.Delivered() != 7 {
		t.Fatalf("%d delivered", r.Delivered())
	}
}

func TestBothControlsDeliverEveryone(t *testing.T) {
	for _, c := range []sim.Control{sim.ETA, sim.Nearest, sim.Destination} {
		for _, tpl := range []string{"interfloor", "lunch", "evening"} {
			cfg := group(3)
			cfg.Control = c
			r := simulate(t, cfg, tpl, 4)
			if r.Delivered() != len(r.Passengers) {
				t.Fatalf("%v %s: %d of %d", c, tpl, r.Delivered(), len(r.Passengers))
			}
		}
	}
}
