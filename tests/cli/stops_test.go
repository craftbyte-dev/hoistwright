package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func TestStopsForEqualFloors(t *testing.T) {
	r := run("stops", "--floors", "12", "--most", "14")
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	// one passenger stops once, half way up on average
	contains(t, r, "12 floors of equal population", "passengers", "stops S", "reversal H", "1           1.00     6.50")
	var doc struct {
		Floors int
		Rows   []struct {
			Passengers int
			Stops      float64
			Reversal   float64
		}
	}
	if err := json.Unmarshal([]byte(run("stops", "--floors", "12", "--json").out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Floors != 12 || len(doc.Rows) != 20 {
		t.Fatalf("%+v", doc)
	}
	for i := 1; i < len(doc.Rows); i++ {
		if doc.Rows[i].Stops < doc.Rows[i-1].Stops || doc.Rows[i].Reversal < doc.Rows[i-1].Reversal || doc.Rows[i].Stops > 12 {
			t.Fatalf("row %d: %+v after %+v", i, doc.Rows[i], doc.Rows[i-1])
		}
	}
}

func TestStopsForAGroup(t *testing.T) {
	r := run("stops", "--group", "High", "--most", "5", buildingFile(t, tower))
	contains(t, r, "group High: 10 floors above its home floor, weighted by population")
	if strings.Count(r.out, "\n") != 7 {
		t.Fatalf("%q", r.out)
	}
}

func TestStopsMistakes(t *testing.T) {
	for _, args := range [][]string{
		{"stops"},
		{"stops", "--floors", "5", buildingFile(t, office)},
		{"stops", "--floors", "500"},
		{"stops", "--floors", "5", "--most", "0"},
		{"stops", buildingFile(t, tower)},
	} {
		if r := run(args...); r.code != cli.Usage {
			t.Fatalf("%v: %+v", args, r)
		}
	}
}
