package cli_test

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

type simDoc struct {
	Group      string
	Template   string
	Seed       int64
	Cars       int
	Control    string
	From       float64 `json:"from_s"`
	To         float64 `json:"to_s"`
	Passengers int
	Delivered  int
	Unserved   int
	Waiting    struct {
		Mean float64 `json:"mean_s"`
		P90  float64 `json:"p90_s"`
	}
	Journey struct {
		Mean float64 `json:"mean_s"`
	}
	Over60 float64 `json:"over_60s"`
	Bins   []struct {
		Start    float64 `json:"start_s"`
		Arrivals int
	}
}

func simulateJSON(t *testing.T, args ...string) simDoc {
	t.Helper()
	r := run(append([]string{"simulate", "--json"}, args...)...)
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	var doc simDoc
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatalf("%v\n%s", err, r.out)
	}
	return doc
}

func TestSimulateAnUpPeak(t *testing.T) {
	r := run("simulate", buildingFile(t, office))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "group A: the uppeak template with 4 cars under eta control, seed 1",
		"arriving from 05:00 to 60:00, all delivered", "waiting", "in the car", "journey",
		"half within", "90% within", "waited over 30 s", "the cars made", " m\n")
}

func TestSimulateRepeatsWithASeed(t *testing.T) {
	path := buildingFile(t, office)
	a := simulateJSON(t, "--template", "lunch", "--seed", "7", path)
	b := simulateJSON(t, "--template", "lunch", "--seed", "7", path)
	c := simulateJSON(t, "--template", "lunch", "--seed", "8", path)
	if a.Waiting.Mean != b.Waiting.Mean || a.Passengers != b.Passengers {
		t.Fatalf("%+v against %+v", a, b)
	}
	if a.Passengers == c.Passengers && a.Waiting.Mean == c.Waiting.Mean {
		t.Fatal("another seed gave the same run")
	}
	if a.Template != "lunch" || a.Seed != 7 || a.Control != "eta" || a.From != 300 || a.To != 3600 {
		t.Fatalf("%+v", a)
	}
	if a.Delivered+a.Unserved != a.Passengers || len(a.Bins) != 11 {
		t.Fatalf("%+v", a)
	}
}

func TestSimulateWithFewerCarsWaitsLonger(t *testing.T) {
	path := buildingFile(t, office)
	four := simulateJSON(t, "--template", "morning", path)
	two := simulateJSON(t, "--template", "morning", "--cars", "2", path)
	if two.Cars != 2 || two.Waiting.Mean <= four.Waiting.Mean || two.Over60 <= four.Over60 {
		t.Fatalf("two cars %+v against four %+v", two, four)
	}
	near := simulateJSON(t, "--template", "morning", "--control", "nearest", path)
	if near.Control != "nearest" {
		t.Fatalf("%+v", near)
	}
	dest := simulateJSON(t, "--control", "destination", path)
	if dest.Control != "destination" || dest.Unserved != 0 {
		t.Fatalf("%+v", dest)
	}
	r := run("simulate", path)
	if strings.Contains(r.out, "\n  \n") || strings.HasPrefix(strings.Split(r.out, "\n")[2], "   ") {
		t.Fatalf("an empty header row:\n%s", r.out)
	}
}

func TestSimulateBinsAndWarmup(t *testing.T) {
	path := buildingFile(t, office)
	r := run("simulate", "--bins", "--warmup", "0", path)
	contains(t, r, "arriving from 00:00 to 60:00", "from", "arrivals", "mean wait", "90% wait", "55:00")
	doc := simulateJSON(t, "--warmup", "10", path)
	if doc.From != 600 || doc.Bins[0].Start != 600 {
		t.Fatalf("%+v", doc)
	}
}

func TestSimulateTheHighRiseGroup(t *testing.T) {
	doc := simulateJSON(t, "--group", "High", "--template", "evening", buildingFile(t, tower))
	if doc.Group != "High" || doc.Delivered == 0 {
		t.Fatalf("%+v", doc)
	}
}

func TestSimulateMistakes(t *testing.T) {
	path := buildingFile(t, office)
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"simulate", "--template", "weekend", path}, "--template: no traffic template"},
		{[]string{"simulate", "--control", "fuzzy", path}, "--control: no group control"},
		{[]string{"simulate", "--cars", "17", path}, "--cars: 17"},
		{[]string{"simulate", "--warmup", "-1", path}, "--warmup: -1"},
		{[]string{"simulate", "--warmup", "60", path}, "leaves nothing"},
		{[]string{"simulate", buildingFile(t, tower)}, "pick one with --group"},
	}
	for _, c := range cases {
		r := run(c.args...)
		if r.code != cli.Usage || !strings.Contains(r.err, c.want) {
			t.Fatalf("%v: %+v, want %q", c.args, r, c.want)
		}
	}
}

func TestSimulateDrawsTheCars(t *testing.T) {
	out := filepath.Join(t.TempDir(), "cars.svg")
	r := run("simulate", "--template", "lunch", "--svg", out, "--window", "5", buildingFile(t, office))
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"group A, 4 cars, eta control: lunch from 05:00", "car 4", ">B1<", ">12<"} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("drawing lacks %q", want)
		}
	}
	if r := run("simulate", "--window", "0", buildingFile(t, office)); r.code != cli.Usage {
		t.Fatalf("%+v", r)
	}
}

func TestSimulateAndReplayDrawTheWaits(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.svg"), filepath.Join(dir, "b.svg")
	if r := run("simulate", "--template", "evening", "--hist", a, buildingFile(t, office)); r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	if r := run("replay", "--hist", b, buildingFile(t, office), journeysFile(t, survey)); r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	for path, want := range map[string]string{a: "waiting in the evening template", b: "waiting in "} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), want) || !strings.Contains(string(data), "share of passengers") {
			t.Fatalf("%s lacks %q", path, want)
		}
	}
}

func TestSimulateBreaksWaitingDownByJourney(t *testing.T) {
	r := run("simulate", "--template", "lunch", buildingFile(t, office))
	contains(t, r, "by journey:", " in waited ", " out waited ", " between floors waited ")
	up := run("simulate", buildingFile(t, office))
	if strings.Contains(up.out, "by journey:") {
		t.Fatalf("a pure up peak has one kind of journey:\n%s", up.out)
	}
}

func TestSimulateWithParking(t *testing.T) {
	path := buildingFile(t, office)
	doc := simulateJSON(t, "--template", "morning", "--park", "15", path)
	if doc.Unserved != 0 {
		t.Fatalf("%+v", doc)
	}
	if r := run("simulate", "--park", "-3", path); r.code != cli.Usage {
		t.Fatalf("%+v", r)
	}
}

func TestSimulateCostsEnergy(t *testing.T) {
	r := run("simulate", "--energy", buildingFile(t, machined))
	contains(t, r, "the runs took", "kWh,", "Wh a passenger")
	var doc struct {
		Energy float64 `json:"energy_kwh"`
	}
	if err := json.Unmarshal([]byte(run("simulate", "--json", "--energy", buildingFile(t, machined)).out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Energy <= 0 {
		t.Fatalf("%+v", doc)
	}
	if strings.Contains(run("simulate", buildingFile(t, machined)).out, "the runs took") {
		t.Fatal("energy shown unasked")
	}
}

func TestSimulateOverSeveralRuns(t *testing.T) {
	path := buildingFile(t, office)
	r := run("simulate", "--template", "lunch", "--runs", "4", "--seed", "10", path)
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "group A: the lunch template over 4 runs, seeds 10 to 13", "mean wait", "on average, from", "at worst")
	var doc struct {
		Runs  int
		Means []float64 `json:"mean_waits_s"`
		Mean  float64   `json:"mean_of_means_s"`
		Worst float64   `json:"worst_mean_s"`
	}
	if err := json.Unmarshal([]byte(run("simulate", "--json", "--template", "lunch", "--runs", "3", path).out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Runs != 3 || len(doc.Means) != 3 || doc.Worst < doc.Mean {
		t.Fatalf("%+v", doc)
	}
	// the first run is the one a single run gives
	single := simulateJSON(t, "--template", "lunch", path)
	if math.Abs(doc.Means[0]-single.Waiting.Mean) > 0.051 {
		t.Fatalf("first run %v against a single run's %v", doc.Means[0], single.Waiting.Mean)
	}
	for _, n := range []string{"0", "500"} {
		if r := run("simulate", "--runs", n, path); r.code != cli.Usage {
			t.Fatalf("%s runs: %+v", n, r)
		}
	}
}
