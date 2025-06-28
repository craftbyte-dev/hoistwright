// Package properties_test checks what must hold for any building, drawing hundreds of
// random ones. Each check is first shown to catch a planted fault, so a check that can
// never fail does not pass for one that holds.
package properties_test

import (
	"fmt"
	"math"
	"math/rand"
	"testing"

	"github.com/craftbyte-dev/hoistwright/criteria"
	"github.com/craftbyte-dev/hoistwright/design"
	"github.com/craftbyte-dev/hoistwright/door"
	"github.com/craftbyte-dev/hoistwright/motion"
	"github.com/craftbyte-dev/hoistwright/rtt"
	"github.com/craftbyte-dev/hoistwright/sim"
)

func randomZone(rng *rand.Rand) rtt.Zone {
	n := 2 + rng.Intn(38)
	z := make(rtt.Zone, n)
	level := 3 + 3*rng.Float64()
	for i := range z {
		z[i] = rtt.Floor{Level: level, Population: float64(rng.Intn(150))}
		level += 2.8 + 2.2*rng.Float64()
	}
	z[rng.Intn(n)].Population += 10
	return z
}

func randomLift(rng *rand.Rand) rtt.Lift {
	return rtt.Lift{
		Drive:      motion.Drive{Speed: 0.5 + 6*rng.Float64(), Accel: 0.5 + rng.Float64(), Jerk: 0.8 + 1.5*rng.Float64()},
		DoorOpen:   1 + 2*rng.Float64(),
		DoorClose:  1.5 + 2*rng.Float64(),
		StartDelay: rng.Float64(),
		Transfer:   0.8 + 0.8*rng.Float64(),
	}
}

// checkRTT is what any up peak result must satisfy.
func checkRTT(r rtt.Result, z rtt.Zone, p float64) error {
	occupied := 0
	for _, f := range z {
		if f.Population > 0 {
			occupied++
		}
	}
	switch {
	case r.Stops < 0 || r.Stops > math.Min(float64(occupied), p)+1e-9:
		return fmt.Errorf("%v stops with %v passengers over %d occupied floors", r.Stops, p, occupied)
	case r.Reversal > float64(len(z))+1e-9 || r.Height > z[len(z)-1].Level+1e-9:
		return fmt.Errorf("reversal %v at %v m above the top", r.Reversal, r.Height)
	case !(r.RTT > 0) || math.IsInf(r.RTT, 0):
		return fmt.Errorf("a round trip of %v", r.RTT)
	case math.Abs(r.Interval*float64(r.Cars)-r.RTT) > 1e-9:
		return fmt.Errorf("interval %v for %d cars and a trip of %v", r.Interval, r.Cars, r.RTT)
	}
	return nil
}

func TestTheRTTCheckCatchesAPlantedFault(t *testing.T) {
	z := rtt.Even(10, 4, 3.5, 50)
	r, _ := rtt.UpPeak(randomLift(rand.New(rand.NewSource(1))), z, 8, 3)
	if err := checkRTT(r, z, 8); err != nil {
		t.Fatal(err)
	}
	bad := r
	bad.Stops = 9
	if checkRTT(bad, z, 8) == nil {
		t.Fatal("more stops than passengers passed")
	}
	bad = r
	bad.Height = 99
	if checkRTT(bad, z, 8) == nil {
		t.Fatal("a reversal above the top passed")
	}
}

func TestRoundTripsOfRandomBuildings(t *testing.T) {
	rng := rand.New(rand.NewSource(2025))
	for k := 0; k < 400; k++ {
		z, l := randomZone(rng), randomLift(rng)
		p := 1 + 19*rng.Float64()
		cars := 1 + rng.Intn(8)
		r, err := rtt.UpPeak(l, z, p, cars)
		if err != nil {
			t.Fatal(err)
		}
		if err := checkRTT(r, z, p); err != nil {
			t.Fatalf("case %d: %v", k, err)
		}
		// more passengers never mean fewer stops or a lower reversal
		more, _ := rtt.UpPeak(l, z, p+2, cars)
		if more.Stops < r.Stops-1e-9 || more.Height < r.Height-1e-9 || more.RTT < r.RTT {
			t.Fatalf("case %d: %v passengers %+v, %v passengers %+v", k, p, r, p+2, more)
		}
	}
}

func TestFlightsOfRandomDrives(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for k := 0; k < 300; k++ {
		d := randomLift(rng).Drive
		a, b := 0.1+60*rng.Float64(), 0.1+60*rng.Float64()
		if a > b {
			a, b = b, a
		}
		if d.Time(a) > d.Time(b)+1e-12 {
			t.Fatalf("%+v: %v m takes longer than %v m", d, a, b)
		}
		p, _ := d.Run(b)
		if math.Abs(p.At(p.Total/2).Pos-b/2) > 1e-6 || p.Peak > d.Speed+1e-9 {
			t.Fatalf("%+v over %v m: %+v", d, b, p)
		}
	}
}

// checkSim is what any finished simulation must satisfy.
func checkSim(r sim.Result, capacity int) error {
	for _, p := range r.Passengers {
		if p.Alight < 0 {
			return fmt.Errorf("passenger %d never arrived", p.ID)
		}
		if p.Board < p.Arrive-1e-9 || p.Entered < p.Board || p.Alight <= p.Entered {
			return fmt.Errorf("passenger %d out of order: %+v", p.ID, p)
		}
	}
	for _, p := range r.Passengers {
		aboard := 0
		for _, q := range r.Passengers {
			if q.Car == p.Car && q.Entered <= p.Entered && p.Entered < q.Alight {
				aboard++
			}
		}
		if aboard > capacity {
			return fmt.Errorf("%d aboard a car for %d", aboard, capacity)
		}
	}
	return nil
}

func TestTheSimulationCheckCatchesAPlantedFault(t *testing.T) {
	r := sim.Result{Passengers: []sim.Passenger{{ID: 0, Arrive: 5, Board: 4, Alight: 9}}}
	if checkSim(r, 10) == nil {
		t.Fatal("boarding before arriving passed")
	}
	full := sim.Result{Passengers: []sim.Passenger{{ID: 0, Board: 1, Entered: 1, Alight: 9}, {ID: 1, Board: 2, Entered: 2, Alight: 9}}}
	if checkSim(full, 1) == nil {
		t.Fatal("two in a car for one passed")
	}
}

func TestSimulationsOfRandomGroups(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	controls := []sim.Control{sim.ETA, sim.Nearest, sim.Destination}
	for k := 0; k < 24; k++ {
		n := 3 + rng.Intn(12)
		floors := []sim.Floor{{Name: "G", Level: 0, Entrance: 1}}
		for i := 1; i < n; i++ {
			floors = append(floors, sim.Floor{Name: fmt.Sprint(i), Level: 3.5 * float64(i), Population: float64(20 + rng.Intn(80))})
		}
		l := randomLift(rng)
		cfg := sim.Config{Floors: floors, Cars: 1 + rng.Intn(4), Control: controls[k%3],
			Car: sim.Car{Capacity: 4 + rng.Intn(14), Drive: l.Drive, DoorOpen: l.DoorOpen, DoorClose: l.DoorClose,
				StartDelay: l.StartDelay, Transfer: l.Transfer}}
		tpl := sim.Template{Name: "random", Periods: []sim.Period{{Minutes: 10, Rate: 2 + 8*rng.Float64(),
			Mix: sim.Mix{Incoming: rng.Float64(), Outgoing: rng.Float64(), Interfloor: rng.Float64()}}}}
		ps, err := sim.Generate(floors, tpl, int64(k))
		if err != nil {
			t.Fatal(err)
		}
		r, err := sim.Run(cfg, ps)
		if err != nil {
			t.Fatal(err)
		}
		if err := checkSim(r, cfg.Car.Capacity); err != nil {
			t.Fatalf("case %d (%v, %d cars of %d): %v", k, cfg.Control, cfg.Cars, cfg.Car.Capacity, err)
		}
	}
}

func TestEveryBestDesignMeetsTheCriteria(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	office, _ := criteria.ForUse("office")
	for k := 0; k < 30; k++ {
		z := rtt.Even(4+rng.Intn(16), 4.5, 3.4+rng.Float64(), float64(30+rng.Intn(70)))
		opts, err := design.Search(design.Brief{Door: door.Centre, StartDelay: 0.5}, z, office)
		if err != nil {
			t.Fatal(err)
		}
		best, ok := design.Best(opts)
		if !ok {
			continue
		}
		if best.Percent < office.Handling-1e-9 || best.Result.Interval > office.Interval+1e-9 || best.Load < office.MinLoad {
			t.Fatalf("case %d: %+v", k, best)
		}
		for _, o := range opts {
			if o.Met && (o.Cars < best.Cars || (o.Cars == best.Cars && o.Load < best.Load)) {
				t.Fatalf("case %d: %+v ranks after %+v", k, o, best)
			}
		}
	}
}
