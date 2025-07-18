package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
	"github.com/craftbyte-dev/hoistwright/config"
)

// examplesDir is the examples folder at the root of the repository.
const examplesDir = "../../examples"

func TestEveryExampleReadsAndLints(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(examplesDir, "*.json"))
	if err != nil || len(files) < 4 {
		t.Fatalf("%d examples: %v", len(files), err)
	}
	for _, path := range files {
		if _, err := config.Load(path); err != nil {
			t.Fatal(err)
		}
		// Quay House marks its high rise group as the firefighters lift, which skips the
		// low floors: the one slip an example keeps on purpose
		want := cli.OK
		if strings.HasSuffix(path, "quay-house.json") {
			want = cli.Findings
		}
		if r := run("lint", path); r.code != want {
			t.Fatalf("%s: %+v", path, r)
		}
		if r := run("rtt", path); r.code != cli.OK {
			t.Fatalf("%s: %+v", path, r)
		}
	}
}

func TestTheSurveyReplaysThroughTheLowRise(t *testing.T) {
	r := run("replay", "--group", "Low", filepath.Join(examplesDir, "quay-house.json"),
		filepath.Join(examplesDir, "quay-house-survey.csv"))
	if r.code != cli.OK || !strings.Contains(r.out, "18 journeys") || !strings.Contains(r.out, "all delivered") {
		t.Fatalf("%+v", r)
	}
}

func TestTheExamplesFindWhatTheyShouldFind(t *testing.T) {
	quay := filepath.Join(examplesDir, "quay-house.json")
	cases := []struct {
		args []string
		code int
		want string
	}{
		{[]string{"check", quay}, cli.Findings, "MISS interval"},
		{[]string{"check", filepath.Join(examplesDir, "mill-court.json")}, cli.OK, "0 of 2 measures missed"},
		{[]string{"traction", quay}, cli.Findings, "FAILS"},
		{[]string{"firefighting", quay}, cli.Findings, "MISS stop at every floor"},
		{[]string{"zone", filepath.Join(examplesDir, "long-slab.json")}, cli.OK, "2 zones:"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.out, c.want) {
			t.Fatalf("%v: %+v", c.args, r)
		}
	}
	if _, err := os.Stat(filepath.Join(examplesDir, "harbour-hotel.json")); err != nil {
		t.Fatal(err)
	}
}
