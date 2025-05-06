package design_test

import (
	"testing"

	"github.com/craftbyte-dev/hoistwright/criteria"
	"github.com/craftbyte-dev/hoistwright/design"
	"github.com/craftbyte-dev/hoistwright/door"
	"github.com/craftbyte-dev/hoistwright/rtt"
)

var brief = design.Brief{Door: door.Centre, StartDelay: 0.5}

func office(t *testing.T) criteria.Criteria {
	t.Helper()
	c, err := criteria.ForUse("office")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestTheBestOfficeGroupMeetsTheCriteria(t *testing.T) {
	z := rtt.Even(12, 4.5, 3.6, 80)
	opts, err := design.Search(brief, z, office(t))
	if err != nil {
		t.Fatal(err)
	}
	best, ok := design.Best(opts)
	if !ok {
		t.Fatal("no group meets office criteria for 960 people over 12 floors")
	}
	if best.Percent < 12 || best.Result.Interval > 30 {
		t.Fatalf("%+v", best)
	}
	// no option with fewer cars meets the criteria
	for _, o := range opts {
		if o.Met && o.Cars < best.Cars {
			t.Fatalf("%+v beats %+v", o, best)
		}
		if !o.Met && o.Percent >= 12 && o.Result.Interval <= 30 {
			t.Fatalf("an option that meets the criteria is marked as missing them: %+v", o)
		}
	}
	// among the options with as few cars, none is smaller
	for _, o := range opts {
		if o.Met && o.Cars == best.Cars && o.Load < best.Load {
			t.Fatalf("%+v is smaller than %+v", o, best)
		}
	}
}

func TestATallerBuildingNeedsMoreOrFasterCars(t *testing.T) {
	low, _ := design.Search(brief, rtt.Even(10, 4.5, 3.6, 80), office(t))
	high, _ := design.Search(brief, rtt.Even(20, 4.5, 3.6, 80), office(t))
	a, okA := design.Best(low)
	b, okB := design.Best(high)
	if !okA || !okB {
		t.Fatal("no group found")
	}
	if b.Cars < a.Cars || (b.Cars == a.Cars && b.Speed <= a.Speed && b.Load <= a.Load) {
		t.Fatalf("10 floors: %d of %v kg at %v; 20 floors: %d of %v kg at %v", a.Cars, a.Load, a.Speed, b.Cars, b.Load, b.Speed)
	}
}

func TestSpeedsSuitTheRise(t *testing.T) {
	for _, n := range []int{4, 12, 20} {
		z := rtt.Even(n, 4.5, 3.6, 60)
		rise := z[len(z)-1].Level
		opts, err := design.Search(brief, z, office(t))
		if err != nil {
			t.Fatal(err)
		}
		for _, o := range opts {
			run := rise / o.Speed
			if (run < 15 || run > 30) && len(opts) > 0 && o.Speed != design.Speeds[0] {
				t.Fatalf("%d floors: %v m/s runs the %.1f m rise in %.1f s", n, o.Speed, rise, run)
			}
		}
	}
	// a short rise that even the slowest car runs in under 15 s takes the slowest
	short, err := design.Search(brief, rtt.Even(2, 4, 3.5, 40), office(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range short {
		if o.Speed != 1.0 {
			t.Fatalf("a rise of 7.5 m given %v m/s", o.Speed)
		}
	}
}

func TestNoCarSmallerThanTheUseAllows(t *testing.T) {
	opts, err := design.Search(brief, rtt.Even(12, 4.5, 3.6, 80), office(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range opts {
		if o.Load < 1000 {
			t.Fatalf("an office offered a %v kg car", o.Load)
		}
	}
	flats, _ := criteria.ForUse("residential")
	small, _ := design.Search(brief, rtt.Even(8, 3, 2.9, 40), flats)
	if best, ok := design.Best(small); !ok || best.Load != 630 {
		t.Fatalf("flats: %+v", best)
	}
	huge := office(t)
	huge.MinLoad = 3000
	if _, err := design.Search(brief, rtt.Even(8, 3, 2.9, 40), huge); err == nil {
		t.Fatal("a 3000 kg car found among the standards")
	}
}

func TestNearestWhenNothingMeetsTheCriteria(t *testing.T) {
	z := rtt.Even(40, 4.5, 3.6, 150) // 6000 people on 40 floors, one group
	strict := office(t)
	opts, err := design.Search(design.Brief{Door: door.Side, StartDelay: 0.5, MaxCars: 3}, z, strict)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := design.Best(opts); ok {
		t.Fatal("three cars met office criteria for 6000 people")
	}
	n := design.Nearest(opts, strict)
	if n.Cars != 3 {
		t.Fatalf("the nearest miss is %+v", n)
	}
}

func TestSearchRefusals(t *testing.T) {
	z := rtt.Even(10, 4.5, 3.6, 80)
	if _, err := design.Search(brief, nil, office(t)); err == nil {
		t.Fatal("no floors searched")
	}
	if _, err := design.Search(brief, z, criteria.Criteria{}); err == nil {
		t.Fatal("empty criteria searched")
	}
	if _, err := design.Search(design.Brief{MaxCars: 40}, z, office(t)); err == nil {
		t.Fatal("40 cars searched")
	}
	if _, err := (design.Brief{StartDelay: -1}).Lift(1000, 2.5); err == nil {
		t.Fatal("a negative start delay accepted")
	}
}
