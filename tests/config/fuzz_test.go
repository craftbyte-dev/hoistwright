package config_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/hoistwright/config"
)

func FuzzParse(f *testing.F) {
	f.Add([]byte(office))
	f.Add([]byte(`{"floors": [{"run": "1-3", "level": "0 m", "height": "3 m"}]}`))
	f.Add([]byte(`{}`))
	f.Add([]byte(`[`))
	f.Fuzz(func(t *testing.T, data []byte) {
		file, err := config.Parse(data)
		if err != nil {
			return
		}
		// a file that reads gives a building every calculation can start from
		b := &file.Building
		for i := range b.Groups {
			g := &b.Groups[i]
			r, err := b.UpPeak(g)
			if err != nil {
				return
			}
			if math.IsNaN(r.RTT) || r.RTT <= 0 {
				t.Fatalf("a round trip of %v from %q", r.RTT, data)
			}
		}
	})
}

func FuzzRun(f *testing.F) {
	for _, s := range []string{"1-12", "L3-L9", "9-1", "a-b", "1-99999999999999999999"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, text string) {
		names, err := config.Run(text)
		if err != nil {
			return
		}
		if len(names) == 0 || len(names) > 501 {
			t.Fatalf("%q gave %d floors", text, len(names))
		}
	})
}
