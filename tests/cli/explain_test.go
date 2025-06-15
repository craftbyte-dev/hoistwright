package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func TestExplainListsAndWraps(t *testing.T) {
	r := run("explain")
	if r.code != cli.OK || !strings.Contains(r.out, "topics: buffers, car, destination") {
		t.Fatalf("%+v", r)
	}
	topics := strings.Split(strings.TrimPrefix(strings.TrimSpace(r.out), "topics: "), ", ")
	if len(topics) < 20 {
		t.Fatalf("%d topics", len(topics))
	}
	for _, topic := range topics {
		r := run("explain", topic)
		if r.code != cli.OK || len(r.out) < 100 {
			t.Fatalf("%s: %+v", topic, r)
		}
		for _, line := range strings.Split(strings.TrimRight(r.out, "\n"), "\n") {
			if len(line) > 80 {
				t.Fatalf("%s: a line of %d characters", topic, len(line))
			}
		}
	}
	contains(t, run("explain", "RTT"), "RTT = 2 H tv + (S + 1) ts + 2 P tp")
}

func TestExplainMistakes(t *testing.T) {
	r := run("explain", "trac")
	if r.code != cli.Usage || !strings.Contains(r.err, `no topic "trac"; did you mean traction?`) {
		t.Fatalf("%+v", r)
	}
	if r := run("explain", "weather"); r.code != cli.Usage || strings.Contains(r.err, "did you mean") {
		t.Fatalf("%+v", r)
	}
	if r := run("explain", "rtt", "car"); r.code != cli.Usage {
		t.Fatalf("%+v", r)
	}
}
