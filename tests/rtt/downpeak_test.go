package rtt_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/rtt"
)

func TestALightDownPeakCarriesWhatIsAsked(t *testing.T) {
	z := rtt.Even(12, 4, 3.6, 80)
	r, err := rtt.DownPeak(car, z, 8, 13, 4)
	if err != nil {
		t.Fatal(err)
	}
	// 8 percent of 960 people in five minutes
	near(t, r.Demand, 76.8, 1e-9)
	if r.Saturated {
		t.Fatalf("a light down peak saturated: %+v", r)
	}
	// in balance the group carries the demand: P / INT is the arrival rate
	near(t, r.Handling, r.Demand, 0.001*r.Demand)
	if r.Full > 0.01 {
		t.Fatalf("a car leaves full %v of the time in a light peak", r.Full)
	}
	if r.Passengers >= 13 {
		t.Fatalf("cars full in a light peak: %v", r.Passengers)
	}
	want := 2*r.Height/car.Drive.Speed + (r.Stops+1)*r.StopTime + 2*r.Passengers*car.Transfer
	near(t, r.RTT, want, 1e-9)
}

func TestAHeavyDownPeakSaturates(t *testing.T) {
	z := rtt.Even(12, 4, 3.6, 80)
	r, err := rtt.DownPeak(car, z, 40, 13, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Saturated {
		t.Fatalf("two cars carried 40 percent: %+v", r)
	}
	near(t, r.Passengers, 13, 0.01)
	if r.Handling >= r.Demand {
		t.Fatalf("handling %v against a demand of %v", r.Handling, r.Demand)
	}
	// the cars fill near the top and make fewer stops than an up peak trip of 13
	up, _ := rtt.UpPeak(car, z, 13, 2)
	if r.Stops >= up.Stops {
		t.Fatalf("down peak stops %v against %v up", r.Stops, up.Stops)
	}
}

func TestMoreDemandLengthensTheTripUntilTheCarsFill(t *testing.T) {
	z := rtt.Even(15, 4.5, 3.5, 70)
	prev := rtt.DownResult{}
	for d := 2.0; d <= 40; d += 2 {
		r, err := rtt.DownPeak(car, z, d, 16, 4)
		if err != nil {
			t.Fatal(err)
		}
		if r.Iterations >= 200 {
			t.Fatalf("demand %v did not settle", d)
		}
		if r.Passengers > 16+1e-9 || r.Passengers < prev.Passengers-1e-6 {
			t.Fatalf("demand %v: %v passengers after %v", d, r.Passengers, prev.Passengers)
		}
		if !prev.Saturated && !r.Saturated && r.RTT < prev.RTT-1e-6 {
			t.Fatalf("demand %v: trip %v shorter than %v below saturation", d, r.RTT, prev.RTT)
		}
		if r.Full < prev.Full-1e-9 {
			t.Fatalf("demand %v: cars full %v of the time after %v", d, r.Full, prev.Full)
		}
		if prev.Saturated && !r.Saturated {
			t.Fatalf("demand %v stopped saturating", d)
		}
		if r.Reversal > 15+1e-9 || r.Height > z[14].Level+1e-9 {
			t.Fatalf("reversal past the top: %+v", r.Result)
		}
		prev = r
	}
	if !prev.Saturated {
		t.Fatal("40 percent never saturated four cars")
	}
	// at three times what saturates the group the cars fill near the top: fewer stops
	// than at the edge of saturation
	edge, _ := rtt.DownPeak(car, z, 14, 16, 4)
	if prev.Stops >= edge.Stops {
		t.Fatalf("stops %v at 40 percent against %v at 14", prev.Stops, edge.Stops)
	}
}

func TestDownPeakSettles(t *testing.T) {
	r, err := rtt.DownPeak(car, rtt.Even(20, 4, 3.8, 90), 12, 17, 6)
	if err != nil {
		t.Fatal(err)
	}
	if r.Iterations >= 200 {
		t.Fatalf("did not settle in %d iterations", r.Iterations)
	}
}

func TestDownPeakRefusals(t *testing.T) {
	z := rtt.Even(5, 4, 3.5, 50)
	cases := []struct {
		zone     rtt.Zone
		demand   float64
		capacity float64
		cars     int
		want     string
	}{
		{nil, 10, 13, 2, "at least one floor"},
		{z, 0, 13, 2, "demand of 0 percent"},
		{z, 120, 13, 2, "demand of 120 percent"},
		{z, 10, 0, 2, "carries no one"},
		{z, 10, 0.5, 2, "carries no one"},
		{z, 10, 13, 0, "at least one car"},
	}
	for _, c := range cases {
		_, err := rtt.DownPeak(car, c.zone, c.demand, c.capacity, c.cars)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v", c, err)
		}
	}
	if _, err := rtt.DownPeak(rtt.Lift{}, z, 10, 13, 2); err == nil {
		t.Fatal("a lift that cannot move")
	}
}
