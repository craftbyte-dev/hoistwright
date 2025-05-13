// Package ropes works out the safety factor a lift's suspension ropes need and the one
// they have, as EN 81-50 sets it out.
//
// A rope bent over sheaves tires: the smaller the sheave against the rope and the more
// bends it makes, the sooner its wires break. EN 81-50 turns the sheave ratio Dt/dr and
// the bends, counted as an equivalent number of pulleys, into the safety factor the ropes
// must have, and never less than 12 for three ropes or more, 16 for two.
package ropes

import (
	"errors"
	"fmt"
	"math"
	"sort"

	"github.com/craftbyte-dev/hoistwright/traction"
)

// G is standard gravity, m/s2.
const G = 9.80665

// undercutTable is the equivalent number of pulleys a U groove of each undercut angle
// counts as, and veeTable that of a V groove of each included angle, after EN 81-50.
var (
	undercutTable = [][2]float64{{0, 1.0}, {75, 2.5}, {80, 3.0}, {85, 3.8}, {90, 5.0}, {95, 6.7}, {100, 10.0}, {105, 15.2}}
	veeTable      = [][2]float64{{35, 18.5}, {36, 15.2}, {38, 10.5}, {40, 7.1}, {42, 5.6}, {45, 4.0}}
)

// interpolate reads a table at x, holding its ends outside it.
func interpolate(table [][2]float64, x float64) float64 {
	if x <= table[0][0] {
		return table[0][1]
	}
	last := table[len(table)-1]
	if x >= last[0] {
		return last[1]
	}
	i := sort.Search(len(table), func(i int) bool { return table[i][0] >= x })
	lo, hi := table[i-1], table[i]
	return lo[1] + (hi[1]-lo[1])*(x-lo[0])/(hi[0]-lo[0])
}

// GrooveEquivalent is the equivalent number of pulleys of the traction sheave's groove. An
// undercut groove between none and 75 degrees counts as the 75 degree one.
func GrooveEquivalent(g traction.Groove) float64 {
	if g.Kind == traction.V {
		return interpolate(veeTable, g.Angle)
	}
	if g.Undercut == 0 {
		return 1
	}
	return interpolate(undercutTable, math.Max(75, g.Undercut))
}

// PulleyEquivalent is the equivalent number of pulleys of the deflector and diverter
// pulleys: (Dt/Dp)^4 (simple + 4 reverse), a reverse bend tiring the rope four times as
// fast as a simple one.
func PulleyEquivalent(sheave, pulley float64, simple, reverse int) float64 {
	if simple+reverse == 0 || pulley <= 0 {
		return 0
	}
	return math.Pow(sheave/pulley, 4) * float64(simple+4*reverse)
}

// Required is the safety factor EN 81-50 asks for a sheave ratio and equivalent number of
// pulleys: 10 ^ (2.6834 - log(695.85e6 N / (Dt/dr)^8.567) / log(77.09 (Dt/dr)^-2.894)).
func Required(ratio, equivalent float64) float64 {
	num := math.Log10(695.85e6 * equivalent / math.Pow(ratio, 8.567))
	den := math.Log10(77.09 * math.Pow(ratio, -2.894))
	return math.Pow(10, 2.6834-num/den)
}

// Least is the smallest safety factor allowed whatever the formula gives: 16 for two
// ropes, 12 for more.
func Least(ropes int) float64 {
	if ropes <= 2 {
		return 16
	}
	return 12
}

// Suspension is what the check needs of a lift's roping.
type Suspension struct {
	CarMass, Load  float64 // kg
	Roping         int
	Ropes          int
	Diameter       float64 // m
	RopeMass       float64 // kg a metre of each rope
	BreakingLoad   float64 // N of each rope
	Travel         float64 // m
	Cable          float64 // kg a metre
	Sheave         float64 // m
	Groove         traction.Groove
	SimplePulleys  int
	ReversePulleys int
	PulleyDiameter float64 // m
}

// Result is the safety factor check.
type Result struct {
	Ratio      float64 // Dt/dr
	Equivalent float64 // N equiv, groove and pulleys together
	Formula    float64 // the factor the formula asks
	Least      float64 // the floor for the rope count
	Required   float64 // the greater of the two
	Tension    float64 // N in the most loaded rope, the full car at the bottom landing
	Actual     float64 // breaking load over that tension
	RatioOK    bool    // Dt/dr is at least 40
	OK         bool
}

// Check reports a suspension that cannot be worked out.
func (s Suspension) Check() error {
	for _, f := range []struct {
		name string
		v    float64
	}{{"car mass", s.CarMass}, {"rated load", s.Load}, {"rope diameter", s.Diameter}, {"rope mass", s.RopeMass},
		{"breaking load", s.BreakingLoad}, {"travel", s.Travel}, {"sheave", s.Sheave}} {
		if !(f.v > 0) || math.IsInf(f.v, 0) {
			return fmt.Errorf("the %s must be more than zero, not %v", f.name, f.v)
		}
	}
	if s.Roping != 1 && s.Roping != 2 {
		return fmt.Errorf("roping of %d to one: give 1 or 2", s.Roping)
	}
	if s.Ropes < 2 || s.Ropes > 12 {
		return fmt.Errorf("%d ropes: a traction lift has 2 to 12", s.Ropes)
	}
	if s.Cable < 0 {
		return errors.New("the cable mass must be zero or more")
	}
	return s.Groove.Check()
}

// Tension is the force in one rope with the full car at the bottom landing: the car and its
// load shared over the falls, with the whole travel of rope above it and half the cable
// below. Any compensating chain then hangs almost all on the counterweight side.
func (s Suspension) Tension() float64 {
	r := float64(s.Roping)
	hung := (s.CarMass + s.Load + s.Cable*s.Travel/2) * G / r
	rope := float64(s.Ropes) * s.RopeMass * s.Travel * G
	return (hung + rope) / float64(s.Ropes)
}

// Factor works out the safety factor the ropes need and the one they have.
func Factor(s Suspension) (Result, error) {
	if err := s.Check(); err != nil {
		return Result{}, err
	}
	r := Result{Ratio: s.Sheave / s.Diameter}
	r.Equivalent = GrooveEquivalent(s.Groove) + PulleyEquivalent(s.Sheave, s.PulleyDiameter, s.SimplePulleys, s.ReversePulleys)
	r.Formula = Required(r.Ratio, r.Equivalent)
	r.Least = Least(s.Ropes)
	r.Required = math.Max(r.Formula, r.Least)
	r.Tension = s.Tension()
	r.Actual = s.BreakingLoad / r.Tension
	r.RatioOK = r.Ratio >= 40-1e-9
	r.OK = r.RatioOK && r.Actual >= r.Required-1e-9
	return r, nil
}

// FewestRopes is the least number of the same ropes that gives the factor needed, or zero
// when even twelve do not.
func FewestRopes(s Suspension) (int, error) {
	if err := s.Check(); err != nil {
		return 0, err
	}
	for n := 2; n <= 12; n++ {
		s.Ropes = n
		r, err := Factor(s)
		if err != nil {
			return 0, err
		}
		if r.Actual >= r.Required-1e-9 {
			return n, nil
		}
	}
	return 0, nil
}
