package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func TestLintFiles(t *testing.T) {
	good := buildingFile(t, machined)
	r := run("lint", good)
	if r.code != cli.OK || !strings.Contains(r.out, "nothing to look at") {
		t.Fatalf("%+v", r)
	}
	slow := buildingFile(t, strings.Replace(office, `"speed": "2.5 m/s"`, `"speed": "0.63 m/s"`, 1))
	r = run("lint", good, slow)
	if r.code != cli.Findings || !strings.Contains(r.out, "group A: the run from bottom to top takes") {
		t.Fatalf("%+v", r)
	}
	if !strings.Contains(r.out, "1 notes in 1 of 2 files") {
		t.Fatalf("no closing count:\n%s", r.out)
	}
	if strings.Contains(run("lint", good).out, "notes in") {
		t.Fatal("a count for a single file")
	}
	var doc map[string][]struct{ Where, Message string }
	if err := json.Unmarshal([]byte(run("lint", "--json", good, slow).out), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc[good]) != 0 || len(doc[slow]) == 0 {
		t.Fatalf("%+v", doc)
	}
	if r := run("lint"); r.code != cli.Usage {
		t.Fatalf("%+v", r)
	}
	if r := run("lint", "/no/such.json"); r.code != cli.Failed {
		t.Fatalf("%+v", r)
	}
}
