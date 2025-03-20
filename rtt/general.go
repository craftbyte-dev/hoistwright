package rtt

import (
	"fmt"
	"math"
)

// Floor is one floor a group serves above its main entrance.
type Floor struct {
	Level      float64 // height above the main entrance floor, m
	Population float64 // people who work or live there
}

// Zone describes the floors a group serves above its main entrance, lowest first.
type Zone []Floor

// Check reports floors out of order, below the entrance or with no one in them at all.
func (z Zone) Check() error {
	if len(z) == 0 {
		return fmt.Errorf("a group must serve at least one floor above the main entrance")
	}
	prev := 0.0
	people := 0.0
	for i, f := range z {
		if !(f.Level > prev) || math.IsInf(f.Level, 0) {
			return fmt.Errorf("floor %d at %v m is not above the one below it at %v m", i+1, f.Level, prev)
		}
		if !(f.Population >= 0) || math.IsInf(f.Population, 0) {
			return fmt.Errorf("floor %d has a population of %v", i+1, f.Population)
		}
		prev = f.Level
		people += f.Population
	}
	if people == 0 {
		return fmt.Errorf("no one lives or works on the floors the group serves")
	}
	return nil
}

// Population is the number of people the zone holds.
func (z Zone) Population() float64 {
	total := 0.0
	for _, f := range z {
		total += f.Population
	}
	return total
}

// Spacing is the average height between the floors of the zone, which sets the time each
// stop costs. A zone of one floor takes the run up to it.
func (z Zone) Spacing() float64 {
	if len(z) == 1 {
		return z[0].Level
	}
	return (z[len(z)-1].Level - z[0].Level) / float64(len(z)-1)
}

// Express is the run from the main entrance to the zone's first floor beyond one average
// floor: the part of the shaft a high rise group passes without stopping.
func (z Zone) Express() float64 {
	return math.Max(0, z[0].Level-z.Spacing())
}

// UpPeak is the round trip time for a zone of floors with their own populations and
// heights. The stops and reversal are weighted by population, the run is twice the
// expected height of the reversal floor at rated speed, and each stop costs what a stop
// costs over the zone's average floor:
// RTT = 2 dH / v + (S + 1) ts + 2 P tp.
func UpPeak(l Lift, z Zone, p float64, cars int) (Result, error) {
	if err := z.Check(); err != nil {
		return Result{}, err
	}
	if err := checkLoad(p); err != nil {
		return Result{}, err
	}
	shares := make([]float64, len(z))
	levels := make([]float64, len(z))
	for i, f := range z {
		shares[i] = f.Population
		levels[i] = f.Level
	}
	r := Result{Floors: len(z), Passengers: p}
	var err error
	if r.Stops, err = Stops(shares, p); err != nil {
		return Result{}, err
	}
	if r.Reversal, err = ReversalFloor(shares, p); err != nil {
		return Result{}, err
	}
	if r.Height, err = ReversalHeight(shares, levels, p); err != nil {
		return Result{}, err
	}
	return finish(l, r, z.Spacing(), cars)
}

// Even is a zone of n floors of equal height and population above the main entrance,
// with the first floor at the given level.
func Even(n int, first, height, population float64) Zone {
	z := make(Zone, n)
	for i := range z {
		z[i] = Floor{Level: first + float64(i)*height, Population: population}
	}
	return z
}
