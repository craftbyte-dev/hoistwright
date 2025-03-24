package building_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/building"
	"github.com/craftbyte-dev/hoistwright/car"
	"github.com/craftbyte-dev/hoistwright/door"
	"github.com/craftbyte-dev/hoistwright/motion"
	"github.com/craftbyte-dev/hoistwright/rtt"
	"github.com/craftbyte-dev/hoistwright/units"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v (within %v)", got, want, tol)
	}
}

// office is a basement, a ground floor entrance and twelve office floors of 80 people.
func office() *building.Building {
	b := &building.Building{Name: "Test House", Units: units.Metric}
	b.Floors = append(b.Floors, building.Floor{Name: "B1", Level: -3.5})
	b.Floors = append(b.Floors, building.Floor{Name: "G", Level: 0, Entrance: true})
	var serves []string
	for i := 1; i <= 12; i++ {
		name := fmt.Sprint(i)
		b.Floors = append(b.Floors, building.Floor{Name: name, Level: 0.4 + 3.6*float64(i), Population: 80})
		serves = append(serves, name)
	}
	b.Groups = []building.Group{{
		Name:       "A",
		Cars:       4,
		Serves:     append([]string{"B1", "G"}, serves...),
		Car:        car.Car{Load: 1000},
		Drive:      motion.Drive{Speed: 2.5, Accel: 1.0, Jerk: 1.5},
		Door:       door.Door{Kind: door.Centre, Width: 1.1},
		StartDelay: 0.5,
	}}
	return b
}

func TestAGroupBecomesARoundTrip(t *testing.T) {
	b := office()
	if err := b.Check(); err != nil {
		t.Fatal(err)
	}
	g := &b.Groups[0]
	l, err := g.Lift()
	if err != nil {
		t.Fatal(err)
	}
	near(t, l.DoorOpen, 2.0, 0)
	near(t, l.DoorClose, 2.8, 0)
	near(t, l.Transfer, 1.0, 0)
	p, rated, err := g.Passengers()
	if err != nil {
		t.Fatal(err)
	}
	if rated != 13 {
		t.Fatalf("rated %d", rated)
	}
	near(t, p, 10.4, 1e-12)
	z, err := b.Zone(g)
	if err != nil {
		t.Fatal(err)
	}
	// the basement is below home and takes no part; levels are measured from the ground
	if len(z) != 12 {
		t.Fatalf("zone of %d floors", len(z))
	}
	near(t, z[0].Level, 4.0, 1e-12)
	near(t, z.Spacing(), 3.6, 1e-12)
	r, err := b.UpPeak(g)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := rtt.UpPeak(l, z, 10.4, 4)
	near(t, r.RTT, want.RTT, 0)
	near(t, r.Percent(z.Population()), 100*r.Handling/960, 1e-12)
}

func TestTheHomeFloor(t *testing.T) {
	b := office()
	g := &b.Groups[0]
	if i, err := b.HomeOf(g); err != nil || b.Floors[i].Name != "G" {
		t.Fatalf("home %v, %v", i, err)
	}
	g.Home = "b1"
	if i, err := b.HomeOf(g); err != nil || b.Floors[i].Name != "B1" {
		t.Fatalf("named home %v, %v", i, err)
	}
	// loading in the basement adds the ground floor run to every trip
	z, _ := b.Zone(g)
	near(t, z[0].Level, 3.5, 1e-12)
	g.Home = "roof"
	if _, err := b.HomeOf(g); err == nil || !strings.Contains(err.Error(), "not in the building") {
		t.Fatalf("got %v", err)
	}
	g.Home = "5"
	g.Serves = []string{"G", "1", "2"}
	if _, err := b.HomeOf(g); err == nil || !strings.Contains(err.Error(), "not one the group serves") {
		t.Fatalf("got %v", err)
	}
	g.Home = ""
	g.Serves = []string{"3", "4"}
	if _, err := b.HomeOf(g); err == nil || !strings.Contains(err.Error(), "serves no entrance floor") {
		t.Fatalf("got %v", err)
	}
	g.Home, g.Serves = "12", []string{"11", "12"}
	if _, err := b.Zone(g); err == nil || !strings.Contains(err.Error(), "no floor above its home floor 12") {
		t.Fatalf("got %v", err)
	}
	if b.Index("nowhere") != -1 || b.Index("g") != 1 {
		t.Fatal("index")
	}
}

func TestGivenTransferAndLoadingAreKept(t *testing.T) {
	b := office()
	g := &b.Groups[0]
	g.Transfer, g.Loading = 1.5, 0.6
	l, _ := g.Lift()
	near(t, l.Transfer, 1.5, 0)
	p, _, _ := g.Passengers()
	near(t, p, 0.6*13, 1e-12)
}

func TestBuildingRefusals(t *testing.T) {
	cases := []struct {
		change func(b *building.Building)
		want   string
	}{
		{func(b *building.Building) { b.Floors = b.Floors[:1] }, "at least two floors"},
		{func(b *building.Building) { b.Floors[3].Name = " " }, "floor 4 has no name"},
		{func(b *building.Building) { b.Floors[3].Name = "g" }, `two floors are named "g"`},
		{func(b *building.Building) { b.Floors[3].Level = 1 }, "floor 2 at 1 m is not above floor 1"},
		{func(b *building.Building) { b.Floors[3].Population = -5 }, "population of -5"},
		{func(b *building.Building) { b.Groups = nil }, "no lift groups"},
		{func(b *building.Building) { b.Groups[0].Cars = 0 }, "group A: needs at least one car"},
		{func(b *building.Building) { b.Groups[0].Serves = []string{"G"} }, "at least two floors"},
		{func(b *building.Building) { b.Groups[0].Serves[2] = "99" }, `serves floor "99"`},
		{func(b *building.Building) { b.Floors[1].Entrance = false }, "serves no entrance floor"},
		{func(b *building.Building) { b.Groups[0].Drive.Speed = 0 }, "rated speed"},
		{func(b *building.Building) { b.Groups[0].Door.Width = 3 }, "no typical times"},
		{func(b *building.Building) { b.Groups[0].Car.Load = 20 }, "rated load 20 kg"},
		{func(b *building.Building) { b.Groups[0].Loading = 1.5 }, "loading of 1.5"},
	}
	for _, c := range cases {
		b := office()
		c.change(b)
		err := b.Check()
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("got %v, want %q", err, c.want)
		}
	}
}
