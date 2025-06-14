package config_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/craftbyte-dev/hoistwright/config"
)

// keys gathers every key in a decoded JSON document.
func keys(v any, into map[string]bool) {
	switch x := v.(type) {
	case map[string]any:
		for k, val := range x {
			into[k] = true
			keys(val, into)
		}
	case []any:
		for _, val := range x {
			keys(val, into)
		}
	}
}

// described gathers every property in the schema and says whether each has a description.
func described(s map[string]any, into map[string]bool) {
	if props, ok := s["properties"].(map[string]any); ok {
		for k, p := range props {
			pm := p.(map[string]any)
			_, has := pm["description"]
			into[k] = has
			described(pm, into)
		}
	}
	if items, ok := s["items"].(map[string]any); ok {
		described(items, into)
	}
}

func TestTheSchemaDescribesEveryKey(t *testing.T) {
	s := config.Schema()
	if s["title"] != "hoistwright building file" || s["type"] != "object" {
		t.Fatalf("%v", s)
	}
	props := map[string]bool{}
	described(s, props)
	for k, has := range props {
		if !has {
			t.Errorf("key %q has no description", k)
		}
	}
	files, _ := filepath.Glob("../../examples/*.json")
	if len(files) == 0 {
		t.Fatal("no examples")
	}
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var doc any
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatal(err)
		}
		used := map[string]bool{}
		keys(doc, used)
		for k := range used {
			if _, ok := props[k]; !ok {
				t.Errorf("%s uses %q, which the schema lacks", path, k)
			}
		}
	}
}

func TestTheSchemaIsJSON(t *testing.T) {
	data, err := json.Marshal(config.Schema())
	if err != nil {
		t.Fatal(err)
	}
	var back map[string]any
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	groups := back["properties"].(map[string]any)["groups"].(map[string]any)
	if groups["type"] != "array" {
		t.Fatalf("%v", groups)
	}
	item := groups["items"].(map[string]any)["properties"].(map[string]any)
	if item["cars"].(map[string]any)["type"] != "integer" || item["loading"].(map[string]any)["type"] != "number" {
		t.Fatalf("%v", item)
	}
}
