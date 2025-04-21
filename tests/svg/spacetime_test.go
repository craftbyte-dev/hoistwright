package svg_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/sim"
	"github.com/craftbyte-dev/hoistwright/svg"
)

func TestASpaceTimeDiagram(t *testing.T) {
	floors := []sim.Floor{{Name: "G", Level: 0}, {Name: "1", Level: 4}, {Name: "2", Level: 7.5}}
	trace := [][]sim.Segment{
		{
			{From: 0, To: 10, Start: 0, End: 0, Doors: true},
			{From: 10.5, To: 20, Start: 0, End: 7.5},
			{From: 20, To: 30, Start: 7.5, End: 7.5, Doors: true},
			{From: 900, To: 910, Start: 7.5, End: 0}, // past the window
		},
		{{From: 50, To: 70, Start: 4, End: 0}},
	}
	out := svg.SpaceTime(trace, floors, 0, 120, "group A, the first two minutes")
	counts := wellFormed(t, out)
	// three floor lines, the time grid, the frame, five segments and two key marks
	if counts["line"] < 3+5+2 {
		t.Fatalf("%v", counts)
	}
	for _, want := range []string{"group A, the first two minutes", ">G<", ">2<", "car 1", "car 2", "minutes",
		`stroke-width="4"`, "#b8442c"} {
		if !strings.Contains(out, want) {
			t.Errorf("lacks %q", want)
		}
	}
	if strings.Contains(out, ">car 3<") {
		t.Fatal("a third car")
	}
}

func TestASpaceTimeWindowCutsSegments(t *testing.T) {
	floors := []sim.Floor{{Name: "G", Level: 0}, {Name: "9", Level: 40}}
	trace := [][]sim.Segment{{{From: 0, To: 60, Start: 0, End: 40}}}
	out := svg.SpaceTime(trace, floors, 30, 90, "")
	wellFormed(t, out)
	// the run is cut at 30 s, half way up, which is 20 m on the axis
	if !strings.Contains(out, `x1="70"`) {
		t.Fatalf("the cut run does not start at the left edge:\n%s", out)
	}
	flat := svg.SpaceTime(nil, []sim.Floor{{Name: "G", Level: 0}}, 5, 5, "")
	wellFormed(t, flat)
}
