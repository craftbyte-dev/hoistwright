package motion

import "math"

// State is where a car is a given time into a run.
type State struct {
	T   float64 // s from the start
	Pos float64 // m from the start
	Vel float64 // m/s
	Acc float64 // m/s2
}

type segment struct {
	dur, jerk float64
}

// segments lists the seven phases of the run with the jerk applied in each.
func (p Plan) segments() []segment {
	if p.Total == 0 {
		return nil
	}
	j := 0.0
	if p.Jerk > 0 {
		j = p.PeakAcc / p.Jerk
	}
	return []segment{
		{p.Jerk, j}, {p.Hold, 0}, {p.Jerk, -j},
		{p.Cruise, 0},
		{p.Jerk, -j}, {p.Hold, 0}, {p.Jerk, j},
	}
}

// advance moves a state on by dt under a constant jerk.
func advance(s State, dt, jerk float64) State {
	return State{
		T:   s.T + dt,
		Pos: s.Pos + s.Vel*dt + s.Acc*dt*dt/2 + jerk*dt*dt*dt/6,
		Vel: s.Vel + s.Acc*dt + jerk*dt*dt/2,
		Acc: s.Acc + jerk*dt,
	}
}

// At is the state of the car t seconds into the run. Before the start it is at rest at
// the start, and after the end at rest at the end.
func (p Plan) At(t float64) State {
	s := State{}
	if t <= 0 || p.Total == 0 {
		return s
	}
	if t >= p.Total {
		return State{T: t, Pos: p.Distance}
	}
	for _, g := range p.segments() {
		if t <= s.T+g.dur {
			return advance(s, t-s.T, g.jerk)
		}
		s = advance(s, g.dur, g.jerk)
	}
	return State{T: t, Pos: p.Distance}
}

// Samples lists the state every step seconds from the start to the end of the run,
// always including the end.
func (p Plan) Samples(step float64) []State {
	if !(step > 0) {
		step = p.Total / 100
	}
	out := []State{p.At(0)}
	if p.Total == 0 {
		return out
	}
	n := int(math.Ceil(p.Total/step - 1e-9))
	for i := 1; i < n; i++ {
		out = append(out, p.At(float64(i)*step))
	}
	end := p.At(p.Total)
	end.T = p.Total
	return append(out, end)
}

// TimeAt is the time at which the car first reaches the given distance from the start,
// found by bisection since position only grows through a run. A distance beyond the run
// is reached at its end.
func (p Plan) TimeAt(x float64) float64 {
	if x <= 0 || p.Total == 0 {
		return 0
	}
	if x >= p.Distance {
		return p.Total
	}
	lo, hi := 0.0, p.Total
	for i := 0; i < 100 && hi-lo > 1e-9; i++ {
		mid := (lo + hi) / 2
		if p.At(mid).Pos < x {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2
}

// StoppingDistance is how far a car cruising at speed v needs to stop under the drive,
// the mirror of the ramp up to that speed. A car committed to a stop closer than this has
// to pass it.
func (d Drive) StoppingDistance(v float64) float64 {
	if v <= 0 {
		return 0
	}
	t, _ := d.rampTime(v)
	return v * t / 2
}
