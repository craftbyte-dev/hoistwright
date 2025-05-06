// Package criteria holds the standards of service a lift installation is designed to and
// grades a design against them.
//
// The figures by use follow the ranges commonly quoted for each kind of building, after
// CIBSE Guide D and Barney: an office lobby must clear a larger share of its people in
// five minutes than a block of flats, and its people expect a shorter interval. A client
// or a brief may set its own, which the building file can give.
package criteria

import (
	"fmt"
	"sort"
	"strings"

	"github.com/craftbyte-dev/hoistwright/rtt"
)

// Criteria are the targets a group is designed to.
type Criteria struct {
	Use      string  `json:"use"`
	Handling float64 `json:"handling_percent"` // least up peak handling capacity, percent in five minutes
	Interval float64 `json:"interval_s"`       // longest up peak interval
	Waiting  float64 `json:"waiting_s"`        // longest mean waiting time in a simulated peak
	Over60   float64 `json:"over60_share"`     // largest share of passengers waiting over a minute
	MinLoad  float64 `json:"min_load_kg"`      // the smallest car worth offering, kg
}

// ByUse lists the criteria for each kind of building.
var ByUse = map[string]Criteria{
	"office":      {Use: "office", Handling: 12, Interval: 30, Waiting: 25, Over60: 0.05, MinLoad: 1000},
	"hotel":       {Use: "hotel", Handling: 12, Interval: 40, Waiting: 30, Over60: 0.08, MinLoad: 1000},
	"residential": {Use: "residential", Handling: 6, Interval: 60, Waiting: 45, Over60: 0.15, MinLoad: 630},
	"hospital":    {Use: "hospital", Handling: 10, Interval: 40, Waiting: 30, Over60: 0.08, MinLoad: 1275},
	"school":      {Use: "school", Handling: 15, Interval: 45, Waiting: 35, Over60: 0.10, MinLoad: 1000},
}

// Uses lists the kinds of building in order of name.
func Uses() []string {
	out := make([]string, 0, len(ByUse))
	for u := range ByUse {
		out = append(out, u)
	}
	sort.Strings(out)
	return out
}

// ForUse returns the criteria for a kind of building; an empty use takes office.
func ForUse(use string) (Criteria, error) {
	key := strings.ToLower(strings.TrimSpace(use))
	if key == "" {
		key = "office"
	}
	c, ok := ByUse[key]
	if !ok {
		return Criteria{}, fmt.Errorf("no criteria for a %q building (%s)", use, strings.Join(Uses(), ", "))
	}
	return c, nil
}

// Check reports criteria that cannot be designed to.
func (c Criteria) Check() error {
	switch {
	case !(c.Handling > 0) || c.Handling > 50:
		return fmt.Errorf("a handling capacity of %v%% is not a target", c.Handling)
	case !(c.Interval > 0) || c.Interval > 300:
		return fmt.Errorf("an interval of %v s is not a target", c.Interval)
	case !(c.Waiting > 0) || c.Waiting > 300:
		return fmt.Errorf("a waiting time of %v s is not a target", c.Waiting)
	case !(c.Over60 >= 0) || c.Over60 > 1:
		return fmt.Errorf("a share of %v waiting over a minute is not a target", c.Over60)
	case !(c.MinLoad >= 0) || c.MinLoad > 5000:
		return fmt.Errorf("a smallest car of %v kg is not a target", c.MinLoad)
	}
	return nil
}

// Finding is one measure set against its target.
type Finding struct {
	Measure string  `json:"measure"`
	Value   float64 `json:"value"`
	Target  float64 `json:"target"`
	Unit    string  `json:"unit"`
	Met     bool    `json:"met"`
	// Below is set when the value must reach the target, clear when it must stay under.
	Below bool `json:"at_least"`
}

func (f Finding) String() string {
	word := "at most"
	if f.Below {
		word = "at least"
	}
	verdict := "meets"
	if !f.Met {
		verdict = "misses"
	}
	return fmt.Sprintf("%s %.1f%s %s %s %.1f%s", f.Measure, f.Value, f.Unit, verdict, word, f.Target, f.Unit)
}

// UpPeak grades a round trip calculation for a zone of the given population.
func (c Criteria) UpPeak(r rtt.Result, population float64) []Finding {
	hc := r.Percent(population)
	return []Finding{
		{Measure: "handling capacity", Value: hc, Target: c.Handling, Unit: "%", Met: hc >= c.Handling-1e-9, Below: true},
		{Measure: "interval", Value: r.Interval, Target: c.Interval, Unit: " s", Met: r.Interval <= c.Interval+1e-9},
	}
}

// Simulated grades a simulation's mean wait and the share waiting over a minute.
func (c Criteria) Simulated(meanWait, over60 float64) []Finding {
	return []Finding{
		{Measure: "mean waiting time", Value: meanWait, Target: c.Waiting, Unit: " s", Met: meanWait <= c.Waiting+1e-9},
		{Measure: "waiting over a minute", Value: 100 * over60, Target: 100 * c.Over60, Unit: "%",
			Met: over60 <= c.Over60+1e-12},
	}
}

// AllMet says whether every finding meets its target.
func AllMet(fs []Finding) bool {
	for _, f := range fs {
		if !f.Met {
			return false
		}
	}
	return true
}
