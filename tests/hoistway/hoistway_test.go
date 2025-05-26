package hoistway_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/hoistwright/hoistway"
	"github.com/craftbyte-dev/hoistwright/safety"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v (within %v)", got, want, tol)
	}
}

func TestAnOfficeShaft(t *testing.T) {
	s, err := hoistway.Estimate(2.5, 2.0, 1.4, 2.3, nil)
	if err != nil {
		t.Fatal(err)
	}
	stroke := safety.GravityStop(2.5)
	near(t, s.Stroke, stroke, 1e-12)
	near(t, s.Pit, 0.15+stroke+0.30+0.50+0.25, 1e-12)
	near(t, s.Headroom, 2.3+0.40+0.15+stroke+0.035*6.25+1.0, 1e-12)
	// about two metres of pit and four and a half of headroom, as such lifts have
	if s.Pit < 1.6 || s.Pit > 2.4 || s.Headroom < 4.0 || s.Headroom > 5.0 {
		t.Fatalf("%+v", s)
	}
	near(t, s.Width, 2.65, 1e-12)
	near(t, s.Depth, 1.85, 1e-12)
}

func TestAFasterLiftNeedsDeeperPitsAndMoreHeadroom(t *testing.T) {
	prev := hoistway.Shaft{}
	for _, v := range []float64{0.63, 1.0, 1.6, 2.5, 4, 6} {
		s, err := hoistway.Estimate(v, 1.6, 1.4, 2.3, nil)
		if err != nil {
			t.Fatal(err)
		}
		if s.Pit < prev.Pit || s.Headroom < prev.Headroom {
			t.Fatalf("%v m/s: %+v after %+v", v, s, prev)
		}
		prev = s
	}
	near(t, hoistway.Jump(4), 0.56, 1e-12)
}

func TestAWellOfShafts(t *testing.T) {
	s, _ := hoistway.Estimate(2.5, 2.0, 1.4, 2.3, nil)
	w, d := hoistway.Well(s, 4)
	near(t, w, 4*2.65+3*0.2, 1e-12)
	near(t, d, 1.85, 1e-12)
	near(t, hoistway.Footprint(s, 4), w*d, 1e-12)
	if w, d := hoistway.Well(s, 0); w != 0 || d != 0 {
		t.Fatal("a well of no shafts")
	}
	near(t, hoistway.Footprint(s, 0), 0, 0)
}

func TestEstimateRefusals(t *testing.T) {
	if _, err := hoistway.Estimate(2.5, 0, 1.4, 2.3, nil); err == nil {
		t.Fatal("a car of no width")
	}
	if _, err := hoistway.Estimate(2.5, 2, 1.4, 9, nil); err == nil {
		t.Fatal("a car 9 m high")
	}
	if _, err := hoistway.Estimate(0, 2, 1.4, 2.3, nil); err == nil {
		t.Fatal("a car that does not move")
	}
	spring := safety.Linear
	if _, err := hoistway.Estimate(2.5, 2, 1.4, 2.3, &spring); err == nil {
		t.Fatal("spring buffers at 2.5 m/s")
	}
}
