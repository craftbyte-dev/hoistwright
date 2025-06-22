package cli_test

import (
	"os"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

// words splits a command line as a shell would, honouring single quotes.
func words(line string) []string {
	var out []string
	var cur strings.Builder
	quoted, any := false, false
	for _, r := range line {
		switch {
		case r == '\'':
			quoted = !quoted
			any = true
		case r == ' ' && !quoted:
			if any {
				out = append(out, cur.String())
				cur.Reset()
				any = false
			}
		default:
			cur.WriteRune(r)
			any = true
		}
	}
	if any {
		out = append(out, cur.String())
	}
	return out
}

func TestEveryCommandHasAnExampleThatRuns(t *testing.T) {
	r := run("help")
	examples := cli.Examples()
	for _, line := range strings.Split(r.out, "\n") {
		f := strings.Fields(line)
		if len(f) > 1 && strings.HasPrefix(line, "  ") {
			if _, ok := examples[f[0]]; !ok {
				t.Errorf("command %s has no example", f[0])
			}
		}
	}
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Chdir("../.."); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(root)
	for name, line := range examples {
		args := words(line)
		if args[0] != "hoistwright" || args[1] != name {
			t.Fatalf("%s: example %q does not start with its command", name, line)
		}
		for i, a := range args {
			if a == "section.svg" {
				args[i] = dir + "/section.svg"
			}
		}
		// an example may find something wanting; it must not fail to run
		res := run(args[1:]...)
		if res.code != cli.OK && res.code != cli.Findings {
			t.Errorf("%s: %q exits %d: %s", name, line, res.code, res.err)
		}
	}
}

func TestHelpShowsTheExample(t *testing.T) {
	contains(t, run("help", "rtt"), "example: hoistwright rtt examples/quay-house.json")
	if got := words("a 'b c' d"); len(got) != 3 || got[1] != "b c" {
		t.Fatalf("%q", got)
	}
}
