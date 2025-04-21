package svg

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/hoistwright/sim"
)

// palette colours each car's path, repeating past eight cars.
var palette = []string{"#1f5fa8", "#b8442c", "#2f8f46", "#8a4fb0", "#c28a12", "#20808a", "#a83273", "#5b5b5b"}

// SpaceTime draws each car's level against time over a window of a simulation, with the
// floors as lines across: the picture lift engineers call a space time diagram. Runs are
// drawn as lines and stops as heavier marks, so bunched cars and long stops show at once.
func SpaceTime(trace [][]sim.Segment, floors []sim.Floor, from, to float64, title string) string {
	d := New(960, 560)
	d.Text(480, 22, "middle", title)
	lo, hi := floors[0].Level, floors[len(floors)-1].Level
	c := &Chart{Doc: d, Left: 70, Top: 50, Width: 860, High: 450, X0: from / 60, X1: to / 60, Y0: lo, Y1: hi}
	if c.X1 <= c.X0 {
		c.X1 = c.X0 + 1
	}
	if c.Y1 <= c.Y0 {
		c.Y1 = c.Y0 + 1
	}
	grid := Style{Stroke: "#e2e2e2", Width: 1}
	every := int(math.Ceil(float64(len(floors)) / 30))
	for i, f := range floors {
		d.Line(c.Left, c.Y(f.Level), c.Left+c.Width, c.Y(f.Level), grid)
		if i%every == 0 || i == len(floors)-1 {
			d.Text(c.Left-6, c.Y(f.Level)+4, "end", f.Name)
		}
	}
	step := Nice(c.X1-c.X0, 10)
	for m := math.Ceil(c.X0/step) * step; m <= c.X1+1e-9; m += step {
		d.Line(c.X(m), c.Top, c.X(m), c.Top+c.High, grid)
		d.Text(c.X(m), c.Top+c.High+15, "middle", label(m, step))
	}
	d.Rect(c.Left, c.Top, c.Width, c.High, Style{Stroke: "#333333", Width: 1})
	d.Text(c.Left+c.Width/2, c.Top+c.High+32, "middle", "minutes")
	for i, segs := range trace {
		colour := palette[i%len(palette)]
		run := Style{Stroke: colour, Width: 1.5}
		stop := Style{Stroke: colour, Width: 4}
		for _, s := range segs {
			if s.To < from || s.From > to {
				continue
			}
			a, b := math.Max(s.From, from), math.Min(s.To, to)
			ya, yb := s.Start, s.End
			if s.To > s.From {
				ya = s.Start + (s.End-s.Start)*(a-s.From)/(s.To-s.From)
				yb = s.Start + (s.End-s.Start)*(b-s.From)/(s.To-s.From)
			}
			style := run
			if s.Doors {
				style = stop
			}
			d.Line(c.X(a/60), c.Y(ya), c.X(b/60), c.Y(yb), style)
		}
		d.Text(c.Left+c.Width-10, c.Top+16+14*float64(i), "end", fmt.Sprintf("car %d", i+1))
		d.Line(c.Left+c.Width-6, c.Top+12+14*float64(i), c.Left+c.Width-2, c.Top+12+14*float64(i), stop)
	}
	return d.String()
}
