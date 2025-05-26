// Package hoistway estimates the shaft a lift needs: the pit below the lowest landing,
// the headroom above the highest, and the plan the car and counterweight take.
//
// The figures add up the spaces EN 81-20 keeps clear, a refuge on the car roof and in the
// pit, the run by before the buffers, the buffer stroke and the jump of the car when the
// counterweight lands on its buffer, to typical sizes for the car's structure. They are
// for early planning; the maker's drawings govern.
package hoistway

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/hoistwright/safety"
)

// Typical sizes of the parts the clearances are added to, m.
const (
	RunBy          = 0.15 // between the car or counterweight and its buffer at the end landing
	RoofStructure  = 0.40 // from the car ceiling to the top of its crosshead and fittings
	UnderCar       = 0.25 // from the car floor to the lowest part of its sling and safety gear
	BufferBase     = 0.30 // the closed height of a buffer over its stroke
	RoofRefuge     = 1.00 // a crouching refuge on the car roof
	PitRefuge      = 0.50 // the free height kept under the car in the pit
	SideClearance  = 0.65 // across the shaft for side counterweight, guides and running room
	FrontClearance = 0.45 // front to back for the door sill and running room
	Divider        = 0.20 // between shafts in a common well
)

// Jump is how far the car rises past the top when the counterweight lands on its buffer at
// speed, m: 0.035 v^2.
func Jump(speed float64) float64 { return 0.035 * speed * speed }

// Shaft is the estimate for one lift.
type Shaft struct {
	Pit      float64 // below the lowest landing, m
	Headroom float64 // from the highest landing to the shaft ceiling, m
	Width    float64 // m
	Depth    float64 // m
	Stroke   float64 // m, the buffer stroke used
}

// Estimate works out a shaft for a car of the given inside size and height at a rated
// speed, with the buffer kind given or the simplest the speed allows.
func Estimate(speed, carWidth, carDepth, carHeight float64, buffer *safety.BufferKind) (Shaft, error) {
	for _, f := range []struct {
		name string
		v    float64
	}{{"car width", carWidth}, {"car depth", carDepth}, {"car height", carHeight}} {
		if !(f.v > 0) || f.v > 6 {
			return Shaft{}, fmt.Errorf("a %s of %v m", f.name, f.v)
		}
	}
	p, err := safety.For(speed, buffer, false)
	if err != nil {
		return Shaft{}, err
	}
	s := Shaft{Stroke: p.Stroke}
	s.Pit = RunBy + p.Stroke + BufferBase + PitRefuge + UnderCar
	// the counterweight's buffer stroke and run by let the car rise further at the top
	s.Headroom = carHeight + RoofStructure + RunBy + p.Stroke + Jump(speed) + RoofRefuge
	s.Width = carWidth + SideClearance
	s.Depth = carDepth + FrontClearance
	return s, nil
}

// Well is the plan of a group's shafts side by side in one well, m.
func Well(s Shaft, cars int) (width, depth float64) {
	if cars < 1 {
		return 0, 0
	}
	n := float64(cars)
	return n*s.Width + (n-1)*Divider, s.Depth
}

// Footprint is the floor area a group's well takes on every floor it passes, m2.
func Footprint(s Shaft, cars int) float64 {
	w, d := Well(s, cars)
	return math.Max(0, w*d)
}
