package cli_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/cli"
)

// metric finds a metric unit written after a number.
var metric = regexp.MustCompile(`\d (m|mm|m/s|m/s2|m/s3|kg|kN|kW|m2|kg/m)\b`)

func TestUSUnitsEverywhere(t *testing.T) {
	path := buildingFile(t, machined)
	commands := [][]string{
		{"info"}, {"rtt"}, {"rtt", "--peak", "down"}, {"rtt", "--mix", "45,45,10", "--trials", "500"},
		{"flight"}, {"size", "--top", "2"}, {"traction"}, {"ropes"}, {"drive"}, {"safety"}, {"hoistway"},
		{"sensitivity"}, {"report"}, {"zone", "--zones", "1"},
	}
	for _, args := range commands {
		full := append(append([]string{}, args...), "--units", "us", path)
		r := run(full...)
		if r.code != cli.OK && r.code != cli.Findings {
			t.Fatalf("%v: %+v", full, r)
		}
		// newton metres for torque and kWh for energy are written the same in both
		out := strings.NewReplacer(" N m", "", "kWh", "").Replace(r.out)
		if m := metric.FindString(out); m != "" {
			t.Errorf("%v writes %q in US units:\n%s", args, m, r.out)
		}
	}
	for _, args := range [][]string{
		{"car", "--load", "3500 lb"}, {"escalator", "--rise", "15 ft"}, {"shuttle", "--rise", "600 ft", "--people", "3000"},
		{"profile", "--distance", "100 ft", "--speed", "500 fpm"},
	} {
		r := run(append(args, "--units", "us")...)
		if m := metric.FindString(r.out); m != "" {
			t.Errorf("%v writes %q in US units:\n%s", args, m, r.out)
		}
	}
}

// imperial finds a US unit written after a number.
var imperial = regexp.MustCompile(`\d (ft|in|fpm|ft/s2|ft/s3|lb|lbf|hp|ft2|lb/ft)\b`)

func TestMetricUnitsEverywhere(t *testing.T) {
	path := buildingFile(t, tower)
	for _, args := range [][]string{
		{"info"}, {"rtt"}, {"flight", "--group", "Low"}, {"size", "--top", "1"}, {"traction"}, {"ropes"},
		{"drive"}, {"safety"}, {"hoistway"}, {"sensitivity"}, {"report"}, {"compare", path},
	} {
		full := append(append([]string{}, args...), "--units", "si", path)
		r := run(full...)
		if r.code != cli.OK && r.code != cli.Findings {
			t.Fatalf("%v: %+v", full, r)
		}
		if m := imperial.FindString(r.out); m != "" {
			t.Errorf("%v writes %q in metric units:\n%s", args, m, r.out)
		}
	}
	// a file in US units writes them unless asked otherwise
	if m := imperial.FindString(run("rtt", path).out); m == "" {
		t.Fatal("a US file written without US units")
	}
}

func TestTheChecksCatchAPlantedUnit(t *testing.T) {
	if metric.FindString("a car of 1275 kg") == "" || imperial.FindString("at 500 fpm") == "" {
		t.Fatal("the unit patterns find nothing")
	}
	if metric.FindString("at 500 fpm") != "" || imperial.FindString("a car of 1275 kg") != "" {
		t.Fatal("the unit patterns cross over")
	}
}
