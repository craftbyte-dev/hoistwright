package drive_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/drive"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v (within %v)", got, want, tol)
	}
}

var office = drive.Machine{
	CarMass: 1600, Load: 1275, Balance: 0.45, Roping: 2, Ropes: 6, RopeMass: 0.35, Travel: 47.6,
	Speed: 2.5, Accel: 1.0, Sheave: 0.4, Efficiency: 0.85,
}

func TestAnOfficeMachine(t *testing.T) {
	s, err := drive.Size(office)
	if err != nil {
		t.Fatal(err)
	}
	// the full car outweighs the counterweight by 55 percent of the load
	if !s.FullUp {
		t.Fatal("the empty car down taken as the worse case at 45 percent balance")
	}
	near(t, s.Unbalance, 0.55*1275*drive.G, 1e-9)
	near(t, s.Running, 0.55*1275*drive.G*2.5/0.85, 1e-6)
	// about 20 kW running: the next motor is 22 kW
	near(t, s.Running, 20.2e3, 100)
	near(t, s.Motor, 22000, 0)
	// a 400 mm sheave turning a 2 to 1 rope at 5 m/s
	near(t, s.SheaveRPM, 2.5*2*60/(math.Pi*0.4), 1e-9)
	near(t, s.MotorRPM, s.SheaveRPM, 0)
	near(t, s.Torque, s.Unbalance/2*0.2, 1e-9)
	if s.Peak <= s.Running || s.PeakTorque <= s.Torque {
		t.Fatalf("%+v", s)
	}
	rope := 2 * 4 * 6 * 0.35 * 47.6
	near(t, s.MovingMass, (1600+1275+1600+0.45*1275+rope)*1.1, 1e-9)
	near(t, s.Regenerated, s.Unbalance*2.5*0.85, 1e-9)
}

func TestAHeavierCounterweightTurnsTheWorseCase(t *testing.T) {
	heavy := office
	heavy.Balance = 0.55
	s, _ := drive.Size(heavy)
	if s.FullUp {
		t.Fatal("at 55 percent the counterweight outweighs the empty car more than the full car outweighs it")
	}
	near(t, s.Unbalance, 0.55*1275*drive.G, 1e-9)
	half := office
	half.Balance = 0.5
	h, _ := drive.Size(half)
	if h.Unbalance >= s.Unbalance {
		t.Fatal("half balance should leave the least unbalance")
	}
}

func TestAGearedMachineTurnsFaster(t *testing.T) {
	geared := office
	geared.Gear = 30
	s, _ := drive.Size(geared)
	near(t, s.MotorRPM, 30*s.SheaveRPM, 1e-9)
}

func TestMotorRatings(t *testing.T) {
	for i := 1; i < len(drive.Motors); i++ {
		if drive.Motors[i] <= drive.Motors[i-1] {
			t.Fatal("motor ratings out of order")
		}
	}
	huge := office
	huge.Load, huge.Speed = 5000, 10
	s, _ := drive.Size(huge)
	near(t, s.Motor, drive.Motors[len(drive.Motors)-1], 0)
}

func TestDriveRefusals(t *testing.T) {
	cases := []struct {
		change func(*drive.Machine)
		want   string
	}{
		{func(m *drive.Machine) { m.Speed = 0 }, "rated speed"},
		{func(m *drive.Machine) { m.Sheave = math.Inf(1) }, "sheave"},
		{func(m *drive.Machine) { m.Balance = 0.1 }, "balance of 0.1"},
		{func(m *drive.Machine) { m.Roping = 4 }, "roping of 4"},
		{func(m *drive.Machine) { m.Ropes = 0 }, "0 ropes"},
		{func(m *drive.Machine) { m.Efficiency = 1.2 }, "efficiency of 1.2"},
		{func(m *drive.Machine) { m.Gear = -2 }, "gear ratio"},
	}
	for _, c := range cases {
		m := office
		c.change(&m)
		_, err := drive.Size(m)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("got %v, want %q", err, c.want)
		}
	}
}
