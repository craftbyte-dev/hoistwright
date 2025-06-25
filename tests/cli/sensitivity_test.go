package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func TestSensitivityOfAnOffice(t *testing.T) {
	r := run("sensitivity", buildingFile(t, office))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "group A", "as designed", "cars", "speed", "2.00 m/s", "3.00 m/s", "door times", "-0.5 s each",
		"transfer", "loading", "60%, 10.2 aboard")
	var doc map[string][]struct {
		Choice   string
		Value    string
		Interval float64 `json:"interval_s"`
		Handling float64 `json:"handling_percent"`
	}
	if err := json.Unmarshal([]byte(run("sensitivity", "--json", buildingFile(t, office)).out), &doc); err != nil {
		t.Fatal(err)
	}
	vs := doc["A"]
	base := vs[0]
	for _, v := range vs[1:] {
		switch {
		case v.Choice == "cars" && v.Value == "5" && v.Interval >= base.Interval:
			t.Fatalf("a fifth car did not shorten the interval: %+v", v)
		case v.Choice == "door times" && v.Value == "-0.5 s each" && v.Interval >= base.Interval:
			t.Fatalf("quicker doors did not help: %+v", v)
		case v.Choice == "speed" && v.Value == "3.00 m/s" && v.Handling <= base.Handling:
			t.Fatalf("a faster car did not help: %+v", v)
		}
	}
	if len(vs) != 11 {
		t.Fatalf("%d variants", len(vs))
	}
}

func TestSensitivityAtTheEndsOfTheSpeeds(t *testing.T) {
	fast := buildingFile(t, `{"floors": [{"name": "G", "level": "0 m", "entrance": true},
	  {"run": "1-40", "level": "5 m", "height": "4 m", "population": 60}],
	  "groups": [{"cars": 1, "serves": ["all"], "load": "1600 kg", "speed": "8 m/s"}]}`)
	r := run("sensitivity", fast)
	contains(t, r, "7.00 m/s")
	if r := run("sensitivity", "--units", "x", fast); r.code != cli.Usage {
		t.Fatalf("%+v", r)
	}
}
