package sim

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/hoistwright/energy"
	"github.com/craftbyte-dev/hoistwright/motion"
)

// Car is one car of the simulated group: its drive, doors and size.
type Car struct {
	Capacity                                  int // persons
	Drive                                     motion.Drive
	DoorOpen, DoorClose, StartDelay, Transfer float64 // s
	// AdvanceOpening is how long before stopping the doors begin to open, s.
	AdvanceOpening float64
}

// Config is a group to simulate and the floors it serves.
type Config struct {
	Floors []Floor
	Car    Car
	Cars   int
	Home   int // floor index the cars start at
	// Control is how calls are given to cars.
	Control Control
	// Drain is how long after the last arrival the simulation runs on to deliver those
	// still travelling, s. Zero allows half an hour.
	Drain float64
	// Trace keeps every run and every stop of every car, for drawing.
	Trace bool
	// Park sends a car left idle away from home back there after this many seconds,
	// ready for the next arrivals; zero leaves idle cars where they stop.
	Park float64
	// Energy, when given, costs each run with the load aboard.
	Energy *energy.Lift
}

// Check reports a group that cannot be simulated.
func (c Config) Check() error {
	switch {
	case len(c.Floors) < 2:
		return fmt.Errorf("a group needs at least two floors to simulate, not %d", len(c.Floors))
	case c.Cars < 1 || c.Cars > 16:
		return fmt.Errorf("%d is not a number of cars in a group", c.Cars)
	case c.Car.Capacity < 1:
		return fmt.Errorf("a car for %d persons carries no one", c.Car.Capacity)
	case c.Home < 0 || c.Home >= len(c.Floors):
		return fmt.Errorf("home floor %d is not one the group serves", c.Home)
	case !(c.Park >= 0) || c.Park > 3600:
		return fmt.Errorf("parking after %v s", c.Park)
	}
	for i := 1; i < len(c.Floors); i++ {
		if !(c.Floors[i].Level > c.Floors[i-1].Level) {
			return fmt.Errorf("floor %s is not above floor %s", c.Floors[i].Name, c.Floors[i-1].Name)
		}
	}
	for _, t := range []float64{c.Car.DoorOpen, c.Car.DoorClose, c.Car.StartDelay, c.Car.Transfer} {
		if !(t >= 0) || math.IsInf(t, 0) {
			return fmt.Errorf("car times must be zero or more, not %v s", t)
		}
	}
	if c.Car.AdvanceOpening > c.Car.DoorOpen || c.Car.AdvanceOpening < 0 {
		return fmt.Errorf("doors cannot begin to open %v s early", c.Car.AdvanceOpening)
	}
	return c.Car.Drive.Check()
}

type phase int

const (
	idle phase = iota
	moving
	opening
	transfer
	closing
)

type carState struct {
	id       int
	floor    int
	dir      int // +1 up, -1 down, 0 none
	phase    phase
	until    float64 // when the current phase ends
	target   int     // the floor a moving car is bound for
	origin   int     // the floor it left
	departed float64 // when it left, before the start delay
	opened   float64 // when the doors last began to open
	load     []*Passenger
	carCalls []bool
	// under destination control: passengers given to the car and still on the landing,
	// by floor and direction (0 up, 1 down), and everyone given to it by destination
	pickups  [2][]int
	dests    []int
	assigned int
	stats    CarStats
	trace    []Segment
	// parking is set while a car waits to park and while it runs home empty
	parking bool
}

// CarStats is what one car did.
type CarStats struct {
	Stops    int
	Runs     int
	Distance float64 // m
	Carried  int
	Energy   float64 // J taken from the supply, when the config costs it
}

type engine struct {
	cfg     Config
	cars    []*carState
	waiting [][]*Passenger
	upCall  []int // the car answering each floor's up call, or -1
	downCal []int
	now     float64
}

func newEngine(cfg Config) *engine {
	n := len(cfg.Floors)
	e := &engine{cfg: cfg, waiting: make([][]*Passenger, n), upCall: make([]int, n), downCal: make([]int, n)}
	for i := range e.upCall {
		e.upCall[i], e.downCal[i] = -1, -1
	}
	for i := 0; i < cfg.Cars; i++ {
		c := &carState{id: i, floor: cfg.Home, until: math.Inf(1), carCalls: make([]bool, n), dests: make([]int, n)}
		c.pickups = [2][]int{make([]int, n), make([]int, n)}
		e.cars = append(e.cars, c)
	}
	return e
}

func (e *engine) level(f int) float64 { return e.cfg.Floors[f].Level }

// calls returns the slice of hall calls for a direction.
func (e *engine) calls(dir int) []int {
	if dir > 0 {
		return e.upCall
	}
	return e.downCal
}

func direction(p *Passenger) int {
	if p.Up() {
		return 1
	}
	return -1
}

// side is the index of a direction in a car's pickups.
func side(dir int) int {
	if dir > 0 {
		return 0
	}
	return 1
}

// hasCall says whether a car is answering a call at floor f heading in dir.
func (e *engine) hasCall(c *carState, f, dir int) bool {
	if e.cfg.Control == Destination {
		return c.pickups[side(dir)][f] > 0
	}
	return e.calls(dir)[f] == c.id
}

// waitingFor lists those on a landing a car may take heading in dir: everyone going
// that way under collective control, only those given to the car under destination
// control.
func (e *engine) waitingFor(c *carState, f, dir int) []*Passenger {
	var out []*Passenger
	for _, p := range e.waiting[f] {
		if direction(p) == dir && (e.cfg.Control != Destination || p.Car == c.id) {
			out = append(out, p)
		}
	}
	return out
}

// arrive puts a passenger on the landing and makes sure a car is coming.
func (e *engine) arrive(p *Passenger) {
	e.waiting[p.From] = append(e.waiting[p.From], p)
	if e.cfg.Control == Destination {
		e.assignPassenger(p)
		return
	}
	dir := direction(p)
	if e.calls(dir)[p.From] < 0 {
		e.assign(p.From, dir)
	}
}

// assign gives a hall call to the car the controller picks and wakes it if idle.
func (e *engine) assign(floor, dir int) {
	best, bestCost := 0, math.Inf(1)
	for _, c := range e.cars {
		if cost := e.callCost(c, floor, dir); cost < bestCost {
			best, bestCost = c.id, cost
		}
	}
	e.calls(dir)[floor] = best
	e.wake(e.cars[best], floor, dir)
}

// wake starts an idle car on a new call, or shortens a moving car's run to take it.
func (e *engine) wake(c *carState, floor, dir int) {
	if c.phase == idle {
		c.until = e.now
	}
	if at, ok := e.stopShort(c, floor, dir); ok {
		c.stats.Distance -= math.Abs(e.level(c.target) - e.level(floor))
		c.target, c.until = floor, at
	}
}

// stopShort says whether a moving car can still stop at a floor before its target, going
// its way, and when it would arrive. A run from rest to the nearer floor follows the same
// path as the run under way until the moment the two part: the end of the first jerk if
// the shorter run peaks at a lower acceleration, the end of the held acceleration if it
// peaks at a lower speed, else the end of its cruise. Up to then the car can take the
// shorter run instead.
func (e *engine) stopShort(c *carState, floor, dir int) (float64, bool) {
	if c.phase != moving || dir != c.dir || (floor-c.origin)*dir <= 0 || (c.target-floor)*dir <= 0 {
		return 0, false
	}
	d := e.cfg.Car.Drive
	short, err := d.Run(e.level(floor) - e.level(c.origin))
	if err != nil {
		return 0, false
	}
	long, _ := d.Run(e.level(c.target) - e.level(c.origin))
	parts := short.Jerk + short.Hold + short.Jerk + short.Cruise
	switch {
	case short.PeakAcc < long.PeakAcc-1e-12:
		parts = short.Jerk
	case short.Peak < long.Peak-1e-12:
		parts = short.Jerk + short.Hold
	}
	start := c.departed + e.cfg.Car.StartDelay
	if e.now > start+parts {
		return 0, false
	}
	return start + short.Total, true
}

// wanted says whether a car has reason to go to floor f heading in dir.
func (e *engine) wanted(c *carState, f, dir int) bool {
	return c.carCalls[f] || e.hasCall(c, f, dir)
}

// anyBeyond says whether a car has any call or passenger to serve past its floor in dir.
func (e *engine) anyBeyond(c *carState, dir int) bool {
	for f := c.floor + dir; f >= 0 && f < len(e.cfg.Floors); f += dir {
		if c.carCalls[f] || e.hasCall(c, f, 1) || e.hasCall(c, f, -1) {
			return true
		}
	}
	return false
}

// nextStop is the floor a car should stop at next heading in dir: the nearest car call or
// call in its direction, else the furthest call against it, where it will turn.
func (e *engine) nextStop(c *carState, dir int) int {
	far := -1
	for f := c.floor + dir; f >= 0 && f < len(e.cfg.Floors); f += dir {
		if e.wanted(c, f, dir) {
			return f
		}
		if e.hasCall(c, f, -dir) {
			far = f
		}
	}
	return far
}

// decide picks what a car with closed doors does next.
func (e *engine) decide(c *carState) {
	full := len(c.load) >= e.cfg.Car.Capacity
	for _, d := range []int{c.dir, 1, -1} {
		if !full && d != 0 && e.hasCall(c, c.floor, d) && len(e.waitingFor(c, c.floor, d)) > 0 {
			c.dir = d
			e.open(c)
			return
		}
	}
	// a call answered at this floor while the doors were shut needs no stop
	for _, d := range []int{1, -1} {
		if e.cfg.Control != Destination && e.calls(d)[c.floor] == c.id && (!full || len(e.waitingDir(c.floor, d)) == 0) {
			e.calls(d)[c.floor] = -1
		}
	}
	dir := 0
	switch {
	case c.dir != 0 && e.anyBeyond(c, c.dir):
		dir = c.dir
	case e.anyBeyond(c, 1):
		dir = 1
	case e.anyBeyond(c, -1):
		dir = -1
	}
	if dir == 0 {
		c.dir, c.phase, c.until = 0, idle, math.Inf(1)
		if e.cfg.Park > 0 && c.floor != e.cfg.Home && len(c.load) == 0 {
			c.parking, c.until = true, e.now+e.cfg.Park
		}
		return
	}
	c.parking = false
	c.dir = dir
	c.target = e.nextStop(c, dir)
	c.origin, c.departed = c.floor, e.now
	dist := e.level(c.target) - e.level(c.floor)
	c.phase = moving
	c.until = e.now + e.cfg.Car.StartDelay + e.cfg.Car.Drive.Time(dist)
	c.stats.Runs++
	c.stats.Distance += math.Abs(dist)
	e.cost(c, dist)
}

// park runs an idle car home empty.
func (e *engine) park(c *carState) {
	c.target = e.cfg.Home
	c.origin, c.departed = c.floor, e.now
	c.dir = sign(c.target - c.floor)
	dist := e.level(c.target) - e.level(c.floor)
	c.phase = moving
	c.until = e.now + e.cfg.Car.StartDelay + e.cfg.Car.Drive.Time(dist)
	c.stats.Runs++
	c.stats.Distance += math.Abs(dist)
	e.cost(c, dist)
}

// PersonMass is the mass counted for each passenger when costing a run, kg.
const PersonMass = 75.0

// cost adds the energy of a run to a car's tally.
func (e *engine) cost(c *carState, dist float64) {
	if e.cfg.Energy == nil || dist == 0 {
		return
	}
	c.stats.Energy += e.cfg.Energy.Run(float64(len(c.load))*PersonMass, math.Abs(dist), dist > 0)
}

func (e *engine) open(c *carState) {
	c.phase = opening
	c.opened = e.now
	c.until = e.now + e.cfg.Car.DoorOpen
	c.stats.Stops++
}

// waitingDir lists those on a landing going in a direction, in the order they came.
func (e *engine) waitingDir(f, dir int) []*Passenger {
	var out []*Passenger
	for _, p := range e.waiting[f] {
		if direction(p) == dir {
			out = append(out, p)
		}
	}
	return out
}

// exchange lets people off and on at a car's floor and returns how many moved.
func (e *engine) exchange(c *carState) int {
	moved := 0
	tp := e.cfg.Car.Transfer
	kept := c.load[:0]
	for _, p := range c.load {
		if p.To == c.floor {
			moved++
			p.Alight = e.now + float64(moved)*tp
			c.dests[p.To]--
		} else {
			kept = append(kept, p)
		}
	}
	c.load = kept
	c.carCalls[c.floor] = false
	// carry on the way it was going if it has reason to, else turn for whoever waits
	up, down := len(e.waitingFor(c, c.floor, 1)) > 0, len(e.waitingFor(c, c.floor, -1)) > 0
	switch {
	case c.dir > 0 && (up || e.anyBeyond(c, 1)):
		c.dir = 1
	case c.dir < 0 && (down || e.anyBeyond(c, -1)):
		c.dir = -1
	case up:
		c.dir = 1
	case down:
		c.dir = -1
	default:
		c.dir = 0
	}
	if c.dir == 0 {
		return moved
	}
	dc := e.cfg.Control == Destination
	var left []*Passenger
	for _, p := range e.waiting[c.floor] {
		mine := !dc || p.Car == c.id
		if mine && direction(p) == c.dir && len(c.load) < e.cfg.Car.Capacity {
			moved++
			p.Board = math.Max(c.opened, p.Arrive)
			p.Entered = e.now + float64(moved)*tp
			if dc {
				c.pickups[side(c.dir)][c.floor]--
				c.assigned--
			} else {
				p.Car = c.id
				c.dests[p.To]++
			}
			c.load = append(c.load, p)
			c.carCalls[p.To] = true
			c.stats.Carried++
		} else {
			left = append(left, p)
		}
	}
	e.waiting[c.floor] = left
	// the call is answered, or those left for want of room will call again as the doors
	// close
	if !dc {
		e.calls(c.dir)[c.floor] = -1
	}
	return moved
}

// step moves a car on from the phase that has just ended.
func (e *engine) step(c *carState) {
	switch c.phase {
	case idle:
		if c.parking && !e.anyBeyond(c, 1) && !e.anyBeyond(c, -1) && !e.hasCall(c, c.floor, 1) && !e.hasCall(c, c.floor, -1) {
			e.park(c)
			return
		}
		c.parking = false
		e.decide(c)
	case moving:
		if e.cfg.Trace {
			c.trace = append(c.trace, Segment{From: c.departed + e.cfg.Car.StartDelay, To: e.now,
				Start: e.level(c.origin), End: e.level(c.target)})
		}
		c.floor = c.target
		if c.parking {
			// home with no one to collect: stand with the doors shut
			c.parking = false
			c.phase = idle
			e.decide(c)
			return
		}
		e.open(c)
		// doors that began to open while the car levelled are open the sooner
		c.opened -= e.cfg.Car.AdvanceOpening
		c.until -= e.cfg.Car.AdvanceOpening
	case opening, transfer:
		if moved := e.exchange(c); moved > 0 {
			c.phase = transfer
			c.until = e.now + float64(moved)*e.cfg.Car.Transfer
			return
		}
		c.phase = closing
		c.until = e.now + e.cfg.Car.DoorClose
	case closing:
		if e.cfg.Trace {
			c.trace = append(c.trace, Segment{From: c.opened, To: e.now, Start: e.level(c.floor),
				End: e.level(c.floor), Doors: true})
		}
		// anyone left behind for want of room calls another car
		if e.cfg.Control == Destination {
			e.reassignLeft(c)
		} else {
			for _, d := range []int{1, -1} {
				if len(e.waitingDir(c.floor, d)) > 0 && e.calls(d)[c.floor] < 0 {
					e.assign(c.floor, d)
				}
			}
		}
		c.phase = idle
		e.decide(c)
	}
}

// Run simulates the group through the passengers, who must be in order of arrival, and
// returns them with their times filled in.
func Run(cfg Config, passengers []Passenger) (Result, error) {
	if err := cfg.Check(); err != nil {
		return Result{}, err
	}
	for i := range passengers {
		p := passengers[i]
		if p.From < 0 || p.From >= len(cfg.Floors) || p.To < 0 || p.To >= len(cfg.Floors) || p.From == p.To {
			return Result{}, fmt.Errorf("passenger %d travels from floor %d to %d", p.ID, p.From, p.To)
		}
		if i > 0 && p.Arrive < passengers[i-1].Arrive {
			return Result{}, fmt.Errorf("passenger %d arrives before the one listed ahead of them", p.ID)
		}
	}
	ps := make([]Passenger, len(passengers))
	copy(ps, passengers)
	for i := range ps {
		ps[i].Board, ps[i].Alight, ps[i].Entered, ps[i].Car = -1, -1, -1, -1
	}
	drain := cfg.Drain
	if drain == 0 {
		drain = 1800
	}
	limit := drain
	if len(ps) > 0 {
		limit += ps[len(ps)-1].Arrive
	}
	e := newEngine(cfg)
	next := 0
	for guard := 0; guard < 50_000_000; guard++ {
		t := math.Inf(1)
		if next < len(ps) {
			t = ps[next].Arrive
		}
		for _, c := range e.cars {
			t = math.Min(t, c.until)
		}
		if math.IsInf(t, 1) || t > limit {
			break
		}
		e.now = t
		for next < len(ps) && ps[next].Arrive <= e.now {
			e.arrive(&ps[next])
			next++
		}
		for busy, steps := true, 0; busy; steps++ {
			if steps > 100_000 {
				return Result{}, fmt.Errorf("the simulation stalled at %.1f s", e.now)
			}
			busy = false
			for _, c := range e.cars {
				if c.until <= e.now {
					e.step(c)
					busy = true
				}
			}
		}
	}
	r := Result{Passengers: ps, End: e.now, Floors: cfg.Floors}
	for _, c := range e.cars {
		r.Cars = append(r.Cars, c.stats)
		if cfg.Trace {
			r.Trace = append(r.Trace, c.trace)
		}
	}
	return r, nil
}

// Result is a finished simulation.
type Result struct {
	Passengers []Passenger
	Cars       []CarStats
	End        float64 // s, when the last event happened
	// Trace is each car's runs and stops in order, when the config asked for it.
	Trace [][]Segment
	// Floors are the floors the group served, for telling journeys in from journeys out.
	Floors []Floor
}

// Segment is a stretch of a car's time: a run between two levels, or a stop with its
// doors open from when they began to open to when they had closed.
type Segment struct {
	From, To   float64 // s
	Start, End float64 // level, m
	Doors      bool
}

// Delivered counts the passengers who reached their floor.
func (r Result) Delivered() int {
	n := 0
	for _, p := range r.Passengers {
		if p.Alight >= 0 {
			n++
		}
	}
	return n
}
