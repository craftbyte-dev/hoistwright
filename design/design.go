// Package design searches for the lift groups that meet a building's standards of
// service: how many cars, how big and how fast.
//
// Every combination of car count, standard rated load and standard speed is worked out by
// the classical up peak calculation. Those that carry the share of the population the
// criteria ask in five minutes, at no longer an interval, are kept, the fewest and
// smallest cars first: a car saved is a shaft saved, which is floor space on every floor.
package design

import (
	"fmt"
	"math"
	"sort"

	"github.com/craftbyte-dev/hoistwright/car"
	"github.com/craftbyte-dev/hoistwright/config"
	"github.com/craftbyte-dev/hoistwright/criteria"
	"github.com/craftbyte-dev/hoistwright/door"
	"github.com/craftbyte-dev/hoistwright/motion"
	"github.com/craftbyte-dev/hoistwright/rtt"
)

// Speeds are the rated speeds lifts are commonly made in, m/s.
var Speeds = []float64{1.0, 1.6, 2.0, 2.5, 3.0, 3.5, 4.0, 5.0, 6.0, 7.0, 8.0}

// Brief is what the search holds fixed: the door kind, start delay and loading of the
// cars, and how many cars a group may have.
type Brief struct {
	Door       door.Kind
	StartDelay float64
	Loading    float64 // share of rated persons boarding; zero takes 0.8
	MaxCars    int     // zero allows 8
	Jerk       float64 // zero takes the usual figure
	// The run from the main entrance to the top of the zone at rated speed should take
	// between these, s; zero takes 15 and 30. A slower car makes the top floors wait, a
	// faster one costs more and never reaches its speed between floors.
	MinRun, MaxRun float64
}

// speedsFor lists the standard speeds that run a rise in the brief's window of time, or
// the one that comes nearest when none does.
func (b Brief) speedsFor(rise float64) []float64 {
	lo, hi := b.MinRun, b.MaxRun
	if lo == 0 {
		lo = 15
	}
	if hi == 0 {
		hi = 30
	}
	var out []float64
	nearest, gap := Speeds[0], math.Inf(1)
	for _, v := range Speeds {
		t := rise / v
		if t >= lo-1e-9 && t <= hi+1e-9 {
			out = append(out, v)
		}
		if d := math.Max(lo-t, t-hi); d < gap {
			nearest, gap = v, d
		}
	}
	if len(out) == 0 {
		out = []float64{nearest}
	}
	return out
}

// Option is one group that was worked out.
type Option struct {
	Cars    int
	Load    float64 // kg
	Speed   float64 // m/s
	Persons int
	Result  rtt.Result
	Percent float64 // handling capacity, percent of the population
	Met     bool
}

// Lift is the car a brief gives for a rated load and speed, with the usual door width and
// acceleration for them.
func (b Brief) Lift(load, speed float64) (rtt.Lift, error) {
	jerk := b.Jerk
	if jerk == 0 {
		jerk = config.DefaultJerk
	}
	width := config.DefaultDoorWidth(load)
	open, close, err := door.Door{Kind: b.Door, Width: width}.Times()
	if err != nil {
		return rtt.Lift{}, err
	}
	l := rtt.Lift{Drive: motion.Drive{Speed: speed, Accel: config.DefaultAccel(speed), Jerk: jerk},
		DoorOpen: open, DoorClose: close, StartDelay: b.StartDelay, Transfer: door.Transfer(width)}
	return l, l.Check()
}

// Search works out every group for a zone and returns them, those that meet the criteria
// first and fewest cars, smallest car and slowest speed first within each.
func Search(b Brief, z rtt.Zone, c criteria.Criteria) ([]Option, error) {
	if err := z.Check(); err != nil {
		return nil, err
	}
	if err := c.Check(); err != nil {
		return nil, err
	}
	maxCars := b.MaxCars
	if maxCars == 0 {
		maxCars = 8
	}
	if maxCars < 1 || maxCars > 16 {
		return nil, fmt.Errorf("a group of up to %d cars", maxCars)
	}
	loading := b.Loading
	if loading == 0 {
		loading = door.DefaultLoading
	}
	population := z.Population()
	rise := z[len(z)-1].Level
	var out []Option
	for _, std := range car.Standards {
		if std.Load < c.MinLoad-1e-9 {
			continue
		}
		persons, err := car.Car{Load: std.Load, Width: std.Width, Depth: std.Depth}.Persons()
		if err != nil {
			return nil, err
		}
		p, err := door.Passengers(persons, loading)
		if err != nil {
			return nil, err
		}
		for _, v := range b.speedsFor(rise) {
			l, err := b.Lift(std.Load, v)
			if err != nil {
				return nil, err
			}
			for n := 1; n <= maxCars; n++ {
				r, err := rtt.UpPeak(l, z, p, n)
				if err != nil {
					return nil, err
				}
				pct := r.Percent(population)
				out = append(out, Option{Cars: n, Load: std.Load, Speed: v, Persons: persons, Result: r,
					Percent: pct, Met: pct >= c.Handling-1e-9 && r.Interval <= c.Interval+1e-9})
			}
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no standard car is as large as the %v kg the criteria ask", c.MinLoad)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Met != b.Met {
			return a.Met
		}
		if a.Cars != b.Cars {
			return a.Cars < b.Cars
		}
		if a.Load != b.Load {
			return a.Load < b.Load
		}
		return a.Speed < b.Speed
	})
	return out, nil
}

// Best is the first option that meets the criteria, if any does.
func Best(options []Option) (Option, bool) {
	if len(options) > 0 && options[0].Met {
		return options[0], true
	}
	return Option{}, false
}

// Nearest is the option that comes closest to meeting the criteria when none does: the
// one whose worse shortfall, as a share of its target, is least.
func Nearest(options []Option, c criteria.Criteria) Option {
	best, gap := Option{}, math.Inf(1)
	for _, o := range options {
		short := math.Max((c.Handling-o.Percent)/c.Handling, (o.Result.Interval-c.Interval)/c.Interval)
		if short < gap {
			best, gap = o, short
		}
	}
	return best
}
