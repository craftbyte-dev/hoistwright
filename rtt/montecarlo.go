package rtt

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
)

// Stop is a floor a group serves in a mixed traffic calculation, the main entrance among
// them.
type Stop struct {
	Level      float64 // m
	Population float64
	Entrance   float64 // share of those coming and going who use it; zero for none
}

// Mix is how the journeys of a mixed period divide: in from the entrances, out to them,
// and between floors.
type Mix struct {
	Incoming, Outgoing, Interfloor float64
}

// MonteCarloResult is a round trip found by drawing many trips at random.
type MonteCarloResult struct {
	Trials     int
	Passengers float64 // a trip, in both directions together
	RTT        float64 // mean round trip time, s
	Spread     float64 // standard deviation of the round trip time, s
	UpStops    float64 // mean stops going up
	DownStops  float64 // mean stops coming down
	Highest    float64 // mean level of the highest floor reached, m
	Cars       int
	Interval   float64
	Handling   float64 // passengers in five minutes
}

// MonteCarlo works out the round trip of mixed traffic by drawing trips: the passengers of
// each trip are drawn from the mix, the car calls at every floor one of them boards or
// leaves at, up then down, turning at the highest and the lowest, and the trip takes the
// flight between each pair of stops, the doors at each and every passenger's transfer.
// The mean over many trips is the round trip time; unlike the classical formula it takes
// the real flight times and any mix of journeys.
func MonteCarlo(l Lift, stops []Stop, mix Mix, p float64, cars, trials int, seed int64) (MonteCarloResult, error) {
	if err := l.Check(); err != nil {
		return MonteCarloResult{}, err
	}
	if len(stops) < 2 {
		return MonteCarloResult{}, fmt.Errorf("a group needs at least two floors, not %d", len(stops))
	}
	for i := 1; i < len(stops); i++ {
		if !(stops[i].Level > stops[i-1].Level) {
			return MonteCarloResult{}, fmt.Errorf("floor %d is not above the floor below it", i+1)
		}
	}
	if !(p > 0) || p > 100 {
		return MonteCarloResult{}, fmt.Errorf("%v passengers a trip", p)
	}
	if cars < 1 || trials < 1 || trials > 10_000_000 {
		return MonteCarloResult{}, fmt.Errorf("%d cars and %d trials", cars, trials)
	}
	total := mix.Incoming + mix.Outgoing + mix.Interfloor
	if mix.Incoming < 0 || mix.Outgoing < 0 || mix.Interfloor < 0 || !(total > 0) {
		return MonteCarloResult{}, fmt.Errorf("a mix of %+v", mix)
	}
	pops := make([]float64, len(stops))
	gates := make([]float64, len(stops))
	for i, s := range stops {
		pops[i], gates[i] = s.Population, s.Entrance
	}
	people, entrances := cumulative(pops), cumulative(gates)
	if people == nil {
		return MonteCarloResult{}, fmt.Errorf("no one lives or works on the floors the group serves")
	}
	if entrances == nil && mix.Interfloor < total {
		return MonteCarloResult{}, fmt.Errorf("journeys in and out need an entrance floor")
	}
	rng := rand.New(rand.NewSource(seed))
	draw := func(cum []float64, skip int) int {
		for {
			x := rng.Float64() * cum[len(cum)-1]
			i := sort.SearchFloat64s(cum, x)
			if cum[i] == x {
				i++
			}
			if i != skip {
				return i
			}
		}
	}
	home := 0
	if entrances != nil {
		home = sort.SearchFloat64s(entrances, 1e-300)
	}
	out := MonteCarloResult{Trials: trials, Passengers: p, Cars: cars}
	sum, sumSq := 0.0, 0.0
	for t := 0; t < trials; t++ {
		n := int(math.Floor(p))
		if rng.Float64() < p-float64(n) {
			n++
		}
		up := map[int]bool{}
		down := map[int]bool{}
		hi, lo := home, home
		for k := 0; k < n; k++ {
			var from, to int
			switch x := rng.Float64() * total; {
			case x < mix.Incoming:
				from = draw(entrances, -1)
				to = draw(people, from)
			case x < mix.Incoming+mix.Outgoing:
				to = draw(entrances, -1)
				from = draw(people, to)
			default:
				from = draw(people, -1)
				to = draw(people, from)
			}
			if to > from {
				up[from], up[to] = true, true
			} else {
				down[from], down[to] = true, true
			}
			hi = max(hi, from, to)
			lo = min(lo, from, to)
		}
		// the route: up from home through the up stops to the top, down through the down
		// stops to the bottom, and back to home
		route := []int{home}
		for f := home + 1; f <= hi; f++ {
			if up[f] || (f == hi && !up[f]) {
				route = append(route, f)
			}
		}
		for f := hi - 1; f >= lo; f-- {
			if down[f] || (f == lo && f != hi) {
				route = append(route, f)
			}
		}
		if route[len(route)-1] != home {
			route = append(route, home)
		}
		rtt := 0.0
		stopsMade := 0
		for i := 1; i < len(route); i++ {
			a, b := route[i-1], route[i]
			if a == b {
				continue
			}
			rtt += l.StartDelay + l.Drive.Time(stops[b].Level-stops[a].Level)
		}
		stopsMade = len(route) - 1
		rtt += float64(stopsMade) * (l.DoorOpen + l.DoorClose)
		rtt += 2 * float64(n) * l.Transfer
		sum += rtt
		sumSq += rtt * rtt
		out.UpStops += float64(len(up))
		out.DownStops += float64(len(down))
		out.Highest += stops[hi].Level - stops[home].Level
	}
	nt := float64(trials)
	out.RTT = sum / nt
	out.Spread = math.Sqrt(math.Max(0, sumSq/nt-out.RTT*out.RTT))
	out.UpStops /= nt
	out.DownStops /= nt
	out.Highest /= nt
	out.Interval = out.RTT / float64(cars)
	if out.Interval > 0 {
		out.Handling = 300 * p / out.Interval
	}
	return out, nil
}

// cumulative is the running sum of weights, or nil when they are all zero.
func cumulative(w []float64) []float64 {
	out := make([]float64, len(w))
	total := 0.0
	for i, x := range w {
		total += math.Max(0, x)
		out[i] = total
	}
	if total <= 0 {
		return nil
	}
	return out
}
