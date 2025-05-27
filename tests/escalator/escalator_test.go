package escalator_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/escalator"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v (within %v)", got, want, tol)
	}
}

var store = escalator.Escalator{Width: 1000, Speed: 0.5, Rise: 4.5, Angle: 30, Flat: 3}

func TestCapacity(t *testing.T) {
	if err := store.Check(); err != nil {
		t.Fatal(err)
	}
	// two people a step, 1.25 steps a second
	near(t, store.Theoretical(), 9000, 1e-9)
	near(t, store.Practical(), 6000, 0)
	narrow := escalator.Escalator{Width: 600, Speed: 0.75, Rise: 4.5, Angle: 30, Flat: 2}
	near(t, narrow.Theoretical(), 6750, 1e-9)
	near(t, narrow.Practical(), 4900, 0)
	for _, w := range []int{600, 800, 1000} {
		for _, v := range escalator.Speeds {
			e := escalator.Escalator{Width: w, Speed: v, Rise: 5, Angle: 30, Flat: 2}
			if e.Practical() >= e.Theoretical() {
				t.Fatalf("%d mm at %v: practical %v against %v", w, v, e.Practical(), e.Theoretical())
			}
		}
	}
}

func TestSizeAndRide(t *testing.T) {
	near(t, store.Incline(), 9, 1e-9)
	near(t, store.Run(), 4.5*math.Sqrt(3)+2.4, 1e-9)
	near(t, store.Ride(), (9+2.4)/0.5, 1e-9)
	steep := escalator.Escalator{Width: 800, Speed: 0.5, Rise: 5, Angle: 35, Flat: 2}
	if err := steep.Check(); err != nil {
		t.Fatal(err)
	}
	if steep.Run() >= (escalator.Escalator{Width: 800, Speed: 0.5, Rise: 5, Angle: 30, Flat: 2}).Run() {
		t.Fatal("a steeper escalator is no shorter")
	}
}

func TestHowManyForADemand(t *testing.T) {
	// 6000 an hour is 500 in five minutes
	n, err := store.Needed(500)
	if err != nil || n != 1 {
		t.Fatalf("%d %v", n, err)
	}
	n, _ = store.Needed(501)
	if n != 2 {
		t.Fatalf("%d for 501", n)
	}
	n, _ = store.Needed(0)
	if n != 0 {
		t.Fatalf("%d for nobody", n)
	}
	if _, err := store.Needed(-3); err == nil {
		t.Fatal("a negative demand")
	}
	if _, err := (escalator.Escalator{}).Needed(10); err == nil {
		t.Fatal("an escalator of nothing")
	}
}

func TestEscalatorRefusals(t *testing.T) {
	cases := []struct {
		e    escalator.Escalator
		want string
	}{
		{escalator.Escalator{Width: 700, Speed: 0.5, Rise: 4, Angle: 30, Flat: 2}, "700 mm"},
		{escalator.Escalator{Width: 800, Speed: 0.6, Rise: 4, Angle: 30, Flat: 2}, "0.6 m/s"},
		{escalator.Escalator{Width: 800, Speed: 0.5, Rise: 0, Angle: 30, Flat: 2}, "rise of 0"},
		{escalator.Escalator{Width: 800, Speed: 0.5, Rise: 7, Angle: 35, Flat: 2}, "at most 6 m"},
		{escalator.Escalator{Width: 800, Speed: 0.65, Rise: 4, Angle: 35, Flat: 2}, "at 0.5 m/s"},
		{escalator.Escalator{Width: 800, Speed: 0.5, Rise: 4, Angle: 27, Flat: 2}, "angle of 27"},
		{escalator.Escalator{Width: 800, Speed: 0.5, Rise: 4, Angle: 30, Flat: 1}, "1 flat steps"},
	}
	for _, c := range cases {
		err := c.e.Check()
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%+v: got %v, want %q", c.e, err, c.want)
		}
	}
}
