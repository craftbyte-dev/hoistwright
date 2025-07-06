package rtt_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/motion"
	"github.com/craftbyte-dev/hoistwright/rtt"
)

var car = rtt.Lift{
	Drive:      motion.Drive{Speed: 2.5, Accel: 1.0, Jerk: 1.5},
	DoorOpen:   1.8,
	DoorClose:  2.6,
	StartDelay: 0.5,
	Transfer:   1.2,
}

func TestAWorkedUpPeak(t *testing.T) {
	// twelve floors of 3.6 m above the lobby, four cars of 13 persons at 80 percent
	r, err := rtt.UpPeakEqual(car, 12, 3.6, 10.4, 4)
	if err != nil {
		t.Fatal(err)
	}
	near(t, r.FloorTime, 1.44, 1e-12)
	// one floor peaks at 1.593 m/s: 2 (1.593 + 0.667) s of flight, plus the start delay
	near(t, r.FlightOne, 5.019, 1e-3)
	near(t, r.Performance, 9.419, 1e-3)
	near(t, r.StopTime, 7.979, 1e-3)
	near(t, r.RTT, 2*11.376*1.44+8.145*7.979+2*10.4*1.2, 0.02)
	near(t, r.Interval, r.RTT/4, 1e-12)
	near(t, r.Handling, 300*10.4*4/r.RTT, 1e-9)
	near(t, r.Handling, 101.7, 0.1)
	// a thousand people above the lobby: about ten percent in five minutes
	near(t, r.Percent(1000), 10.17, 0.01)
	if r.Percent(0) != 0 {
		t.Fatal("a percentage of nobody")
	}
}

func TestTheTermsAddUp(t *testing.T) {
	r, err := rtt.UpPeakEqual(car, 20, 4, 12, 6)
	if err != nil {
		t.Fatal(err)
	}
	want := 2*r.Reversal*r.FloorTime + (r.Stops+1)*r.StopTime + 2*r.Passengers*car.Transfer
	near(t, r.RTT, want, 1e-9)
	near(t, r.Height, r.Reversal*4, 1e-12)
	if r.Cars != 6 || r.Floors != 20 {
		t.Fatalf("%+v", r)
	}
}

func TestMoreCarsShortenTheIntervalNotTheTrip(t *testing.T) {
	one, _ := rtt.UpPeakEqual(car, 12, 3.6, 10.4, 1)
	six, _ := rtt.UpPeakEqual(car, 12, 3.6, 10.4, 6)
	near(t, one.RTT, six.RTT, 0)
	near(t, one.Interval, 6*six.Interval, 1e-9)
	near(t, six.Handling, 6*one.Handling, 1e-9)
}

func TestFasterDoorsAndCarsShortenTheTrip(t *testing.T) {
	base, _ := rtt.UpPeakEqual(car, 15, 3.8, 12, 4)
	quick := car
	quick.DoorClose, quick.DoorOpen = 2.0, 1.4
	doors, _ := rtt.UpPeakEqual(quick, 15, 3.8, 12, 4)
	if doors.RTT >= base.RTT {
		t.Fatalf("faster doors: %v against %v", doors.RTT, base.RTT)
	}
	// each stop saves the second of door time
	near(t, base.RTT-doors.RTT, (base.Stops+1)*1.0, 1e-9)
	fast := car
	fast.Drive.Speed = 4
	speed, _ := rtt.UpPeakEqual(fast, 15, 3.8, 12, 4)
	if speed.RTT >= base.RTT {
		t.Fatalf("faster car: %v against %v", speed.RTT, base.RTT)
	}
}

func TestAnEmptyCarStillReturns(t *testing.T) {
	// with no passengers the car makes the one stop at the lobby and goes nowhere
	r, err := rtt.UpPeakEqual(car, 10, 3.5, 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	near(t, r.RTT, r.StopTime, 1e-12)
	near(t, r.Handling, 0, 0)
}

func TestUpPeakRefusals(t *testing.T) {
	bad := []struct {
		lift   rtt.Lift
		n      int
		height float64
		p      float64
		cars   int
		want   string
	}{
		{car, 0, 3.6, 10, 4, "at least one floor"},
		{car, 10, 0, 10, 4, "floor height"},
		{car, 10, math.Inf(1), 10, 4, "floor height"},
		{car, 10, 3.6, -2, 4, "passengers a trip"},
		{car, 10, 3.6, 10, 0, "at least one car"},
		{rtt.Lift{Drive: car.Drive, DoorOpen: -1}, 10, 3.6, 10, 4, "door opening time"},
		{rtt.Lift{Drive: car.Drive, Transfer: math.NaN()}, 10, 3.6, 10, 4, "passenger transfer time"},
		{rtt.Lift{}, 10, 3.6, 10, 4, "rated speed"},
	}
	for _, c := range bad {
		_, err := rtt.UpPeakEqual(c.lift, c.n, c.height, c.p, c.cars)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v, want %q", c, err, c.want)
		}
	}
}

func TestAdvanceOpeningSavesTimeAtEveryStop(t *testing.T) {
	early := car
	early.AdvanceOpening = 0.6
	a, _ := rtt.UpPeakEqual(car, 12, 3.6, 10.4, 4)
	b, err := rtt.UpPeakEqual(early, 12, 3.6, 10.4, 4)
	if err != nil {
		t.Fatal(err)
	}
	near(t, a.RTT-b.RTT, (a.Stops+1)*0.6, 1e-9)
	early.AdvanceOpening = 3
	if _, err := rtt.UpPeakEqual(early, 12, 3.6, 10.4, 4); err == nil {
		t.Fatal("doors opening earlier than they take to open")
	}
	early.AdvanceOpening = -1
	if _, err := rtt.UpPeakEqual(early, 12, 3.6, 10.4, 4); err == nil {
		t.Fatal("a negative advance opening")
	}
}
