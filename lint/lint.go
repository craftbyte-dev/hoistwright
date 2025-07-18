// Package lint looks a building file over for slips that read without error but are
// unlikely to be meant: a floor with people no lift reaches, a storey four metres short,
// a car too fast to reach its speed before it must stop.
package lint

import (
	"fmt"
	"sort"
	"strings"

	"github.com/craftbyte-dev/hoistwright/config"
)

// Note is one thing worth a second look.
type Note struct {
	Where   string `json:"where"`
	Message string `json:"message"`
}

// Check looks a building file over.
func Check(f config.File) []Note {
	b := &f.Building
	var out []Note
	add := func(where, format string, a ...any) {
		out = append(out, Note{Where: where, Message: fmt.Sprintf(format, a...)})
	}
	served := map[string]bool{}
	for _, g := range b.Groups {
		for _, name := range g.Serves {
			served[strings.ToLower(name)] = true
		}
	}
	for i, fl := range b.Floors {
		where := "floor " + fl.Name
		if fl.Population > 0 && !served[strings.ToLower(fl.Name)] {
			add(where, "%.0f people live or work here and no group stops here", fl.Population)
		}
		if fl.Entrance && !served[strings.ToLower(fl.Name)] {
			add(where, "an entrance no group serves")
		}
		if i > 0 {
			h := fl.Level - b.Floors[i-1].Level
			switch {
			case h < 2.4:
				add(where, "only %.2f m above floor %s: is the level right?", h, b.Floors[i-1].Name)
			case h > 8:
				add(where, "%.2f m above floor %s: is there a floor missing?", h, b.Floors[i-1].Name)
			}
		}
	}
	seen := map[string]string{}
	for i := range b.Groups {
		g := &b.Groups[i]
		where := "group " + g.Name
		names := append([]string(nil), g.Serves...)
		for k := range names {
			names[k] = strings.ToLower(names[k])
		}
		sort.Strings(names)
		key := strings.Join(names, ",")
		if other, ok := seen[key]; ok {
			add(where, "serves the same floors as group %s: could they be one group?", other)
		}
		seen[key] = g.Name
		lo, hi := 1e18, -1e18
		for _, name := range g.Serves {
			lvl := b.Floors[b.Index(name)].Level
			lo, hi = min(lo, lvl), max(hi, lvl)
		}
		rise := hi - lo
		if full := g.Drive.FullSpeedDistance(); full > rise {
			add(where, "at %.2f m/s the car needs %.1f m to reach its speed, more than its %.1f m of travel", g.Drive.Speed, full, rise)
		}
		if run := rise / g.Drive.Speed; run > 45 {
			add(where, "the run from bottom to top takes %.0f s at rated speed: a faster car would serve the top floors better", run)
		}
		if g.Car.Load < f.Criteria.MinLoad {
			add(where, "a %.0f kg car is smaller than the %.0f kg usual for a %s building", g.Car.Load, f.Criteria.MinLoad, f.Criteria.Use)
		}
		if g.Car.Width > 0 && g.Door.Width > g.Car.Width {
			add(where, "the %.0f mm door is wider than the %.0f mm car", g.Door.Width*1000, g.Car.Width*1000)
		}
		if g.Cars > 8 {
			add(where, "%d cars in one group: passengers struggle to see and reach more than eight", g.Cars)
		}
		if g.Loading > 0.9 {
			add(where, "a loading of %.2f leaves no room: 0.8 is usual", g.Loading)
		}
		if g.StartDelay > 1.5 {
			add(where, "a start delay of %.1f s: modern controllers start within a second of the doors locking", g.StartDelay)
		}
		if g.Door.Open > 5 || g.Door.Close > 5 {
			add(where, "doors taking %.1f s to open and %.1f s to close: is that a goods door?", g.Door.Open, g.Door.Close)
		}
		if g.Duty == "goods" && g.Car.Load < 1600 {
			add(where, "a goods lift of %.0f kg: pallets and trolleys usually need 1600 kg or more", g.Car.Load)
		}
		if g.Firefighting != nil && len(g.Serves) < len(b.Floors) {
			var missing []string
			for _, fl := range b.Floors {
				found := false
				for _, name := range g.Serves {
					found = found || strings.EqualFold(name, fl.Name)
				}
				if !found {
					missing = append(missing, fl.Name)
				}
			}
			add(where, "a firefighters lift must stop at every floor; it skips %s", strings.Join(missing, ", "))
		}
		if home, err := b.HomeOf(g); err == nil && !b.Floors[home].Entrance {
			add(where, "it loads at %s, which is not an entrance: is that where people arrive?", b.Floors[home].Name)
		}
		if g.Machine != nil && g.Machine.Travel > 0 {
			if d := g.Machine.Travel - rise; d > 1 || d < -1 {
				add(where, "the machine's travel of %.1f m differs from the %.1f m between the floors it serves", g.Machine.Travel, rise)
			}
		}
		if g.Machine != nil {
			m := b.MachineOf(g)
			if r := m.Sheave / m.RopeDiameter; r < 40 {
				add(where, "a sheave of %.0f mm is only %.1f rope diameters: EN 81-20 asks 40", m.Sheave*1000, r)
			}
			if g.Machine.Balance != 0 && (g.Machine.Balance < 0.4 || g.Machine.Balance > 0.5) {
				add(where, "a balance of %.2f: counterweights are usually set at 0.4 to 0.5", g.Machine.Balance)
			}
		}
	}
	return out
}
