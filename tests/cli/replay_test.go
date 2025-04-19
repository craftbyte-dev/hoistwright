package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func journeysFile(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "survey.csv")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

const survey = `time,from,to,note
08:30:00,G,7,
08:30:04,G,12,
08:30:09,G,3,
08:31:30,5,G,courier
08:32:10,G,9,
08:32:11,G,9,
08:33:00,B1,10,from the car park
`

func TestReplayASurvey(t *testing.T) {
	building, journeys := buildingFile(t, office), journeysFile(t, survey)
	r := run("replay", building, journeys)
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "group A: 7 journeys from", "survey.csv with 4 cars under eta control",
		"7 passengers arriving from 00:00", "all delivered", "waiting", "journey")
	var doc struct {
		Journeys  string
		Delivered int
		Control   string
		Cars      int
		Waiting   struct {
			Max float64 `json:"max_s"`
		}
	}
	out := run("replay", "--json", "--cars", "1", "--control", "destination", building, journeys).out
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if doc.Delivered != 7 || doc.Cars != 1 || doc.Control != "destination" || !strings.HasSuffix(doc.Journeys, "survey.csv") {
		t.Fatalf("%+v", doc)
	}
	if strings.Contains(out, `"seed"`) || strings.Contains(out, `"template"`) {
		t.Fatalf("a replay has no seed or template:\n%s", out)
	}
}

func TestReplayMistakes(t *testing.T) {
	building := buildingFile(t, office)
	cases := []struct {
		args []string
		code int
		want string
	}{
		{[]string{"replay", building}, cli.Usage, "give a building file and a journeys file, not 1"},
		{[]string{"replay", "--cars", "-2", building, journeysFile(t, survey)}, cli.Usage, "--cars: -2"},
		{[]string{"replay", "--control", "x", building, journeysFile(t, survey)}, cli.Usage, "--control"},
		{[]string{"replay", building, "/no/such/survey.csv"}, cli.Failed, "survey.csv"},
		{[]string{"replay", building, journeysFile(t, "time,from,to\n1,G,40\n")}, cli.Failed, `survey.csv: line 2: to "40"`},
		{[]string{"replay", buildingFile(t, tower), journeysFile(t, survey)}, cli.Usage, "pick one with --group"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != c.code || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: %+v, want %q", c.args, r, c.want)
		}
	}
}
