package config

// The optional parts of a building file: its criteria, its own traffic templates, and the
// machine of each group.

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/hoistwright/building"
	"github.com/craftbyte-dev/hoistwright/criteria"
	"github.com/craftbyte-dev/hoistwright/door"
	"github.com/craftbyte-dev/hoistwright/motion"
	"github.com/craftbyte-dev/hoistwright/safety"
	"github.com/craftbyte-dev/hoistwright/sim"
	"github.com/craftbyte-dev/hoistwright/traction"
	"github.com/craftbyte-dev/hoistwright/units"
)

// criteriaOf reads the standards of service: those for the building's use, with any of
// them set apart.
func criteriaOf(rc *rawCriteria) (criteria.Criteria, error) {
	if rc == nil {
		return criteria.ForUse("")
	}
	c, err := criteria.ForUse(rc.Use)
	if err != nil {
		return c, fmt.Errorf("criteria.use: %v", err)
	}
	if rc.Handling != nil {
		c.Handling = *rc.Handling
	}
	if rc.Over60 != nil {
		c.Over60 = *rc.Over60 / 100
	}
	if rc.Interval != "" {
		if c.Interval, err = quantity("criteria.interval", rc.Interval, units.Duration, true, false); err != nil {
			return c, err
		}
	}
	if rc.Waiting != "" {
		if c.Waiting, err = quantity("criteria.waiting", rc.Waiting, units.Duration, true, false); err != nil {
			return c, err
		}
	}
	if rc.MinLoad != "" {
		if c.MinLoad, err = quantity("criteria.minLoad", rc.MinLoad, units.Mass, true, false); err != nil {
			return c, err
		}
	}
	if err := c.Check(); err != nil {
		return c, fmt.Errorf("criteria: %v", err)
	}
	return c, nil
}

func templateOf(path string, rt rawTemplate) (sim.Template, error) {
	t := sim.Template{Name: strings.TrimSpace(rt.Name), About: rt.About}
	if t.Name == "" {
		return t, fmt.Errorf("%s.name: is needed", path)
	}
	if len(rt.Periods) == 0 {
		return t, fmt.Errorf("%s.periods: a template needs at least one period", path)
	}
	for _, p := range rt.Periods {
		t.Periods = append(t.Periods, sim.Period{Minutes: p.Minutes, Rate: p.Rate,
			Mix: sim.Mix{Incoming: p.Incoming, Outgoing: p.Outgoing, Interfloor: p.Interfloor}})
	}
	if err := t.Check(); err != nil {
		return t, fmt.Errorf("%s: %v", path, err)
	}
	return t, nil
}

// Template finds a traffic template by name, the file's own first.
func (f File) Template(name string) (sim.Template, error) {
	for _, t := range f.Templates {
		if strings.EqualFold(t.Name, strings.TrimSpace(name)) {
			t.Periods = append([]sim.Period(nil), t.Periods...)
			return t, nil
		}
	}
	t, err := sim.TemplateNamed(name)
	if err != nil && len(f.Templates) > 0 {
		names := make([]string, len(f.Templates))
		for i, t := range f.Templates {
			names[i] = t.Name
		}
		return t, fmt.Errorf("%v, nor in the file (%s)", err, strings.Join(names, ", "))
	}
	return t, err
}

// machineOf reads a group's drive and roping; what is left out is filled in later from
// usual practice.
func machineOf(path string, rm rawMachine) (building.Machine, error) {
	var m building.Machine
	var err error
	fields := []struct {
		key  string
		text string
		kind units.Kind
		into *float64
	}{
		{"carMass", rm.CarMass, units.Mass, &m.CarMass},
		{"ropeDiameter", rm.RopeDiameter, units.Length, &m.RopeDiameter},
		{"ropeMass", rm.RopeMass, units.LinearMass, &m.RopeMass},
		{"breakingLoad", rm.BreakingLoad, units.Force, &m.BreakingLoad},
		{"cable", rm.Cable, units.LinearMass, &m.Cable},
		{"sheave", rm.Sheave, units.Length, &m.Sheave},
		{"braking", rm.Braking, units.Acceleration, &m.Braking},
		{"travel", rm.Travel, units.Length, &m.Travel},
		{"pulleyDiameter", rm.PulleyDiameter, units.Length, &m.PulleyDiameter},
		{"idle", rm.Idle, units.Power, &m.Idle},
	}
	for _, f := range fields {
		if *f.into, err = quantity(path+"."+f.key, f.text, f.kind, false, false); err != nil {
			return m, err
		}
	}
	if rm.Compensation != nil {
		m.CompensationGiven = true
		if m.Compensation, err = quantity(path+".compensation", *rm.Compensation, units.LinearMass, true, false); err != nil {
			return m, err
		}
	}
	switch {
	case rm.Balance != 0 && (rm.Balance < 0.3 || rm.Balance > 0.6):
		return m, fmt.Errorf("%s.balance: %v is outside the 0.3 to 0.6 counterweights are set to", path, rm.Balance)
	case rm.Roping != 0 && rm.Roping != 1 && rm.Roping != 2:
		return m, fmt.Errorf("%s.roping: %d to one; give 1 or 2", path, rm.Roping)
	case rm.Ropes != 0 && (rm.Ropes < 2 || rm.Ropes > 12):
		return m, fmt.Errorf("%s.ropes: %d; a traction lift has 2 to 12", path, rm.Ropes)
	case rm.Wrap < 0 || rm.Wrap > 360:
		return m, fmt.Errorf("%s.wrap: %v degrees is not a wrap", path, rm.Wrap)
	case rm.Efficiency < 0 || rm.Efficiency > 1:
		return m, fmt.Errorf("%s.efficiency: %v is not a share between 0 and 1", path, rm.Efficiency)
	case rm.Gear < 0 || rm.Gear > 100:
		return m, fmt.Errorf("%s.gear: %v is not a gear reduction", path, rm.Gear)
	case rm.SimplePulleys < 0 || rm.ReversePulleys < 0 || rm.SimplePulleys+rm.ReversePulleys > 10:
		return m, fmt.Errorf("%s: %d simple and %d reverse pulleys", path, rm.SimplePulleys, rm.ReversePulleys)
	}
	m.Balance, m.Roping, m.Ropes, m.Wrap, m.Efficiency = rm.Balance, rm.Roping, rm.Ropes, rm.Wrap, rm.Efficiency
	m.SimplePulleys, m.ReversePulleys, m.Gear = rm.SimplePulleys, rm.ReversePulleys, rm.Gear
	m.Regenerative = rm.Regenerative
	m.CaptiveRoller = rm.CaptiveRoller
	if rm.Buffer != "" {
		kind, err := bufferNamed(rm.Buffer)
		if err != nil {
			return m, fmt.Errorf("%s.buffer: %v", path, err)
		}
		m.Buffer = &kind
	}
	if rm.Groove != nil {
		switch strings.ToLower(strings.TrimSpace(rm.Groove.Kind)) {
		case "", "u", "semicircular":
			m.Groove.Kind = traction.U
		case "v", "vee":
			m.Groove.Kind = traction.V
		default:
			return m, fmt.Errorf("%s.groove.kind: %q is neither u nor v", path, rm.Groove.Kind)
		}
		m.Groove.Undercut, m.Groove.Angle = rm.Groove.Undercut, rm.Groove.Angle
		if err := m.Groove.Check(); err != nil {
			return m, fmt.Errorf("%s.groove: %v", path, err)
		}
	}
	return m, nil
}

func driveOf(path string, rg rawGroup) (motion.Drive, error) {
	var d motion.Drive
	var err error
	if d.Speed, err = quantity(path+".speed", rg.Speed, units.Speed, true, false); err != nil {
		return d, err
	}
	if d.Speed == 0 || d.Speed > 20 {
		return d, fmt.Errorf("%s.speed: %s is not the rated speed of a lift", path, rg.Speed)
	}
	d.Accel = DefaultAccel(d.Speed)
	if rg.Acceleration != "" {
		if d.Accel, err = quantity(path+".acceleration", rg.Acceleration, units.Acceleration, true, false); err != nil {
			return d, err
		}
	}
	d.Jerk = DefaultJerk
	if rg.Jerk != "" {
		if d.Jerk, err = quantity(path+".jerk", rg.Jerk, units.Jerk, true, false); err != nil {
			return d, err
		}
	}
	if d.Accel == 0 || d.Accel > 2.5 {
		return d, fmt.Errorf("%s.acceleration: %v m/s2 is not a lift's acceleration", path, d.Accel)
	}
	if d.Jerk == 0 || d.Jerk > 5 {
		return d, fmt.Errorf("%s.jerk: %v m/s3 is not a lift's jerk", path, d.Jerk)
	}
	return d, nil
}

func doorOf(path string, rd *rawDoor, load float64) (door.Door, error) {
	d := door.Door{Kind: door.Centre, Width: DefaultDoorWidth(load)}
	if rd == nil {
		return d, nil
	}
	var err error
	if d.Kind, err = door.KindNamed(rd.Kind); err != nil {
		return d, fmt.Errorf("%s.kind: %v", path, err)
	}
	if rd.Width != "" {
		if d.Width, err = quantity(path+".width", rd.Width, units.Length, true, false); err != nil {
			return d, err
		}
	}
	if d.Open, err = quantity(path+".open", rd.Open, units.Duration, false, false); err != nil {
		return d, err
	}
	if d.Close, err = quantity(path+".close", rd.Close, units.Duration, false, false); err != nil {
		return d, err
	}
	if _, _, err := d.Times(); err != nil {
		return d, fmt.Errorf("%s: %v", path, err)
	}
	return d, nil
}

// bufferNamed reads a kind of buffer.
func bufferNamed(name string) (safety.BufferKind, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "spring", "linear":
		return safety.Linear, nil
	case "polyurethane", "non linear", "nonlinear":
		return safety.NonLinear, nil
	case "oil", "hydraulic", "dissipation":
		return safety.Dissipation, nil
	}
	return 0, fmt.Errorf("%q is not spring, polyurethane or oil", name)
}
