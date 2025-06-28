// Package sim simulates a lift group through a period of traffic, passenger by passenger,
// to find the waiting and journey times the round trip calculation can only estimate.
//
// Passengers arrive at random as a Poisson stream whose rate and mix of journeys follow a
// traffic template. Each car moves under its jerk limited drive, opens and closes its
// doors and lets people on and off at their transfer time, and a group controller decides
// which car answers each call.
package sim

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
)

// Floor is a floor the group serves, as the simulation sees it.
type Floor struct {
	Name       string
	Level      float64 // m
	Population float64
	// Entrance is the share of people coming in from outside who use this floor; zero
	// for floors with no way out of the building.
	Entrance float64
}

// Mix is how a period's journeys divide: in from the entrances, out to them, and between
// floors. The shares are scaled to sum to one.
type Mix struct {
	Incoming, Outgoing, Interfloor float64
}

func (m Mix) total() float64 { return m.Incoming + m.Outgoing + m.Interfloor }

// Period is a stretch of a template with a steady arrival rate.
type Period struct {
	Minutes float64 // how long it lasts
	Rate    float64 // arrivals in five minutes as a percentage of the population
	Mix     Mix
}

// Template is a day's shape of traffic over one stretch, such as the morning arrival.
type Template struct {
	Name    string
	About   string
	Periods []Period
}

// Duration is the length of the template in seconds.
func (t Template) Duration() float64 {
	total := 0.0
	for _, p := range t.Periods {
		total += p.Minutes * 60
	}
	return total
}

// Check reports a template that cannot be run.
func (t Template) Check() error {
	if len(t.Periods) == 0 {
		return fmt.Errorf("template %q has no periods", t.Name)
	}
	for i, p := range t.Periods {
		switch {
		case !(p.Minutes > 0) || p.Minutes > 600:
			return fmt.Errorf("template %q period %d lasts %v minutes", t.Name, i+1, p.Minutes)
		case !(p.Rate >= 0) || p.Rate > 100:
			return fmt.Errorf("template %q period %d has a rate of %v percent", t.Name, i+1, p.Rate)
		case p.Mix.Incoming < 0 || p.Mix.Outgoing < 0 || p.Mix.Interfloor < 0 || !(p.Mix.total() > 0):
			return fmt.Errorf("template %q period %d has a mix of %+v", t.Name, i+1, p.Mix)
		}
	}
	return nil
}

// The templates hoistwright knows. They are typical shapes for offices; the demand of a
// real building should be measured or agreed with its owner.
var Templates = []Template{
	{Name: "uppeak", About: "a pure up peak: everyone arriving, 12 percent in five minutes for an hour",
		Periods: []Period{{60, 12, Mix{1, 0, 0}}}},
	{Name: "morning", About: "a modern office morning: arrivals building to a peak with some leaving and some between floors",
		Periods: []Period{{10, 6, Mix{85, 5, 10}}, {10, 10, Mix{85, 5, 10}}, {20, 13, Mix{85, 5, 10}},
			{10, 10, Mix{85, 5, 10}}, {10, 6, Mix{85, 5, 10}}}},
	{Name: "lunch", About: "the lunch hour: as many going out as coming back, and some between floors",
		Periods: []Period{{10, 8, Mix{45, 45, 10}}, {40, 11, Mix{45, 45, 10}}, {10, 8, Mix{45, 45, 10}}}},
	{Name: "evening", About: "the evening down peak: nearly everyone leaving",
		Periods: []Period{{10, 6, Mix{5, 90, 5}}, {20, 12, Mix{5, 90, 5}}, {10, 6, Mix{5, 90, 5}}}},
	{Name: "interfloor", About: "a quiet working day: visits between floors and few in or out",
		Periods: []Period{{60, 4, Mix{10, 10, 80}}}},
}

// TemplateNamed finds a template by name.
func TemplateNamed(name string) (Template, error) {
	names := make([]string, len(Templates))
	for i, t := range Templates {
		if strings.EqualFold(t.Name, strings.TrimSpace(name)) {
			// a copy, so a caller changing a period leaves the table alone
			t.Periods = append([]Period(nil), t.Periods...)
			return t, nil
		}
		names[i] = t.Name
	}
	return Template{}, fmt.Errorf("no traffic template %q (%s)", name, strings.Join(names, ", "))
}

// Passenger is one person's journey and what became of it.
type Passenger struct {
	ID       int
	Arrive   float64 // s from the start, when they reach the landing
	From, To int     // floor indexes
	// Filled in by the simulation; negative until it happens.
	Board  float64 // when the doors of the car they boarded began to open
	Alight float64 // when they stepped out at their floor
	// Entered is when they stepped into the car, after anyone getting out there.
	Entered float64
	Car     int
}

// Waiting is the time from reaching the landing to the doors of their car opening.
func (p Passenger) Waiting() float64 { return p.Board - p.Arrive }

// Transit is the time from the doors opening for them to stepping out at their floor.
func (p Passenger) Transit() float64 { return p.Alight - p.Board }

// Journey is the whole time from reaching the landing to stepping out.
func (p Passenger) Journey() float64 { return p.Alight - p.Arrive }

// Up says whether the journey goes up.
func (p Passenger) Up() bool { return p.To > p.From }

// picker draws an index at random in proportion to weights.
type picker struct {
	cum []float64
}

func newPicker(weights []float64) picker {
	cum := make([]float64, len(weights))
	total := 0.0
	for i, w := range weights {
		total += math.Max(0, w)
		cum[i] = total
	}
	return picker{cum: cum}
}

func (p picker) ok() bool { return len(p.cum) > 0 && p.cum[len(p.cum)-1] > 0 }

func (p picker) pick(rng *rand.Rand) int {
	x := rng.Float64() * p.cum[len(p.cum)-1]
	return sort.Search(len(p.cum), func(i int) bool { return p.cum[i] > x })
}

// pickOther draws an index other than skip, trying a few times before giving up.
func (p picker) pickOther(rng *rand.Rand, skip int) (int, bool) {
	for try := 0; try < 64; try++ {
		if i := p.pick(rng); i != skip {
			return i, true
		}
	}
	return 0, false
}

// Generate draws the passengers of a template over the floors, with the given seed so
// that a run can be repeated. Journeys that the floors cannot make, such as arrivals in a
// building with no entrance, are left out.
func Generate(floors []Floor, t Template, seed int64) ([]Passenger, error) {
	if err := t.Check(); err != nil {
		return nil, err
	}
	if len(floors) < 2 {
		return nil, fmt.Errorf("a group needs at least two floors to simulate, not %d", len(floors))
	}
	pops := make([]float64, len(floors))
	gates := make([]float64, len(floors))
	population := 0.0
	for i, f := range floors {
		pops[i], gates[i] = f.Population, f.Entrance
		population += f.Population
	}
	if population <= 0 {
		return nil, fmt.Errorf("no one lives or works on the floors the group serves")
	}
	people, entrances := newPicker(pops), newPicker(gates)
	rng := rand.New(rand.NewSource(seed))
	var out []Passenger
	start := 0.0
	for _, p := range t.Periods {
		end := start + p.Minutes*60
		lambda := p.Rate / 100 * population / 300
		in, outShare := p.Mix.Incoming/p.Mix.total(), p.Mix.Outgoing/p.Mix.total()
		for clock := start; lambda > 0; {
			clock += rng.ExpFloat64() / lambda
			if clock >= end {
				break
			}
			var from, to int
			ok := true
			switch x := rng.Float64(); {
			case x < in:
				if ok = entrances.ok(); ok {
					from = entrances.pick(rng)
					to, ok = people.pickOther(rng, from)
				}
			case x < in+outShare:
				if ok = entrances.ok(); ok {
					to = entrances.pick(rng)
					from, ok = people.pickOther(rng, to)
				}
			default:
				from = people.pick(rng)
				to, ok = people.pickOther(rng, from)
			}
			if ok {
				out = append(out, Passenger{ID: len(out), Arrive: clock, From: from, To: to,
					Board: -1, Alight: -1, Entered: -1, Car: -1})
			}
		}
		start = end
	}
	return out, nil
}
