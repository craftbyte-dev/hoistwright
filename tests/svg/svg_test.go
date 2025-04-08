package svg_test

import (
	"encoding/xml"
	"io"
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/motion"
	"github.com/craftbyte-dev/hoistwright/svg"
)

// wellFormed parses a drawing as XML and counts its elements by name.
func wellFormed(t *testing.T, doc string) map[string]int {
	t.Helper()
	counts := map[string]int{}
	dec := xml.NewDecoder(strings.NewReader(doc))
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("not well formed: %v\n%s", err, doc)
		}
		if se, ok := tok.(xml.StartElement); ok {
			counts[se.Name.Local]++
		}
	}
	return counts
}

func TestShapesAndText(t *testing.T) {
	d := svg.New(200, 100)
	d.Line(0, 0, 10.5, 20.25, svg.Style{Stroke: "black", Width: 1.5, Dash: "4 2"})
	d.Rect(5, 5, -3, 10, svg.Style{Fill: "red"})
	d.Poly([]float64{0, 1, 2}, []float64{3, 4, -0.001}, svg.Style{Stroke: "blue"})
	d.Text(10, 10, "middle", "lift A & B <1>")
	out := d.String()
	counts := wellFormed(t, out)
	if counts["svg"] != 1 || counts["line"] != 1 || counts["rect"] != 2 || counts["polyline"] != 1 || counts["text"] != 1 {
		t.Fatalf("%v", counts)
	}
	for _, want := range []string{`x2="10.5"`, `y2="20.25"`, `stroke-dasharray="4 2"`, `width="0"`,
		"2,0", "lift A &amp; B &lt;1&gt;", `stroke-width="1.5"`, `fill="none"`} {
		if !strings.Contains(out, want) {
			t.Errorf("lacks %q:\n%s", want, out)
		}
	}
}

func TestNiceSteps(t *testing.T) {
	cases := []struct {
		span float64
		n    int
		want float64
	}{
		{100, 5, 20}, {19.17, 8, 2.5}, {2.5, 5, 0.5}, {0.9, 5, 0.2}, {7, 8, 1}, {1234, 8, 200},
		{0, 5, 1}, {-3, 5, 1}, {10, 0, 1},
	}
	for _, c := range cases {
		if got := svg.Nice(c.span, c.n); math.Abs(got-c.want) > 1e-12 {
			t.Errorf("Nice(%v, %d) = %v, want %v", c.span, c.n, got, c.want)
		}
	}
}

func TestAxesMapTheDataIntoThePlot(t *testing.T) {
	d := svg.New(400, 300)
	c := svg.Axes(d, 50, 20, 300, 200, 0, 19.17, 0, 2.5, "time, s", "speed, m/s")
	if c.X0 != 0 || c.X1 != 20 || c.Y0 != 0 || c.Y1 != 2.5 {
		t.Fatalf("ranges %v to %v and %v to %v", c.X0, c.X1, c.Y0, c.Y1)
	}
	if c.X(0) != 50 || c.X(20) != 350 || c.Y(0) != 220 || c.Y(2.5) != 20 {
		t.Fatal("corners")
	}
	out := d.String()
	for _, want := range []string{">17.5<", ">0.5<", ">time, s<", ">speed, m/s<"} {
		if !strings.Contains(out, want) {
			t.Errorf("lacks %q", want)
		}
	}
	// a flat range is widened rather than divided by zero
	flat := svg.Axes(svg.New(10, 10), 0, 0, 10, 10, 3, 3, -1, -1, "", "")
	if flat.X1 <= flat.X0 || flat.Y1 <= flat.Y0 {
		t.Fatalf("%+v", flat)
	}
	// negative ticks print without a minus zero
	neg := svg.New(400, 300)
	svg.Axes(neg, 50, 20, 300, 200, 0, 10, -1, 1, "", "")
	if out := neg.String(); strings.Contains(out, ">-0<") || strings.Contains(out, ">-0.0<") || !strings.Contains(out, ">-0.5<") {
		t.Fatal("a minus zero tick")
	}
}

func TestAProfileChart(t *testing.T) {
	p, err := motion.Drive{Speed: 2.5, Accel: 1, Jerk: 1.5}.Run(40)
	if err != nil {
		t.Fatal(err)
	}
	out := svg.Profile(p, "group A from G to 12", "m/s", 1, "m/s2", 1)
	counts := wellFormed(t, out)
	if counts["polyline"] != 2 {
		t.Fatalf("%v", counts)
	}
	for _, want := range []string{"group A from G to 12", "speed, m/s", "acceleration, m/s2", "time, s"} {
		if !strings.Contains(out, want) {
			t.Errorf("lacks %q", want)
		}
	}
	still, _ := motion.Drive{Speed: 1, Accel: 1, Jerk: 1}.Run(0)
	wellFormed(t, svg.Profile(still, "nothing", "fpm", 196.85, "ft/s2", 3.28))
}
