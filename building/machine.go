package building

import (
	"math"

	"github.com/craftbyte-dev/hoistwright/drive"
	"github.com/craftbyte-dev/hoistwright/energy"
	"github.com/craftbyte-dev/hoistwright/ropes"
	"github.com/craftbyte-dev/hoistwright/safety"
	"github.com/craftbyte-dev/hoistwright/traction"
)

// Machine is the drive and roping of a traction group. Any figure left at zero is taken
// from the usual practice for the car, and Assumed lists which, so a report can say so.
type Machine struct {
	CarMass      float64 // kg, the empty car with its sling
	Balance      float64 // share of the rated load in the counterweight
	Roping       int
	Ropes        int
	RopeDiameter float64 // m
	RopeMass     float64 // kg a metre of each rope
	BreakingLoad float64 // N, the least breaking load of each rope
	Compensation float64 // kg a metre
	// CompensationGiven is set when the file says what compensation there is, even none.
	CompensationGiven bool
	Cable             float64 // kg a metre of travelling cable
	Sheave            float64 // m, the traction sheave's pitch diameter
	Groove            traction.Groove
	Wrap              float64 // degrees
	Braking           float64 // m/s2 in an emergency stop
	Travel            float64 // m
	Efficiency        float64 // of the machine and its sheaves, 0 to 1
	Gear              float64 // reduction from motor to sheave; 0 for gearless
	// Regenerative is set for a drive that returns braking energy to the supply.
	Regenerative bool
	// Idle is the power drawn standing, W; zero takes 150.
	Idle float64
	// Buffer is the kind of buffer, nil for the simplest the speed allows.
	Buffer *safety.BufferKind
	// CaptiveRoller is set for instantaneous gear whose rollers are held captive.
	CaptiveRoller  bool
	SimplePulleys  int     // pulleys the ropes bend round one way
	ReversePulleys int     // pulleys that bend them back the other way
	PulleyDiameter float64 // m
	Assumed        []string
}

// RopeMassFor is the usual mass a metre of a lift rope of the given diameter: about
// 0.0034 d^2 kg for d in mm, for eight strand ropes with a fibre core.
func RopeMassFor(d float64) float64 { return 0.0034 * math.Pow(d*1000, 2) }

// BreakingLoadFor is the usual least breaking load of such a rope of 1570 and 1770 MPa
// dual tensile wires: about 0.52 d^2 kN for d in mm.
func BreakingLoadFor(d float64) float64 { return 520 * math.Pow(d*1000, 2) }

// MachineOf is a group's machine with every figure filled in.
func (b *Building) MachineOf(g *Group) Machine {
	m := Machine{}
	if g.Machine != nil {
		m = *g.Machine
		m.Assumed = nil
	}
	assume := func(name string) { m.Assumed = append(m.Assumed, name) }
	if m.CarMass == 0 {
		m.CarMass = g.Car.Load + 300
		assume("car mass")
	}
	if m.Balance == 0 {
		m.Balance = 0.45
		assume("balance")
	}
	if m.Roping == 0 {
		m.Roping = 2
		assume("roping")
	}
	if m.RopeDiameter == 0 {
		m.RopeDiameter = 0.010
		assume("rope diameter")
	}
	if m.Ropes == 0 {
		m.Ropes = 6
		assume("ropes")
	}
	if m.RopeMass == 0 {
		m.RopeMass = RopeMassFor(m.RopeDiameter)
		assume("rope mass")
	}
	if m.BreakingLoad == 0 {
		m.BreakingLoad = BreakingLoadFor(m.RopeDiameter)
		assume("breaking load")
	}
	if m.Sheave == 0 {
		m.Sheave = 40 * m.RopeDiameter
		assume("sheave")
	}
	if m.PulleyDiameter == 0 {
		m.PulleyDiameter = m.Sheave
	}
	if m.Groove == (traction.Groove{}) {
		m.Groove = traction.Groove{Kind: traction.U, Undercut: 90, Angle: 30}
		assume("groove")
	}
	if m.Wrap == 0 {
		m.Wrap = 180
	}
	if m.Braking == 0 {
		m.Braking = 0.5
		assume("braking")
	}
	if m.Travel == 0 {
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, f := range b.Floors {
			for _, name := range g.Serves {
				if name == f.Name || b.Index(name) == b.Index(f.Name) {
					lo, hi = math.Min(lo, f.Level), math.Max(hi, f.Level)
				}
			}
		}
		m.Travel = hi - lo
	}
	// past about 30 m of travel the ropes' own weight is balanced by a chain below
	if !m.CompensationGiven && m.Travel > 30 {
		m.Compensation = float64(m.Ropes) * m.RopeMass
		assume("compensation")
	}
	if m.Cable == 0 {
		m.Cable = 1.0
		assume("cable")
	}
	if m.Efficiency == 0 {
		m.Efficiency = 0.85
		assume("efficiency")
	}
	if m.Idle == 0 {
		m.Idle = 150
		assume("idle power")
	}
	return m
}

// Install is the machine as the traction check sees it.
func (m Machine) Install(g *Group) traction.Install {
	return traction.Install{CarMass: m.CarMass, Load: g.Car.Load, Balance: m.Balance, Roping: m.Roping,
		Ropes: m.Ropes, RopeMass: m.RopeMass, Travel: m.Travel, Compensation: m.Compensation, Cable: m.Cable,
		Speed: g.Drive.Speed, Braking: m.Braking, Wrap: m.Wrap, Groove: m.Groove}
}

// Energy is the machine as the energy estimate sees it, its moving mass from the sizing.
func (m Machine) Energy(g *Group, moving float64) energy.Lift {
	return energy.Lift{CarMass: m.CarMass, Load: g.Car.Load, Balance: m.Balance, MovingMass: moving, Travel: m.Travel,
		Speed: g.Drive.Speed, Efficiency: m.Efficiency, Regenerative: m.Regenerative, Idle: m.Idle}
}

// Drive is the machine as the sizing sees it.
func (m Machine) Drive(g *Group) drive.Machine {
	return drive.Machine{CarMass: m.CarMass, Load: g.Car.Load, Balance: m.Balance, Roping: m.Roping, Ropes: m.Ropes,
		RopeMass: m.RopeMass, Travel: m.Travel, Speed: g.Drive.Speed, Accel: g.Drive.Accel, Sheave: m.Sheave,
		Gear: m.Gear, Efficiency: m.Efficiency}
}

// Suspension is the machine's roping as the safety factor check sees it.
func (m Machine) Suspension(g *Group) ropes.Suspension {
	return ropes.Suspension{CarMass: m.CarMass, Load: g.Car.Load, Roping: m.Roping, Ropes: m.Ropes,
		Diameter: m.RopeDiameter, RopeMass: m.RopeMass, BreakingLoad: m.BreakingLoad, Travel: m.Travel,
		Cable: m.Cable, Sheave: m.Sheave, Groove: m.Groove, SimplePulleys: m.SimplePulleys,
		ReversePulleys: m.ReversePulleys, PulleyDiameter: m.PulleyDiameter}
}
