package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

func TestSchemaCommand(t *testing.T) {
	r := run("schema")
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc["$schema"] == nil || doc["required"] == nil {
		t.Fatalf("%v", doc)
	}
	if r := run("schema", "x.json"); r.code != cli.Usage {
		t.Fatalf("%+v", r)
	}
}
