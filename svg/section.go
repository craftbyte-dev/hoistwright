package svg

import (
	"math"
)

// Level is a floor drawn in a section.
type Level struct {
	Name   string
	Height float64 // m
}

// Shaft is a group drawn in a section: the floors it stops at, by index into the levels.
type Shaft struct {
	Name  string
	Label string
	Stops []bool
}

// Section draws a building's floors up the page and each group as a shaft beside them,
// a dot where it stops and a dashed run where it passes floors express.
func Section(levels []Level, shafts []Shaft, title string) string {
	width := 220 + 130*float64(len(shafts))
	d := New(math.Max(width, 420), 640)
	d.Text(d.W/2, 22, "middle", title)
	if len(levels) == 0 {
		return d.String()
	}
	lo, hi := levels[0].Height, levels[len(levels)-1].Height
	if hi <= lo {
		hi = lo + 1
	}
	top, bottom := 60.0, 600.0
	y := func(h float64) float64 { return bottom - (h-lo)/(hi-lo)*(bottom-top) }
	every := int(math.Ceil(float64(len(levels)) / 40))
	right := 160 + 130*float64(len(shafts))
	for i, l := range levels {
		d.Line(150, y(l.Height), right, y(l.Height), Style{Stroke: "#dddddd", Width: 1})
		if i%every == 0 || i == len(levels)-1 {
			d.Text(140, y(l.Height)+4, "end", l.Name)
		}
	}
	for k, s := range shafts {
		x := 220 + 130*float64(k)
		first, last := -1, -1
		for i, stop := range s.Stops {
			if stop {
				if first < 0 {
					first = i
				}
				last = i
			}
		}
		if first < 0 {
			continue
		}
		colour := palette[k%len(palette)]
		d.Rect(x-14, y(levels[last].Height)-6, 28, y(levels[first].Height)-y(levels[last].Height)+12,
			Style{Stroke: colour, Width: 1, Fill: "#f4f7fb"})
		// runs between stops: solid where it stops at every floor, dashed past floors it skips
		prev := first
		for i := first + 1; i <= last; i++ {
			if !s.Stops[i] {
				continue
			}
			style := Style{Stroke: colour, Width: 3}
			if i-prev > 1 {
				style.Dash = "6 4"
			}
			d.Line(x, y(levels[prev].Height), x, y(levels[i].Height), style)
			prev = i
		}
		for i, stop := range s.Stops {
			if stop {
				d.Circle(x, y(levels[i].Height), 3.5, Style{Fill: colour})
			}
		}
		d.Text(x, bottom+18, "middle", s.Name)
		d.Text(x, bottom+32, "middle", s.Label)
	}
	return d.String()
}
