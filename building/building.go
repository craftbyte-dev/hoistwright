// Package building describes a building's floors and the lift groups that serve them, and
// turns a group into the terms the traffic calculations need.
package building

import (
	"fmt"
	"math"
	"strings"

	"github.com/craftbyte-dev/hoistwright/car"
	"github.com/craftbyte-dev/hoistwright/door"
	"github.com/craftbyte-dev/hoistwright/motion"
	"github.com/craftbyte-dev/hoistwright/rtt"
	"github.com/craftbyte-dev/hoistwright/units"
)

// Floor is one floor of the building.
type Floor struct {
	Name       string
	Level      float64 // m above the building's datum, usually the ground floor
	Population float64 // people who work or live there
	Entrance   bool    // people arrive here from outside
}

// Group is a set of lifts that serve the same floors and answer the same calls.
type Group struct {
	Name   string
	Cars   int
	Serves []string // floor names, in any order
	Car    car.Car
	Drive  motion.Drive
	Door   door.Door
	// Delay between the doors locking and the car moving, s.
	StartDelay float64
	// How long before the car stops its doors begin to open, s.
	AdvanceOpening float64
	// Seconds for one passenger to get in or out; zero takes the typical figure for the
	// door width.
	Transfer float64
	// Share of rated persons that board in the up peak; zero takes 0.8.
	Loading float64
	// The floor the group loads at in the up peak; empty takes its lowest entrance.
	Home string
	// Machine is the drive and roping, if the file describes it.
	Machine *Machine
	// Firefighting marks a firefighters lift group and says how it is used.
	Firefighting *Firefighting
	// Duty is passenger, service or goods; only passenger groups are graded for traffic.
	Duty string
}

// Graded says whether a group carries the building's passengers and so is graded against
// its standards of service.
func (g *Group) Graded() bool { return g.Duty == "" || g.Duty == "passenger" }

// Firefighting is how a firefighters lift is used.
type Firefighting struct {
	Access    string // the fire service access level
	Stretcher bool   // the car must take a stretcher
}

// Building is the whole installation.
type Building struct {
	Name   string
	Units  units.System
	Floors []Floor // from the bottom up
	Groups []Group
}

// Index is the position of a floor in the building, or -1.
func (b *Building) Index(name string) int {
	for i, f := range b.Floors {
		if strings.EqualFold(f.Name, name) {
			return i
		}
	}
	return -1
}

// Check reports floors out of order and groups that serve floors the building lacks.
func (b *Building) Check() error {
	if len(b.Floors) < 2 {
		return fmt.Errorf("a building needs at least two floors, not %d", len(b.Floors))
	}
	seen := map[string]bool{}
	for i, f := range b.Floors {
		key := strings.ToLower(f.Name)
		switch {
		case strings.TrimSpace(f.Name) == "":
			return fmt.Errorf("floor %d has no name", i+1)
		case seen[key]:
			return fmt.Errorf("two floors are named %q", f.Name)
		case i > 0 && !(f.Level > b.Floors[i-1].Level):
			return fmt.Errorf("floor %s at %v m is not above floor %s at %v m",
				f.Name, f.Level, b.Floors[i-1].Name, b.Floors[i-1].Level)
		case !(f.Population >= 0) || math.IsInf(f.Population, 0):
			return fmt.Errorf("floor %s has a population of %v", f.Name, f.Population)
		}
		seen[key] = true
	}
	if len(b.Groups) == 0 {
		return fmt.Errorf("the building has no lift groups")
	}
	for i := range b.Groups {
		if err := b.checkGroup(&b.Groups[i]); err != nil {
			return fmt.Errorf("group %s: %w", b.Groups[i].Name, err)
		}
	}
	return nil
}

func (b *Building) checkGroup(g *Group) error {
	if g.Cars < 1 {
		return fmt.Errorf("needs at least one car, not %d", g.Cars)
	}
	if len(g.Serves) < 2 {
		return fmt.Errorf("must serve at least two floors")
	}
	for _, name := range g.Serves {
		if b.Index(name) < 0 {
			return fmt.Errorf("serves floor %q, which the building does not have", name)
		}
	}
	if _, err := b.HomeOf(g); err != nil {
		return err
	}
	if _, err := g.Lift(); err != nil {
		return err
	}
	_, _, err := g.Passengers()
	return err
}

// served lists the indexes of the floors a group serves, from the bottom up.
func (b *Building) served(g *Group) []int {
	var out []int
	for i, f := range b.Floors {
		for _, name := range g.Serves {
			if strings.EqualFold(name, f.Name) {
				out = append(out, i)
				break
			}
		}
	}
	return out
}

// HomeOf is the index of the floor a group loads at in the up peak.
func (b *Building) HomeOf(g *Group) (int, error) {
	if g.Home != "" {
		i := b.Index(g.Home)
		if i < 0 {
			return 0, fmt.Errorf("home floor %q is not in the building", g.Home)
		}
		for _, s := range b.served(g) {
			if s == i {
				return i, nil
			}
		}
		return 0, fmt.Errorf("home floor %q is not one the group serves", g.Home)
	}
	for _, i := range b.served(g) {
		if b.Floors[i].Entrance {
			return i, nil
		}
	}
	return 0, fmt.Errorf("serves no entrance floor: name its home floor")
}

// Lift is the group's car as the round trip calculation sees it.
func (g *Group) Lift() (rtt.Lift, error) {
	open, close, err := g.Door.Times()
	if err != nil {
		return rtt.Lift{}, err
	}
	l := rtt.Lift{Drive: g.Drive, DoorOpen: open, DoorClose: close, StartDelay: g.StartDelay,
		Transfer: g.Transfer, AdvanceOpening: g.AdvanceOpening}
	if l.Transfer == 0 {
		l.Transfer = door.Transfer(g.Door.Width)
	}
	return l, l.Check()
}

// Passengers is the average load a trip in the up peak and the car's rated persons.
func (g *Group) Passengers() (float64, int, error) {
	rated, err := g.Car.Persons()
	if err != nil {
		return 0, 0, err
	}
	loading := g.Loading
	if loading == 0 {
		loading = door.DefaultLoading
	}
	p, err := door.Passengers(rated, loading)
	return p, rated, err
}

// Zone is the floors a group serves above its home floor, with levels measured from it.
// Floors below the home floor take no part in the up peak.
func (b *Building) Zone(g *Group) (rtt.Zone, error) {
	home, err := b.HomeOf(g)
	if err != nil {
		return nil, err
	}
	var z rtt.Zone
	for _, i := range b.served(g) {
		if i > home {
			f := b.Floors[i]
			z = append(z, rtt.Floor{Level: f.Level - b.Floors[home].Level, Population: f.Population})
		}
	}
	if len(z) == 0 {
		return nil, fmt.Errorf("serves no floor above its home floor %s", b.Floors[home].Name)
	}
	return z, nil
}

// UpPeak is the classical up peak round trip calculation for a group.
func (b *Building) UpPeak(g *Group) (rtt.Result, error) {
	z, err := b.Zone(g)
	if err != nil {
		return rtt.Result{}, err
	}
	l, err := g.Lift()
	if err != nil {
		return rtt.Result{}, err
	}
	p, _, err := g.Passengers()
	if err != nil {
		return rtt.Result{}, err
	}
	return rtt.UpPeak(l, z, p, g.Cars)
}
