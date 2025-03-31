package cli_test

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
	"github.com/craftbyte-dev/hoistwright/motion"
)

func TestFlightFromTheHomeFloor(t *testing.T) {
	r := run("flight", buildingFile(t, office))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	d := motion.Drive{Speed: 2.5, Accel: 1.0, Jerk: 1.5}
	top := d.Time(4.5 + 11*3.6)
	contains(t, r, "group A: flights from G at 2.50 m/s, 1.00 m/s2 and 1.50 m/s3, start delay 0.5 s",
		"44.10 m", number(top, 2)+" s", number(top+0.5, 2)+" s", "2.50 m/s",
		"the car reaches its rated speed on runs of 7.92 m and more")
	// the basement is a run down of 3.5 m that never reaches rated speed
	contains(t, r, "3.50 m")
	if strings.Index(r.out, "\n  12 ") > strings.Index(r.out, "\n  B1 ") {
		t.Fatalf("top floor not first:\n%s", r.out)
	}
}

func TestFlightFromAnotherFloorAsJSON(t *testing.T) {
	r := run("flight", "--from", "6", "--json", buildingFile(t, office))
	var doc struct {
		From string
		Full float64 `json:"full_speed_distance_m"`
		Runs []struct {
			To       string
			Distance float64 `json:"distance_m"`
			Run      float64 `json:"run_s"`
			Flight   float64 `json:"flight_s"`
			Peak     float64 `json:"peak_m_s"`
		}
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatalf("%v\n%s", err, r.out)
	}
	if doc.From != "6" || len(doc.Runs) != 13 {
		t.Fatalf("%+v", doc)
	}
	for _, run := range doc.Runs {
		if math.Abs(run.Flight-run.Run-0.5) > 0.011 {
			t.Fatalf("%+v", run)
		}
		if run.To == "5" && (run.Distance != -3.6 || run.Peak >= 2.5) {
			t.Fatalf("one floor down: %+v", run)
		}
		if run.To == "B1" && run.Peak != 2.5 {
			t.Fatalf("to the basement: %+v", run)
		}
	}
}

func TestFlightMatrix(t *testing.T) {
	r := run("flight", "--matrix", "--group", "low", buildingFile(t, tower))
	contains(t, r, "group Low: flight times in seconds", "from", "-")
	lines := strings.Split(strings.TrimSpace(r.out), "\n")
	// a title, a header and one row for each of the eleven floors
	if len(lines) != 13 {
		t.Fatalf("%d lines:\n%s", len(lines), r.out)
	}
	var doc struct {
		Floors []string
		Flight [][]float64 `json:"flight_s"`
	}
	if err := json.Unmarshal([]byte(run("flight", "--matrix", "--json", "--group", "Low", buildingFile(t, tower)).out), &doc); err != nil {
		t.Fatal(err)
	}
	n := len(doc.Floors)
	if n != 11 || doc.Floors[0] != "L" {
		t.Fatalf("%+v", doc.Floors)
	}
	for i := 0; i < n; i++ {
		if doc.Flight[i][i] != 0 {
			t.Fatal("a flight to the same floor")
		}
		for j := 0; j < n; j++ {
			if doc.Flight[i][j] != doc.Flight[j][i] {
				t.Fatalf("up and down differ between %d and %d", i, j)
			}
		}
	}
}

func TestFlightMistakes(t *testing.T) {
	if r := run("flight", "--from", "40", buildingFile(t, office)); r.code != cli.Usage || !strings.Contains(r.err, `does not serve a floor "40"`) {
		t.Fatalf("%+v", r)
	}
	if r := run("flight", buildingFile(t, tower)); r.code != cli.Usage || !strings.Contains(r.err, "pick one with --group (Low, High)") {
		t.Fatalf("%+v", r)
	}
}
