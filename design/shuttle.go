package design

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/hoistwright/rtt"
)

// Shuttle is an express group between the main entrance and a sky lobby high in a tower,
// where people change to the local groups above.
type Shuttle struct {
	Rise       float64 // m between the two lobbies
	People     float64 // above the sky lobby
	Passengers float64 // a car carries each trip up, on each deck
	Decks      int     // 1, or 2 for double deck cars that load two floors at once
}

// ShuttleResult is how many shuttle cars carry the traffic.
type ShuttleResult struct {
	RTT      float64 // s
	Cars     int
	Interval float64 // s
	Handling float64 // persons in five minutes
	Percent  float64 // of the people above
}

// SizeShuttle finds the fewest shuttle cars that carry the criteria's share of the people
// above in five minutes at no longer an interval. A trip runs up express, lets everyone
// out, and returns empty: RTT = 2 (tf + doors) + 2 P tp, the decks loading side by side.
func SizeShuttle(l rtt.Lift, s Shuttle, handling, interval float64) (ShuttleResult, error) {
	if err := l.Check(); err != nil {
		return ShuttleResult{}, err
	}
	switch {
	case !(s.Rise > 0) || math.IsInf(s.Rise, 0):
		return ShuttleResult{}, fmt.Errorf("a rise of %v m between the lobbies", s.Rise)
	case !(s.People > 0) || math.IsInf(s.People, 0):
		return ShuttleResult{}, fmt.Errorf("%v people above the sky lobby", s.People)
	case !(s.Passengers > 0) || s.Passengers > 100:
		return ShuttleResult{}, fmt.Errorf("%v passengers a trip", s.Passengers)
	case s.Decks != 1 && s.Decks != 2:
		return ShuttleResult{}, fmt.Errorf("%d decks: give 1 or 2", s.Decks)
	case !(handling > 0) || !(interval > 0):
		return ShuttleResult{}, fmt.Errorf("targets of %v%% and %v s", handling, interval)
	}
	leg := l.StartDelay + l.Drive.Time(s.Rise) + l.DoorOpen + l.DoorClose - l.AdvanceOpening
	r := ShuttleResult{RTT: 2*leg + 2*s.Passengers*l.Transfer}
	carried := float64(s.Decks) * s.Passengers
	demand := handling / 100 * s.People
	byDemand := math.Ceil(demand * r.RTT / (300 * carried))
	byInterval := math.Ceil(r.RTT/interval - 1e-9)
	r.Cars = int(math.Max(1, math.Max(byDemand, byInterval)))
	r.Interval = r.RTT / float64(r.Cars)
	r.Handling = 300 * carried / r.Interval
	r.Percent = 100 * r.Handling / s.People
	return r, nil
}
