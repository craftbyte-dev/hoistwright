package cli

// helpExamples is a command line for each command that runs as written from the root of
// the repository, shown by help and run by the tests.
var helpExamples = map[string]string{
	"car":          "hoistwright car --load '1275 kg'",
	"check":        "hoistwright check examples/mill-court.json",
	"compare":      "hoistwright compare examples/long-slab.json examples/long-slab.json",
	"completion":   "hoistwright completion bash",
	"drive":        "hoistwright drive examples/quay-house.json",
	"energy":       "hoistwright energy --group Low examples/quay-house.json",
	"escalator":    "hoistwright escalator --rise '4.5 m' --demand 600",
	"explain":      "hoistwright explain traction",
	"firefighting": "hoistwright firefighting examples/harbour-hotel.json",
	"flight":       "hoistwright flight --group High examples/quay-house.json",
	"hoistway":     "hoistwright hoistway examples/quay-house.json",
	"info":         "hoistwright info examples/quay-house.json",
	"lint":         "hoistwright lint examples/mill-court.json",
	"new":          "hoistwright new --floors 12 --use office",
	"profile":      "hoistwright profile --distance '40 m' --speed '2.5 m/s'",
	"replay":       "hoistwright replay --group Low examples/quay-house.json examples/quay-house-survey.csv",
	"report":       "hoistwright report examples/mill-court.json",
	"ropes":        "hoistwright ropes examples/quay-house.json",
	"rtt":          "hoistwright rtt examples/quay-house.json",
	"safety":       "hoistwright safety examples/harbour-hotel.json",
	"schema":       "hoistwright schema",
	"section":      "hoistwright section --out section.svg examples/quay-house.json",
	"sensitivity":  "hoistwright sensitivity --group Low examples/quay-house.json",
	"shuttle":      "hoistwright shuttle --rise '180 m' --people 4000",
	"simulate":     "hoistwright simulate --group Low --template lunch examples/quay-house.json",
	"stops":        "hoistwright stops --floors 12",
	"size":         "hoistwright size --group Low examples/quay-house.json",
	"traction":     "hoistwright traction --group Low examples/quay-house.json",
	"traffic":      "hoistwright traffic --template lunch --group Low examples/quay-house.json",
	"zone":         "hoistwright zone examples/long-slab.json",
}

// Examples is every command's example, for the tests to run.
func Examples() map[string]string {
	out := make(map[string]string, len(helpExamples))
	for k, v := range helpExamples {
		out[k] = v
	}
	return out
}

func init() {
	for name, ex := range helpExamples {
		examples[name] = ex
	}
}
