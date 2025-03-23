package door_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/door"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v (within %v)", got, want, tol)
	}
}

func TestTypicalTimesAndInterpolation(t *testing.T) {
	cases := []struct {
		d           door.Door
		open, close float64
	}{
		{door.Door{Kind: door.Centre, Width: 1.1}, 2.0, 2.8},
		{door.Door{Kind: door.Side, Width: 0.9}, 2.7, 3.3},
		{door.Door{Kind: door.Centre, Width: 0.8}, 1.6, 2.2},
		{door.Door{Kind: door.Centre, Width: 1.4}, 2.6, 3.4},
		// half way between 1.2 m and 1.4 m
		{door.Door{Kind: door.Centre, Width: 1.3}, 2.4, 3.2},
		// a maker's figures are taken as given
		{door.Door{Kind: door.Centre, Width: 1.1, Open: 1.5, Close: 2.1}, 1.5, 2.1},
		// and one given figure keeps the other typical
		{door.Door{Kind: door.Side, Width: 1.0, Close: 3.0}, 2.9, 3.0},
		// a maker's figures need no width at all
		{door.Door{Open: 2, Close: 3}, 2, 3},
	}
	for _, c := range cases {
		o, cl, err := c.d.Times()
		if err != nil {
			t.Fatal(err)
		}
		near(t, o, c.open, 1e-9)
		near(t, cl, c.close, 1e-9)
	}
}

func TestCentreDoorsAreQuickerThanSideDoors(t *testing.T) {
	for w := 0.8; w <= 1.4; w += 0.05 {
		co, cc, err := door.Door{Kind: door.Centre, Width: w}.Times()
		if err != nil {
			t.Fatal(err)
		}
		so, sc, err := door.Door{Kind: door.Side, Width: w}.Times()
		if err != nil {
			t.Fatal(err)
		}
		if co >= so || cc >= sc {
			t.Fatalf("%v m: centre %v/%v, side %v/%v", w, co, cc, so, sc)
		}
	}
}

func TestDoorRefusals(t *testing.T) {
	cases := []struct {
		d    door.Door
		want string
	}{
		{door.Door{Kind: door.Centre, Width: 0.6}, "no typical times for a 600 mm centre opening door"},
		{door.Door{Kind: door.Side, Width: 2.0}, "no typical times for a 2000 mm side opening door"},
		{door.Door{Width: 1.1, Open: -1}, "must be zero or more"},
		{door.Door{Width: 1.1, Close: math.NaN()}, "must be zero or more"},
	}
	for _, c := range cases {
		_, _, err := c.d.Times()
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v, want %q", c.d, err, c.want)
		}
	}
}

func TestKinds(t *testing.T) {
	for _, n := range []string{"centre", "Center", "c/o", ""} {
		if k, err := door.KindNamed(n); err != nil || k != door.Centre {
			t.Fatalf("%q: %v %v", n, k, err)
		}
	}
	for _, n := range []string{"side", "S/O", "two speed"} {
		if k, err := door.KindNamed(n); err != nil || k != door.Side {
			t.Fatalf("%q: %v %v", n, k, err)
		}
	}
	if _, err := door.KindNamed("folding"); err == nil {
		t.Fatal("a folding door was read")
	}
	if door.Side.String() != "side" || door.Centre.String() != "centre" {
		t.Fatal("kind names")
	}
}

func TestTransferAndPassengers(t *testing.T) {
	near(t, door.Transfer(0.8), 1.4, 0)
	near(t, door.Transfer(1.0), 1.2, 0)
	near(t, door.Transfer(1.1), 1.0, 0)
	p, err := door.Passengers(13, door.DefaultLoading)
	if err != nil {
		t.Fatal(err)
	}
	near(t, p, 10.4, 1e-12)
	if _, err := door.Passengers(0, 0.8); err == nil {
		t.Fatal("a car for nobody carried passengers")
	}
	for _, f := range []float64{0, -0.2, 1.2, math.NaN()} {
		if _, err := door.Passengers(13, f); err == nil {
			t.Fatalf("loading %v accepted", f)
		}
	}
}
