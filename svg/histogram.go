package svg

import (
	"math"
	"sort"
)

// Histogram draws how a set of times spread: bars of the share of passengers in each bin,
// a line of the share at or under each time on the right hand scale, and marks at the
// mean and the 90th percentile.
func Histogram(values []float64, bin float64, title, xlabel string) string {
	d := New(760, 460)
	d.Text(380, 22, "middle", title)
	if len(values) == 0 || !(bin > 0) {
		d.Text(380, 230, "middle", "no passengers to show")
		return d.String()
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	top := sorted[len(sorted)-1]
	n := int(math.Floor(top/bin)) + 1
	counts := make([]int, n)
	total := 0.0
	for _, v := range sorted {
		counts[min(n-1, max(0, int(math.Floor(v/bin))))]++
		total += v
	}
	share := func(k int) float64 { return 100 * float64(k) / float64(len(sorted)) }
	most := 0.0
	for _, k := range counts {
		most = math.Max(most, share(k))
	}
	c := Axes(d, 70, 50, 600, 330, 0, float64(n)*bin, 0, most, xlabel, "share of passengers, %")
	for i, k := range counts {
		x0, x1 := c.X(float64(i)*bin), c.X(float64(i+1)*bin)
		d.Rect(x0+1, c.Y(share(k)), x1-x0-2, c.Y(0)-c.Y(share(k)), Style{Fill: "#9bbbe0", Stroke: "#1f5fa8", Width: 1})
	}
	// the cumulative share, scaled onto the right hand axis of 0 to 100
	right := c.Left + c.Width
	for p := 0.0; p <= 100; p += 25 {
		y := c.Top + c.High - p/100*c.High
		d.Line(right, y, right+4, y, Style{Stroke: "#333333", Width: 1})
		d.Text(right+8, y+4, "start", label(p, 25))
	}
	d.Text(right, c.Top-8, "end", "at or under, %")
	xs, ys := []float64{c.X(0)}, []float64{c.Top + c.High}
	run := 0
	for i, k := range counts {
		run += k
		xs = append(xs, c.X(float64(i+1)*bin))
		ys = append(ys, c.Top+c.High-float64(run)/float64(len(sorted))*c.High)
	}
	d.Poly(xs, ys, Style{Stroke: "#b8442c", Width: 2})
	mean := total / float64(len(sorted))
	p90 := sorted[int(math.Ceil(0.9*float64(len(sorted))))-1]
	for _, m := range []struct {
		v    float64
		name string
	}{{mean, "mean"}, {p90, "90%"}} {
		d.Line(c.X(m.v), c.Top, c.X(m.v), c.Top+c.High, Style{Stroke: "#333333", Width: 1, Dash: "5 3"})
		d.Text(c.X(m.v)+3, c.Top+12, "start", m.name)
	}
	return d.String()
}
