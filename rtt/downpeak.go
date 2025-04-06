package rtt

import (
	"fmt"
	"math"
)

// DownResult is a down peak calculation: a round trip with the demand it was worked for.
type DownResult struct {
	Result
	Demand     float64 // persons leaving in five minutes
	Full       float64 // chance a car leaves the top of its trip full
	Saturated  bool    // the cars leave full more often than not and the queues grow
	Iterations int
}

// DownPeak works out the round trip in the evening down peak, when people leave from
// every floor for the main entrance at a rate of demand percent of the zone's population
// in five minutes.
//
// A car runs up empty to the highest floor anyone is waiting at and stops on the way down
// wherever someone is, until it is full. How many wait at each floor depends on the
// interval, and the interval on the stops, so the two are found together: start from a
// full car, work out who is waiting, the stops and the trip, and repeat until the
// interval settles. Waiting passengers are taken as Poisson counts, so a floor with q
// expected is a stop with chance 1 - exp(-q), the car is still taking people there while
// fewer than its capacity wait above, and it leaves with the lesser of everyone waiting
// and its capacity.
func DownPeak(l Lift, z Zone, demand float64, capacity float64, cars int) (DownResult, error) {
	if err := z.Check(); err != nil {
		return DownResult{}, err
	}
	if !(demand > 0) || demand > 100 {
		return DownResult{}, fmt.Errorf("a demand of %v percent in five minutes is not a share of the population", demand)
	}
	if !(capacity >= 1) || math.IsInf(capacity, 0) {
		return DownResult{}, fmt.Errorf("a car of %v persons carries no one", capacity)
	}
	c := int(math.Floor(capacity))
	if cars < 1 {
		return DownResult{}, fmt.Errorf("a group needs at least one car, not %d", cars)
	}
	rate := make([]float64, len(z)) // persons a second from each floor
	total := 0.0
	for i, f := range z {
		rate[i] = f.Population * demand / 100 / 300
		total += rate[i]
	}
	out := DownResult{Demand: total * 300}
	// the first guess is a full car stopping as often as an up peak trip would
	first, err := UpPeak(l, z, capacity, cars)
	if err != nil {
		return DownResult{}, err
	}
	interval := first.Interval
	var r Result
	for it := 1; it <= 200; it++ {
		r = Result{Floors: len(z)}
		above := 0.0 // expected passengers waiting above the floor being looked at
		none := 1.0  // chance nobody waits above it
		for i := len(z) - 1; i >= 0; i-- {
			q := rate[i] * interval
			stop := 1 - math.Exp(-q)
			r.Height += z[i].Level * stop * none
			r.Reversal += float64(i+1) * stop * none
			none *= 1 - stop
			// the car stops here only if it is not already full
			r.Stops += stop * poissonBelow(c, above)
			above += q
		}
		r.Passengers = expectedMin(above, c)
		out.Full = 1 - poissonBelow(c, above)
		r, err = finish(l, r, z.Spacing(), cars)
		if err != nil {
			return DownResult{}, err
		}
		out.Iterations = it
		next := 0.5*interval + 0.5*r.Interval
		if math.Abs(next-interval) < 1e-6*interval {
			break
		}
		interval = next
	}
	out.Result = r
	// the cars leave full and still fall short of the demand
	out.Saturated = out.Full > 0.5
	return out, nil
}

// poissonTerms lists the chance of each count from 0 to n-1 for a Poisson mean, worked in
// logarithms so a large mean does not underflow.
func poissonTerms(n int, mean float64) []float64 {
	out := make([]float64, n)
	if mean <= 0 {
		if n > 0 {
			out[0] = 1
		}
		return out
	}
	lm := math.Log(mean)
	for k := 0; k < n; k++ {
		lg, _ := math.Lgamma(float64(k + 1))
		out[k] = math.Exp(float64(k)*lm - mean - lg)
	}
	return out
}

// poissonBelow is the chance a Poisson count of the given mean is under n.
func poissonBelow(n int, mean float64) float64 {
	total := 0.0
	for _, p := range poissonTerms(n, mean) {
		total += p
	}
	return math.Min(1, total)
}

// expectedMin is the expected value of the lesser of a Poisson count and n: the load a
// car of n persons leaves with when that many on average are waiting.
func expectedMin(mean float64, n int) float64 {
	terms := poissonTerms(n, mean)
	below, e := 0.0, 0.0
	for k, p := range terms {
		e += float64(k) * p
		below += p
	}
	return e + float64(n)*math.Max(0, 1-below)
}
