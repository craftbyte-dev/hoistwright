package lint_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/config"
	"github.com/craftbyte-dev/hoistwright/lint"
)

const clean = `{
  "floors": [
    {"name": "G", "level": "0 m", "entrance": true},
    {"run": "1-12", "level": "4.5 m", "height": "3.6 m", "population": 80}
  ],
  "groups": [{"name": "A", "cars": 4, "serves": ["all"], "load": "1275 kg", "speed": "2.5 m/s",
    "machine": {"balance": 0.45, "sheave": "400 mm", "ropeDiameter": "10 mm"}}]
}`

func notes(t *testing.T, text string) []lint.Note {
	t.Helper()
	f, err := config.Parse([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return lint.Check(f)
}

func TestACleanFileHasNoNotes(t *testing.T) {
	if n := notes(t, clean); len(n) != 0 {
		t.Fatalf("%+v", n)
	}
}

func TestSlipsAreNoted(t *testing.T) {
	cases := []struct {
		from, to string
		where    string
		want     string
	}{
		{`"serves": ["all"]`, `"serves": ["G", "1-11"]`, "floor 12", "80 people live or work here and no group stops here"},
		{`{"name": "G", "level": "0 m", "entrance": true},`, `{"name": "G", "level": "0 m", "entrance": true}, {"name": "M", "level": "1 m"},`,
			"floor M", "only 1.00 m above floor G"},
		{`"height": "3.6 m"`, `"height": "9 m"`, "floor 2", "is there a floor missing?"},
		{`"speed": "2.5 m/s"`, `"speed": "8 m/s"`, "group A", "needs"},
		{`"speed": "2.5 m/s"`, `"speed": "0.63 m/s"`, "group A", "a faster car would serve"},
		{`"load": "1275 kg"`, `"load": "800 kg"`, "group A", "smaller than the 1000 kg usual for a office building"},
		{`"cars": 4`, `"cars": 10`, "group A", "10 cars in one group"},
		{`"cars": 4,`, `"cars": 4, "loading": 0.95,`, "group A", "a loading of 0.95"},
		{`"sheave": "400 mm"`, `"sheave": "320 mm"`, "group A", "only 32.0 rope diameters"},
		{`"balance": 0.45`, `"balance": 0.55`, "group A", "a balance of 0.55"},
		{`"load": "1275 kg"`, `"load": "1275 kg", "width": "1.0 m", "depth": "2.4 m", "door": {"width": "1100 mm", "open": "2 s", "close": "3 s"}`,
			"group A", "the 1100 mm door is wider than the 1000 mm car"},
	}
	for _, c := range cases {
		if !strings.Contains(clean, c.from) {
			t.Fatalf("the clean file lacks %q", c.from)
		}
		found := false
		for _, n := range notes(t, strings.Replace(clean, c.from, c.to, 1)) {
			if n.Where == c.where && strings.Contains(n.Message, c.want) {
				found = true
			}
		}
		if !found {
			t.Fatalf("%s: no note %q at %s: %+v", c.to, c.want, c.where, notes(t, strings.Replace(clean, c.from, c.to, 1)))
		}
	}
}

func TestTwoGroupsOverTheSameFloors(t *testing.T) {
	twice := strings.Replace(clean, `"groups": [`, `"groups": [{"name": "B", "cars": 2, "serves": ["all"], "load": "1275 kg", "speed": "2.5 m/s"},`, 1)
	found := false
	for _, n := range notes(t, twice) {
		found = found || strings.Contains(n.Message, "serves the same floors as group B")
	}
	if !found {
		t.Fatal("two groups over the same floors not noted")
	}
}
