package traction_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/traction"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v (within %v)", got, want, tol)
	}
}

// office is a 1275 kg car of 2 to 1 roping on six 10 mm ropes over 43 m, with a chain
// below that weighs what the ropes do.
var office = traction.Install{
	CarMass: 1600, Load: 1275, Balance: 0.5, Roping: 2, Ropes: 6, RopeMass: 0.35, Travel: 43,
	Compensation: 2.1, Cable: 1.2, Speed: 2.5, Braking: 0.5, Wrap: 180,
	Groove: traction.Groove{Kind: traction.U, Undercut: 95, Angle: 30},
}

func TestGrooveFactors(t *testing.T) {
	// a plain semicircular groove grips 4/pi as well as the bare coefficient
	plain := traction.Groove{Kind: traction.U}
	near(t, plain.Factor(0.1), 0.4/math.Pi, 1e-12)
	// an undercut grips harder, and more so the deeper it is
	prev := plain.Factor(0.1)
	for beta := 75.0; beta <= 105; beta += 5 {
		f := traction.Groove{Kind: traction.U, Undercut: beta, Angle: 30}.Factor(0.1)
		if f <= prev {
			t.Fatalf("undercut %v: f %v not above %v", beta, f, prev)
		}
		prev = f
	}
	// a vee groove: mu / sin(gamma/2)
	vee := traction.Groove{Kind: traction.V, Angle: 40}
	near(t, vee.Factor(0.1), 0.1/math.Sin(20*math.Pi/180), 1e-12)
	near(t, traction.MuBraking(0), 0.1, 0)
	near(t, traction.MuBraking(2.5), 0.08, 1e-12)
	if traction.U.String() != "semicircular" || traction.V.String() != "vee" {
		t.Fatal("groove names")
	}
}

func TestAnOfficeLiftGripsAndSlips(t *testing.T) {
	cases, err := traction.Check(office)
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != 3 {
		t.Fatalf("%d cases", len(cases))
	}
	for _, c := range cases {
		if !c.Holds || c.Margin() < 0 {
			t.Fatalf("%+v", c)
		}
		near(t, c.Limit, math.Exp(c.F*math.Pi), 1e-12)
	}
	// the loading case by hand: car side 2 to 1 with 43 m of six ropes on it
	g := traction.G
	car := (1600+1.25*1275)*g/2 + (1.2*43/2)*g/2 + 6*0.35*43*g
	cw := (1600+0.5*1275)*g/2 + 2.1*43*g/2
	near(t, cases[0].Ratio, car/cw, 1e-9)
	near(t, office.Counterweight(), 1600+0.5*1275, 1e-9)
	if !cases[0].MustGrip || !cases[1].MustGrip || cases[2].MustGrip {
		t.Fatal("which cases must grip")
	}
}

func TestALightCarOnAPlainGrooveSlips(t *testing.T) {
	light := office
	light.CarMass = 600
	light.Roping = 1
	light.Groove = traction.Groove{Kind: traction.U}
	cases, err := traction.Check(light)
	if err != nil {
		t.Fatal(err)
	}
	// a 600 kg car carrying 1275 kg at 125 percent on a plain groove cannot hold
	if cases[0].Holds || cases[0].Margin() >= 0 {
		t.Fatalf("%+v", cases[0])
	}
}

func TestAHardVeeGrooveMayFailToSlip(t *testing.T) {
	grippy := office
	grippy.Groove = traction.Groove{Kind: traction.V, Angle: 30}
	grippy.CarMass, grippy.Roping, grippy.Travel, grippy.Ropes, grippy.RopeMass = 600, 1, 150, 8, 0.6
	grippy.Compensation = 0
	cases, _ := traction.Check(grippy)
	// 720 kg of rope down to the landed counterweight against a 600 kg car: a sharp vee
	// lifts the car into the headroom when the ropes should slip
	if cases[2].Holds || cases[2].Margin() >= 0 {
		t.Fatalf("%+v", cases[2])
	}
	near(t, cases[2].Ratio, (600+1.2*150/2)/(8*0.6*150), 1e-9)
}

func TestCompensationEasesTheEmptyCarAtTheTop(t *testing.T) {
	bare := office
	bare.Compensation = 0
	without, _ := traction.Check(bare)
	with, _ := traction.Check(office)
	// 43 m of rope on the counterweight side with nothing under the car to balance it
	if without[1].Holds || !with[1].Holds || with[1].Ratio >= without[1].Ratio {
		t.Fatalf("braking without a chain %+v, with %+v", without[1], with[1])
	}
}

func TestBrakingHarderNeedsMoreGrip(t *testing.T) {
	soft, _ := traction.Check(office)
	hard := office
	hard.Braking = 2.5
	harder, _ := traction.Check(hard)
	if harder[1].Ratio <= soft[1].Ratio {
		t.Fatalf("%v against %v", harder[1].Ratio, soft[1].Ratio)
	}
}

func TestInstallRefusals(t *testing.T) {
	cases := []struct {
		change func(*traction.Install)
		want   string
	}{
		{func(i *traction.Install) { i.CarMass = 0 }, "car mass"},
		{func(i *traction.Install) { i.Speed = math.Inf(1) }, "rated speed"},
		{func(i *traction.Install) { i.Balance = 0.8 }, "balance of 0.8"},
		{func(i *traction.Install) { i.Roping = 3 }, "roping of 3"},
		{func(i *traction.Install) { i.Ropes = 1 }, "1 ropes"},
		{func(i *traction.Install) { i.Cable = -1 }, "zero or more"},
		{func(i *traction.Install) { i.Wrap = 400 }, "more than once round"},
		{func(i *traction.Install) { i.Braking = 10 }, "past free fall"},
		{func(i *traction.Install) { i.Groove.Undercut = 120 }, "undercut of 120"},
		{func(i *traction.Install) { i.Groove.Angle = 70 }, "seat angle of 70"},
		{func(i *traction.Install) { i.Groove = traction.Groove{Kind: traction.V, Angle: 10} }, "vee groove of 10"},
		{func(i *traction.Install) { i.Groove.Kind = 9 }, "unknown groove"},
	}
	for _, c := range cases {
		in := office
		c.change(&in)
		_, err := traction.Check(in)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("got %v, want %q", err, c.want)
		}
	}
}
