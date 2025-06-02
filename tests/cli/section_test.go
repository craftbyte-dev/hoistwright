package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func TestSectionDrawsEveryGroup(t *testing.T) {
	out := filepath.Join(t.TempDir(), "section.svg")
	r := run("section", "--out", out, buildingFile(t, tower))
	if r.code != cli.OK || !strings.Contains(r.out, "drew 21 floors and 2 groups to") {
		t.Fatalf("%+v", r)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Two Group Tower", ">Low<", ">High<", "4 x 3500 lb, 800 fpm", "6 4"} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("drawing lacks %q", want)
		}
	}
	if r := run("section", buildingFile(t, tower)); r.code != cli.Usage {
		t.Fatalf("%+v", r)
	}
}
