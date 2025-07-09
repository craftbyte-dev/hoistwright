package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func TestReportOfAnOffice(t *testing.T) {
	r := run("report", buildingFile(t, machined))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "# Test House: lift design report", "14 floors from B1 to 12, 960 people, 1 lift groups",
		"office criteria", "## Group A", "4 cars of 1275 kg for 17 persons at 2.50 m/s", "### Up peak",
		"| term | value |", "| --- | --- |", "| round trip time |", "handling capacity", "**misses**",
		"### Machine", "| traction case | T1/T2 | e^(f alpha) | result |", "emergency braking",
		"6 ropes of 10.0 mm on a 400.0 mm sheave", "the next standard motor is", "progressive safety gear",
		"Shaft: a pit of about", "Energy: running class", "maker's as the design firms up")
	if strings.Contains(r.out, "Assumed:") {
		t.Fatalf("the full machine needs no assumptions:\n%s", r.out)
	}
}

func TestReportWithASimulationToAFile(t *testing.T) {
	out := filepath.Join(t.TempDir(), "report.md")
	r := run("report", "--out", out, "--simulate", "lunch", buildingFile(t, tower))
	if r.code != cli.OK || !strings.Contains(r.out, "wrote the report to") {
		t.Fatalf("%+v", r)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{"## Group Low", "## Group High", "Simulated through the lunch template, seed 1",
		"mean waiting time", "Assumed: car mass", " ft", "fpm"} {
		if !strings.Contains(text, want) {
			t.Fatalf("report lacks %q", want)
		}
	}
	if strings.ContainsRune(text, '—') {
		t.Fatal("the report holds an em dash")
	}
	if r := run("report", "--simulate", "brunch", buildingFile(t, tower)); r.code != cli.Usage {
		t.Fatalf("%+v", r)
	}
}

func TestReportOpensWithASummary(t *testing.T) {
	r := run("report", buildingFile(t, tower))
	contains(t, r, "## Summary", "| group | cars | interval | handling | meets the criteria | traction | ropes | motor | energy class |",
		"| Low | 4 x 3500 lb at 500 fpm |", "| High | 4 x 3500 lb at 800 fpm |")
	if strings.Index(r.out, "## Summary") > strings.Index(r.out, "## Group Low") {
		t.Fatal("the summary does not open the report")
	}
	good := strings.Replace(machined, `"cars": 4`, `"cars": 6`, 1)
	contains(t, run("report", buildingFile(t, good)), "| yes | yes | yes | 18.5 kW |")
	contains(t, run("report", buildingFile(t, office)), "| **no** |")
}

func TestReportSummaryAlone(t *testing.T) {
	r := run("report", "--summary", buildingFile(t, tower))
	if r.code != cli.OK || strings.Contains(r.out, "## Group") || !strings.Contains(r.out, "## Summary") {
		t.Fatalf("%+v", r)
	}
	if strings.Count(r.out, "\n| ") != 4 {
		t.Fatalf("a header, a rule and two groups:\n%s", r.out)
	}
	if r := run("report", "--summary", "--simulate", "lunch", buildingFile(t, tower)); r.code != cli.Usage {
		t.Fatalf("%+v", r)
	}
}
