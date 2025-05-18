// Package drive sizes a traction lift's machine: the force it must hold, the power it
// draws running and accelerating, the torque at its sheave and the speed it turns.
package drive

import (
	"fmt"
	"math"
)

// G is standard gravity, m/s2.
const G = 9.80665

// Rotating is the share added to the moving masses for the sheave, motor and pulleys that
// turn with them; a tenth is usual for a gearless machine.
const Rotating = 0.10

// Machine is what sizing needs.
type Machine struct {
	CarMass, Load float64 // kg
	Balance       float64 // share of the load in the counterweight
	Roping        int
	Ropes         int
	RopeMass      float64 // kg a metre of each rope
	Travel        float64 // m
	Speed         float64 // rated, m/s
	Accel         float64 // m/s2
	Sheave        float64 // m
	Gear          float64 // reduction from motor to sheave; 0 or 1 for gearless
	Efficiency    float64 // of the whole drive, 0 to 1
}

// Check reports a machine that cannot be sized.
func (m Machine) Check() error {
	for _, f := range []struct {
		name string
		v    float64
	}{{"car mass", m.CarMass}, {"rated load", m.Load}, {"rated speed", m.Speed}, {"acceleration", m.Accel},
		{"sheave", m.Sheave}, {"travel", m.Travel}} {
		if !(f.v > 0) || math.IsInf(f.v, 0) {
			return fmt.Errorf("the %s must be more than zero, not %v", f.name, f.v)
		}
	}
	switch {
	case !(m.Balance >= 0.3) || m.Balance > 0.6:
		return fmt.Errorf("a balance of %v is outside 0.3 to 0.6", m.Balance)
	case m.Roping != 1 && m.Roping != 2:
		return fmt.Errorf("roping of %d to one: give 1 or 2", m.Roping)
	case m.Ropes < 1 || m.RopeMass < 0:
		return fmt.Errorf("%d ropes of %v kg a metre", m.Ropes, m.RopeMass)
	case !(m.Efficiency > 0) || m.Efficiency > 1:
		return fmt.Errorf("an efficiency of %v is not a share between 0 and 1", m.Efficiency)
	case m.Gear < 0:
		return fmt.Errorf("a gear ratio of %v", m.Gear)
	}
	return nil
}

// Sizing is what the machine must do.
type Sizing struct {
	Unbalance   float64 // N the machine holds with the worse of a full car up and an empty car down
	FullUp      bool    // the full car is the worse case
	MovingMass  float64 // kg of everything the machine accelerates, rotating parts included
	Running     float64 // W drawn at rated speed against the unbalance
	Peak        float64 // W drawn at the end of acceleration
	Regenerated float64 // W given back running the heavier side down at rated speed
	SheaveRPM   float64
	MotorRPM    float64
	Torque      float64 // N m at the sheave at rated speed
	PeakTorque  float64 // N m at the sheave while accelerating
	Motor       float64 // W, the next standard motor rating at or above the running power
}

// Motors are standard motor ratings, W.
var Motors = []float64{3700, 5500, 7500, 11000, 15000, 18500, 22000, 30000, 37000, 45000, 55000, 75000,
	90000, 110000, 132000, 160000, 200000, 250000}

// Size works out what the machine must do.
func Size(m Machine) (Sizing, error) {
	if err := m.Check(); err != nil {
		return Sizing{}, err
	}
	var s Sizing
	up := (1 - m.Balance) * m.Load // the full car outweighs the counterweight by this
	down := m.Balance * m.Load     // the counterweight outweighs the empty car by this
	s.FullUp = up >= down
	s.Unbalance = math.Max(up, down) * G
	r := float64(m.Roping)
	cw := m.CarMass + m.Balance*m.Load
	rope := 2 * r * r * float64(m.Ropes) * m.RopeMass * m.Travel
	s.MovingMass = (m.CarMass + m.Load + cw + rope) * (1 + Rotating)
	s.Running = s.Unbalance * m.Speed / m.Efficiency
	s.Peak = (s.Unbalance + s.MovingMass*m.Accel) * m.Speed / m.Efficiency
	s.Regenerated = s.Unbalance * m.Speed * m.Efficiency
	s.SheaveRPM = m.Speed * r * 60 / (math.Pi * m.Sheave)
	gear := m.Gear
	if gear == 0 {
		gear = 1
	}
	s.MotorRPM = s.SheaveRPM * gear
	radius := m.Sheave / 2
	s.Torque = s.Unbalance / r * radius
	s.PeakTorque = (s.Unbalance + s.MovingMass*m.Accel) / r * radius
	s.Motor = Motors[len(Motors)-1]
	for _, w := range Motors {
		if w >= s.Running-1e-9 {
			s.Motor = w
			break
		}
	}
	return s, nil
}
