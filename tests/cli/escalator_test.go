package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func TestEscalatorForAStore(t *testing.T) {
	r := run("escalator", "--rise", "4.5 m", "--demand", "800")
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "a 1000 mm escalator at 0.50 m/s rising 4.50 m at 30 degrees",
		"6000 persons an hour in practice, 9000 in theory", "9.00 m of slope", "with 3 flat steps each end",
		"22.8 s standing", "800 persons in five minutes need 2 escalators each way")
	var doc struct {
		Needed   int
		Run      float64 `json:"run_m"`
		Practice float64 `json:"practical_per_hour"`
	}
	if err := json.Unmarshal([]byte(run("escalator", "--rise", "15 ft", "--width", "800", "--speed", "0.65", "--json").out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Practice != 5900 || doc.Needed != 0 || doc.Run < 9 {
		t.Fatalf("%+v", doc)
	}
	contains(t, run("escalator", "--rise", "15 ft", "--units", "us"), "a 40 in escalator at 98 fpm rising 15.0 ft")
}

func TestEscalatorMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"escalator"}, "give the rise with --rise"},
		{[]string{"escalator", "--rise", "high"}, "--rise:"},
		{[]string{"escalator", "--rise", "8 m", "--angle", "35"}, "at most 6 m"},
		{[]string{"escalator", "--rise", "4 m", "--width", "900"}, "900 mm"},
		{[]string{"escalator", "--rise", "4 m", "--demand", "-5"}, "--demand:"},
		{[]string{"escalator", "--rise", "4 m", "store.json"}, "takes no file"},
		{[]string{"escalator", "--rise", "4 m", "--units", "x"}, "--units"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: %+v, want %q", c.args, r, c.want)
		}
	}
}
