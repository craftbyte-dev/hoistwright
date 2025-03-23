// Package door gives the times a lift's doors take, and how long passengers take to pass
// through them.
//
// Door times dominate a round trip: a car stops ten or more times in the up peak and opens
// and closes its doors at each. The times here are typical of modern operators; a maker's
// figures, where known, should be written into the building file instead.
package door

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Kind is how the door panels part.
type Kind int

const (
	// Centre opening doors part in the middle; they are the quickest for their width.
	Centre Kind = iota
	// Side opening doors slide to one side, usually in two speeds.
	Side
)

func (k Kind) String() string {
	if k == Side {
		return "side"
	}
	return "centre"
}

// KindNamed reads a door kind.
func KindNamed(name string) (Kind, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "centre", "center", "co", "c/o":
		return Centre, nil
	case "side", "so", "s/o", "two speed":
		return Side, nil
	}
	return 0, fmt.Errorf("door %q is neither centre nor side opening", name)
}

type timing struct {
	width       float64 // clear opening, m
	open, close float64 // s
}

// typical times, opening and closing, by clear width.
var typical = map[Kind][]timing{
	Centre: {
		{0.80, 1.6, 2.2}, {0.90, 1.8, 2.4}, {1.00, 1.9, 2.6}, {1.10, 2.0, 2.8},
		{1.20, 2.2, 3.0}, {1.40, 2.6, 3.4},
	},
	Side: {
		{0.80, 2.5, 3.0}, {0.90, 2.7, 3.3}, {1.00, 2.9, 3.5}, {1.10, 3.0, 3.7},
		{1.20, 3.2, 4.0}, {1.40, 3.6, 4.6},
	},
}

// Door is a car and landing door pair.
type Door struct {
	Kind  Kind
	Width float64 // clear opening, m
	// Opening and closing times in seconds. Zero takes the typical time for the width.
	Open, Close float64
}

// Times returns the door's opening and closing times, interpolating the typical table for
// any that are not given.
func (d Door) Times() (open, close float64, err error) {
	open, close = d.Open, d.Close
	if open < 0 || close < 0 || math.IsNaN(open) || math.IsNaN(close) {
		return 0, 0, fmt.Errorf("door times %v s and %v s must be zero or more", open, close)
	}
	if open > 0 && close > 0 {
		return open, close, nil
	}
	rows := typical[d.Kind]
	if !(d.Width >= rows[0].width-1e-9) || d.Width > rows[len(rows)-1].width+1e-9 {
		return 0, 0, fmt.Errorf("no typical times for a %v mm %v opening door: give its times",
			math.Round(d.Width*1000), d.Kind)
	}
	i := sort.Search(len(rows), func(i int) bool { return rows[i].width >= d.Width-1e-9 })
	r := rows[i]
	to, tc := r.open, r.close
	if r.width > d.Width+1e-9 {
		lo := rows[i-1]
		f := (d.Width - lo.width) / (r.width - lo.width)
		to = lo.open + f*(r.open-lo.open)
		tc = lo.close + f*(r.close-lo.close)
	}
	if open == 0 {
		open = to
	}
	if close == 0 {
		close = tc
	}
	return open, close, nil
}

// Transfer is the typical time for one passenger to get in or out through a door of the
// given clear width: a door under 1 m lets people through one at a time, and one of
// 1.1 m or more lets two pass.
func Transfer(width float64) float64 {
	switch {
	case width < 0.9:
		return 1.4
	case width < 1.1:
		return 1.2
	}
	return 1.0
}

// DefaultLoading is the share of rated persons taken to board in the up peak. A car is
// seldom filled to its rating: people stand apart and wait for the next.
const DefaultLoading = 0.8

// Passengers is the average number of passengers a trip for a car of the rated persons.
func Passengers(rated int, loading float64) (float64, error) {
	if rated < 1 {
		return 0, fmt.Errorf("a car rated for %d persons carries no one", rated)
	}
	if !(loading > 0) || loading > 1 {
		return 0, fmt.Errorf("a loading of %v is not a share between 0 and 1", loading)
	}
	return loading * float64(rated), nil
}
