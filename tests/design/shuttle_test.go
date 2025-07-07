package design_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/design"
	"github.com/craftbyte-dev/hoistwright/motion"
	"github.com/craftbyte-dev/hoistwright/rtt"
)

var express = rtt.Lift{Drive: motion.Drive{Speed: 7, Accel: 1.2, Jerk: 1.8}, DoorOpen: 2.2, DoorClose: 3.0,
	StartDelay: 0.5, Transfer: 1.0}

func TestAShuttleToASkyLobby(t *testing.T) {
	s := design.Shuttle{Rise: 180, People: 4000, Passengers: 20, Decks: 1}
	r, err := design.SizeShuttle(express, s, 12, 40)
	if err != nil {
		t.Fatal(err)
	}
	leg := 0.5 + express.Drive.Time(180) + 2.2 + 3.0
	if math.Abs(r.RTT-(2*leg+40)) > 1e-9 {
		t.Fatalf("%+v", r)
	}
	if r.Percent < 12 || r.Interval > 40 {
		t.Fatalf("%+v", r)
	}
	// one car fewer would miss a target
	fewer := float64(r.Cars - 1)
	if fewer >= 1 && 300*20/(r.RTT/fewer)*100/4000 >= 12 && r.RTT/fewer <= 40 {
		t.Fatalf("%d cars would do", r.Cars-1)
	}
}

func TestDoubleDecksHalveTheCars(t *testing.T) {
	single, _ := design.SizeShuttle(express, design.Shuttle{Rise: 180, People: 6000, Passengers: 20, Decks: 1}, 12, 60)
	double, _ := design.SizeShuttle(express, design.Shuttle{Rise: 180, People: 6000, Passengers: 20, Decks: 2}, 12, 60)
	if double.Cars > (single.Cars+1)/2+1 || double.Handling < single.Handling*0.9 {
		t.Fatalf("single %+v, double %+v", single, double)
	}
}

func TestShuttleRefusals(t *testing.T) {
	good := design.Shuttle{Rise: 100, People: 1000, Passengers: 15, Decks: 1}
	cases := []struct {
		change func(*design.Shuttle)
		want   string
	}{
		{func(s *design.Shuttle) { s.Rise = 0 }, "a rise of 0"},
		{func(s *design.Shuttle) { s.People = -5 }, "-5 people"},
		{func(s *design.Shuttle) { s.Passengers = 0 }, "0 passengers"},
		{func(s *design.Shuttle) { s.Decks = 3 }, "3 decks"},
	}
	for _, c := range cases {
		s := good
		c.change(&s)
		_, err := design.SizeShuttle(express, s, 12, 40)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("got %v, want %q", err, c.want)
		}
	}
	if _, err := design.SizeShuttle(express, good, 0, 40); err == nil {
		t.Fatal("no target")
	}
	if _, err := design.SizeShuttle(rtt.Lift{}, good, 12, 40); err == nil {
		t.Fatal("a lift that cannot move")
	}
}
