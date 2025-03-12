package motion_test

import (
	"errors"
	"math"
	"testing"

	"github.com/craftbyte-dev/hoistwright/motion"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v (within %v)", got, want, tol)
	}
}

var office = motion.Drive{Speed: 2.5, Accel: 1.0, Jerk: 1.5}

func TestALongRunReachesRatedSpeed(t *testing.T) {
	// full speed needs v^2/a + v a/j = 6.25 + 1.667 m
	near(t, office.FullSpeedDistance(), 6.25+2.5/1.5, 1e-12)
	p, err := office.Run(40)
	if err != nil {
		t.Fatal(err)
	}
	near(t, p.Peak, 2.5, 1e-12)
	near(t, p.PeakAcc, 1.0, 1e-12)
	// the textbook time for a run at full speed: d/v + v/a + a/j
	near(t, p.Total, 40/2.5+2.5/1.0+1.0/1.5, 1e-9)
	near(t, p.Jerk, 1/1.5, 1e-12)
	near(t, p.Hold, 2.5-1/1.5, 1e-12)
}

func TestAShortRunPeaksBelowRatedSpeed(t *testing.T) {
	// one storey of 3.6 m is under the 7.9 m the drive needs to reach 2.5 m/s
	p, err := office.Run(3.6)
	if err != nil {
		t.Fatal(err)
	}
	if p.Peak >= 2.5 || p.Cruise != 0 {
		t.Fatalf("peak %v, cruise %v", p.Peak, p.Cruise)
	}
	near(t, p.PeakAcc, 1.0, 1e-12)
	// the ramp up and down cover the run exactly
	near(t, p.Peak*p.Peak/1.0+p.Peak*1.0/1.5, 3.6, 1e-9)
	near(t, p.Total, 2*(p.Peak/1.0+1.0/1.5), 1e-9)
}

func TestAVeryShortRunNeverReachesFullAcceleration(t *testing.T) {
	// a levelling move of 5 cm
	p, err := office.Run(0.05)
	if err != nil {
		t.Fatal(err)
	}
	if p.PeakAcc >= 1.0 || p.Hold != 0 {
		t.Fatalf("peak acceleration %v, hold %v", p.PeakAcc, p.Hold)
	}
	// jerk alone: d = 2 vp^1.5 / sqrt(j), t = 4 (d / 2j)^(1/3)
	near(t, 2*math.Pow(p.Peak, 1.5)/math.Sqrt(1.5), 0.05, 1e-12)
	near(t, p.Total, 4*math.Cbrt(0.05/(2*1.5)), 1e-12)
}

func TestTimeGrowsWithDistanceAndIsContinuous(t *testing.T) {
	drives := []motion.Drive{office, {Speed: 1, Accel: 0.6, Jerk: 0.5}, {Speed: 6, Accel: 1.2, Jerk: 1.8}}
	for _, d := range drives {
		// the time rises as the cube root of a very short run, so start one step in
		prev := d.Time(0.025)
		for i := 2; i <= 4000; i++ {
			x := float64(i) * 0.025
			got := d.Time(x)
			if got <= prev {
				t.Fatalf("%+v: time %v at %v m is not more than %v", d, got, x, prev)
			}
			if got-prev > 0.5 {
				t.Fatalf("%+v: time jumps from %v to %v at %v m", d, prev, got, x)
			}
			prev = got
		}
	}
}

func TestADownRunTakesAsLongAsAnUpRun(t *testing.T) {
	near(t, office.Time(-11), office.Time(11), 0)
	if got := office.Time(0); got != 0 {
		t.Fatalf("a run of nothing takes %v s", got)
	}
}

func TestADriveThatCannotReachFullAccelerationAtRatedSpeed(t *testing.T) {
	// a slow car with a large acceleration and a gentle jerk: a^2/j = 2 is over v = 0.5
	d := motion.Drive{Speed: 0.5, Accel: 1.0, Jerk: 0.5}
	v, j := d.Speed, d.Jerk
	near(t, d.FullSpeedDistance(), 2*v*math.Sqrt(v/j), 1e-12)
	p, err := d.Run(10)
	if err != nil {
		t.Fatal(err)
	}
	near(t, p.Peak, 0.5, 1e-12)
	near(t, p.PeakAcc, math.Sqrt(0.5*0.5), 1e-12)
	near(t, p.Total, 4*math.Sqrt(v/j)+(10-2*v*math.Sqrt(v/j))/v, 1e-9)
}

func TestRefusals(t *testing.T) {
	bad := []motion.Drive{{}, {Speed: 1, Accel: 1}, {Speed: 1, Jerk: 1}, {Speed: math.Inf(1), Accel: 1, Jerk: 1},
		{Speed: 1, Accel: math.NaN(), Jerk: 1}}
	for _, d := range bad {
		if _, err := d.Run(3); !errors.Is(err, motion.ErrDrive) {
			t.Fatalf("%+v: got %v", d, err)
		}
	}
	if _, err := office.Run(math.NaN()); err == nil {
		t.Fatal("NaN distance planned")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("Time did not panic on a dead drive")
		}
	}()
	motion.Drive{}.Time(1)
}
