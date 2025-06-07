// Package units reads and writes the quantities a lift installation is described in.
//
// Values are held in SI base units: metres, metres a second and its derivatives,
// kilograms, seconds, square metres, watts, joules and newtons. A building file can be
// written in metric or US units, or a mix, and every reader goes through Parse so a
// missing or wrong unit is reported the same way everywhere.
package units

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Kind is what a quantity measures.
type Kind int

const (
	Length Kind = iota
	Speed
	Acceleration
	Jerk
	Mass
	Duration
	Area
	Power
	Energy
	Force
	LinearMass
)

var kindNames = [...]string{
	"length", "speed", "acceleration", "jerk", "mass", "duration", "area", "power", "energy",
	"force", "mass a length",
}

func (k Kind) String() string {
	if k < 0 || int(k) >= len(kindNames) {
		return fmt.Sprintf("Kind(%d)", int(k))
	}
	return kindNames[k]
}

// Conversion factors to SI, and standard gravity.
const (
	Inch   = 0.0254
	Foot   = 0.3048
	Pound  = 0.45359237
	Minute = 60.0
	Hour   = 3600.0
	G      = 9.80665
)

var factors = map[Kind]map[string]float64{
	Length: {
		"m": 1, "metre": 1, "metres": 1, "meter": 1, "meters": 1,
		"mm": 0.001, "cm": 0.01, "km": 1000,
		"ft": Foot, "foot": Foot, "feet": Foot, "in": Inch, "inch": Inch, "inches": Inch,
	},
	Speed: {
		"m/s": 1, "m/min": 1 / Minute, "km/h": 1000 / Hour,
		"ft/s": Foot, "ft/min": Foot / Minute, "fpm": Foot / Minute, "mph": 1609.344 / Hour,
	},
	Acceleration: {
		"m/s2": 1, "m/s^2": 1, "ft/s2": Foot, "ft/s^2": Foot, "g": G,
	},
	Jerk: {
		"m/s3": 1, "m/s^3": 1, "ft/s3": Foot, "ft/s^3": Foot,
	},
	Mass: {
		"kg": 1, "t": 1000, "tonne": 1000, "tonnes": 1000,
		"lb": Pound, "lbs": Pound, "pound": Pound, "pounds": Pound,
	},
	Duration: {
		"s": 1, "sec": 1, "secs": 1, "ms": 0.001, "min": Minute, "mins": Minute,
		"h": Hour, "hr": Hour, "hrs": Hour, "hours": Hour,
	},
	Area: {
		"m2": 1, "m^2": 1, "mm2": 1e-6, "mm^2": 1e-6, "cm2": 1e-4,
		"ft2": Foot * Foot, "ft^2": Foot * Foot, "sq ft": Foot * Foot, "in2": Inch * Inch,
	},
	Power: {
		"w": 1, "kw": 1000, "mw": 1e6, "hp": 745.6998715822702,
	},
	Energy: {
		"j": 1, "kj": 1000, "mj": 1e6, "wh": Hour, "kwh": 1000 * Hour, "mwh": 1e6 * Hour,
	},
	Force: {
		"n": 1, "kn": 1000, "lbf": Pound * G, "kgf": G,
	},
	LinearMass: {
		"kg/m": 1, "g/m": 0.001, "lb/ft": Pound / Foot,
	},
}

// examples are named in the message for a quantity written without a unit.
var examples = map[Kind]string{
	Length: "m or ft", Speed: "m/s or fpm", Acceleration: "m/s2 or ft/s2",
	Jerk: "m/s3 or ft/s3", Mass: "kg or lb", Duration: "s or min", Area: "m2 or ft2",
	Power: "kW or hp", Energy: "kWh or J", Force: "kN or lbf", LinearMass: "kg/m or lb/ft",
}

var number = regexp.MustCompile(`^[-+]?(\d+(\.\d*)?|\.\d+)([eE][-+]?\d+)?`)

// Parse reads a quantity such as "2.5 m/s", "3500lb" or "1.2 s" and returns it in SI.
func Parse(text string, kind Kind) (float64, error) {
	table, ok := factors[kind]
	if !ok {
		return 0, fmt.Errorf("no quantity of kind %v", kind)
	}
	s := strings.TrimSpace(text)
	num := number.FindString(s)
	if num == "" {
		return 0, fmt.Errorf("%q is not a %v: it does not start with a number", text, kind)
	}
	v, err := strconv.ParseFloat(num, 64)
	if err != nil || math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, fmt.Errorf("%q is not a %v: %s is out of range", text, kind, num)
	}
	unit := strings.ToLower(strings.Join(strings.Fields(s[len(num):]), " "))
	if unit == "" {
		return 0, fmt.Errorf("%q needs a unit of %v, such as %s", text, kind, examples[kind])
	}
	f, ok := table[unit]
	if !ok {
		return 0, fmt.Errorf("%q is not a %v: %q is not a unit of %v (%s)",
			text, kind, unit, kind, strings.Join(Names(kind), ", "))
	}
	return v * f, nil
}

// Positive reads a quantity that must be greater than zero.
func Positive(text string, kind Kind) (float64, error) {
	v, err := Parse(text, kind)
	if err != nil {
		return 0, err
	}
	if v <= 0 {
		return 0, fmt.Errorf("%q must be more than zero", text)
	}
	return v, nil
}

// Names lists the units of a kind in order.
func Names(kind Kind) []string {
	out := make([]string, 0, len(factors[kind]))
	for n := range factors[kind] {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Factor is the SI value of one unit of a kind, and whether the unit is known.
func Factor(kind Kind, unit string) (float64, bool) {
	f, ok := factors[kind][strings.ToLower(unit)]
	return f, ok
}

// In converts an SI value to the named unit. It panics on a unit it does not know, since
// the units it is called with are written in the program, not read.
func In(v float64, kind Kind, unit string) float64 {
	f, ok := Factor(kind, unit)
	if !ok {
		panic(fmt.Sprintf("units: no %v unit %q", kind, unit))
	}
	return v / f
}

// Format writes an SI value in the named unit to the given decimals, never as -0.
func Format(v float64, kind Kind, unit string, decimals int) string {
	return Number(In(v, kind, unit), decimals) + " " + unit
}

// Number writes a plain number to the given decimals, never as -0.
func Number(x float64, decimals int) string {
	s := strconv.FormatFloat(x, 'f', decimals, 64)
	if strings.Trim(s, "-0.") == "" {
		s = strings.TrimPrefix(s, "-")
	}
	return s
}

// System is the set of units a report is written in.
type System struct {
	Name                                          string
	Length, Speed, Acceleration, Jerk, Mass, Area string
	Power, Energy, Force, LinearMass              string
}

// The two systems a building file can ask its reports in.
var (
	Metric = System{Name: "si", Length: "m", Speed: "m/s", Acceleration: "m/s2", Jerk: "m/s3",
		Mass: "kg", Area: "m2", Power: "kW", Energy: "kWh", Force: "kN", LinearMass: "kg/m"}
	US = System{Name: "us", Length: "ft", Speed: "fpm", Acceleration: "ft/s2", Jerk: "ft/s3",
		Mass: "lb", Area: "ft2", Power: "hp", Energy: "kWh", Force: "lbf", LinearMass: "lb/ft"}
)

// SystemNamed returns the system for "si" or "us".
func SystemNamed(name string) (System, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "si", "metric":
		return Metric, nil
	case "us", "imperial":
		return US, nil
	}
	return System{}, fmt.Errorf("units %q is neither si nor us", name)
}

// Unit is the system's unit for a kind; durations are always seconds.
func (s System) Unit(kind Kind) string {
	switch kind {
	case Length:
		return s.Length
	case Speed:
		return s.Speed
	case Acceleration:
		return s.Acceleration
	case Jerk:
		return s.Jerk
	case Mass:
		return s.Mass
	case Area:
		return s.Area
	case Power:
		return s.Power
	case Energy:
		return s.Energy
	case Force:
		return s.Force
	case LinearMass:
		return s.LinearMass
	}
	return "s"
}

// Show writes an SI value in the system's unit for its kind.
func (s System) Show(v float64, kind Kind, decimals int) string {
	return Format(v, kind, s.Unit(kind), decimals)
}

// decimals is how finely each unit is usually written.
var decimals = map[string]int{
	"m": 2, "ft": 1, "m/s": 2, "fpm": 0, "m/s2": 2, "ft/s2": 1, "m/s3": 2, "ft/s3": 1,
	"kg": 0, "lb": 0, "m2": 2, "ft2": 1, "kW": 1, "hp": 1, "kWh": 2, "kN": 2, "lbf": 0,
	"kg/m": 2, "lb/ft": 2,
}

// Decimals is how finely the system's unit for a kind is usually written.
func (s System) Decimals(kind Kind) int {
	if d, ok := decimals[s.Unit(kind)]; ok {
		return d
	}
	return 1
}

// Write writes an SI value in the system's unit for its kind, to the precision usual for
// that unit.
func (s System) Write(v float64, kind Kind) string {
	return Format(v, kind, s.Unit(kind), s.Decimals(kind))
}
