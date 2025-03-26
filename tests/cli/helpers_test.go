package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

type result struct {
	code     int
	out, err string
}

func run(args ...string) result {
	return runWith("", args...)
}

func runWith(stdin string, args ...string) result {
	var out, errb bytes.Buffer
	code := cli.Run(args, strings.NewReader(stdin), &out, &errb)
	return result{code: code, out: out.String(), err: errb.String()}
}

// buildingFile writes a building file into a fresh directory and returns its path.
func buildingFile(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "building.json")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// office is a twelve storey office over a ground floor entrance with a basement.
const office = `{
  "name": "Test House",
  "floors": [
    {"name": "B1", "level": "-3.5 m"},
    {"name": "G", "level": "0 m", "entrance": true},
    {"run": "1-12", "level": "4.5 m", "height": "3.6 m", "population": 80}
  ],
  "groups": [
    {"name": "A", "cars": 4, "serves": ["B1", "G", "1-12"], "load": "1275 kg", "speed": "2.5 m/s"}
  ]
}`

// tower has a low rise and a high rise group over the same lobby.
const tower = `{
  "name": "Two Group Tower",
  "units": "us",
  "floors": [
    {"name": "L", "level": "0 ft", "entrance": true},
    {"run": "2-21", "level": "18 ft", "height": "13 ft", "population": 90}
  ],
  "groups": [
    {"name": "Low", "cars": 4, "serves": ["L", "2-11"], "load": "3500 lb", "speed": "500 fpm"},
    {"name": "High", "cars": 4, "serves": ["L", "12-21"], "load": "3500 lb", "speed": "800 fpm"}
  ]
}`

func contains(t *testing.T, r result, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(r.out, w) {
			t.Fatalf("output lacks %q:\n%s\nstderr: %s", w, r.out, r.err)
		}
	}
}
