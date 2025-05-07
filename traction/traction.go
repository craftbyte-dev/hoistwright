// Package traction checks that a traction lift's ropes grip its drive sheave when they
// should and slip when they should, by the Euler and Eytelwein relation as EN 81-50 sets
// it out.
//
// The ropes hold on the sheave as long as the ratio of the greater rope tension to the
// lesser, T1/T2, stays within e^(f alpha): f the friction factor the groove gives, alpha
// the angle the ropes wrap. They must hold while a car is loaded at a landing and while it
// stops in an emergency, and they must slip if the counterweight lands on its buffer with
// the machine still turning, so that the car is not dragged into the headroom.
package traction

import (
	"errors"
	"fmt"
	"math"
)

// G is standard gravity, m/s2.
const G = 9.80665

// GrooveKind is the shape of the sheave's grooves.
type GrooveKind int

const (
	// U is a semicircular groove, with or without an undercut.
	U GrooveKind = iota
	// V is a hardened vee groove.
	V
)

func (k GrooveKind) String() string {
	if k == V {
		return "vee"
	}
	return "semicircular"
}

// Groove is a sheave groove. Angles are in degrees.
type Groove struct {
	Kind     GrooveKind
	Undercut float64 // beta, for a U groove; 0 for none
	Angle    float64 // gamma: the seat angle of a U groove, the included angle of a V
}

// Check reports a groove that is not made.
func (g Groove) Check() error {
	switch g.Kind {
	case U:
		if g.Undercut < 0 || g.Undercut > 106 {
			return fmt.Errorf("an undercut of %v degrees is outside 0 to 106", g.Undercut)
		}
		if g.Angle < 0 || g.Angle > 60 {
			return fmt.Errorf("a seat angle of %v degrees is outside 0 to 60", g.Angle)
		}
	case V:
		if g.Angle < 25 || g.Angle > 60 {
			return fmt.Errorf("a vee groove of %v degrees is outside 25 to 60", g.Angle)
		}
	default:
		return errors.New("unknown groove kind")
	}
	return nil
}

func rad(deg float64) float64 { return deg * math.Pi / 180 }

// Factor is the groove's friction factor f for a rope to sheave friction coefficient mu.
// A U groove gives mu 4 (cos(gamma/2) - sin(beta/2)) / (pi - beta - gamma - sin beta +
// sin gamma); a hardened V groove gives mu / sin(gamma/2).
func (g Groove) Factor(mu float64) float64 {
	if g.Kind == V {
		return mu / math.Sin(rad(g.Angle)/2)
	}
	b, c := rad(g.Undercut), rad(g.Angle)
	return mu * 4 * (math.Cos(c/2) - math.Sin(b/2)) / (math.Pi - b - c - math.Sin(b) + math.Sin(c))
}

// The friction coefficients EN 81-50 takes for each case.
const (
	MuLoading = 0.1
	MuStalled = 0.2
)

// MuBraking is the friction coefficient in an emergency stop at rated speed v, which falls
// as the rope slides faster: 0.1 / (1 + v/10).
func MuBraking(v float64) float64 { return 0.1 / (1 + v/10) }

// Install is what the check needs to know of a lift.
type Install struct {
	CarMass      float64 // P: the empty car with its sling and fittings, kg
	Load         float64 // Q: the rated load, kg
	Balance      float64 // share of the rated load the counterweight carries, usually 0.4 to 0.5
	Roping       int     // 1 for one to one, 2 for two to one
	Ropes        int
	RopeMass     float64 // kg a metre of each rope
	Travel       float64 // m
	Compensation float64 // kg a metre of chain or rope hung below car and counterweight, 0 for none
	Cable        float64 // kg a metre of the travelling cable
	Speed        float64 // rated, m/s
	Braking      float64 // the car's deceleration in an emergency stop, m/s2
	Wrap         float64 // alpha, degrees
	Groove       Groove
}

// Counterweight is the counterweight's mass: the car and the balanced share of the load.
func (in Install) Counterweight() float64 { return in.CarMass + in.Balance*in.Load }

// Check reports an installation that cannot be worked out.
func (in Install) Check() error {
	pos := []struct {
		name string
		v    float64
	}{{"car mass", in.CarMass}, {"rated load", in.Load}, {"rope mass", in.RopeMass}, {"travel", in.Travel},
		{"rated speed", in.Speed}, {"braking deceleration", in.Braking}, {"wrap angle", in.Wrap}}
	for _, p := range pos {
		if !(p.v > 0) || math.IsInf(p.v, 0) {
			return fmt.Errorf("the %s must be more than zero, not %v", p.name, p.v)
		}
	}
	switch {
	case !(in.Balance >= 0.3) || in.Balance > 0.6:
		return fmt.Errorf("a balance of %v is outside the 0.3 to 0.6 counterweights are set to", in.Balance)
	case in.Roping != 1 && in.Roping != 2:
		return fmt.Errorf("roping of %d to one: give 1 or 2", in.Roping)
	case in.Ropes < 2 || in.Ropes > 12:
		return fmt.Errorf("%d ropes: a traction lift has 2 to 12", in.Ropes)
	case in.Compensation < 0 || in.Cable < 0:
		return errors.New("the compensation and cable masses must be zero or more")
	case in.Wrap > 360:
		return fmt.Errorf("a wrap of %v degrees is more than once round", in.Wrap)
	case in.Braking >= G:
		return fmt.Errorf("a braking deceleration of %v m/s2 is past free fall", in.Braking)
	}
	return in.Groove.Check()
}

// sides are the rope tensions at the sheave, N, with the car at the bottom or the top.
func (in Install) sides(carMass, cwMass float64, carAtBottom bool, carAcc, cwAcc float64) (car, cw float64) {
	ropes := float64(in.Ropes) * in.RopeMass * in.Travel
	r := float64(in.Roping)
	carRope, cwRope := ropes, 0.0
	carComp, cwComp := 0.0, in.Compensation*in.Travel
	carCable := in.Cable * in.Travel / 2
	if !carAtBottom {
		carRope, cwRope = 0, ropes
		carComp, cwComp = in.Compensation*in.Travel, 0
		carCable = 0
	}
	car = (carMass*(G+carAcc)+(carComp+carCable)*G)/r + carRope*G
	cw = (cwMass*(G+cwAcc)+cwComp*G)/r + cwRope*G
	return car, cw
}

// Case is one of the three conditions with the ratio of tensions it gives.
type Case struct {
	Name     string
	Mu, F    float64
	Limit    float64 // e^(f alpha)
	Ratio    float64 // T1/T2
	MustGrip bool    // the ropes must hold: ratio at most the limit; else they must slip
	Holds    bool    // the condition is met
}

// Margin is how far the case is from failing, as a share of the limit.
func (c Case) Margin() float64 {
	if c.MustGrip {
		return (c.Limit - c.Ratio) / c.Limit
	}
	return (c.Ratio - c.Limit) / c.Limit
}

// Check works out the three cases of EN 81-50: the car loaded to 125 percent at the bottom
// landing, an emergency stop with the full car at the bottom or the empty car at the top,
// whichever pulls harder, and the car held while the counterweight rests on its buffer.
func Check(in Install) ([]Case, error) {
	if err := in.Check(); err != nil {
		return nil, err
	}
	alpha := rad(in.Wrap)
	cw := in.Counterweight()
	mk := func(name string, mu float64, ratio float64, grip bool) Case {
		f := in.Groove.Factor(mu)
		c := Case{Name: name, Mu: mu, F: f, Limit: math.Exp(f * alpha), Ratio: ratio, MustGrip: grip}
		if grip {
			c.Holds = c.Ratio <= c.Limit
		} else {
			c.Holds = c.Ratio >= c.Limit
		}
		return c
	}
	t1, t2 := in.sides(in.CarMass+1.25*in.Load, cw, true, 0, 0)
	loading := mk("car loading at 125 percent", MuLoading, ratio(t1, t2), true)
	a := in.Braking
	// the full car stopping on its way down at the bottom: the car side grows, the
	// counterweight side, slowing on its way up, eases
	t1, t2 = in.sides(in.CarMass+in.Load, cw, true, a, -a)
	down := ratio(t1, t2)
	// the empty car stopping on its way up at the top: the counterweight is heavier
	t1, t2 = in.sides(in.CarMass, cw, false, -a, a)
	up := ratio(t1, t2)
	braking := mk("emergency braking", MuBraking(in.Speed), math.Max(down, up), true)
	// the counterweight on its buffer and the machine turning up: the empty car at the top
	// hangs on its side with the compensation and half the cable below it, only the ropes
	// down to the counterweight on the other
	ropes := float64(in.Ropes) * in.RopeMass * in.Travel
	carSide := (in.CarMass + in.Compensation*in.Travel + in.Cable*in.Travel/2) * G / float64(in.Roping)
	cwSide := ropes * G
	stalled := mk("car stalled, counterweight on its buffer", MuStalled, carSide/cwSide, false)
	return []Case{loading, braking, stalled}, nil
}

func ratio(a, b float64) float64 {
	if a < b {
		a, b = b, a
	}
	return a / b
}
