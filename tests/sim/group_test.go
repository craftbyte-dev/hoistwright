package sim_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/energy"
	"github.com/craftbyte-dev/hoistwright/motion"
	"github.com/craftbyte-dev/hoistwright/sim"
)

var drive = motion.Drive{Speed: 2.5, Accel: 1.0, Jerk: 1.5}

func group(cars int) sim.Config {
	return sim.Config{
		Floors: office(),
		Car:    sim.Car{Capacity: 17, Drive: drive, DoorOpen: 2.0, DoorClose: 2.8, StartDelay: 0.5, Transfer: 1.0},
		Cars:   cars,
	}
}

func simulate(t *testing.T, cfg sim.Config, template string, seed int64) sim.Result {
	t.Helper()
	tpl, err := sim.TemplateNamed(template)
	if err != nil {
		t.Fatal(err)
	}
	ps, err := sim.Generate(cfg.Floors, tpl, seed)
	if err != nil {
		t.Fatal(err)
	}
	r, err := sim.Run(cfg, ps)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestOnePassengerRidesAlone(t *testing.T) {
	cfg := group(1)
	ps := []sim.Passenger{{ID: 0, Arrive: 5, From: 0, To: 12}}
	r, err := sim.Run(cfg, ps)
	if err != nil {
		t.Fatal(err)
	}
	p := r.Passengers[0]
	// the car waits at the lobby, so the doors open the moment the call is made
	near(t, p.Board, 5, 1e-9)
	// open, step in, close, run 43.6 m, open, step out
	run := 0.5 + drive.Time(cfg.Floors[12].Level)
	near(t, p.Alight, 5+2.0+1.0+2.8+run+2.0+1.0, 1e-9)
	if p.Car != 0 || r.Delivered() != 1 {
		t.Fatalf("%+v", r)
	}
	// the input is left as it was
	if ps[0].Board != 0 {
		t.Fatal("Run wrote into its input")
	}
}

func TestACallFromAboveBringsTheCarUp(t *testing.T) {
	cfg := group(1)
	r, err := sim.Run(cfg, []sim.Passenger{{ID: 0, Arrive: 0, From: 6, To: 0}})
	if err != nil {
		t.Fatal(err)
	}
	p := r.Passengers[0]
	near(t, p.Board, 0.5+drive.Time(cfg.Floors[6].Level), 1e-9)
	if r.Cars[0].Runs != 2 || r.Cars[0].Stops != 2 {
		t.Fatalf("%+v", r.Cars[0])
	}
	near(t, r.Cars[0].Distance, 2*cfg.Floors[6].Level, 1e-9)
}

func TestACarPicksUpOnTheWay(t *testing.T) {
	cfg := group(1)
	ps := []sim.Passenger{
		{ID: 0, Arrive: 0, From: 0, To: 10},
		{ID: 1, Arrive: 1, From: 4, To: 8}, // calls up while the car is still loading
	}
	r, err := sim.Run(cfg, ps)
	if err != nil {
		t.Fatal(err)
	}
	a, b := r.Passengers[0], r.Passengers[1]
	if b.Board > a.Alight || a.Car != b.Car {
		t.Fatalf("the second passenger was not picked up on the way: %+v %+v", a, b)
	}
	// the run up stops at 4, 8 and 10
	if r.Cars[0].Stops != 4 {
		t.Fatalf("%+v", r.Cars[0])
	}
}

func TestEveryoneIsDeliveredInAnUpPeak(t *testing.T) {
	r := simulate(t, group(4), "uppeak", 11)
	if r.Delivered() != len(r.Passengers) {
		t.Fatalf("%d of %d delivered", r.Delivered(), len(r.Passengers))
	}
	minRun := drive.Time(3.6)
	carried := 0
	for _, c := range r.Cars {
		carried += c.Carried
	}
	if carried != len(r.Passengers) {
		t.Fatalf("cars carried %d of %d", carried, len(r.Passengers))
	}
	for _, p := range r.Passengers {
		if p.Waiting() < -1e-9 || p.Transit() < minRun || p.Car < 0 {
			t.Fatalf("%+v", p)
		}
	}
}

func TestEveryoneIsDeliveredAtLunch(t *testing.T) {
	r := simulate(t, group(4), "lunch", 5)
	if r.Delivered() != len(r.Passengers) {
		t.Fatalf("%d of %d delivered", r.Delivered(), len(r.Passengers))
	}
	for _, p := range r.Passengers {
		if p.Journey() < p.Transit() || p.Board < p.Arrive-1e-9 {
			t.Fatalf("%+v", p)
		}
	}
}

func TestAFullCarLeavesPeopleForTheNext(t *testing.T) {
	cfg := group(1)
	cfg.Car.Capacity = 3
	var ps []sim.Passenger
	for i := 0; i < 7; i++ {
		ps = append(ps, sim.Passenger{ID: i, Arrive: float64(i) * 0.1, From: 0, To: 1 + i%12})
	}
	r, err := sim.Run(cfg, ps)
	if err != nil {
		t.Fatal(err)
	}
	if r.Delivered() != 7 {
		t.Fatalf("%d delivered", r.Delivered())
	}
	// nobody shares the car with more than two others
	for _, p := range r.Passengers {
		aboard := 0
		for _, q := range r.Passengers {
			if q.Board <= p.Board && p.Board < q.Alight {
				aboard++
			}
		}
		if aboard > 3 {
			t.Fatalf("%d aboard a car for 3 when passenger %d boarded", aboard, p.ID)
		}
	}
	// three trips up from the lobby: three, three and one
	if r.Cars[0].Carried != 7 || r.Cars[0].Distance < 3*2*cfg.Floors[3].Level {
		t.Fatalf("%+v", r.Cars[0])
	}
}

func TestMoreCarsWaitLess(t *testing.T) {
	mean := func(r sim.Result) float64 {
		total := 0.0
		for _, p := range r.Passengers {
			total += p.Waiting()
		}
		return total / float64(len(r.Passengers))
	}
	two := mean(simulate(t, group(2), "lunch", 3))
	five := mean(simulate(t, group(5), "lunch", 3))
	if five >= two {
		t.Fatalf("five cars wait %v s against %v s for two", five, two)
	}
}

func TestRunRefusals(t *testing.T) {
	cases := []struct {
		change func(*sim.Config)
		want   string
	}{
		{func(c *sim.Config) { c.Floors = c.Floors[:1] }, "at least two floors"},
		{func(c *sim.Config) { c.Cars = 0 }, "not a number of cars"},
		{func(c *sim.Config) { c.Car.Capacity = 0 }, "carries no one"},
		{func(c *sim.Config) { c.Home = 40 }, "home floor 40"},
		{func(c *sim.Config) { c.Floors[3].Level = 1 }, "is not above"},
		{func(c *sim.Config) { c.Car.DoorOpen = -1 }, "zero or more"},
		{func(c *sim.Config) { c.Car.Drive.Speed = 0 }, "rated speed"},
	}
	for _, k := range cases {
		cfg := group(2)
		k.change(&cfg)
		_, err := sim.Run(cfg, nil)
		if err == nil || !strings.Contains(err.Error(), k.want) {
			t.Fatalf("got %v, want %q", err, k.want)
		}
	}
	if _, err := sim.Run(group(1), []sim.Passenger{{From: 2, To: 2}}); err == nil {
		t.Fatal("a journey to nowhere")
	}
	if _, err := sim.Run(group(1), []sim.Passenger{{From: 0, To: 99}}); err == nil {
		t.Fatal("a journey off the top")
	}
	out := []sim.Passenger{{ID: 0, Arrive: 9, From: 0, To: 1}, {ID: 1, Arrive: 2, From: 0, To: 1}}
	if _, err := sim.Run(group(1), out); err == nil {
		t.Fatal("passengers out of order")
	}
	r, err := sim.Run(group(2), nil)
	if err != nil || r.Delivered() != 0 || math.IsInf(r.End, 0) {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestATraceFollowsEachCar(t *testing.T) {
	cfg := group(2)
	cfg.Trace = true
	r, err := sim.Run(cfg, []sim.Passenger{{ID: 0, Arrive: 0, From: 0, To: 12}, {ID: 1, Arrive: 1, From: 6, To: 0}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Trace) != 2 {
		t.Fatalf("%d traces", len(r.Trace))
	}
	runs, stops := 0, 0
	for i, segs := range r.Trace {
		prev := 0.0
		for _, s := range segs {
			if s.To < s.From || s.From < prev-1e-9 {
				t.Fatalf("car %d segments out of order: %+v", i, segs)
			}
			prev = s.To
			if s.Doors {
				stops++
				if s.Start != s.End {
					t.Fatalf("a stop that moves: %+v", s)
				}
			} else {
				runs++
			}
		}
	}
	total := 0
	for _, c := range r.Cars {
		total += c.Runs
	}
	if runs != total || stops != 4 {
		t.Fatalf("%d runs and %d stops traced against %+v", runs, stops, r.Cars)
	}
	plain, _ := sim.Run(group(2), []sim.Passenger{{ID: 0, Arrive: 0, From: 0, To: 12}})
	if plain.Trace != nil {
		t.Fatal("a trace kept unasked")
	}
}

func TestAnIdleCarParksAtHome(t *testing.T) {
	cfg := group(1)
	cfg.Park = 10
	cfg.Trace = true
	r, err := sim.Run(cfg, []sim.Passenger{{ID: 0, Arrive: 0, From: 0, To: 8}})
	if err != nil {
		t.Fatal(err)
	}
	// up with the passenger, then home empty ten seconds after the doors close
	if r.Cars[0].Runs != 2 || r.Cars[0].Stops != 2 {
		t.Fatalf("%+v", r.Cars[0])
	}
	near(t, r.Cars[0].Distance, 2*cfg.Floors[8].Level, 1e-9)
	last := r.Trace[0][len(r.Trace[0])-1]
	if last.Doors || last.End != 0 {
		t.Fatalf("the last segment is not the run home: %+v", last)
	}
	stay := group(1)
	plain, _ := sim.Run(stay, []sim.Passenger{{ID: 0, Arrive: 0, From: 0, To: 8}})
	if plain.Cars[0].Runs != 1 {
		t.Fatalf("an unparked car moved: %+v", plain.Cars[0])
	}
}

func TestACallStopsTheCarParking(t *testing.T) {
	cfg := group(1)
	cfg.Park = 5
	ps := []sim.Passenger{
		{ID: 0, Arrive: 0, From: 0, To: 10},
		// a call from 6 while the car waits to park at 10
		{ID: 1, Arrive: 29, From: 6, To: 12},
	}
	r, err := sim.Run(cfg, ps)
	if err != nil {
		t.Fatal(err)
	}
	if r.Delivered() != 2 {
		t.Fatalf("%d delivered", r.Delivered())
	}
}

func TestParkingSendsIdleCarsHomeInTheMorning(t *testing.T) {
	plain := group(4)
	parked := group(4)
	parked.Park = 15
	a := simulate(t, plain, "morning", 4)
	b := simulate(t, parked, "morning", 4)
	if b.Delivered() != len(b.Passengers) {
		t.Fatalf("%d of %d delivered", b.Delivered(), len(b.Passengers))
	}
	runs := func(r sim.Result) int {
		n := 0
		for _, c := range r.Cars {
			n += c.Runs
		}
		return n
	}
	// a parked car leaves the lobby with whoever is there, so parking is no sure gain;
	// it must still send cars home
	if runs(b) <= runs(a) {
		t.Fatalf("parking made %d runs against %d", runs(b), runs(a))
	}
	bad := group(2)
	bad.Park = -1
	if _, err := sim.Run(bad, nil); err == nil {
		t.Fatal("parking after a negative time")
	}
}

func TestAdvanceOpeningInTheSimulation(t *testing.T) {
	plain := group(1)
	early := group(1)
	early.Car.AdvanceOpening = 0.8
	ps := []sim.Passenger{{ID: 0, Arrive: 0, From: 3, To: 9}}
	a, _ := sim.Run(plain, ps)
	b, err := sim.Run(early, ps)
	if err != nil {
		t.Fatal(err)
	}
	// two stops, each 0.8 s sooner
	near(t, a.Passengers[0].Alight-b.Passengers[0].Alight, 1.6, 1e-9)
	near(t, a.Passengers[0].Board-b.Passengers[0].Board, 0.8, 1e-9)
	early.Car.AdvanceOpening = 5
	if _, err := sim.Run(early, ps); err == nil {
		t.Fatal("doors opening earlier than they take")
	}
}

func TestASimulationCostsItsRuns(t *testing.T) {
	cfg := group(1)
	lift := energy.Lift{CarMass: 1600, Load: 1275, Balance: 0.45, MovingMass: 6000, Travel: 44, Speed: 2.5,
		Efficiency: 0.85, Idle: 150}
	cfg.Energy = &lift
	r, err := sim.Run(cfg, []sim.Passenger{{ID: 0, Arrive: 0, From: 0, To: 12}})
	if err != nil {
		t.Fatal(err)
	}
	// one run up with one passenger aboard
	want := lift.Run(75, cfg.Floors[12].Level, true)
	near(t, r.Cars[0].Energy, want, 1e-6)
	near(t, r.Summarise(0, 0).Energy, want, 1e-6)
	plain, _ := sim.Run(group(1), []sim.Passenger{{ID: 0, Arrive: 0, From: 0, To: 12}})
	if plain.Cars[0].Energy != 0 {
		t.Fatal("energy costed unasked")
	}
}
