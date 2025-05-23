// Package safety works out the overspeed and end of travel protection EN 81-20 asks of a
// lift for its rated speed: the kind of safety gear, the window the overspeed governor
// must trip in, and the kind and stroke of the buffers.
package safety

import (
	"fmt"
	"math"
)

// G is standard gravity, m/s2.
const G = 9.80665

// GearKind is how a safety gear grips the guide rails.
type GearKind int

const (
	// Instantaneous gear bites at once; it is allowed only on slow lifts.
	Instantaneous GearKind = iota
	// Progressive gear slides to a stop under a limited force.
	Progressive
)

func (k GearKind) String() string {
	if k == Progressive {
		return "progressive"
	}
	return "instantaneous"
}

// InstantaneousLimit is the fastest rated speed instantaneous safety gear may serve, m/s.
const InstantaneousLimit = 0.63

// Gear is the kind of safety gear a rated speed needs.
func Gear(speed float64) GearKind {
	if speed <= InstantaneousLimit+1e-9 {
		return Instantaneous
	}
	return Progressive
}

// Trip is the window the overspeed governor must trip in, m/s: at least 115 percent of
// rated speed, and no faster than the limit for the safety gear. A roller gear that holds
// its rollers captive may trip a little later than other instantaneous gear.
func Trip(speed float64, captiveRoller bool) (lo, hi float64) {
	lo = 1.15 * speed
	switch {
	case Gear(speed) == Instantaneous && captiveRoller:
		hi = 1.0
	case Gear(speed) == Instantaneous:
		hi = 0.8
	case speed <= 1.0:
		hi = 1.5
	default:
		hi = 1.25*speed + 0.25/speed
	}
	return lo, hi
}

// BufferKind is how a buffer takes up the car.
type BufferKind int

const (
	// Linear buffers store the energy in springs or polyurethane, up to 1 m/s.
	Linear BufferKind = iota
	// NonLinear buffers store it in polyurethane shaped to stiffen, up to 1.6 m/s.
	NonLinear
	// Dissipation buffers push oil through orifices, at any speed.
	Dissipation
)

var bufferNames = map[BufferKind]string{Linear: "energy accumulation, linear", NonLinear: "energy accumulation, non linear",
	Dissipation: "energy dissipation, oil"}

func (k BufferKind) String() string { return bufferNames[k] }

// Buffer is the simplest kind of buffer a rated speed allows.
func Buffer(speed float64) BufferKind {
	switch {
	case speed <= 1.0+1e-9:
		return Linear
	case speed <= 1.6+1e-9:
		return NonLinear
	}
	return Dissipation
}

// GravityStop is the distance a car striking at 115 percent of rated speed needs to stop
// at a steady 1 g: (1.15 v)^2 / 2 g, about 0.0674 v^2.
func GravityStop(speed float64) float64 { return math.Pow(1.15*speed, 2) / (2 * G) }

// Stroke is the least stroke a buffer of the given kind needs at a rated speed, m. A
// linear buffer, whose force grows as it is pressed, needs twice the gravity stopping
// distance and never less than 65 mm; the others need the gravity stopping distance.
func Stroke(kind BufferKind, speed float64) float64 {
	if kind == Linear {
		return math.Max(2*GravityStop(speed), 0.065)
	}
	return GravityStop(speed)
}

// Allowed says whether a buffer kind may serve a rated speed.
func Allowed(kind BufferKind, speed float64) bool {
	switch kind {
	case Linear:
		return speed <= 1.0+1e-9
	case NonLinear:
		return speed <= 1.6+1e-9
	}
	return true
}

// Protection is what a lift of a rated speed needs.
type Protection struct {
	Speed            float64
	Gear             GearKind
	TripMin, TripMax float64
	Buffer           BufferKind
	Stroke           float64
	// Deceleration is the average deceleration on the buffer at that stroke, in g.
	Deceleration float64
}

// For works out a lift's protection, with the buffer kind given or the simplest allowed.
func For(speed float64, buffer *BufferKind, captiveRoller bool) (Protection, error) {
	if !(speed > 0) || speed > 20 {
		return Protection{}, fmt.Errorf("a rated speed of %v m/s", speed)
	}
	p := Protection{Speed: speed, Gear: Gear(speed), Buffer: Buffer(speed)}
	p.TripMin, p.TripMax = Trip(speed, captiveRoller)
	if buffer != nil {
		if !Allowed(*buffer, speed) {
			return Protection{}, fmt.Errorf("%s buffers do not serve %v m/s", *buffer, speed)
		}
		p.Buffer = *buffer
	}
	p.Stroke = Stroke(p.Buffer, speed)
	p.Deceleration = math.Pow(1.15*speed, 2) / (2 * p.Stroke) / G
	return p, nil
}
