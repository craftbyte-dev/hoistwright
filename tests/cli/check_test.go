package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func TestCheckFindsAnIntervalTooLong(t *testing.T) {
	r := run("check", buildingFile(t, office))
	if r.code != cli.Findings {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "Test House against office criteria: at least 12.0% in five minutes, an interval of at most 30.0 s",
		"group A", "ok   handling capacity", "MISS interval", "1 of 2 measures missed")
}

func TestCheckPassesWithMoreCars(t *testing.T) {
	five := strings.Replace(office, `"cars": 4`, `"cars": 6`, 1)
	r := run("check", buildingFile(t, five))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "0 of 2 measures missed")
}

func TestCheckAgainstTheFilesOwnCriteria(t *testing.T) {
	flats := strings.Replace(office, `"groups": [`, `"criteria": {"use": "residential", "interval": "50 s"}, "groups": [`, 1)
	r := run("check", buildingFile(t, flats))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "against residential criteria: at least 6.0% in five minutes, an interval of at most 50.0 s")
}

func TestCheckWithASimulation(t *testing.T) {
	five := strings.Replace(office, `"cars": 4`, `"cars": 6`, 1)
	r := run("check", "--simulate", "lunch", buildingFile(t, five))
	contains(t, r, "mean waiting time", "waiting over a minute", "of 4 measures missed")
	var doc struct {
		Criteria struct{ Use string }
		Groups   []struct {
			Group    string
			Findings []struct {
				Measure string
				Met     bool
			}
		}
		Missed int
	}
	if err := json.Unmarshal([]byte(run("check", "--json", "--simulate", "lunch", buildingFile(t, five)).out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Criteria.Use != "office" || len(doc.Groups) != 1 || len(doc.Groups[0].Findings) != 4 {
		t.Fatalf("%+v", doc)
	}
	if r := run("check", "--simulate", "brunch", buildingFile(t, five)); r.code != cli.Usage {
		t.Fatalf("%+v", r)
	}
}

func TestCheckEveryGroup(t *testing.T) {
	r := run("check", buildingFile(t, tower))
	contains(t, r, "group Low", "group High", "of 4 measures missed")
}
