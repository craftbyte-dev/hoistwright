package rtt_test

import (
	"errors"
	"math"
	"math/rand"
	"testing"

	"github.com/craftbyte-dev/hoistwright/rtt"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v (within %v)", got, want, tol)
	}
}

func equal(n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = 1
	}
	return out
}

func TestTheEqualFloorFormulas(t *testing.T) {
	// twelve floors above the lobby and a car of 13 persons loaded to 80 percent
	near(t, rtt.StopsEqual(12, 10.4), 7.145, 1e-3)
	near(t, rtt.ReversalEqual(12, 10.4), 11.376, 1e-3)
	// one passenger stops once, at a floor half way up on average
	near(t, rtt.StopsEqual(12, 1), 1, 1e-12)
	near(t, rtt.ReversalEqual(12, 1), 6.5, 1e-12)
	// a single floor is always the stop and the top
	near(t, rtt.StopsEqual(1, 7), 1, 1e-12)
	near(t, rtt.ReversalEqual(1, 7), 1, 1e-12)
	if rtt.StopsEqual(0, 5) != 0 || rtt.ReversalEqual(12, 0) != 0 {
		t.Fatal("an empty building or car makes stops")
	}
}

func TestUnequalSharesMatchTheEqualFormulasWhenEqual(t *testing.T) {
	for _, n := range []int{2, 5, 12, 30} {
		for _, p := range []float64{1, 4.8, 10.4, 16} {
			s, err := rtt.Stops(equal(n), p)
			if err != nil {
				t.Fatal(err)
			}
			near(t, s, rtt.StopsEqual(n, p), 1e-9)
			h, err := rtt.ReversalFloor(equal(n), p)
			if err != nil {
				t.Fatal(err)
			}
			near(t, h, rtt.ReversalEqual(n, p), 1e-9)
		}
	}
}

func TestTheFormulasAgreeWithRandomTrips(t *testing.T) {
	// a building with a busy floor low down and quiet floors at the top
	shares := []float64{120, 60, 60, 60, 40, 40, 20, 10}
	const p = 9
	rng := rand.New(rand.NewSource(7))
	cum := make([]float64, len(shares))
	total := 0.0
	for i, s := range shares {
		total += s
		cum[i] = total
	}
	stops, top := 0.0, 0.0
	const trips = 200000
	for k := 0; k < trips; k++ {
		seen := map[int]bool{}
		high := 0
		for q := 0; q < p; q++ {
			x := rng.Float64() * total
			f := 0
			for cum[f] < x {
				f++
			}
			seen[f] = true
			if f+1 > high {
				high = f + 1
			}
		}
		stops += float64(len(seen))
		top += float64(high)
	}
	s, _ := rtt.Stops(shares, p)
	h, _ := rtt.ReversalFloor(shares, p)
	near(t, stops/trips, s, 0.02)
	near(t, top/trips, h, 0.02)
}

func TestReversalIsADistribution(t *testing.T) {
	shares := []float64{0, 3, 1, 0, 2}
	if h, _ := rtt.ReversalFloor(shares, 0); h != 0 {
		t.Fatalf("an empty car reaches floor %v", h)
	}
	for _, p := range []float64{0.5, 1, 6, 20} {
		chance, err := rtt.Reversal(shares, p)
		if err != nil {
			t.Fatal(err)
		}
		sum := 0.0
		for _, c := range chance {
			if c < -1e-12 {
				t.Fatalf("p %v: negative chance %v", p, chance)
			}
			sum += c
		}
		near(t, sum, 1, 1e-12)
		// nobody lives on the lowest or the fourth floor, so neither can be the top
		near(t, chance[0], 0, 1e-12)
		near(t, chance[3], 0, 1e-12)
	}
}

func TestReversalHeightWeighsTheLevels(t *testing.T) {
	// a car of one passenger: the expected top is the population weighted level
	h, err := rtt.ReversalHeight([]float64{1, 1, 2}, []float64{4, 8, 20}, 1)
	if err != nil {
		t.Fatal(err)
	}
	near(t, h, (4+8+2*20)/4.0, 1e-12)
	// a full car almost surely reaches the top floor
	h, _ = rtt.ReversalHeight([]float64{1, 1, 2}, []float64{4, 8, 20}, 60)
	near(t, h, 20, 1e-9)
	if _, err := rtt.ReversalHeight([]float64{1, 1}, []float64{3}, 2); err == nil {
		t.Fatal("mismatched heights accepted")
	}
}

func TestRefusals(t *testing.T) {
	for _, shares := range [][]float64{nil, {0, 0}, {1, -1}, {math.NaN()}, {math.Inf(1)}} {
		if _, err := rtt.Stops(shares, 3); !errors.Is(err, rtt.ErrShares) {
			t.Fatalf("%v: got %v", shares, err)
		}
		if _, err := rtt.ReversalFloor(shares, 3); !errors.Is(err, rtt.ErrShares) {
			t.Fatalf("%v: got %v", shares, err)
		}
	}
	for _, p := range []float64{-1, math.NaN(), math.Inf(1)} {
		if _, err := rtt.Stops([]float64{1}, p); err == nil {
			t.Fatalf("load %v accepted", p)
		}
		if _, err := rtt.Reversal([]float64{1}, p); err == nil {
			t.Fatalf("load %v accepted", p)
		}
	}
	if _, err := rtt.ReversalHeight(nil, nil, 1); err == nil {
		t.Fatal("no floors accepted")
	}
}
