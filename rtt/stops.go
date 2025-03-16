// Package rtt works out the round trip time of a lift group in the morning up peak by the
// classical calculation, and from it the interval and handling capacity.
//
// A car leaves the main entrance with P passengers, stops at each floor one of them is
// bound for, reverses at the highest and returns express. The expected number of stops S
// and the expected highest reversal floor H follow from P and how the building's
// population is shared between the floors; the round trip time follows from those and the
// times to run, stop and let people on and off.
package rtt

import (
	"errors"
	"fmt"
	"math"
)

// ErrShares is returned for population shares that cannot be used.
var ErrShares = errors.New("floor shares must be zero or more and not all zero")

// normal scales the shares to sum to one.
func normal(shares []float64) ([]float64, error) {
	total := 0.0
	for _, s := range shares {
		if s < 0 || math.IsNaN(s) || math.IsInf(s, 0) {
			return nil, ErrShares
		}
		total += s
	}
	if total == 0 {
		return nil, ErrShares
	}
	out := make([]float64, len(shares))
	for i, s := range shares {
		out[i] = s / total
	}
	return out, nil
}

func checkLoad(p float64) error {
	if !(p >= 0) || math.IsInf(p, 0) {
		return fmt.Errorf("passengers a trip %v must be zero or more", p)
	}
	return nil
}

// StopsEqual is the expected number of stops a car makes above the main entrance with p
// passengers among n floors of equal population: n (1 - (1 - 1/n)^p).
func StopsEqual(n int, p float64) float64 {
	if n <= 0 || p <= 0 {
		return 0
	}
	N := float64(n)
	return N * (1 - math.Pow(1-1/N, p))
}

// ReversalEqual is the expected highest floor a car reaches, counting the first floor
// above the main entrance as 1: n - sum over i below n of (i/n)^p.
func ReversalEqual(n int, p float64) float64 {
	if n <= 0 || p <= 0 {
		return 0
	}
	N := float64(n)
	h := N
	for i := 1; i < n; i++ {
		h -= math.Pow(float64(i)/N, p)
	}
	return h
}

// Stops is the expected number of stops with p passengers when floor i holds shares[i] of
// the population: the sum over floors of the chance that at least one passenger is bound
// for it.
func Stops(shares []float64, p float64) (float64, error) {
	u, err := normal(shares)
	if err != nil {
		return 0, err
	}
	if err := checkLoad(p); err != nil {
		return 0, err
	}
	s := 0.0
	for _, ui := range u {
		if ui > 0 {
			s += 1 - math.Pow(1-ui, p)
		}
	}
	return s, nil
}

// Reversal gives the chance that each floor is the highest a car reaches with p
// passengers. Floors are listed from the bottom up, and the chance that no passenger goes
// above floor j is the share at or below it to the power p.
func Reversal(shares []float64, p float64) ([]float64, error) {
	u, err := normal(shares)
	if err != nil {
		return nil, err
	}
	if err := checkLoad(p); err != nil {
		return nil, err
	}
	out := make([]float64, len(u))
	if p == 0 {
		// an empty car makes no trip and reaches no floor
		return out, nil
	}
	below, prev := 0.0, 0.0
	for j, uj := range u {
		below += uj
		if j == len(u)-1 {
			below = 1
		}
		f := math.Pow(below, p)
		out[j] = f - prev
		prev = f
	}
	return out, nil
}

// ReversalFloor is the expected highest floor, counting the lowest listed floor as 1, and
// zero for an empty car.
func ReversalFloor(shares []float64, p float64) (float64, error) {
	chance, err := Reversal(shares, p)
	if err != nil {
		return 0, err
	}
	h := 0.0
	for j, c := range chance {
		h += float64(j+1) * c
	}
	return h, nil
}

// ReversalHeight is the expected height of the highest stop above the main entrance,
// where heights[i] is floor i's level above it.
func ReversalHeight(shares, heights []float64, p float64) (float64, error) {
	if len(heights) != len(shares) {
		return 0, fmt.Errorf("%d floor heights for %d floors", len(heights), len(shares))
	}
	chance, err := Reversal(shares, p)
	if err != nil {
		return 0, err
	}
	h := 0.0
	for j, c := range chance {
		h += heights[j] * c
	}
	return h, nil
}
