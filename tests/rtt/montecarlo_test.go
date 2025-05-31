package rtt_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/rtt"
)

// stops is a lobby with an entrance and twelve floors of 80 people above it.
func stops() []rtt.Stop {
	out := []rtt.Stop{{Level: 0, Entrance: 1}}
	for i := 1; i <= 12; i++ {
		out = append(out, rtt.Stop{Level: 0.4 + 3.6*float64(i), Population: 80})
	}
	return out
}

func TestAPureUpPeakAgreesWithTheClassicalFormula(t *testing.T) {
	classic, err := rtt.UpPeak(car, rtt.Even(12, 4, 3.6, 80), 10, 4)
	if err != nil {
		t.Fatal(err)
	}
	mc, err := rtt.MonteCarlo(car, stops(), rtt.Mix{Incoming: 1}, 10, 4, 40000, 1)
	if err != nil {
		t.Fatal(err)
	}
	// the classical formula charges every stop what a single floor flight loses against
	// running at speed; a longer jump loses v/a + a/j, a little more, since the car then
	// reaches its speed, so the drawn trips agree closely but not exactly
	if mc.RTT > 1.03*classic.RTT || mc.RTT < 0.97*classic.RTT {
		t.Fatalf("drawn %v s against classical %v s", mc.RTT, classic.RTT)
	}
	near(t, mc.UpStops-1, classic.Stops, 0.05) // the drawn stops include the lobby
	near(t, mc.DownStops, 0, 0)
	near(t, mc.Highest, classic.Height, 0.3)
	near(t, mc.Interval, mc.RTT/4, 1e-9)
	near(t, mc.Handling, 300*10/mc.Interval, 1e-9)
	if mc.Spread <= 0 {
		t.Fatal("no spread over 40000 trips")
	}
}

func TestATwoWayLunchTripStopsBothWays(t *testing.T) {
	lunch, err := rtt.MonteCarlo(car, stops(), rtt.Mix{Incoming: 45, Outgoing: 45, Interfloor: 10}, 12, 4, 20000, 3)
	if err != nil {
		t.Fatal(err)
	}
	up, _ := rtt.MonteCarlo(car, stops(), rtt.Mix{Incoming: 1}, 12, 4, 20000, 3)
	if lunch.DownStops < 3 || lunch.UpStops < 3 {
		t.Fatalf("%+v", lunch)
	}
	// six up and six down each make fewer stops than twelve all going up, but the car stops
	// on both legs, so the trip is no shorter
	if lunch.RTT < 0.9*up.RTT {
		t.Fatalf("lunch %v against up peak %v", lunch.RTT, up.RTT)
	}
}

func TestTheSameSeedRepeats(t *testing.T) {
	a, _ := rtt.MonteCarlo(car, stops(), rtt.Mix{Incoming: 1, Outgoing: 1}, 8.4, 3, 5000, 9)
	b, _ := rtt.MonteCarlo(car, stops(), rtt.Mix{Incoming: 1, Outgoing: 1}, 8.4, 3, 5000, 9)
	if a != b {
		t.Fatal("the same seed gave another answer")
	}
}

func TestInterfloorTrafficNeedsNoEntrance(t *testing.T) {
	s := stops()
	s[0].Entrance = 0
	r, err := rtt.MonteCarlo(car, s, rtt.Mix{Interfloor: 1}, 6, 2, 5000, 1)
	if err != nil {
		t.Fatal(err)
	}
	if r.RTT <= 0 {
		t.Fatalf("%+v", r)
	}
	if _, err := rtt.MonteCarlo(car, s, rtt.Mix{Incoming: 1}, 6, 2, 100, 1); err == nil {
		t.Fatal("arrivals with no entrance")
	}
}

func TestMonteCarloRefusals(t *testing.T) {
	cases := []struct {
		stops  []rtt.Stop
		mix    rtt.Mix
		p      float64
		cars   int
		trials int
		want   string
	}{
		{stops()[:1], rtt.Mix{Incoming: 1}, 5, 2, 10, "at least two floors"},
		{[]rtt.Stop{{Level: 0, Entrance: 1}, {Level: 0, Population: 5}}, rtt.Mix{Incoming: 1}, 5, 2, 10, "not above"},
		{stops(), rtt.Mix{Incoming: 1}, 0, 2, 10, "0 passengers"},
		{stops(), rtt.Mix{Incoming: 1}, 5, 0, 10, "0 cars"},
		{stops(), rtt.Mix{Incoming: 1}, 5, 2, 0, "0 trials"},
		{stops(), rtt.Mix{}, 5, 2, 10, "a mix of"},
		{stops(), rtt.Mix{Incoming: -1, Outgoing: 2}, 5, 2, 10, "a mix of"},
		{[]rtt.Stop{{Level: 0, Entrance: 1}, {Level: 4}}, rtt.Mix{Incoming: 1}, 5, 2, 10, "no one lives"},
	}
	for _, c := range cases {
		_, err := rtt.MonteCarlo(car, c.stops, c.mix, c.p, c.cars, c.trials, 1)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v, want %q", c, err, c.want)
		}
	}
	if _, err := rtt.MonteCarlo(rtt.Lift{}, stops(), rtt.Mix{Incoming: 1}, 5, 2, 10, 1); err == nil {
		t.Fatal("a lift that cannot move")
	}
}
