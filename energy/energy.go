// Package energy estimates the energy a traction lift uses and grades it on the scales
// ISO 25745-2 sets out.
//
// The running energy is worked out from the machine: the work done against the out of
// balance load, the friction of guides and ropes, and the kinetic energy given to the
// moving masses at every start, all through the drive's efficiency. A regenerative drive
// returns the energy of an overhauling load and of each stop to the supply; any other
// burns it in a resistor. The figures are an estimate for design; ISO 25745-1 measures
// the real lift.
package energy

import (
	"fmt"
	"math"
)

// G is standard gravity, m/s2.
const G = 9.80665

// Friction is the share of the moving weight the guides and ropes resist with.
const Friction = 0.015

// Lift is what the estimate needs.
type Lift struct {
	CarMass, Load float64 // kg
	Balance       float64
	MovingMass    float64 // kg of everything accelerated, turning parts included
	Travel        float64 // m
	Speed         float64 // m/s
	Efficiency    float64 // 0 to 1
	Regenerative  bool
	Idle          float64 // W drawn standing with the car lit and the controller on
}

// Check reports a lift that cannot be estimated.
func (l Lift) Check() error {
	for _, f := range []struct {
		name string
		v    float64
	}{{"car mass", l.CarMass}, {"rated load", l.Load}, {"moving mass", l.MovingMass}, {"travel", l.Travel},
		{"rated speed", l.Speed}} {
		if !(f.v > 0) || math.IsInf(f.v, 0) {
			return fmt.Errorf("the %s must be more than zero, not %v", f.name, f.v)
		}
	}
	switch {
	case !(l.Balance >= 0.3) || l.Balance > 0.6:
		return fmt.Errorf("a balance of %v is outside 0.3 to 0.6", l.Balance)
	case !(l.Efficiency > 0) || l.Efficiency > 1:
		return fmt.Errorf("an efficiency of %v is not a share between 0 and 1", l.Efficiency)
	case l.Idle < 0 || math.IsNaN(l.Idle):
		return fmt.Errorf("an idle power of %v W", l.Idle)
	}
	return nil
}

// Run is the energy, J, taken from the supply for one run of the given length carrying the
// given load, up or down. It is negative when a regenerative drive gives back more than
// it takes.
func (l Lift) Run(load, distance float64, up bool) float64 {
	cw := l.CarMass + l.Balance*l.Load
	heavier := (l.CarMass + load) - cw // the car side outweighs the counterweight by this
	work := heavier * G * distance
	if !up {
		work = -work
	}
	work += Friction * (l.CarMass + load + cw) * G * distance
	kinetic := 0.5 * l.MovingMass * l.Speed * l.Speed
	e := kinetic / l.Efficiency // to start
	if work >= 0 {
		e += work / l.Efficiency
	} else if l.Regenerative {
		e += work * l.Efficiency
	}
	if l.Regenerative {
		e -= kinetic * l.Efficiency // the stop gives it back
	}
	return e
}

// Cycle is the ISO 25745-2 reference cycle: the empty car run the whole travel up and
// back down, J.
func (l Lift) Cycle() float64 {
	return l.Run(0, l.Travel, true) + l.Run(0, l.Travel, false)
}

// Specific is the running energy of the reference cycle for each kilogram of rated load
// and metre run, in mWh/(kg m), the figure the running classes grade.
func (l Lift) Specific() float64 {
	return l.Cycle() / 3.6 / (l.Load * 2 * l.Travel)
}

// RunningBounds are the upper limits of the running energy classes A to F, mWh/(kg m);
// past the last is G.
var RunningBounds = []float64{0.72, 1.08, 1.62, 2.43, 3.65, 5.47}

// IdleBounds are the upper limits of the idle power classes A to F, W.
var IdleBounds = []float64{50, 100, 200, 400, 800, 1600}

// Class grades a figure against class bounds: A for the first bound, G past the last.
func Class(v float64, bounds []float64) string {
	for i, b := range bounds {
		if v <= b+1e-12 {
			return string(rune('A' + i))
		}
	}
	return string(rune('A' + len(bounds)))
}

// Category is an ISO 25745-2 usage category: how many trips a day and how long running.
type Category struct {
	Number int
	Trips  float64
	Hours  float64
	About  string
}

// Categories are the six usage categories.
var Categories = []Category{
	{1, 50, 0.2, "very low: a small residential building"},
	{2, 125, 0.5, "low: a residential building of up to 20 flats"},
	{3, 300, 1.5, "medium: a residential building of up to 50 flats, a small office"},
	{4, 750, 3, "high: a medium office, a hotel"},
	{5, 1500, 6, "very high: a large office, a hospital"},
	{6, 2500, 12, "extremely high: a tall office tower"},
}

// CategoryNumber finds a usage category.
func CategoryNumber(n int) (Category, error) {
	if n < 1 || n > len(Categories) {
		return Category{}, fmt.Errorf("usage category %d is not 1 to %d", n, len(Categories))
	}
	return Categories[n-1], nil
}

// Average describes the typical trip: a share of the rated load, over a share of the
// travel, half up and half down.
const (
	AverageLoad     = 0.25
	AverageDistance = 0.49
)

// Day is a day's energy.
type Day struct {
	Category Category
	Trip     float64 // J for the average trip
	Running  float64 // J a day running
	Standing float64 // J a day standing idle
	Total    float64 // J
}

// Daily estimates a day's energy in a usage category.
func (l Lift) Daily(c Category) (Day, error) {
	if err := l.Check(); err != nil {
		return Day{}, err
	}
	s := AverageDistance * l.Travel
	load := AverageLoad * l.Load
	trip := (l.Run(load, s, true) + l.Run(load, s, false)) / 2
	d := Day{Category: c, Trip: trip, Running: c.Trips * trip, Standing: l.Idle * (24 - c.Hours) * 3600}
	d.Total = d.Running + d.Standing
	return d, nil
}
