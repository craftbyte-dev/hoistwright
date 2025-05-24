package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func TestSafetyForAnOffice(t *testing.T) {
	r := run("safety", buildingFile(t, office))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "group A at 2.50 m/s", "safety gear", "progressive", "governor trips", "between 2.88 m/s and 3.23 m/s",
		"energy dissipation, oil, at least 421.4 mm of stroke, 1.00 g on average", "overspeeding upward")
}

func TestSafetyForASlowLiftWithItsOwnBuffer(t *testing.T) {
	slow := strings.Replace(office, `"speed": "2.5 m/s"}`, `"speed": "0.5 m/s", "machine": {"buffer": "polyurethane", "captiveRoller": true}}`, 1)
	var doc struct {
		Groups []struct {
			Gear    string
			TripMax float64 `json:"trip_max_m_s"`
			Buffer  string
			Stroke  float64 `json:"stroke_m"`
		}
	}
	if err := json.Unmarshal([]byte(run("safety", "--json", buildingFile(t, slow)).out), &doc); err != nil {
		t.Fatal(err)
	}
	g := doc.Groups[0]
	if g.Gear != "instantaneous" || g.TripMax != 1 || !strings.Contains(g.Buffer, "non linear") {
		t.Fatalf("%+v", g)
	}
	spring := strings.Replace(office, `"speed": "2.5 m/s"}`, `"speed": "2.5 m/s", "machine": {"buffer": "spring"}}`, 1)
	if r := run("safety", buildingFile(t, spring)); r.code != cli.Failed || !strings.Contains(r.err, "do not serve 2.5 m/s") {
		t.Fatalf("%+v", r)
	}
	odd := strings.Replace(office, `"speed": "2.5 m/s"}`, `"speed": "2.5 m/s", "machine": {"buffer": "rubber"}}`, 1)
	if r := run("safety", buildingFile(t, odd)); r.code != cli.Failed || !strings.Contains(r.err, "groups[0].machine.buffer:") {
		t.Fatalf("%+v", r)
	}
}

func TestSafetyInUSUnits(t *testing.T) {
	contains(t, run("safety", buildingFile(t, tower)), "group Low at 500 fpm", "group High at 800 fpm", " in of stroke")
}
