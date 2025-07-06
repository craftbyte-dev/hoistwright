// Package config reads a building file: the floors, who is on them, and the lift groups
// that serve them, written in JSON with a unit on every quantity.
//
// Every mistake is reported with the path to the key, such as groups[1].speed, so a long
// file can be put right without hunting.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/hoistwright/building"
	"github.com/craftbyte-dev/hoistwright/car"
	"github.com/craftbyte-dev/hoistwright/criteria"
	"github.com/craftbyte-dev/hoistwright/door"
	"github.com/craftbyte-dev/hoistwright/motion"
	"github.com/craftbyte-dev/hoistwright/safety"
	"github.com/craftbyte-dev/hoistwright/sim"
	"github.com/craftbyte-dev/hoistwright/traction"
	"github.com/craftbyte-dev/hoistwright/units"
)

// File is a building file read and checked.
type File struct {
	Building building.Building
	// Templates are the building's own traffic templates, used before the built in ones.
	Templates []sim.Template
	// Criteria are the standards of service the design is checked against.
	Criteria criteria.Criteria
}

type rawFloor struct {
	Name       string   `json:"name"`
	Run        string   `json:"run"`
	Level      string   `json:"level"`
	Height     string   `json:"height"`
	Population *float64 `json:"population"`
	Entrance   bool     `json:"entrance"`
}

type rawDoor struct {
	Kind  string `json:"kind"`
	Width string `json:"width"`
	Open  string `json:"open"`
	Close string `json:"close"`
}

type rawGroup struct {
	Name           string           `json:"name"`
	Cars           int              `json:"cars"`
	Serves         []string         `json:"serves"`
	Load           string           `json:"load"`
	Width          string           `json:"width"`
	Depth          string           `json:"depth"`
	Speed          string           `json:"speed"`
	Acceleration   string           `json:"acceleration"`
	Jerk           string           `json:"jerk"`
	Door           *rawDoor         `json:"door"`
	StartDelay     string           `json:"startDelay"`
	AdvanceOpening string           `json:"advanceOpening"`
	Transfer       string           `json:"transfer"`
	Loading        float64          `json:"loading"`
	Home           string           `json:"home"`
	Machine        *rawMachine      `json:"machine"`
	Firefighting   *rawFirefighting `json:"firefighting"`
}

type rawFirefighting struct {
	Access    string `json:"access"`
	Stretcher bool   `json:"stretcher"`
}

type rawGroove struct {
	Kind     string  `json:"kind"`
	Undercut float64 `json:"undercut"`
	Angle    float64 `json:"angle"`
}

type rawMachine struct {
	CarMass        string     `json:"carMass"`
	Balance        float64    `json:"balance"`
	Roping         int        `json:"roping"`
	Ropes          int        `json:"ropes"`
	RopeDiameter   string     `json:"ropeDiameter"`
	RopeMass       string     `json:"ropeMass"`
	BreakingLoad   string     `json:"breakingLoad"`
	Compensation   *string    `json:"compensation"`
	Cable          string     `json:"cable"`
	Sheave         string     `json:"sheave"`
	Groove         *rawGroove `json:"groove"`
	Wrap           float64    `json:"wrap"`
	Braking        string     `json:"braking"`
	Travel         string     `json:"travel"`
	Efficiency     float64    `json:"efficiency"`
	Gear           float64    `json:"gear"`
	Regenerative   bool       `json:"regenerative"`
	Idle           string     `json:"idle"`
	Buffer         string     `json:"buffer"`
	CaptiveRoller  bool       `json:"captiveRoller"`
	SimplePulleys  int        `json:"simplePulleys"`
	ReversePulleys int        `json:"reversePulleys"`
	PulleyDiameter string     `json:"pulleyDiameter"`
}

type rawPeriod struct {
	Minutes    float64 `json:"minutes"`
	Rate       float64 `json:"rate"`
	Incoming   float64 `json:"incoming"`
	Outgoing   float64 `json:"outgoing"`
	Interfloor float64 `json:"interfloor"`
}

type rawTemplate struct {
	Name    string      `json:"name"`
	About   string      `json:"about"`
	Periods []rawPeriod `json:"periods"`
}

type rawCriteria struct {
	Use      string   `json:"use"`
	Handling *float64 `json:"handling"`
	Interval string   `json:"interval"`
	Waiting  string   `json:"waiting"`
	Over60   *float64 `json:"over60"`
	MinLoad  string   `json:"minLoad"`
}

type raw struct {
	Name      string        `json:"name"`
	Units     string        `json:"units"`
	Floors    []rawFloor    `json:"floors"`
	Groups    []rawGroup    `json:"groups"`
	Templates []rawTemplate `json:"templates"`
	Criteria  *rawCriteria  `json:"criteria"`
}

// Defaults for what a group may leave out.
const (
	DefaultJerk       = 1.5 // m/s3
	DefaultStartDelay = 0.5 // s
)

// DefaultAccel is the acceleration a drive of the given rated speed usually has: gentler
// for slow cars, brisker for the fast ones of tall buildings.
func DefaultAccel(speed float64) float64 {
	switch {
	case speed <= 1.6:
		return 0.8
	case speed < 5:
		return 1.0
	}
	return 1.2
}

// DefaultDoorWidth is the clear opening usual for a rated load.
func DefaultDoorWidth(load float64) float64 {
	switch {
	case load >= 1000:
		return 1.1
	case load >= 630:
		return 0.9
	}
	return 0.8
}

// Load reads a building file from disk.
func Load(path string) (File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return File{}, err
	}
	f, err := Parse(data)
	if err != nil {
		return File{}, fmt.Errorf("%s: %w", path, err)
	}
	return f, nil
}

// Parse reads a building file.
func Parse(data []byte) (File, error) {
	var r raw
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return File{}, jsonError(data, err)
	}
	if dec.More() {
		return File{}, errors.New("more than one JSON value in the file")
	}
	var f File
	b := &f.Building
	b.Name = r.Name
	sys, err := units.SystemNamed(r.Units)
	if err != nil {
		return File{}, fmt.Errorf("units: %v", err)
	}
	b.Units = sys
	if len(r.Floors) == 0 {
		return File{}, errors.New("floors: a building needs its floors")
	}
	for i, rf := range r.Floors {
		floors, err := floorsOf(fmt.Sprintf("floors[%d]", i), rf)
		if err != nil {
			return File{}, err
		}
		b.Floors = append(b.Floors, floors...)
	}
	if len(r.Groups) == 0 {
		return File{}, errors.New("groups: a building needs at least one lift group")
	}
	for i, rg := range r.Groups {
		g, err := groupOf(fmt.Sprintf("groups[%d]", i), rg, b)
		if err != nil {
			return File{}, err
		}
		b.Groups = append(b.Groups, g)
	}
	if err := b.Check(); err != nil {
		return File{}, err
	}
	seen := map[string]bool{}
	for i, rt := range r.Templates {
		t, err := templateOf(fmt.Sprintf("templates[%d]", i), rt)
		if err != nil {
			return File{}, err
		}
		key := strings.ToLower(t.Name)
		if seen[key] {
			return File{}, fmt.Errorf("templates[%d].name: two templates are named %q", i, t.Name)
		}
		seen[key] = true
		f.Templates = append(f.Templates, t)
	}
	if f.Criteria, err = criteriaOf(r.Criteria); err != nil {
		return File{}, err
	}
	return f, nil
}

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

var runPattern = regexp.MustCompile(`^([A-Za-z]*)(\d+)\s*-\s*([A-Za-z]*)(\d+)$`)

// Run expands a run of floor names such as "1-12" or "L3-L9".
func Run(text string) ([]string, error) {
	m := runPattern.FindStringSubmatch(strings.TrimSpace(text))
	if m == nil {
		return nil, fmt.Errorf("%q is not a run of floors such as 1-12", text)
	}
	if m[3] != "" && !strings.EqualFold(m[1], m[3]) {
		return nil, fmt.Errorf("%q starts and ends with different letters", text)
	}
	from, _ := strconv.Atoi(m[2])
	to, err := strconv.Atoi(m[4])
	if err != nil || to < from || to-from > 500 {
		return nil, fmt.Errorf("%q does not run upward over at most 500 floors", text)
	}
	out := make([]string, 0, to-from+1)
	for n := from; n <= to; n++ {
		out = append(out, m[1]+strconv.Itoa(n))
	}
	return out, nil
}

func floorsOf(path string, rf rawFloor) ([]building.Floor, error) {
	level, err := quantity(path+".level", rf.Level, units.Length, true, true)
	if err != nil {
		return nil, err
	}
	pop := 0.0
	if rf.Population != nil {
		pop = *rf.Population
		if pop < 0 || math.IsNaN(pop) {
			return nil, fmt.Errorf("%s.population: %v is below zero", path, pop)
		}
	}
	if rf.Run == "" {
		if rf.Height != "" {
			return nil, fmt.Errorf("%s.height: only a run of floors takes a height", path)
		}
		if strings.TrimSpace(rf.Name) == "" {
			return nil, fmt.Errorf("%s.name: is needed", path)
		}
		return []building.Floor{{Name: rf.Name, Level: level, Population: pop, Entrance: rf.Entrance}}, nil
	}
	if rf.Name != "" {
		return nil, fmt.Errorf("%s: give a name or a run, not both", path)
	}
	names, err := Run(rf.Run)
	if err != nil {
		return nil, fmt.Errorf("%s.run: %v", path, err)
	}
	height, err := quantity(path+".height", rf.Height, units.Length, true, false)
	if err != nil {
		return nil, err
	}
	if height == 0 {
		return nil, fmt.Errorf("%s.height: must be more than zero", path)
	}
	out := make([]building.Floor, len(names))
	for i, n := range names {
		out[i] = building.Floor{Name: n, Level: level + float64(i)*height, Population: pop, Entrance: rf.Entrance}
	}
	return out, nil
}

// serves expands a group's list of floors, where an entry may be a name, a run or "all".
func serves(path string, list []string, b *building.Building) ([]string, error) {
	var out []string
	for i, s := range list {
		switch {
		case strings.EqualFold(strings.TrimSpace(s), "all"):
			for _, f := range b.Floors {
				out = append(out, f.Name)
			}
		case b.Index(s) >= 0:
			out = append(out, s)
		case runPattern.MatchString(strings.TrimSpace(s)):
			names, err := Run(s)
			if err != nil {
				return nil, fmt.Errorf("%s[%d]: %v", path, i, err)
			}
			out = append(out, names...)
		default:
			return nil, fmt.Errorf("%s[%d]: %q is not a floor of the building", path, i, s)
		}
	}
	return out, nil
}

func groupOf(path string, rg rawGroup, b *building.Building) (building.Group, error) {
	g := building.Group{Name: rg.Name, Cars: rg.Cars, Loading: rg.Loading, Home: rg.Home}
	if g.Name == "" {
		g.Name = string(rune('A' + len(b.Groups)%26))
	}
	if rg.Cars < 1 || rg.Cars > 16 {
		return g, fmt.Errorf("%s.cars: %d is not a number of cars in a group (1 to 16)", path, rg.Cars)
	}
	var err error
	if g.Serves, err = serves(path+".serves", rg.Serves, b); err != nil {
		return g, err
	}
	if g.Car.Load, err = quantity(path+".load", rg.Load, units.Mass, true, false); err != nil {
		return g, err
	}
	if g.Car.Width, err = quantity(path+".width", rg.Width, units.Length, false, false); err != nil {
		return g, err
	}
	if g.Car.Depth, err = quantity(path+".depth", rg.Depth, units.Length, false, false); err != nil {
		return g, err
	}
	if _, err := g.Car.Area(); err != nil {
		return g, fmt.Errorf("%s.load: %v", path, err)
	}
	if g.Drive, err = driveOf(path, rg); err != nil {
		return g, err
	}
	if g.Door, err = doorOf(path+".door", rg.Door, g.Car.Load); err != nil {
		return g, err
	}
	g.StartDelay = DefaultStartDelay
	if rg.StartDelay != "" {
		if g.StartDelay, err = quantity(path+".startDelay", rg.StartDelay, units.Duration, true, false); err != nil {
			return g, err
		}
	}
	if g.Transfer, err = quantity(path+".transfer", rg.Transfer, units.Duration, false, false); err != nil {
		return g, err
	}
	if g.AdvanceOpening, err = quantity(path+".advanceOpening", rg.AdvanceOpening, units.Duration, false, false); err != nil {
		return g, err
	}
	if rg.Loading < 0 || rg.Loading > 1 || math.IsNaN(rg.Loading) {
		return g, fmt.Errorf("%s.loading: %v is not a share between 0 and 1", path, rg.Loading)
	}
	if rg.Firefighting != nil {
		ff := building.Firefighting{Access: rg.Firefighting.Access, Stretcher: rg.Firefighting.Stretcher}
		if ff.Access != "" && b.Index(ff.Access) < 0 {
			return g, fmt.Errorf("%s.firefighting.access: %q is not a floor of the building", path, ff.Access)
		}
		g.Firefighting = &ff
	}
	if rg.Machine != nil {
		m, err := machineOf(path+".machine", *rg.Machine)
		if err != nil {
			return g, err
		}
		g.Machine = &m
	}
	return g, nil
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

// quantity reads one value. Unless negative is allowed it must not be below zero.
func quantity(path, text string, kind units.Kind, required, negative bool) (float64, error) {
	if text == "" {
		if required {
			return 0, fmt.Errorf("%s: is needed", path)
		}
		return 0, nil
	}
	v, err := units.Parse(text, kind)
	if err != nil {
		return 0, fmt.Errorf("%s: %v", path, err)
	}
	if v < 0 && !negative {
		return 0, fmt.Errorf("%s: %s is below zero", path, text)
	}
	return v, nil
}

// jsonError turns a decoding error into one that names a line or a key.
func jsonError(data []byte, err error) error {
	var syn *json.SyntaxError
	var typ *json.UnmarshalTypeError
	switch {
	case errors.As(err, &syn):
		line := 1 + bytes.Count(data[:syn.Offset], []byte("\n"))
		return fmt.Errorf("line %d: %v", line, syn)
	case errors.As(err, &typ):
		return fmt.Errorf("%s: wanted a %v, found a JSON %s", typ.Field, typ.Type, typ.Value)
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		return fmt.Errorf("unknown key %s", strings.TrimPrefix(err.Error(), "json: unknown field "))
	case errors.Is(err, io.EOF):
		return errors.New("the file is empty")
	case errors.Is(err, io.ErrUnexpectedEOF):
		return errors.New("the file ends before its JSON does")
	}
	return err
}

// StandardCar fills in a group's car size from the ISO 4190 table when none is given.
func StandardCar(c car.Car) car.Car {
	if c.Width != 0 || c.Depth != 0 {
		return c
	}
	if s, ok := car.StandardFor(c.Load); ok {
		c.Width, c.Depth = s.Width, s.Depth
	}
	return c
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
