package motion_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/hoistwright/motion"
)

func plans(t *testing.T) []motion.Plan {
	t.Helper()
	var out []motion.Plan
	drives := []motion.Drive{office, {Speed: 0.5, Accel: 1.0, Jerk: 0.5}, {Speed: 6, Accel: 1.2, Jerk: 1.8}}
	for _, d := range drives {
		for _, x := range []float64{0.04, 0.8, 3.6, 7.2, 40, 180} {
			p, err := d.Run(x)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, p)
		}
	}
	return out
}

func TestARunEndsAtRestWhereItWasSent(t *testing.T) {
	for _, p := range plans(t) {
		// just before the end the car is still a hair short and still moving slowly
		end := p.At(p.Total - 1e-9)
		near(t, end.Pos, p.Distance, 1e-6)
		near(t, end.Vel, 0, 1e-6)
		near(t, end.Acc, 0, 1e-6)
		after := p.At(p.Total + 5)
		if after.Pos != p.Distance || after.Vel != 0 {
			t.Fatalf("after the run: %+v", after)
		}
		if before := p.At(-1); before.Pos != 0 || before.Vel != 0 {
			t.Fatalf("before the run: %+v", before)
		}
	}
}

func TestTheProfileStaysInsideTheDrive(t *testing.T) {
	for _, p := range plans(t) {
		peak := 0.0
		for _, s := range p.Samples(0.01) {
			if s.Vel < -1e-9 {
				t.Fatalf("the car runs backwards: %+v", s)
			}
			if math.Abs(s.Acc) > p.PeakAcc+1e-9 {
				t.Fatalf("acceleration %v past %v", s.Acc, p.PeakAcc)
			}
			peak = math.Max(peak, s.Vel)
		}
		near(t, peak, p.Peak, 1e-3)
		// the half way point of a symmetric run is reached at half its time
		near(t, p.At(p.Total/2).Pos, p.Distance/2, 1e-9)
	}
}

func TestVelocityIsTheRateOfPosition(t *testing.T) {
	for _, p := range plans(t) {
		// a central difference over h is off by jerk h^2/24, so keep h small
		h := 1e-3
		for i := 1; i < 999; i++ {
			tt := float64(i) * p.Total / 1000
			slope := (p.At(tt+h/2).Pos - p.At(tt-h/2).Pos) / h
			near(t, slope, p.At(tt).Vel, 1e-4*math.Max(1, p.Peak))
		}
	}
}

func TestSamplesCoverTheRun(t *testing.T) {
	p, _ := office.Run(40)
	s := p.Samples(0.5)
	if s[0].T != 0 || s[len(s)-1].T != p.Total {
		t.Fatalf("samples run %v to %v, want 0 to %v", s[0].T, s[len(s)-1].T, p.Total)
	}
	for i := 1; i < len(s); i++ {
		if s[i].T <= s[i-1].T || s[i].Pos < s[i-1].Pos {
			t.Fatalf("sample %d goes back: %+v after %+v", i, s[i], s[i-1])
		}
	}
	if got := len(p.Samples(0)); got != 101 {
		t.Fatalf("the default step gives %d samples", got)
	}
	still, _ := office.Run(0)
	if got := still.Samples(1); len(got) != 1 {
		t.Fatalf("a run of nothing has %d samples", len(got))
	}
}

func TestTimeAtInvertsPosition(t *testing.T) {
	for _, p := range plans(t) {
		for _, f := range []float64{0.1, 0.25, 0.5, 0.9} {
			x := f * p.Distance
			near(t, p.At(p.TimeAt(x)).Pos, x, 1e-6)
		}
		if p.TimeAt(-1) != 0 || p.TimeAt(p.Distance+1) != p.Total {
			t.Fatal("TimeAt outside the run")
		}
	}
}

func TestStoppingDistanceMirrorsTheRamp(t *testing.T) {
	// a car at rated speed stops in half the distance it needs to start and stop
	near(t, office.StoppingDistance(2.5), office.FullSpeedDistance()/2, 1e-12)
	if office.StoppingDistance(0) != 0 {
		t.Fatal("a car at rest needs room to stop")
	}
	// it is the distance covered after the cruise ends
	p, _ := office.Run(40)
	cruiseEnd := p.Total - (p.Total-p.Cruise)/2
	near(t, p.Distance-p.At(cruiseEnd).Pos, office.StoppingDistance(2.5), 1e-9)
}
