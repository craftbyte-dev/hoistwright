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
	// Destination has each passenger key in their floor at the landing and gives them a
	// car at once, grouping people bound for the same floors into the same car.
	Destination
)

var controlNames = map[Control]string{ETA: "eta", Nearest: "nearest", Destination: "destination"}

func (c Control) String() string { return controlNames[c] }

// ControlNamed reads a control by name.
func ControlNamed(name string) (Control, error) {
	for c, n := range controlNames {
		if strings.EqualFold(strings.TrimSpace(name), n) {
			return c, nil
		}
	}
	return 0, fmt.Errorf("no group control %q (eta, nearest, destination)", name)
}

// callCost is how bad a car is for a call at floor heading dir under the group's control.
func (e *engine) callCost(c *carState, floor, dir int) float64 {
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
	cost := e.eta(c, floor, dir) + full
	// a new stop holds up everyone already riding
	if !e.stopsAt(c, floor) && !e.hasCall(c, floor, dir) {
		cost += RiderWeight * float64(len(c.load)) * e.stopTime()
	}
	return cost
}

// RiderWeight is how much a second of delay to someone already riding counts against a
// second of waiting for the one calling, when the ETA control weighs adding a stop.
const RiderWeight = 0.5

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
	// a car with its doors open here, going this way, takes them as they step in
	if c.floor == floor && (c.phase == opening || c.phase == transfer) && (c.dir == dir || c.dir == 0) &&
		len(c.load) < e.cfg.Car.Capacity {
		return e.now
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
		if c.carCalls[f] || e.hasCall(c, f, 1) || e.hasCall(c, f, -1) {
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

// stopsAt says whether a car will stop at a floor anyway: someone in it or given to it is
// bound there, or it is collecting someone there.
func (e *engine) stopsAt(c *carState, f int) bool {
	return c.carCalls[f] || c.dests[f] > 0 || c.pickups[0][f] > 0 || c.pickups[1][f] > 0
}

// destinationCost is how bad a car is for a passenger under destination control: when it
// could collect them, and the delay to everyone already in or given to it for each stop
// the passenger adds.
func (e *engine) destinationCost(c *carState, p *Passenger) float64 {
	riders := len(c.load) + c.assigned
	cost := e.eta(c, p.From, direction(p))
	added := 0
	for _, f := range []int{p.From, p.To} {
		if !e.stopsAt(c, f) {
			added++
		}
	}
	cost += float64(added*riders) * e.stopTime()
	if riders >= e.cfg.Car.Capacity {
		cost += 1e6
	}
	return cost
}

// assignPassenger gives a passenger a car under destination control.
func (e *engine) assignPassenger(p *Passenger) {
	best, bestCost := e.cars[0], math.Inf(1)
	for _, c := range e.cars {
		if cost := e.destinationCost(c, p); cost < bestCost {
			best, bestCost = c, cost
		}
	}
	dir := direction(p)
	p.Car = best.id
	best.pickups[side(dir)][p.From]++
	best.dests[p.To]++
	best.assigned++
	e.wake(best, p.From, dir)
}

// reassignLeft gives another car to those a full car had to leave on the landing.
func (e *engine) reassignLeft(c *carState) {
	for _, p := range e.waiting[c.floor] {
		if p.Car != c.id {
			continue
		}
		c.pickups[side(direction(p))][p.From]--
		c.dests[p.To]--
		c.assigned--
		e.assignPassenger(p)
	}
}
