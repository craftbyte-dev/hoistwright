package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func TestFirefightingForAMarkedGroup(t *testing.T) {
	marked := strings.Replace(office, `"speed": "2.5 m/s"}`, `"speed": "2.5 m/s", "firefighting": {"access": "G"}}`, 1)
	r := run("firefighting", buildingFile(t, marked))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "group A as a firefighters lift from G", "ok   reach the furthest floor within 60 s",
		"over 44.1 m", "ok   a rated load of at least 630 kg for a firefighter's gear", "ok   doors at least 800 mm clear",
		"ok   stop at every floor", "within the minute")
}

func TestFirefightingFindsAStretcherTooLong(t *testing.T) {
	stretcher := strings.Replace(office, `"load": "1275 kg", "speed": "2.5 m/s"}`,
		`"load": "1275 kg", "width": "2.0 m", "depth": "1.4 m", "speed": "2.5 m/s", "firefighting": {"stretcher": true}}`, 1)
	r := run("firefighting", buildingFile(t, stretcher))
	if r.code != cli.Findings {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "MISS a car at least 1.10 by 2.10 m inside: 2.00 by 1.40 m")
}

func TestFirefightingForANamedGroupThatSkipsFloors(t *testing.T) {
	var doc struct {
		Groups []struct {
			Access   string
			Findings []struct {
				Need string
				Have string
				Met  bool
			}
		}
	}
	r := run("firefighting", "--group", "High", "--json", buildingFile(t, tower))
	if r.code != cli.Findings {
		t.Fatalf("%+v", r)
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	last := doc.Groups[0].Findings[len(doc.Groups[0].Findings)-1]
	if doc.Groups[0].Access != "L" || last.Met || !strings.Contains(last.Have, "2") {
		t.Fatalf("%+v", doc)
	}
}

func TestFirefightingMistakes(t *testing.T) {
	if r := run("firefighting", buildingFile(t, office)); r.code != cli.Usage || !strings.Contains(r.err, "no group is marked") {
		t.Fatalf("%+v", r)
	}
	bad := strings.Replace(office, `"speed": "2.5 m/s"}`, `"speed": "2.5 m/s", "firefighting": {"access": "roof"}}`, 1)
	if r := run("firefighting", buildingFile(t, bad)); r.code != cli.Failed || !strings.Contains(r.err, "firefighting.access") {
		t.Fatalf("%+v", r)
	}
}
