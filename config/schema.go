package config

import (
	"reflect"
	"strings"
)

// descriptions say what each key of the building file is for, by its JSON name.
var descriptions = map[string]string{
	"name":           "a name, for the building, a floor, a group or a template",
	"units":          "si or us: the units results are written in",
	"floors":         "the floors from the bottom up, one at a time or as runs",
	"run":            "a run of floors such as 1-12 or L3-L9, in place of a name",
	"level":          "the floor's height above the datum, or the first of a run's, such as 4.5 m",
	"height":         "the storey height between the floors of a run",
	"population":     "people who work or live on the floor, or on each floor of a run",
	"entrance":       "people arrive here from outside",
	"groups":         "the lift groups",
	"cars":           "cars in the group, 1 to 16",
	"serves":         "the floors the group stops at: names, runs, or all",
	"load":           "the rated load, such as 1275 kg",
	"width":          "an inside width or a door's clear opening",
	"depth":          "the car's inside depth",
	"speed":          "the rated speed, such as 2.5 m/s",
	"acceleration":   "the drive's acceleration; usual for the speed if left out",
	"jerk":           "the drive's jerk; 1.5 m/s3 if left out",
	"door":           "the car and landing doors",
	"kind":           "centre or side for a door; u or v for a groove",
	"open":           "the door opening time",
	"close":          "the door closing time",
	"startDelay":     "from the doors locking to the car moving; 0.5 s if left out",
	"transfer":       "the time for one passenger to get in or out",
	"advanceOpening": "how long before the car stops its doors begin to open",
	"loading":        "the share of rated persons boarding in the up peak; 0.8 if left out",
	"home":           "the floor the group loads at; its lowest entrance if left out",
	"duty":           "passenger, service or goods; only passenger groups are graded for traffic",
	"machine":        "the drive and roping; what is left out is assumed from usual practice",
	"carMass":        "the empty car with its sling",
	"balance":        "the share of the rated load the counterweight carries, 0.3 to 0.6",
	"roping":         "1 or 2 to one",
	"ropes":          "suspension ropes, 2 to 12",
	"ropeDiameter":   "the rope diameter, such as 10 mm",
	"ropeMass":       "mass a metre of one rope, such as 0.35 kg/m",
	"breakingLoad":   "the least breaking load of one rope, such as 52 kN",
	"compensation":   "mass a metre of the chain below car and counterweight, or 0 kg/m for none",
	"cable":          "mass a metre of the travelling cable",
	"sheave":         "the traction sheave's pitch diameter",
	"groove":         "the sheave groove",
	"undercut":       "a U groove's undercut angle, degrees",
	"angle":          "a U groove's seat angle or a V groove's included angle, degrees",
	"wrap":           "the angle the ropes wrap the sheave, degrees",
	"braking":        "the car's deceleration in an emergency stop",
	"travel":         "the car's travel; from the floors served if left out",
	"efficiency":     "the drive's efficiency, 0 to 1",
	"gear":           "the reduction from motor to sheave; 0 for gearless",
	"regenerative":   "the drive returns braking energy to the supply",
	"idle":           "the power drawn standing, such as 150 W",
	"buffer":         "spring, polyurethane or oil",
	"captiveRoller":  "instantaneous safety gear with captive rollers",
	"simplePulleys":  "pulleys the ropes bend round one way",
	"reversePulleys": "pulleys that bend them back the other way",
	"pulleyDiameter": "the deflector pulleys' diameter; the sheave's if left out",
	"firefighting":   "marks a firefighters lift group",
	"access":         "the fire service access level",
	"stretcher":      "the car must take a stretcher",
	"templates":      "the building's own traffic templates",
	"about":          "what a template describes",
	"periods":        "the stretches of a template",
	"minutes":        "how long a period lasts",
	"rate":           "arrivals in five minutes as a percentage of the population",
	"incoming":       "the share of journeys in from the entrances",
	"outgoing":       "the share of journeys out to the entrances",
	"interfloor":     "the share of journeys between floors",
	"criteria":       "the standards of service the design is checked against",
	"use":            "office, hotel, residential, hospital or school",
	"handling":       "the least handling capacity, percent of the population in five minutes",
	"interval":       "the longest up peak interval, such as 30 s",
	"waiting":        "the longest mean waiting time in a simulation",
	"over60":         "the largest percentage of passengers waiting over a minute",
	"minLoad":        "the smallest car worth offering",
}

// Schema is a JSON Schema of the building file, built from the types the reader decodes
// into so that the two never drift apart.
func Schema() map[string]any {
	s := schemaOf(reflect.TypeOf(raw{}))
	s["$schema"] = "https://json-schema.org/draft/2020-12/schema"
	s["title"] = "hoistwright building file"
	s["required"] = []string{"floors", "groups"}
	return s
}

func schemaOf(t reflect.Type) map[string]any {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.Struct:
		props := map[string]any{}
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			name := strings.Split(f.Tag.Get("json"), ",")[0]
			if name == "" || name == "-" {
				continue
			}
			p := schemaOf(f.Type)
			if d, ok := descriptions[name]; ok {
				p["description"] = d
			}
			props[name] = p
		}
		return map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	case reflect.Slice:
		return map[string]any{"type": "array", "items": schemaOf(t.Elem())}
	case reflect.String:
		return map[string]any{"type": "string"}
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int:
		return map[string]any{"type": "integer"}
	}
	return map[string]any{"type": "number"}
}
