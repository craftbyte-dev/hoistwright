package units_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/units"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v (within %v)", got, want, tol)
	}
}

func TestParseReadsEachKind(t *testing.T) {
	cases := []struct {
		text string
		kind units.Kind
		want float64
	}{
		{"3.6 m", units.Length, 3.6},
		{"12 ft", units.Length, 3.6576},
		{"1100mm", units.Length, 1.1},
		{"2.5 m/s", units.Speed, 2.5},
		{"500 fpm", units.Speed, 2.54},
		{"350 ft/min", units.Speed, 1.778},
		{"1 m/s2", units.Acceleration, 1},
		{"0.1 g", units.Acceleration, 0.980665},
		{"1.5 m/s^3", units.Jerk, 1.5},
		{"1275 kg", units.Mass, 1275},
		{"3500 lb", units.Mass, 1587.573295},
		{"2 t", units.Mass, 2000},
		{"1.2 s", units.Duration, 1.2},
		{"800 ms", units.Duration, 0.8},
		{"5 min", units.Duration, 300},
		{"2.9 m2", units.Area, 2.9},
		{"30 sq ft", units.Area, 2.787091},
		{"11 kW", units.Power, 11000},
		{"15 hp", units.Power, 11185.498074},
		{"1 kWh", units.Energy, 3.6e6},
		{"25 kN", units.Force, 25000},
		{"0.35 kg/m", units.LinearMass, 0.35},
		{"1 lb/ft", units.LinearMass, 1.488164},
		{"-0.5 m", units.Length, -0.5},
		{".75 s", units.Duration, 0.75},
		{"1e3 kg", units.Mass, 1000},
	}
	for _, c := range cases {
		got, err := units.Parse(c.text, c.kind)
		if err != nil {
			t.Fatalf("%q: %v", c.text, err)
		}
		near(t, got, c.want, 1e-6)
	}
}

func TestParseIgnoresCaseAndSpacing(t *testing.T) {
	got, err := units.Parse("  11   KW ", units.Power)
	if err != nil {
		t.Fatal(err)
	}
	near(t, got, 11000, 1e-9)
	got, err = units.Parse("30 sq   ft", units.Area)
	if err != nil {
		t.Fatal(err)
	}
	near(t, got, 30*units.Foot*units.Foot, 1e-12)
}

func TestParseRefusals(t *testing.T) {
	cases := []struct {
		text string
		kind units.Kind
		want string
	}{
		{"fast", units.Speed, "does not start with a number"},
		{"2.5", units.Speed, "needs a unit of speed, such as m/s or fpm"},
		{"2.5 m", units.Speed, `"m" is not a unit of speed`},
		{"1e999 m", units.Length, "out of range"},
		{"", units.Mass, "does not start with a number"},
	}
	for _, c := range cases {
		_, err := units.Parse(c.text, c.kind)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%q: got %v, want an error containing %q", c.text, err, c.want)
		}
	}
	if _, err := units.Parse("1 m", units.Kind(99)); err == nil {
		t.Fatal("an unknown kind was read")
	}
}

func TestPositiveRefusesZeroAndLess(t *testing.T) {
	if _, err := units.Positive("0 m/s", units.Speed); err == nil {
		t.Fatal("zero speed accepted")
	}
	if _, err := units.Positive("-1 kg", units.Mass); err == nil {
		t.Fatal("negative mass accepted")
	}
	if _, err := units.Positive("1 kg", units.Mass); err != nil {
		t.Fatal(err)
	}
	if _, err := units.Positive("one kg", units.Mass); err == nil {
		t.Fatal("a word was read as a number")
	}
}

func TestFormatRoundTripsAndNeverPrintsMinusZero(t *testing.T) {
	if got := units.Format(2.54, units.Speed, "fpm", 0); got != "500 fpm" {
		t.Fatalf("got %q", got)
	}
	if got := units.Format(-0.0001, units.Length, "m", 2); got != "0.00 m" {
		t.Fatalf("got %q", got)
	}
	if got := units.Number(-0.004, 2); got != "0.00" {
		t.Fatalf("got %q", got)
	}
	for _, kind := range []units.Kind{units.Length, units.Speed, units.Mass, units.Power} {
		for _, n := range units.Names(kind) {
			f, ok := units.Factor(kind, n)
			if !ok || f <= 0 {
				t.Fatalf("%v unit %q has factor %v", kind, n, f)
			}
			near(t, units.In(f, kind, n), 1, 1e-12)
		}
	}
}

func TestInPanicsOnAnUnknownUnit(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	units.In(1, units.Speed, "furlongs")
}

func TestSystems(t *testing.T) {
	us, err := units.SystemNamed("US")
	if err != nil || us.Name != "us" {
		t.Fatalf("got %v, %v", us, err)
	}
	si, err := units.SystemNamed("")
	if err != nil || si.Name != "si" {
		t.Fatalf("got %v, %v", si, err)
	}
	if _, err := units.SystemNamed("cubits"); err == nil {
		t.Fatal("cubits accepted")
	}
	if got := us.Show(2.5, units.Speed, 0); got != "492 fpm" {
		t.Fatalf("got %q", got)
	}
	if got := si.Show(1275, units.Mass, 0); got != "1275 kg" {
		t.Fatalf("got %q", got)
	}
	if us.Decimals(units.Speed) != 0 || si.Decimals(units.Speed) != 2 || si.Decimals(units.Duration) != 1 {
		t.Fatal("decimals by unit")
	}
	if got := us.Unit(units.Duration); got != "s" {
		t.Fatalf("durations in %q", got)
	}
	kinds := []units.Kind{units.Length, units.Speed, units.Acceleration, units.Jerk, units.Mass,
		units.Area, units.Power, units.Energy, units.Force, units.LinearMass}
	for _, k := range kinds {
		if _, ok := units.Factor(k, us.Unit(k)); !ok {
			t.Fatalf("US unit for %v is not readable", k)
		}
		if _, ok := units.Factor(k, si.Unit(k)); !ok {
			t.Fatalf("metric unit for %v is not readable", k)
		}
	}
	if units.Kind(42).String() != "Kind(42)" || units.Jerk.String() != "jerk" {
		t.Fatal("kind names")
	}
}

func TestWriteUsesEachUnitsUsualPrecision(t *testing.T) {
	cases := []struct {
		sys  units.System
		v    float64
		kind units.Kind
		want string
	}{
		{units.Metric, 2.5, units.Speed, "2.50 m/s"},
		{units.US, 2.54, units.Speed, "500 fpm"},
		{units.Metric, 40.3, units.Length, "40.30 m"},
		{units.US, 40.3, units.Length, "132.2 ft"},
		{units.Metric, 1275, units.Mass, "1275 kg"},
		{units.US, 1275, units.Mass, "2811 lb"},
		{units.Metric, 1, units.Acceleration, "1.00 m/s2"},
		{units.US, 1, units.Acceleration, "3.3 ft/s2"},
		{units.Metric, 11000, units.Power, "11.0 kW"},
		{units.US, 2.8, units.Area, "30.1 ft2"},
		{units.Metric, 3.6e6, units.Energy, "1.00 kWh"},
		{units.US, 1000, units.Force, "225 lbf"},
		{units.Metric, 12.25, units.Duration, "12.2 s"},
		{units.US, 0.35, units.LinearMass, "0.24 lb/ft"},
	}
	for _, c := range cases {
		if got := c.sys.Write(c.v, c.kind); got != c.want {
			t.Errorf("%v %v in %s: got %q, want %q", c.v, c.kind, c.sys.Name, got, c.want)
		}
	}
}
