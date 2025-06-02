package svg_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/svg"
)

func TestASectionOfTwoGroups(t *testing.T) {
	levels := []svg.Level{{Name: "G", Height: 0}, {Name: "1", Height: 4}, {Name: "2", Height: 7.5}, {Name: "3", Height: 11}, {Name: "4", Height: 14.5}}
	shafts := []svg.Shaft{
		{Name: "Low", Label: "3 x 1275 kg", Stops: []bool{true, true, true, false, false}},
		{Name: "High", Label: "3 x 1275 kg", Stops: []bool{true, false, false, true, true}},
		{Name: "Idle", Stops: []bool{false, false, false, false, false}},
	}
	out := svg.Section(levels, shafts, "Two Group Tower")
	counts := wellFormed(t, out)
	// three stops low, three high
	if counts["circle"] != 6 {
		t.Fatalf("%v", counts)
	}
	for _, want := range []string{"Two Group Tower", ">Low<", ">High<", "3 x 1275 kg", `stroke-dasharray="6 4"`, ">G<", ">4<"} {
		if !strings.Contains(out, want) {
			t.Errorf("lacks %q", want)
		}
	}
	// the high rise runs express from G to 3: one dashed run
	if strings.Count(out, "6 4") != 1 {
		t.Fatalf("%d express runs", strings.Count(out, "6 4"))
	}
}

func TestAnEmptySection(t *testing.T) {
	wellFormed(t, svg.Section(nil, nil, "nothing"))
	wellFormed(t, svg.Section([]svg.Level{{Name: "G", Height: 0}}, []svg.Shaft{{Name: "A", Stops: []bool{true}}}, "one floor"))
}
