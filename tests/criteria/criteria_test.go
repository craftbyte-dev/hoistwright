package criteria_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/criteria"
	"github.com/craftbyte-dev/hoistwright/motion"
	"github.com/craftbyte-dev/hoistwright/rtt"
)

func TestCriteriaByUse(t *testing.T) {
	c, err := criteria.ForUse("")
	if err != nil || c.Use != "office" || c.Handling != 12 || c.Interval != 30 {
		t.Fatalf("%+v %v", c, err)
	}
	flats, err := criteria.ForUse(" Residential ")
	if err != nil || flats.Handling >= c.Handling || flats.Interval <= c.Interval {
		t.Fatalf("%+v %v", flats, err)
	}
	if _, err := criteria.ForUse("castle"); err == nil || !strings.Contains(err.Error(), "hospital, hotel, office") {
		t.Fatalf("got %v", err)
	}
	for _, u := range criteria.Uses() {
		if err := criteria.ByUse[u].Check(); err != nil {
			t.Fatalf("%s: %v", u, err)
		}
	}
}

func TestCriteriaChecks(t *testing.T) {
	good := criteria.Criteria{Handling: 12, Interval: 30, Waiting: 25, Over60: 0.05}
	cases := map[string]func(*criteria.Criteria){
		"handling capacity": func(c *criteria.Criteria) { c.Handling = 0 },
		"an interval":       func(c *criteria.Criteria) { c.Interval = 400 },
		"a waiting time":    func(c *criteria.Criteria) { c.Waiting = -1 },
		"over a minute":     func(c *criteria.Criteria) { c.Over60 = 2 },
		"smallest car":      func(c *criteria.Criteria) { c.MinLoad = -5 },
	}
	for want, change := range cases {
		c := good
		change(&c)
		if err := c.Check(); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("got %v, want %q", err, want)
		}
	}
}

func TestGradingAnUpPeak(t *testing.T) {
	lift := rtt.Lift{Drive: motion.Drive{Speed: 2.5, Accel: 1, Jerk: 1.5}, DoorOpen: 2, DoorClose: 2.8,
		StartDelay: 0.5, Transfer: 1}
	office, _ := criteria.ForUse("office")
	four, _ := rtt.UpPeak(lift, rtt.Even(12, 4, 3.6, 80), 13.6, 4)
	fs := office.UpPeak(four, 960)
	// 12.2 percent meets 12; an interval of 34.8 s misses 30
	if !fs[0].Met || fs[1].Met || criteria.AllMet(fs) {
		t.Fatalf("%+v", fs)
	}
	if got := fs[1].String(); got != "interval 34.8 s misses at most 30.0 s" {
		t.Fatalf("%q", got)
	}
	if got := fs[0].String(); got != "handling capacity 12.2% meets at least 12.0%" {
		t.Fatalf("%q", got)
	}
	five, _ := rtt.UpPeak(lift, rtt.Even(12, 4, 3.6, 80), 13.6, 5)
	if !criteria.AllMet(office.UpPeak(five, 960)) {
		t.Fatalf("five cars: %+v", office.UpPeak(five, 960))
	}
}

func TestGradingASimulation(t *testing.T) {
	office, _ := criteria.ForUse("office")
	fs := office.Simulated(22, 0.07)
	if !fs[0].Met || fs[1].Met {
		t.Fatalf("%+v", fs)
	}
	if got := fs[1].String(); got != "waiting over a minute 7.0% misses at most 5.0%" {
		t.Fatalf("%q", got)
	}
	if !criteria.AllMet(nil) {
		t.Fatal("no findings is not a failure")
	}
}
