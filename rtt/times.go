package rtt

import (
	"fmt"
	"math"
)

// Times are the passenger's view of the up peak: how long they wait at the lobby and how
// long they then ride.
type Times struct {
	LoadFactor float64 // P over the car's rated persons
	Waiting    float64 // average waiting time, s
	Travel     float64 // average travel time from the lobby to the floor, s
	Journey    float64 // waiting plus travel, s
	// Optimistic is set when the car fills past 80 percent of its rating, where the
	// waiting time estimate is known to run low.
	Optimistic bool
}

// WaitingShare is the average waiting time as a share of the interval for a car load
// factor, after Barney and Al-Sharif: 0.4 + (1.8 LF - 0.77)^2 between half and full
// loads, and 0.4 below half.
func WaitingShare(loadFactor float64) float64 {
	if loadFactor < 0.5 {
		return 0.4
	}
	return 0.4 + math.Pow(1.8*math.Min(loadFactor, 1)-0.77, 2)
}

// Times works out the waiting and travel times for a car of the given rated persons. The
// travel time is half the run to the reversal floor, half the stops and every passenger's
// own transfer: 0.5 H tv + 0.5 S ts + P tp.
func (r Result) Times(rated int, transfer float64) (Times, error) {
	if rated < 1 {
		return Times{}, fmt.Errorf("a car rated for %d persons", rated)
	}
	if r.Cars < 1 || r.RTT <= 0 || r.Speed <= 0 {
		return Times{}, fmt.Errorf("the round trip has not been worked out")
	}
	lf := r.Passengers / float64(rated)
	t := Times{LoadFactor: lf, Optimistic: lf > 0.8+1e-9}
	t.Waiting = WaitingShare(lf) * r.Interval
	t.Travel = 0.5*r.Height/r.Speed + 0.5*r.Stops*r.StopTime + r.Passengers*transfer
	t.Journey = t.Waiting + t.Travel
	return t, nil
}

// Grade names the quality of an office lift service from its up peak interval, after the
// figures Barney gives: 20 s and under is excellent, over 50 s unsatisfactory.
func Grade(interval float64) string {
	switch {
	case interval <= 20:
		return "excellent"
	case interval <= 25:
		return "very good"
	case interval <= 30:
		return "good"
	case interval <= 40:
		return "fair"
	case interval <= 50:
		return "poor"
	}
	return "unsatisfactory"
}
