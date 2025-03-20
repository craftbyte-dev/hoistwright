package rtt_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/rtt"
)

func TestAnEvenZoneMatchesTheEqualCalculation(t *testing.T) {
	for _, n := range []int{1, 4, 12, 25} {
		for _, p := range []float64{1, 6.4, 10.4, 16} {
			want, err := rtt.UpPeakEqual(car, n, 3.6, p, 4)
			if err != nil {
				t.Fatal(err)
			}
			got, err := rtt.UpPeak(car, rtt.Even(n, 3.6, 3.6, 80), p, 4)
			if err != nil {
				t.Fatal(err)
			}
			near(t, got.RTT, want.RTT, 1e-9)
			near(t, got.Stops, want.Stops, 1e-9)
			near(t, got.Reversal, want.Reversal, 1e-9)
			near(t, got.Height, want.Height, 1e-9)
		}
	}
}

func TestABusyLowFloorShortensTheTrip(t *testing.T) {
	even := rtt.Even(10, 4, 3.6, 100)
	heavy := rtt.Even(10, 4, 3.6, 50)
	heavy[0].Population = 550 // the same thousand people, half on the first floor
	a, _ := rtt.UpPeak(car, even, 10, 3)
	b, _ := rtt.UpPeak(car, heavy, 10, 3)
	if b.Stops >= a.Stops || b.Reversal >= a.Reversal || b.RTT >= a.RTT {
		t.Fatalf("busy first floor: %+v against %+v", b, a)
	}
	near(t, even.Population(), heavy.Population(), 1e-9)
}

func TestAnExpressZoneAddsTheRunButNotTheStops(t *testing.T) {
	low := rtt.Even(10, 4, 3.6, 80)
	high := rtt.Even(10, 4+40, 3.6, 80) // the same ten floors, 40 m further up the shaft
	a, _ := rtt.UpPeak(car, low, 10, 4)
	b, _ := rtt.UpPeak(car, high, 10, 4)
	near(t, b.Stops, a.Stops, 1e-12)
	near(t, b.StopTime, a.StopTime, 1e-12)
	// the car runs the 40 m up and back at rated speed
	near(t, b.RTT-a.RTT, 2*40/car.Drive.Speed, 1e-9)
	near(t, high.Express(), 40+4-3.6, 1e-9)
	near(t, low.Express(), 0.4, 1e-9)
}

func TestTheSpacingOfAZone(t *testing.T) {
	z := rtt.Zone{{Level: 5, Population: 1}, {Level: 8.5, Population: 1}, {Level: 15, Population: 1}}
	near(t, z.Spacing(), 5, 1e-12)
	one := rtt.Zone{{Level: 4.2, Population: 30}}
	near(t, one.Spacing(), 4.2, 1e-12)
	near(t, one.Express(), 0, 0)
	r, err := rtt.UpPeak(car, one, 3, 1)
	if err != nil {
		t.Fatal(err)
	}
	// a shuttle between two floors: always one stop, always at the top
	near(t, r.Stops, 1, 1e-12)
	near(t, r.Height, 4.2, 1e-12)
}

func TestAnEmptyFloorIsNeverAStop(t *testing.T) {
	z := rtt.Even(6, 4, 3.5, 60)
	z[5].Population = 0 // a plant floor at the top
	r, err := rtt.UpPeak(car, z, 8, 2)
	if err != nil {
		t.Fatal(err)
	}
	if r.Reversal > 5+1e-9 {
		t.Fatalf("the car reverses at floor %v above the last occupied floor", r.Reversal)
	}
	if r.Height > z[4].Level+1e-9 {
		t.Fatalf("reversal height %v above %v", r.Height, z[4].Level)
	}
}

func TestZoneRefusals(t *testing.T) {
	cases := []struct {
		zone rtt.Zone
		want string
	}{
		{nil, "at least one floor"},
		{rtt.Zone{{Level: 0, Population: 10}}, "not above"},
		{rtt.Zone{{Level: 4, Population: 10}, {Level: 4, Population: 10}}, "not above"},
		{rtt.Zone{{Level: math.Inf(1), Population: 10}}, "not above"},
		{rtt.Zone{{Level: 4, Population: -1}}, "population of -1"},
		{rtt.Zone{{Level: 4, Population: math.NaN()}}, "population of NaN"},
		{rtt.Zone{{Level: 4}, {Level: 8}}, "no one lives or works"},
	}
	for _, c := range cases {
		_, err := rtt.UpPeak(car, c.zone, 8, 2)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%v: got %v, want %q", c.zone, err, c.want)
		}
	}
	if _, err := rtt.UpPeak(car, rtt.Even(3, 4, 3, 10), -1, 2); err == nil {
		t.Fatal("a negative load was accepted")
	}
	if _, err := rtt.UpPeak(car, rtt.Even(3, 4, 3, 10), 5, 0); err == nil {
		t.Fatal("a group of no cars was accepted")
	}
}
