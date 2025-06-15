package cli

import (
	"fmt"
	"sort"
	"strings"
)

func init() {
	register("explain", command{
		summary: "short notes on the terms and rules behind the figures",
		usage:   "hoistwright explain [TOPIC]",
		run:     runExplain,
	})
}

// notes say where a figure comes from, in the order a designer meets them; the standard
// itself is the authority.
var notes = map[string]string{
	"rtt": `The round trip time is how long a car takes in the morning up peak to load at the main
entrance, run up stopping where its passengers ask, turn at the highest of them and come back:
RTT = 2 H tv + (S + 1) ts + 2 P tp. P is the passengers a trip, S the probable stops, H the
highest reversal floor, tv the time to pass a floor at speed, ts what each stop costs over
running at speed, and tp a passenger's time to step in or out.`,
	"stops": `The probable stops S are the floors at least one of P passengers is bound for. With
equal floors S = N (1 - (1 - 1/N)^P); with floors of their own populations each counts its
chance that someone chooses it.`,
	"reversal": `The highest reversal floor H is where a car turns: the highest floor any passenger
is bound for. hoistwright weighs it by population and by each floor's real height, so a zone
served express from the lobby adds its run without adding stops.`,
	"interval": `The interval is the time between cars leaving the main entrance, the round trip
time over the cars. Offices aim for 30 s or less: 20 s is excellent and over 50 s
unsatisfactory.`,
	"handling": `The handling capacity is how many people the group carries in the five busiest
minutes, 300 P / interval, written as a percentage of the population it serves. Offices
aim for 12 percent or more, flats for 6.`,
	"waiting": `The average waiting time in the up peak follows from the interval and how full the
cars are, after Barney and Al-Sharif: (0.4 + (1.8 LF - 0.77)^2) times the interval for a
load factor LF over half. Past 80 percent full the estimate runs low.`,
	"downpeak": `In the evening people leave from every floor. A car runs up empty to the highest
floor anyone waits at and fills on the way down. How many wait depends on the interval and
the interval on the stops, so hoistwright finds both together. When the cars leave full more
often than not the queues grow: the group is saturated.`,
	"mixed": `Lunch time mixes arrivals, departures and visits between floors. hoistwright draws
many trips at random, each with its passengers' real origins and destinations, and averages
their round trips with the flight time of every jump.`,
	"simulate": `A simulation runs each passenger: they arrive at random as a Poisson stream, a
controller gives their call to a car, the car moves under its drive and opens its doors. It
finds the spread of waiting times that the formulas can only estimate. Leave out the first
minutes, while the cars spread out from where they started.`,
	"eta": `ETA control gives each call to the car estimated to reach it first, following each car's
stops ahead of it, with a charge for the riders a new stop holds up. A car already moving can
take a call ahead of it if it has not begun to slow for its next stop.`,
	"destination": `Under destination control people key their floor at the landing and are told
which car to take. Grouping people bound for the same floors cuts the stops on each trip, so
cars come round sooner: the up peak handling rises markedly.`,
	"zoning": `A tall building is split into zones: the low rise cars stop at the lower floors and
the high rise cars run express past them. hoistwright searches every split for the fewest
cars that meet the criteria.`,
	"traction": `The ropes grip the sheave while the greater tension over the lesser stays within
e^(f alpha), f the groove's friction factor and alpha the wrap. EN 81-50 asks that they hold
with the car loaded to 125 percent and in an emergency stop, and that they slip if the
counterweight lands on its buffer, so the car is not dragged into the headroom.`,
	"ropes": `EN 81-50 turns the sheave to rope ratio and the bends the ropes make into the safety
factor they need: never less than 12 for three ropes or more, 16 for two. The factor they
have is the breaking load over the tension with the full car at the bottom.`,
	"drive": `The machine holds the out of balance load: the full car against a counterweight of
the car and part of the load, or the counterweight against the empty car. It draws more while
it accelerates everything that moves, and a regenerative drive gives energy back running the
heavier side down.`,
	"energy": `ISO 25745-2 grades running energy by the reference cycle, the empty car up and
down the whole travel, per kilogram of rated load and metre, from A to G, and idle power from
A for 50 W or less. hoistwright estimates both from the machine.`,
	"safety": `A car that overspeeds is stopped by its safety gear, set off by the governor at
115 percent of rated speed or more. Gear that bites at once is allowed only up to 0.63 m/s;
faster cars need progressive gear that slides to a stop.`,
	"buffers": `Buffers stop a car or counterweight that runs past the end landing. Springs serve up
to 1 m/s and need twice the stroke a 1 g stop from 115 percent of speed takes; oil buffers
serve any speed with that stroke alone, 0.0674 v^2.`,
	"hoistway": `The pit and headroom add the clear spaces EN 81-20 keeps, a refuge on the car roof
and in the pit, to the run by, buffer stroke and the car's jump when the counterweight lands
at speed. They are estimates for early planning.`,
	"firefighting": `A firefighters lift must reach the furthest floor from the fire service access
level within 60 s, stop at every floor, and take a firefighter's gear or a stretcher.`,
	"car": `A car may not be roomier than its rated load allows, so a crowd cannot overload it:
EN 81-20 sets the largest area for each load and the persons each area admits.`,
}

func runExplain(e env, args []string) error {
	fs := flags("explain")
	topics, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	names := make([]string, 0, len(notes))
	for n := range notes {
		names = append(names, n)
	}
	sort.Strings(names)
	if len(topics) == 0 {
		fmt.Fprintf(e.stdout, "topics: %s\n", strings.Join(names, ", "))
		return nil
	}
	if len(topics) > 1 {
		return usagef("give one topic, not %d", len(topics))
	}
	key := strings.ToLower(strings.TrimSpace(topics[0]))
	text, ok := notes[key]
	if !ok {
		msg := fmt.Sprintf("no topic %q", topics[0])
		for _, n := range names {
			if strings.HasPrefix(n, key) || strings.HasPrefix(key, n) {
				msg += fmt.Sprintf("; did you mean %s?", n)
				break
			}
		}
		return usagef("%s (%s)", msg, strings.Join(names, ", "))
	}
	fmt.Fprint(e.stdout, fill(strings.Join(strings.Fields(text), " "), 80))
	return nil
}

// fill wraps text to the given width.
func fill(text string, width int) string {
	var b strings.Builder
	line := ""
	for _, w := range strings.Fields(text) {
		if line != "" && len(line)+1+len(w) > width {
			b.WriteString(line + "\n")
			line = w
		} else if line == "" {
			line = w
		} else {
			line += " " + w
		}
	}
	if line != "" {
		b.WriteString(line + "\n")
	}
	return b.String()
}
