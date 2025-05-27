// Package escalator works out the capacity and size of escalators, after EN 115-1.
//
// An escalator carries a steady stream rather than batches, so it is sized by how many
// people an hour it moves: in theory one person on each step of a 600 mm unit, one and a
// half on 800 mm and two on 1000 mm, in practice markedly fewer, since people leave gaps
// and hesitate at the combs.
package escalator

import (
	"fmt"
	"math"
)

// StepDepth is the depth of a step, m.
const StepDepth = 0.4

// perStep is how many people stand on one step of each nominal width, mm.
var perStep = map[int]float64{600: 1, 800: 1.5, 1000: 2}

// practical is the most people an hour an escalator carries in use, by width and speed,
// after the table EN 115-1 gives.
var practical = map[int]map[float64]float64{
	600:  {0.5: 3600, 0.65: 4400, 0.75: 4900},
	800:  {0.5: 4800, 0.65: 5900, 0.75: 6600},
	1000: {0.5: 6000, 0.65: 7300, 0.75: 8200},
}

// Speeds are the rated speeds escalators are made in, m/s.
var Speeds = []float64{0.5, 0.65, 0.75}

// Escalator is one unit.
type Escalator struct {
	Width int     // nominal step width, mm: 600, 800 or 1000
	Speed float64 // m/s: 0.5, 0.65 or 0.75
	Rise  float64 // m
	Angle float64 // degrees: 30, or 35 for a low slow unit
	Flat  int     // flat steps at each end, 2 to 4
}

// Check reports an escalator that is not made, or is not allowed.
func (e Escalator) Check() error {
	if _, ok := perStep[e.Width]; !ok {
		return fmt.Errorf("a step %d mm wide: give 600, 800 or 1000", e.Width)
	}
	if _, ok := practical[e.Width][e.Speed]; !ok {
		return fmt.Errorf("a speed of %v m/s: give 0.5, 0.65 or 0.75", e.Speed)
	}
	if !(e.Rise > 0) || e.Rise > 30 {
		return fmt.Errorf("a rise of %v m", e.Rise)
	}
	switch e.Angle {
	case 30:
	case 35:
		// EN 115-1 allows the steeper unit only for low rises at the slowest speed
		if e.Rise > 6 || e.Speed > 0.5 {
			return fmt.Errorf("a 35 degree escalator may rise at most 6 m at 0.5 m/s, not %v m at %v m/s", e.Rise, e.Speed)
		}
	default:
		return fmt.Errorf("an angle of %v degrees: give 30 or 35", e.Angle)
	}
	if e.Flat < 2 || e.Flat > 4 {
		return fmt.Errorf("%d flat steps: give 2 to 4", e.Flat)
	}
	return nil
}

// Theoretical is the capacity if every step carried its full complement, persons an hour.
func (e Escalator) Theoretical() float64 {
	return e.Speed * 3600 * perStep[e.Width] / StepDepth
}

// Practical is the capacity in use, persons an hour.
func (e Escalator) Practical() float64 { return practical[e.Width][e.Speed] }

// Incline is the length of the sloping part, m.
func (e Escalator) Incline() float64 { return e.Rise / math.Sin(e.Angle*math.Pi/180) }

// Run is the length of the escalator in plan between its comb plates, m: the slope's run
// and the flat steps at each end.
func (e Escalator) Run() float64 {
	return e.Rise/math.Tan(e.Angle*math.Pi/180) + 2*float64(e.Flat)*StepDepth
}

// Ride is how long a standing passenger takes from comb to comb, s.
func (e Escalator) Ride() float64 {
	return (e.Incline() + 2*float64(e.Flat)*StepDepth) / e.Speed
}

// Needed is how many escalators carry a demand of persons in five minutes, in one
// direction, at their practical capacity.
func (e Escalator) Needed(demand5 float64) (int, error) {
	if err := e.Check(); err != nil {
		return 0, err
	}
	if !(demand5 >= 0) || math.IsInf(demand5, 0) {
		return 0, fmt.Errorf("a demand of %v persons", demand5)
	}
	perFive := e.Practical() / 12
	return int(math.Ceil(demand5/perFive - 1e-9)), nil
}
