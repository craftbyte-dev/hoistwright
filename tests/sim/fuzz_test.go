package sim_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/sim"
)

func FuzzReadPassengers(f *testing.F) {
	f.Add("time,from,to\n0,G,4\n12.5,g,12\n3,12,G\n")
	f.Add("badge,to,time,from\n17,4,08:15:30,G\n4,G,08:16,12\n")
	f.Add("time,from,to\n25:00,G,1\n")
	f.Add("")
	f.Fuzz(func(t *testing.T, text string) {
		ps, err := sim.ReadPassengers(strings.NewReader(text), office())
		if err != nil {
			return
		}
		prev := 0.0
		for _, p := range ps {
			if math.IsNaN(p.Arrive) || p.Arrive < 0 || p.Arrive < prev || p.From == p.To {
				t.Fatalf("%+v from %q", p, text)
			}
			prev = p.Arrive
		}
		// whatever reads can be run
		if _, err := sim.Run(group(2), ps); err != nil {
			t.Fatalf("%v from %q", err, text)
		}
	})
}
