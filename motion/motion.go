// Package motion works out how a lift car moves between two stops under a drive that
// limits its speed, acceleration and jerk.
//
// A rest to rest run is an S curve of up to seven phases: jerk up to full acceleration,
// hold it, jerk down to the top speed, cruise, and the same three in reverse to stop. A
// short run never reaches the rated speed, and a very short one never reaches the full
// acceleration either; Plan finds which and returns the phases.
package motion

import (
	"errors"
	"fmt"
	"math"
)

// Drive is what the lift's drive allows: rated speed in m/s, acceleration in m/s2 and
// jerk in m/s3. Deceleration is taken equal to acceleration, as most controllers set it.
type Drive struct {
	Speed, Accel, Jerk float64
}

// Check reports a drive that cannot move a car.
func (d Drive) Check() error {
	switch {
	case !(d.Speed > 0) || math.IsInf(d.Speed, 0):
		return fmt.Errorf("rated speed %v m/s must be more than zero", d.Speed)
	case !(d.Accel > 0) || math.IsInf(d.Accel, 0):
		return fmt.Errorf("acceleration %v m/s2 must be more than zero", d.Accel)
	case !(d.Jerk > 0) || math.IsInf(d.Jerk, 0):
		return fmt.Errorf("jerk %v m/s3 must be more than zero", d.Jerk)
	}
	return nil
}

// rampTime is how long the car takes to reach speed vp from rest, and the peak
// acceleration on the way.
func (d Drive) rampTime(vp float64) (t, ap float64) {
	if vp >= d.Accel*d.Accel/d.Jerk {
		return vp/d.Accel + d.Accel/d.Jerk, d.Accel
	}
	return 2 * math.Sqrt(vp/d.Jerk), math.Sqrt(d.Jerk * vp)
}

// FullSpeedDistance is the shortest run on which the car reaches its rated speed.
func (d Drive) FullSpeedDistance() float64 {
	t, _ := d.rampTime(d.Speed)
	return d.Speed * t
}

// Plan is one rest to rest run.
type Plan struct {
	Distance float64 // m
	Peak     float64 // highest speed reached, m/s
	PeakAcc  float64 // highest acceleration reached, m/s2
	// Phase durations in seconds: jerk, hold acceleration, jerk, cruise. The stop is the
	// mirror of the start.
	Jerk, Hold, Cruise float64
	Total              float64
}

// ErrDrive is returned for a drive that cannot move.
var ErrDrive = errors.New("the drive cannot move the car")

// Run plans a run of the given distance, which may be negative for a run down.
func (d Drive) Run(dist float64) (Plan, error) {
	if err := d.Check(); err != nil {
		return Plan{}, fmt.Errorf("%w: %v", ErrDrive, err)
	}
	if math.IsNaN(dist) || math.IsInf(dist, 0) {
		return Plan{}, fmt.Errorf("distance %v is not a number of metres", dist)
	}
	dist = math.Abs(dist)
	p := Plan{Distance: dist}
	if dist == 0 {
		return p, nil
	}
	if full := d.FullSpeedDistance(); dist >= full {
		p.Peak = d.Speed
		p.Cruise = (dist - full) / d.Speed
	} else {
		p.Peak = d.peakFor(dist)
	}
	ramp, ap := d.rampTime(p.Peak)
	p.PeakAcc = ap
	p.Jerk = ap / d.Jerk
	p.Hold = math.Max(0, ramp-2*p.Jerk)
	p.Total = 2*ramp + p.Cruise
	return p, nil
}

// peakFor is the top speed on a run too short to reach the rated speed: the speed whose
// ramp up and down together cover the distance.
func (d Drive) peakFor(dist float64) float64 {
	a, j := d.Accel, d.Jerk
	// with the full acceleration reached: vp^2/a + vp a/j = dist
	k := a / j
	vp := (-k + math.Sqrt(k*k+4*dist/a)) * a / 2
	if vp >= a*a/j {
		return vp
	}
	// jerk alone: dist = 2 vp^1.5 / sqrt(j)
	return math.Pow(dist*math.Sqrt(j)/2, 2.0/3.0)
}

// Time is the duration of a rest to rest run of the given distance. It panics on a drive
// that cannot move, since every drive is checked when it is read.
func (d Drive) Time(dist float64) float64 {
	p, err := d.Run(dist)
	if err != nil {
		panic(err)
	}
	return p.Total
}
