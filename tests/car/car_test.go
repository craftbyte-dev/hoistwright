package car_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/car"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v (within %v)", got, want, tol)
	}
}

func TestMaxAreaReadsAndInterpolatesTheTable(t *testing.T) {
	cases := []struct{ load, want float64 }{
		{100, 0.37}, {630, 1.66}, {1000, 2.40}, {1275, 2.95}, {1600, 3.56}, {2500, 5.00},
		// half way between 1600 kg and 2000 kg
		{1800, 3.88},
		// past the table, 0.16 m2 a further 100 kg
		{3000, 5.80},
		{2550, 5.08},
	}
	for _, c := range cases {
		got, err := car.MaxArea(c.load)
		if err != nil {
			t.Fatal(err)
		}
		near(t, got, c.want, 1e-9)
	}
	if _, err := car.MaxArea(90); err == nil {
		t.Fatal("a load under the table was read")
	}
	if _, err := car.MaxArea(math.NaN()); err == nil {
		t.Fatal("NaN was read")
	}
}

func TestMaxAreaGrowsWithLoad(t *testing.T) {
	prev := 0.0
	for load := 100.0; load <= 4000; load += 5 {
		a, err := car.MaxArea(load)
		if err != nil {
			t.Fatal(err)
		}
		if a < prev {
			t.Fatalf("%v kg allows %v m2, less than %v", load, a, prev)
		}
		prev = a
	}
}

func TestMinAreaAndPersonsForArea(t *testing.T) {
	near(t, car.MinArea(1), 0.28, 0)
	near(t, car.MinArea(20), 3.13, 0)
	near(t, car.MinArea(22), 3.13+2*0.115, 1e-12)
	near(t, car.MinArea(0), 0, 0)
	if got := car.PersonsForArea(2.95); got != 18 {
		t.Fatalf("2.95 m2 admits %d persons", got)
	}
	if got := car.PersonsForArea(0.2); got != 0 {
		t.Fatalf("0.2 m2 admits %d persons", got)
	}
	for n := 1; n < 40; n++ {
		if got := car.PersonsForArea(car.MinArea(n)); got != n {
			t.Fatalf("the area for %d persons admits %d", n, got)
		}
	}
}

func TestRatedPersons(t *testing.T) {
	cases := []struct {
		c    car.Car
		want int
	}{
		{car.Car{Load: 630}, 8},
		{car.Car{Load: 1000}, 13},
		{car.Car{Load: 1275}, 17},
		{car.Car{Load: 1600}, 21},
		{car.Car{Load: 2000}, 26},
		// a narrow car admits fewer persons than its load would carry
		{car.Car{Load: 1275, Width: 1.1, Depth: 2.1}, 14},
		{car.Car{Load: 630, Width: 1.1, Depth: 1.4}, 8},
	}
	for _, c := range cases {
		got, err := c.c.Persons()
		if err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Fatalf("%+v: %d persons, want %d", c.c, got, c.want)
		}
	}
}

func TestACarRoomierThanItsLoadIsRefused(t *testing.T) {
	_, err := car.Car{Load: 630, Width: 1.4, Depth: 1.4}.Area()
	if err == nil || !strings.Contains(err.Error(), "larger than the 1.66 m2 EN 81-20 allows") {
		t.Fatalf("got %v", err)
	}
	if _, err := (car.Car{Load: 1000, Width: 1.6}).Area(); err == nil {
		t.Fatal("a car with no depth was read")
	}
	if _, err := (car.Car{Load: 50}).Persons(); err == nil {
		t.Fatal("a 50 kg car was rated")
	}
}

func TestTheStandardSizesFitTheirLoads(t *testing.T) {
	prev := 0.0
	for _, s := range car.Standards {
		c := car.Car{Load: s.Load, Width: s.Width, Depth: s.Depth}
		if _, err := c.Area(); err != nil {
			t.Fatalf("%v kg: %v", s.Load, err)
		}
		if s.Load <= prev || s.Use == "" {
			t.Fatalf("standards out of order at %v kg", s.Load)
		}
		prev = s.Load
		got, ok := car.StandardFor(s.Load)
		if !ok || got != s {
			t.Fatalf("StandardFor(%v) = %+v, %v", s.Load, got, ok)
		}
	}
	if _, ok := car.StandardFor(1111); ok {
		t.Fatal("a standard 1111 kg car")
	}
}
