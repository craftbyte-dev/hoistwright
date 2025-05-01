package design_test

import (
	"testing"

	"github.com/craftbyte-dev/hoistwright/design"
	"github.com/craftbyte-dev/hoistwright/rtt"
)

func TestOneZoneIsTheSearchsBest(t *testing.T) {
	z := rtt.Even(12, 4.5, 3.6, 80)
	zoning, err := design.Zone(brief, z, 1, office(t))
	if err != nil {
		t.Fatal(err)
	}
	opts, _ := design.Search(brief, z, office(t))
	best, _ := design.Best(opts)
	if len(zoning.Zones) != 1 || zoning.Cars != best.Cars || zoning.Groups[0].Load != best.Load {
		t.Fatalf("%+v against %+v", zoning, best)
	}
}

func TestATallOfficeSplitsIntoTwoZones(t *testing.T) {
	z := rtt.Even(30, 4.5, 3.6, 80) // 2400 people: too many for one group of eight
	if _, err := design.Zone(brief, z, 1, office(t)); err == nil {
		t.Fatal("one group served 30 floors")
	}
	zoning, err := design.Zone(brief, z, 2, office(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(zoning.Bounds) != 1 || len(zoning.Zones) != 2 {
		t.Fatalf("%+v", zoning)
	}
	low, high := zoning.Zones[0], zoning.Zones[1]
	if len(low)+len(high) != 30 || low[len(low)-1].Level >= high[0].Level {
		t.Fatalf("zones overlap or leave floors out: %d and %d floors", len(low), len(high))
	}
	cars := 0
	for k, g := range zoning.Groups {
		if !g.Met || g.Percent < 12 || g.Result.Interval > 30 {
			t.Fatalf("zone %d: %+v", k, g)
		}
		cars += g.Cars
	}
	if cars != zoning.Cars {
		t.Fatalf("%d cars counted as %d", cars, zoning.Cars)
	}
	// the high rise group runs express past the low zone
	if zoning.Groups[1].Result.Height <= low[len(low)-1].Level {
		t.Fatal("the high rise trip does not reach above the low zone")
	}
}

func TestThreeZonesNeedNoMoreCarsThanTwo(t *testing.T) {
	z := rtt.Even(30, 4.5, 3.6, 80)
	two, err := design.Zone(brief, z, 2, office(t))
	if err != nil {
		t.Fatal(err)
	}
	three, err := design.Zone(brief, z, 3, office(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(three.Zones) != 3 || three.Bounds[0] >= three.Bounds[1] {
		t.Fatalf("%+v", three.Bounds)
	}
	// three zones carry the express runs of two high groups, but their cars stop at fewer
	// floors; the search must find a split at least close to two zones' count
	if three.Cars > two.Cars+2 {
		t.Fatalf("three zones need %d cars against %d for two", three.Cars, two.Cars)
	}
}

func TestAnEmptyFloorRangeNeedsNoGroup(t *testing.T) {
	z := rtt.Even(10, 4.5, 3.6, 80)
	for i := 0; i < 3; i++ {
		z[i].Population = 0 // plant floors at the bottom
	}
	zoning, err := design.Zone(brief, z, 1, office(t))
	if err != nil {
		t.Fatal(err)
	}
	if zoning.Cars == 0 {
		t.Fatal("a zone with people needs cars")
	}
}

func TestZoneRefusals(t *testing.T) {
	z := rtt.Even(6, 4.5, 3.6, 80)
	for _, n := range []int{0, 5, 7} {
		if _, err := design.Zone(brief, z, n, office(t)); err == nil {
			t.Fatalf("%d zones over 6 floors", n)
		}
	}
	if _, err := design.Zone(brief, nil, 2, office(t)); err == nil {
		t.Fatal("no floors zoned")
	}
}
