// Package firefighting checks a lift against what EN 81-72 asks of a firefighters lift:
// that it reaches the furthest floor from the fire service access level within a minute,
// that its car takes a firefighter's gear or a stretcher, and that it stops at every
// floor of the building.
package firefighting

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/hoistwright/motion"
)

// Least sizes EN 81-72 asks.
const (
	MaxRun       = 60.0 // s from the doors closing at the access level to the furthest floor
	CarWidth     = 1.1  // m inside
	CarDepth     = 1.4  // m inside
	StretchDepth = 2.1  // m inside, for a stretcher or an evacuation
	Load         = 630  // kg
	StretchLoad  = 1000 // kg
	DoorWidth    = 0.8  // m clear
)

// Lift is what the check needs.
type Lift struct {
	Drive         motion.Drive
	StartDelay    float64 // s
	Run           float64 // m from the access level to the furthest floor served
	Load          float64 // kg
	Width, Depth  float64 // m inside the car; zero when not known
	DoorWidth     float64 // m
	ServesAll     bool    // stops at every floor of the building
	Stretcher     bool    // must take a stretcher
	MissingFloors []string
}

// Finding is one requirement and whether it is met.
type Finding struct {
	Need string `json:"need"`
	Have string `json:"have"`
	Met  bool   `json:"met"`
}

// Check grades a lift against EN 81-72.
func Check(l Lift) ([]Finding, error) {
	if err := l.Drive.Check(); err != nil {
		return nil, err
	}
	if !(l.Run > 0) || math.IsInf(l.Run, 0) {
		return nil, fmt.Errorf("a run of %v m from the access level", l.Run)
	}
	run := l.StartDelay + l.Drive.Time(l.Run)
	var out []Finding
	out = append(out, Finding{
		Need: fmt.Sprintf("reach the furthest floor within %.0f s", MaxRun),
		Have: fmt.Sprintf("%.1f s over %.1f m", run, l.Run),
		Met:  run <= MaxRun+1e-9,
	})
	load, depth, what := float64(Load), CarDepth, "a firefighter's gear"
	if l.Stretcher {
		load, depth, what = StretchLoad, StretchDepth, "a stretcher"
	}
	out = append(out, Finding{
		Need: fmt.Sprintf("a rated load of at least %.0f kg for %s", load, what),
		Have: fmt.Sprintf("%.0f kg", l.Load),
		Met:  l.Load >= load-1e-9,
	})
	if l.Width > 0 {
		out = append(out, Finding{
			Need: fmt.Sprintf("a car at least %.2f by %.2f m inside", CarWidth, depth),
			Have: fmt.Sprintf("%.2f by %.2f m", l.Width, l.Depth),
			Met:  l.Width >= CarWidth-1e-9 && l.Depth >= depth-1e-9,
		})
	}
	out = append(out, Finding{
		Need: fmt.Sprintf("doors at least %.0f mm clear", DoorWidth*1000),
		Have: fmt.Sprintf("%.0f mm", l.DoorWidth*1000),
		Met:  l.DoorWidth >= DoorWidth-1e-9,
	})
	have := "every floor"
	if !l.ServesAll {
		have = fmt.Sprintf("not %v", l.MissingFloors)
	}
	out = append(out, Finding{Need: "stop at every floor", Have: have, Met: l.ServesAll})
	return out, nil
}

// FastestRun is the longest run from the access level a drive covers within the minute,
// m, found by bisection on the flight time.
func FastestRun(d motion.Drive, startDelay float64) float64 {
	if d.Check() != nil || startDelay >= MaxRun {
		return 0
	}
	lo, hi := 0.0, d.Speed*MaxRun
	for i := 0; i < 100; i++ {
		mid := (lo + hi) / 2
		if startDelay+d.Time(mid) <= MaxRun {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo
}
