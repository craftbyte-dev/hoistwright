package sim

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Control is how the group controller gives calls to cars.
type Control int

const (
	// ETA gives each call to the car estimated to reach it first, following each car's
	// sweep through the stops it already has.
	ETA Control = iota
	// Nearest gives each call to the car nearest to it, with a penalty for busy cars: the
	// way the simplest relay controllers worked.
	Nearest
)

var controlNames = map[Control]string{ETA: "eta", Nearest: "nearest"}

func (c Control) String() string { return controlNames[c] }

// ControlNamed reads a control by name.
func ControlNamed(name string) (Control, error) {
	for c, n := range controlNames {
		if strings.EqualFold(strings.TrimSpace(name), n) {
			return c, nil
		}
	}
	return 0, fmt.Errorf("no group control %q (eta, nearest)", name)
}

// cost is how bad a car is for a call at floor heading dir under the group's control.
func (e *engine) cost(c *carState, floor, dir int) float64 {
	full := 0.0
	if len(c.load) >= e.cfg.Car.Capacity {
		full = 1e6
	}
	if e.cfg.Control == Nearest {
		from := c.floor
		if c.phase == moving {
			from = c.target
		}
		cost := math.Abs(e.level(from)-e.level(floor)) / e.cfg.Car.Drive.Speed
		if c.phase != idle {
			cost += 10 * float64(len(c.load)+1)
		}
		return cost + full
	}
	return e.eta(c, floor, dir) + full
}

// stopTime is what each stop is reckoned to cost a car when estimating: the doors, and a
// couple of people in or out.
func (e *engine) stopTime() float64 {
	return e.cfg.Car.DoorOpen + e.cfg.Car.DoorClose + 2*e.cfg.Car.Transfer
}

// leg is the time to run between two floors, start delay included.
func (e *engine) leg(a, b int) float64 {
	if a == b {
		return 0
	}
	return e.cfg.Car.StartDelay + e.cfg.Car.Drive.Time(e.level(b)-e.level(a))
}

// eta estimates when a car could open its doors at floor heading dir, from where it is,
// what it is doing and the stops it already has.
func (e *engine) eta(c *carState, floor, dir int) float64 {
	if at, ok := e.stopShort(c, floor, dir); ok {
		return at
	}
	pos, t, d := c.floor, e.now, c.dir
	switch c.phase {
	case moving:
		pos, t = c.target, c.until+e.stopTime()
	case opening, transfer:
		t = c.until + e.cfg.Car.Transfer + e.cfg.Car.DoorClose
	case closing:
		t = c.until
	}
	var targets []int
	for f := range e.cfg.Floors {
		if c.carCalls[f] || e.upCall[f] == c.id || e.downCal[f] == c.id {
			targets = append(targets, f)
		}
	}
	if d == 0 {
		d = sign(floor - pos)
		if d == 0 {
			d = dir
		}
	}
	for sweep := 0; sweep < 4; sweep++ {
		ahead := beyond(targets, pos, d)
		past := len(beyond(targets, floor, d)) > 0
		reach := (floor-pos)*d > 0 || (floor == pos && (sweep > 0 || c.phase != moving))
		if reach && (d == dir || !past) {
			for _, a := range ahead {
				if (floor-a)*d <= 0 {
					break
				}
				t += e.leg(pos, a) + e.stopTime()
				pos = a
			}
			return t + e.leg(pos, floor)
		}
		for _, a := range ahead {
			t += e.leg(pos, a) + e.stopTime()
			pos = a
		}
		d = -d
	}
	return t + e.leg(pos, floor)
}

// beyond lists the floors past pos in direction d, nearest first.
func beyond(floors []int, pos, d int) []int {
	var out []int
	for _, f := range floors {
		if (f-pos)*d > 0 {
			out = append(out, f)
		}
	}
	sort.Slice(out, func(i, j int) bool { return (out[i]-pos)*d < (out[j]-pos)*d })
	return out
}

func sign(x int) int {
	switch {
	case x > 0:
		return 1
	case x < 0:
		return -1
	}
	return 0
}
