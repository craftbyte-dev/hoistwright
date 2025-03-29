package rtt_test

import (
	"testing"

	"github.com/craftbyte-dev/hoistwright/rtt"
)

func TestWaitingShare(t *testing.T) {
	// a car loaded to 80 percent: people wait 85 percent of the interval
	near(t, rtt.WaitingShare(0.8), 0.4+0.67*0.67, 1e-12)
	near(t, rtt.WaitingShare(0.5), 0.4+0.13*0.13, 1e-12)
	near(t, rtt.WaitingShare(0.3), 0.4, 0)
	// past a full car the estimate stops growing
	near(t, rtt.WaitingShare(1.3), rtt.WaitingShare(1), 0)
	prev := 0.0
	for lf := 0.0; lf <= 1.0; lf += 0.01 {
		w := rtt.WaitingShare(lf)
		if w < prev-1e-12 {
			t.Fatalf("waiting share falls at %v", lf)
		}
		prev = w
	}
}

func TestTimesOfAWorkedUpPeak(t *testing.T) {
	r, err := rtt.UpPeakEqual(car, 12, 3.6, 10.4, 4)
	if err != nil {
		t.Fatal(err)
	}
	tm, err := r.Times(13, car.Transfer)
	if err != nil {
		t.Fatal(err)
	}
	near(t, tm.LoadFactor, 0.8, 1e-12)
	near(t, tm.Waiting, rtt.WaitingShare(0.8)*r.Interval, 1e-9)
	want := 0.5*r.Reversal*r.FloorTime + 0.5*r.Stops*r.StopTime + r.Passengers*car.Transfer
	near(t, tm.Travel, want, 1e-9)
	near(t, tm.Journey, tm.Waiting+tm.Travel, 1e-12)
	if tm.Optimistic {
		t.Fatal("a car at 80 percent flagged")
	}
	// the travel time is less than the trip up
	if tm.Travel >= r.RTT/2 {
		t.Fatalf("travel %v against a round trip of %v", tm.Travel, r.RTT)
	}
}

func TestAFullCarIsFlagged(t *testing.T) {
	r, _ := rtt.UpPeakEqual(car, 12, 3.6, 12.5, 4)
	tm, err := r.Times(13, car.Transfer)
	if err != nil {
		t.Fatal(err)
	}
	if !tm.Optimistic {
		t.Fatal("a car at 96 percent not flagged")
	}
}

func TestTimesRefusals(t *testing.T) {
	r, _ := rtt.UpPeakEqual(car, 12, 3.6, 10.4, 4)
	if _, err := r.Times(0, 1.2); err == nil {
		t.Fatal("a car for nobody")
	}
	if _, err := (rtt.Result{}).Times(13, 1.2); err == nil {
		t.Fatal("a result never worked out")
	}
	empty, _ := rtt.UpPeakEqual(car, 12, 3.6, 0, 4)
	tm, err := empty.Times(13, 1.2)
	if err != nil {
		t.Fatal(err)
	}
	near(t, tm.Travel, 0, 0)
}

func TestGrades(t *testing.T) {
	cases := map[float64]string{
		18: "excellent", 20: "excellent", 24: "very good", 30: "good", 35: "fair",
		45: "poor", 50: "poor", 61: "unsatisfactory",
	}
	for interval, want := range cases {
		if got := rtt.Grade(interval); got != want {
			t.Errorf("%v s: %q, want %q", interval, got, want)
		}
	}
}
