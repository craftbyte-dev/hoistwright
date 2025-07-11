package sim

import (
	"math"
	"sort"
)

// Dist summarises a set of times.
type Dist struct {
	N                        int
	Mean, P50, P90, P95, Max float64
}

// Percentile is the q-th quantile, 0 to 1, of sorted values, interpolating between
// neighbours.
func Percentile(sorted []float64, q float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	q = math.Min(1, math.Max(0, q))
	x := q * float64(len(sorted)-1)
	i := int(math.Floor(x))
	if i >= len(sorted)-1 {
		return sorted[len(sorted)-1]
	}
	return sorted[i] + (x-float64(i))*(sorted[i+1]-sorted[i])
}

// Summarise works out the distribution of a set of times.
func Summarise(values []float64) Dist {
	d := Dist{N: len(values)}
	if d.N == 0 {
		return d
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	total := 0.0
	for _, v := range sorted {
		total += v
	}
	d.Mean = total / float64(d.N)
	d.P50, d.P90, d.P95 = Percentile(sorted, 0.5), Percentile(sorted, 0.9), Percentile(sorted, 0.95)
	d.Max = sorted[d.N-1]
	return d
}

// Bin is five minutes of a simulation.
type Bin struct {
	Start    float64 // s
	Arrivals int
	Waiting  Dist
}

// Summary is what a simulation found for the passengers who arrived in its window.
type Summary struct {
	From, To   float64 // the window, s
	Passengers int     // who arrived in it
	Delivered  int
	Unserved   int // still waiting or riding when the simulation ended
	Waiting    Dist
	Transit    Dist
	Journey    Dist
	Over30     float64 // share who waited more than 30 s
	Over60     float64 // and more than 60 s
	Bins       []Bin
	Stops      int
	Runs       int
	Distance   float64 // m, all cars
	Energy     float64 // J, all cars, when the simulation costed it
	// Waiting by kind of journey: in from an entrance, out to one, and between floors.
	Incoming, Outgoing, Interfloor Dist
}

// Kind is the kind of a journey.
type Kind int

const (
	In Kind = iota
	Out
	Between
)

func (k Kind) String() string {
	return [...]string{"in", "out", "between"}[k]
}

// KindOf says whether a journey comes in from an entrance, goes out to one, or runs
// between floors.
func KindOf(p Passenger, floors []Floor) Kind {
	entrance := func(i int) bool { return i >= 0 && i < len(floors) && floors[i].Entrance > 0 }
	switch {
	case entrance(p.From) && !entrance(p.To):
		return In
	case entrance(p.To):
		return Out
	}
	return Between
}

// BinLength is the length of each bin of a summary, s.
const BinLength = 300

// Summarise reports on the passengers who arrived between from and to; to of zero takes
// everyone. A warm up at the start can be left out, since the cars all begin at home.
func (r Result) Summarise(from, to float64) Summary {
	if to <= 0 {
		to = math.Inf(1)
	}
	s := Summary{From: from, To: to}
	var wait, transit, journey []float64
	over30, over60 := 0, 0
	bins := map[int]*Bin{}
	var binWaits = map[int][]float64{}
	byKind := map[Kind][]float64{}
	for _, p := range r.Passengers {
		if p.Arrive < from || p.Arrive >= to {
			continue
		}
		s.Passengers++
		k := int(p.Arrive / BinLength)
		if bins[k] == nil {
			bins[k] = &Bin{Start: float64(k) * BinLength}
		}
		bins[k].Arrivals++
		if p.Alight < 0 {
			s.Unserved++
			continue
		}
		s.Delivered++
		w := p.Waiting()
		wait = append(wait, w)
		transit = append(transit, p.Transit())
		journey = append(journey, p.Journey())
		binWaits[k] = append(binWaits[k], w)
		kind := KindOf(p, r.Floors)
		byKind[kind] = append(byKind[kind], w)
		if w > 30 {
			over30++
		}
		if w > 60 {
			over60++
		}
	}
	s.Waiting, s.Transit, s.Journey = Summarise(wait), Summarise(transit), Summarise(journey)
	s.Incoming, s.Outgoing, s.Interfloor = Summarise(byKind[In]), Summarise(byKind[Out]), Summarise(byKind[Between])
	if s.Delivered > 0 {
		s.Over30 = float64(over30) / float64(s.Delivered)
		s.Over60 = float64(over60) / float64(s.Delivered)
	}
	keys := make([]int, 0, len(bins))
	for k := range bins {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	for _, k := range keys {
		b := bins[k]
		b.Waiting = Summarise(binWaits[k])
		s.Bins = append(s.Bins, *b)
	}
	if math.IsInf(s.To, 1) {
		s.To = r.End
	}
	for _, c := range r.Cars {
		s.Stops += c.Stops
		s.Runs += c.Runs
		s.Distance += c.Distance
		s.Energy += c.Energy
	}
	return s
}

// Waits lists the waiting times of the passengers who arrived between from and to and
// were collected; to of zero takes everyone.
func (r Result) Waits(from, to float64) []float64 {
	if to <= 0 {
		to = math.Inf(1)
	}
	var out []float64
	for _, p := range r.Passengers {
		if p.Arrive >= from && p.Arrive < to && p.Board >= 0 {
			out = append(out, p.Waiting())
		}
	}
	return out
}
