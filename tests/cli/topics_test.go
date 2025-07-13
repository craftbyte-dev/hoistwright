package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func TestHelpTopics(t *testing.T) {
	r := run("help", "units")
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	contains(t, r, "quantity", "speed", "fpm", "m/s", "mass a length", "kg/m", "lb/ft", "--units writes them")
	contains(t, run("help", "files"), "floors", "a run of", "groups", "advanceOpening", "criteria", "templates", "hoistwright schema")
	uses := run("help", "uses")
	contains(t, uses, "office", "12%", "30.0 s", "1000 kg", "residential", "630 kg")
	if strings.Count(uses.out, "\n") != 7 {
		t.Fatalf("a line, a header and five uses:\n%s", uses.out)
	}
	if !strings.Contains(run("help").out, "hoistwright help files, units or uses the reference") {
		t.Fatal("the overview does not name the topics")
	}
}

func TestCompletionOffersTheTopics(t *testing.T) {
	contains(t, run("completion", "bash"), "files units uses")
}
