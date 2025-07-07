package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func TestShuttleToASkyLobby(t *testing.T) {
	r := run("shuttle", "--rise", "180 m", "--people", "4000")
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "single deck shuttles of 2000 kg at 6.00 m/s over 180.00 m, for 4000 people above, office criteria",
		"a trip", "back empty", "cars", "leaving every", "of those above")
	var one, two struct {
		Cars     int
		Handling float64 `json:"handling_percent"`
		Interval float64 `json:"interval_s"`
	}
	if err := json.Unmarshal([]byte(run("shuttle", "--rise", "180 m", "--people", "6000", "--json").out), &one); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(run("shuttle", "--rise", "180 m", "--people", "6000", "--decks", "2", "--json").out), &two); err != nil {
		t.Fatal(err)
	}
	if two.Cars >= one.Cars || one.Handling < 12 || two.Interval > 30 {
		t.Fatalf("single %+v, double %+v", one, two)
	}
	contains(t, run("shuttle", "--rise", "600 ft", "--people", "3000", "--units", "us", "--speed", "1200 fpm"), "1200 fpm", "600.0 ft")
}

func TestShuttleMistakes(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"shuttle"}, "give the rise"},
		{[]string{"shuttle", "--rise", "high", "--people", "10"}, "--rise:"},
		{[]string{"shuttle", "--rise", "100 m", "--people", "10", "--load", "50 kg"}, "--load:"},
		{[]string{"shuttle", "--rise", "100 m", "--people", "10", "--speed", "x"}, "--speed:"},
		{[]string{"shuttle", "--rise", "100 m", "--people", "10", "--use", "castle"}, "--use:"},
		{[]string{"shuttle", "--rise", "100 m", "--people", "10", "--decks", "3"}, "3 decks"},
		{[]string{"shuttle", "--rise", "100 m", "--people", "10", "x.json"}, "takes no file"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: %+v, want %q", c.args, r, c.want)
		}
	}
}
