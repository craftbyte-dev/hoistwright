package units_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/units"
)

func FuzzParse(f *testing.F) {
	for _, s := range []string{"2.5 m/s", "500 fpm", "3500lb", "1e3 kg", "-0.5 m", ".75 s", "30 sq ft", "", "x", "1e999 m"} {
		f.Add(s, 1)
	}
	f.Fuzz(func(t *testing.T, text string, k int) {
		kind := units.Kind(((k % 11) + 11) % 11)
		v, err := units.Parse(text, kind)
		if err != nil {
			if !strings.Contains(err.Error(), "quantity") && strings.TrimSpace(err.Error()) == "" {
				t.Fatal("an empty error")
			}
			return
		}
		// whatever reads is a finite number
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("%q read as %v", text, v)
		}
	})
}
