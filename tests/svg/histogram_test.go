package svg_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/svg"
)

func TestAHistogramOfWaits(t *testing.T) {
	waits := []float64{0, 2, 3, 7, 12, 12.5, 18, 31, 44, 61}
	out := svg.Histogram(waits, 5, "waiting at lunch", "waiting, s")
	counts := wellFormed(t, out)
	// a frame, the white ground and one bar for each of the 13 bins up to 61 s
	if counts["rect"] != 2+13 {
		t.Fatalf("%v", counts)
	}
	for _, want := range []string{"waiting at lunch", "waiting, s", "share of passengers, %", "at or under, %",
		">mean<", ">90%<", `stroke-dasharray="5 3"`, ">100<"} {
		if !strings.Contains(out, want) {
			t.Errorf("lacks %q", want)
		}
	}
	if values := []float64{9, 1}; svg.Histogram(values, 5, "", "") == "" || values[0] != 9 {
		t.Fatal("the histogram sorted its input")
	}
}

func TestAHistogramOfNothing(t *testing.T) {
	out := svg.Histogram(nil, 5, "empty", "s")
	wellFormed(t, out)
	if !strings.Contains(out, "no passengers to show") {
		t.Fatal("an empty histogram says nothing")
	}
	wellFormed(t, svg.Histogram([]float64{1}, 0, "", ""))
	// everyone waited the same: one bar
	if counts := wellFormed(t, svg.Histogram([]float64{0, 0, 0}, 5, "", "")); counts["rect"] != 3 {
		t.Fatalf("%v", counts)
	}
}
