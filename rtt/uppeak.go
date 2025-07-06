package rtt

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/hoistwright/motion"
)

// Lift is one car of a group as the round trip calculation sees it.
type Lift struct {
	Drive motion.Drive
	// Door times in seconds, and the delay between the doors locking and the car moving.
	DoorOpen, DoorClose, StartDelay float64
	// AdvanceOpening is how long before the car stops its doors begin to open, s.
	AdvanceOpening float64
	// Transfer is the time for one passenger to get in or out, in seconds.
	Transfer float64
}

// Check reports a lift whose times cannot be used.
func (l Lift) Check() error {
	if err := l.Drive.Check(); err != nil {
		return err
	}
	for _, f := range []struct {
		name string
		v    float64
	}{{"door opening time", l.DoorOpen}, {"door closing time", l.DoorClose},
		{"start delay", l.StartDelay}, {"passenger transfer time", l.Transfer},
		{"advance opening", l.AdvanceOpening}} {
		if !(f.v >= 0) || math.IsInf(f.v, 0) {
			return fmt.Errorf("%s %v s must be zero or more", f.name, f.v)
		}
	}
	if l.AdvanceOpening > l.DoorOpen {
		return fmt.Errorf("doors cannot begin to open %v s early when they take %v s to open", l.AdvanceOpening, l.DoorOpen)
	}
	return nil
}

// Result is a round trip calculation with the terms it was built from, so a report can
// show its working.
type Result struct {
	Floors      int     // floors served above the main entrance
	Passengers  float64 // P, average passengers a trip
	Stops       float64 // S
	Reversal    float64 // H, as a floor number
	Height      float64 // expected height of the reversal floor above the main entrance, m
	FloorTime   float64 // tv: time to pass one average floor at rated speed, s
	FlightOne   float64 // tf(1): flight time over one average floor, with the start delay
	Performance float64 // T: tf(1) plus door closing and opening, less any advance opening
	StopTime    float64 // ts: time lost to each stop, T - tv
	RTT         float64 // round trip time, s
	Speed       float64 // the car's rated speed, m/s
	Cars        int
	Interval    float64 // s between cars leaving the main entrance
	Handling    float64 // passengers carried in five minutes
}

// UpPeakEqual is the classical round trip time for n floors of equal population and
// equal height above the main entrance, p passengers a trip and the given number of cars:
// RTT = 2 H tv + (S + 1) ts + 2 P tp.
func UpPeakEqual(l Lift, n int, floorHeight, p float64, cars int) (Result, error) {
	if n < 1 {
		return Result{}, fmt.Errorf("a group must serve at least one floor above the main entrance")
	}
	if !(floorHeight > 0) || math.IsInf(floorHeight, 0) {
		return Result{}, fmt.Errorf("floor height %v m must be more than zero", floorHeight)
	}
	r := Result{
		Floors:     n,
		Passengers: p,
		Stops:      StopsEqual(n, p),
		Reversal:   ReversalEqual(n, p),
	}
	r.Height = r.Reversal * floorHeight
	return finish(l, r, floorHeight, cars)
}

// finish adds the times, interval and handling capacity to a result whose stops and
// reversal are known.
func finish(l Lift, r Result, floorHeight float64, cars int) (Result, error) {
	if err := l.Check(); err != nil {
		return Result{}, err
	}
	if err := checkLoad(r.Passengers); err != nil {
		return Result{}, err
	}
	if cars < 1 {
		return Result{}, fmt.Errorf("a group needs at least one car, not %d", cars)
	}
	v := l.Drive.Speed
	r.Cars = cars
	r.Speed = v
	r.FloorTime = floorHeight / v
	r.FlightOne = l.Drive.Time(floorHeight) + l.StartDelay
	r.Performance = r.FlightOne + l.DoorClose + l.DoorOpen - l.AdvanceOpening
	r.StopTime = r.Performance - r.FloorTime
	r.RTT = 2*r.Height/v + (r.Stops+1)*r.StopTime + 2*r.Passengers*l.Transfer
	r.Interval = r.RTT / float64(cars)
	if r.Interval > 0 {
		r.Handling = 300 * r.Passengers / r.Interval
	}
	return r, nil
}

// Percent is the handling capacity as a percentage of the population it serves.
func (r Result) Percent(population float64) float64 {
	if population <= 0 {
		return 0
	}
	return 100 * r.Handling / population
}
