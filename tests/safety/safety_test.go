package safety_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/safety"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v (within %v)", got, want, tol)
	}
}

func TestSafetyGearBySpeed(t *testing.T) {
	if safety.Gear(0.5) != safety.Instantaneous || safety.Gear(0.63) != safety.Instantaneous {
		t.Fatal("slow lifts may have instantaneous gear")
	}
	if safety.Gear(1.0) != safety.Progressive || safety.Gear(6) != safety.Progressive {
		t.Fatal("faster lifts need progressive gear")
	}
	if safety.Progressive.String() != "progressive" || safety.Instantaneous.String() != "instantaneous" {
		t.Fatal("gear names")
	}
}

func TestGovernorTripping(t *testing.T) {
	cases := []struct {
		speed   float64
		captive bool
		lo, hi  float64
	}{
		{0.5, false, 0.575, 0.8},
		{0.63, true, 0.7245, 1.0},
		{1.0, false, 1.15, 1.5},
		{2.5, false, 2.875, 1.25*2.5 + 0.1},
		{6.0, false, 6.9, 7.5 + 0.25/6},
	}
	for _, c := range cases {
		lo, hi := safety.Trip(c.speed, c.captive)
		near(t, lo, c.lo, 1e-9)
		near(t, hi, c.hi, 1e-9)
		if hi <= lo {
			t.Fatalf("%v m/s: no window between %v and %v", c.speed, lo, hi)
		}
	}
}

func TestBuffers(t *testing.T) {
	if safety.Buffer(0.63) != safety.Linear || safety.Buffer(1.6) != safety.NonLinear || safety.Buffer(2.5) != safety.Dissipation {
		t.Fatal("buffer kinds by speed")
	}
	near(t, safety.GravityStop(1), 1.15*1.15/(2*safety.G), 1e-12)
	near(t, safety.GravityStop(2.5)/6.25, 0.0674, 1e-4)
	// a slow lift's spring buffer still needs 65 mm
	near(t, safety.Stroke(safety.Linear, 0.4), 0.065, 1e-12)
	near(t, safety.Stroke(safety.Linear, 1.0), 2*safety.GravityStop(1.0), 1e-12)
	near(t, safety.Stroke(safety.Dissipation, 2.5), safety.GravityStop(2.5), 1e-12)
	if safety.Allowed(safety.Linear, 1.6) || safety.Allowed(safety.NonLinear, 2) || !safety.Allowed(safety.Dissipation, 10) {
		t.Fatal("buffer speeds")
	}
	if !strings.Contains(safety.Dissipation.String(), "oil") {
		t.Fatal("buffer names")
	}
}

func TestProtectionForAnOfficeLift(t *testing.T) {
	p, err := safety.For(2.5, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if p.Gear != safety.Progressive || p.Buffer != safety.Dissipation {
		t.Fatalf("%+v", p)
	}
	near(t, p.Stroke, 0.4213, 1e-3)
	// an oil buffer at its least stroke stops the car at an average of 1 g
	near(t, p.Deceleration, 1, 1e-9)
	oil := safety.Dissipation
	slow, err := safety.For(0.8, &oil, false)
	if err != nil || slow.Buffer != safety.Dissipation {
		t.Fatalf("%+v %v", slow, err)
	}
	spring, _ := safety.For(0.8, nil, false)
	near(t, spring.Deceleration, 0.5, 1e-9)
}

func TestProtectionRefusals(t *testing.T) {
	for _, v := range []float64{0, -1, 30, math.NaN()} {
		if _, err := safety.For(v, nil, false); err == nil {
			t.Fatalf("%v m/s accepted", v)
		}
	}
	lin := safety.Linear
	if _, err := safety.For(2.5, &lin, false); err == nil || !strings.Contains(err.Error(), "do not serve 2.5 m/s") {
		t.Fatalf("got %v", err)
	}
}
