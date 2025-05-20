package energy_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/energy"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v (within %v)", got, want, tol)
	}
}

var office = energy.Lift{
	CarMass: 1600, Load: 1275, Balance: 0.45, MovingMass: 6100, Travel: 47.6, Speed: 2.5, Efficiency: 0.85,
	Regenerative: true, Idle: 150,
}

func TestARunAgainstTheCounterweight(t *testing.T) {
	plain := office
	plain.Regenerative = false
	// the full car up outweighs the counterweight by 55 percent of the load
	up := plain.Run(1275, 10, true)
	cw := 1600 + 0.45*1275
	work := 0.55*1275*energy.G*10 + energy.Friction*(1600+1275+cw)*energy.G*10
	near(t, up, (0.5*6100*2.5*2.5+work)/0.85, 1e-6)
	// the empty car up is pulled by the counterweight: without regeneration it costs only
	// the start
	near(t, plain.Run(0, 10, true), 0.5*6100*2.5*2.5/0.85, 1e-6)
}

func TestRegenerationGivesEnergyBack(t *testing.T) {
	plain := office
	plain.Regenerative = false
	if office.Cycle() >= plain.Cycle() {
		t.Fatalf("a regenerative cycle %v against %v", office.Cycle(), plain.Cycle())
	}
	// the empty car going up overhauls: a regenerative drive returns energy
	if office.Run(0, 47.6, true) >= 0 {
		t.Fatal("no energy back from an overhauling run")
	}
	if office.Specific() >= plain.Specific() {
		t.Fatal("regeneration did not lower the specific energy")
	}
}

func TestClasses(t *testing.T) {
	cases := []struct {
		v      float64
		bounds []float64
		want   string
	}{
		{0.5, energy.RunningBounds, "A"}, {0.72, energy.RunningBounds, "A"}, {1.0, energy.RunningBounds, "B"},
		{2.0, energy.RunningBounds, "D"}, {6, energy.RunningBounds, "G"},
		{40, energy.IdleBounds, "A"}, {150, energy.IdleBounds, "C"}, {2000, energy.IdleBounds, "G"},
	}
	for _, c := range cases {
		if got := energy.Class(c.v, c.bounds); got != c.want {
			t.Errorf("%v: %s, want %s", c.v, got, c.want)
		}
	}
	// a modern regenerative office lift grades in the top three running classes
	if c := energy.Class(office.Specific(), energy.RunningBounds); c > "C" {
		t.Fatalf("class %s at %v mWh/kg m", c, office.Specific())
	}
}

func TestADayInEachCategory(t *testing.T) {
	prev := 0.0
	for _, c := range energy.Categories {
		d, err := office.Daily(c)
		if err != nil {
			t.Fatal(err)
		}
		if d.Total <= prev {
			t.Fatalf("category %d uses %v, no more than %v", c.Number, d.Total, prev)
		}
		prev = d.Total
		near(t, d.Running, c.Trips*d.Trip, 1e-6)
		near(t, d.Standing, 150*(24-c.Hours)*3600, 1e-6)
		near(t, d.Total, d.Running+d.Standing, 1e-6)
		if c.About == "" {
			t.Fatal("a category without a description")
		}
	}
	// a busy office lift uses a few kilowatt hours a day
	d, _ := office.Daily(energy.Categories[3])
	if kwh := d.Total / 3.6e6; kwh < 2 || kwh > 30 {
		t.Fatalf("%v kWh a day", kwh)
	}
	if c, err := energy.CategoryNumber(4); err != nil || c.Trips != 750 {
		t.Fatalf("%+v %v", c, err)
	}
	for _, n := range []int{0, 7} {
		if _, err := energy.CategoryNumber(n); err == nil {
			t.Fatalf("category %d", n)
		}
	}
}

func TestEnergyRefusals(t *testing.T) {
	cases := []struct {
		change func(*energy.Lift)
		want   string
	}{
		{func(l *energy.Lift) { l.MovingMass = 0 }, "moving mass"},
		{func(l *energy.Lift) { l.Balance = 0.2 }, "balance of 0.2"},
		{func(l *energy.Lift) { l.Efficiency = 0 }, "efficiency of 0"},
		{func(l *energy.Lift) { l.Idle = -5 }, "idle power of -5"},
	}
	for _, c := range cases {
		l := office
		c.change(&l)
		_, err := l.Daily(energy.Categories[0])
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("got %v, want %q", err, c.want)
		}
	}
}
