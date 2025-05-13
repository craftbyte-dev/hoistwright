package ropes_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/ropes"
	"github.com/craftbyte-dev/hoistwright/traction"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v (within %v)", got, want, tol)
	}
}

var office = ropes.Suspension{
	CarMass: 1600, Load: 1275, Roping: 2, Ropes: 6, Diameter: 0.010, RopeMass: 0.35, BreakingLoad: 52000,
	Travel: 43, Cable: 1.2, Sheave: 0.400,
	Groove: traction.Groove{Kind: traction.U, Undercut: 90, Angle: 30},
}

func TestTheFormula(t *testing.T) {
	// Dt/dr of 40 with five equivalent pulleys asks about 14.5
	near(t, ropes.Required(40, 5), 14.5, 0.1)
	// a larger sheave or fewer bends asks less
	if ropes.Required(50, 5) >= ropes.Required(40, 5) {
		t.Fatal("a larger sheave asks more")
	}
	if ropes.Required(40, 2.5) >= ropes.Required(40, 5) {
		t.Fatal("fewer bends ask more")
	}
	near(t, ropes.Least(2), 16, 0)
	near(t, ropes.Least(3), 12, 0)
	near(t, ropes.Least(8), 12, 0)
}

func TestEquivalentPulleys(t *testing.T) {
	cases := []struct {
		g    traction.Groove
		want float64
	}{
		{traction.Groove{Kind: traction.U}, 1},
		{traction.Groove{Kind: traction.U, Undercut: 90, Angle: 30}, 5.0},
		{traction.Groove{Kind: traction.U, Undercut: 97.5}, (6.7 + 10.0) / 2},
		{traction.Groove{Kind: traction.U, Undercut: 60}, 2.5},
		{traction.Groove{Kind: traction.U, Undercut: 106}, 15.2},
		{traction.Groove{Kind: traction.V, Angle: 40}, 7.1},
		{traction.Groove{Kind: traction.V, Angle: 30}, 18.5},
		{traction.Groove{Kind: traction.V, Angle: 50}, 4.0},
	}
	for _, c := range cases {
		near(t, ropes.GrooveEquivalent(c.g), c.want, 1e-12)
	}
	// a deflector the size of the sheave counts one; a reverse bend four
	near(t, ropes.PulleyEquivalent(0.4, 0.4, 1, 0), 1, 1e-12)
	near(t, ropes.PulleyEquivalent(0.4, 0.4, 0, 1), 4, 1e-12)
	near(t, ropes.PulleyEquivalent(0.4, 0.2, 1, 0), 16, 1e-12)
	near(t, ropes.PulleyEquivalent(0.4, 0.4, 0, 0), 0, 0)
	near(t, ropes.PulleyEquivalent(0.4, 0, 2, 0), 0, 0)
}

func TestAnOfficeSuspension(t *testing.T) {
	r, err := ropes.Factor(office)
	if err != nil {
		t.Fatal(err)
	}
	near(t, r.Ratio, 40, 1e-9)
	near(t, r.Equivalent, 5, 1e-12)
	near(t, r.Required, r.Formula, 0)
	g := ropes.G
	tension := ((1600+1275+1.2*43/2)*g/2 + 6*0.35*43*g) / 6
	near(t, r.Tension, tension, 1e-9)
	near(t, r.Actual, 52000/tension, 1e-9)
	if !r.OK || !r.RatioOK {
		t.Fatalf("%+v", r)
	}
}

func TestASmallSheaveFails(t *testing.T) {
	small := office
	small.Sheave = 0.32
	r, _ := ropes.Factor(small)
	if r.RatioOK || r.OK {
		t.Fatalf("Dt/dr of 32 passed: %+v", r)
	}
}

func TestTwoRopesNeedSixteen(t *testing.T) {
	two := office
	two.Ropes = 2
	two.Roping = 1
	two.CarMass, two.Load = 300, 300
	two.Sheave = 0.8 // a large sheave asks little of the formula
	r, err := ropes.Factor(two)
	if err != nil {
		t.Fatal(err)
	}
	near(t, r.Required, 16, 0)
}

func TestFewestRopes(t *testing.T) {
	n, err := ropes.FewestRopes(office)
	if err != nil {
		t.Fatal(err)
	}
	if n < 2 || n > 6 {
		t.Fatalf("%d ropes", n)
	}
	fewer := office
	fewer.Ropes = n
	if r, _ := ropes.Factor(fewer); r.Actual < r.Required {
		t.Fatalf("%d ropes fall short: %+v", n, r)
	}
	if n > 2 {
		fewer.Ropes = n - 1
		if r, _ := ropes.Factor(fewer); r.Actual >= r.Required {
			t.Fatalf("%d ropes would do", n-1)
		}
	}
	weak := office
	weak.BreakingLoad = 2000
	if n, _ := ropes.FewestRopes(weak); n != 0 {
		t.Fatalf("%d weak ropes found", n)
	}
	bad := office
	bad.Ropes = 0
	if _, err := ropes.FewestRopes(bad); err == nil {
		t.Fatal("a suspension of no ropes")
	}
}

func TestSuspensionRefusals(t *testing.T) {
	cases := []struct {
		change func(*ropes.Suspension)
		want   string
	}{
		{func(s *ropes.Suspension) { s.Diameter = 0 }, "rope diameter"},
		{func(s *ropes.Suspension) { s.BreakingLoad = math.NaN() }, "breaking load"},
		{func(s *ropes.Suspension) { s.Roping = 0 }, "roping of 0"},
		{func(s *ropes.Suspension) { s.Ropes = 20 }, "20 ropes"},
		{func(s *ropes.Suspension) { s.Cable = -1 }, "zero or more"},
		{func(s *ropes.Suspension) { s.Groove.Undercut = 130 }, "undercut of 130"},
	}
	for _, c := range cases {
		s := office
		c.change(&s)
		_, err := ropes.Factor(s)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("got %v, want %q", err, c.want)
		}
	}
}
