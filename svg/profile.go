package svg

import (
	"math"

	"github.com/craftbyte-dev/hoistwright/motion"
)

// Profile draws a run as two charts, speed over acceleration, against time. scale turns
// SI values into the units the axes are labelled in.
func Profile(p motion.Plan, title string, speedUnit string, speedScale float64, accUnit string, accScale float64) string {
	d := New(720, 520)
	d.Text(360, 22, "middle", title)
	samples := p.Samples(math.Max(p.Total/400, 0.005))
	ts := make([]float64, len(samples))
	vs := make([]float64, len(samples))
	as := make([]float64, len(samples))
	for i, s := range samples {
		ts[i] = s.T
		vs[i] = s.Vel * speedScale
		as[i] = s.Acc * accScale
	}
	end := math.Max(p.Total, 1)
	top := Axes(d, 70, 50, 620, 170, 0, end, 0, math.Max(p.Peak*speedScale, 0.1), "time, s", "speed, "+speedUnit)
	top.Series(ts, vs, Style{Stroke: "#1f5fa8", Width: 2})
	peak := math.Max(p.PeakAcc*accScale, 0.1)
	low := Axes(d, 70, 300, 620, 170, 0, end, -peak, peak, "time, s", "acceleration, "+accUnit)
	low.Doc.Line(low.X(low.X0), low.Y(0), low.X(low.X1), low.Y(0), Style{Stroke: "#888888", Width: 1})
	low.Series(ts, as, Style{Stroke: "#b8442c", Width: 2})
	return d.String()
}
