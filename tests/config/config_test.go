package config_test

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/car"
	"github.com/craftbyte-dev/hoistwright/config"
	"github.com/craftbyte-dev/hoistwright/door"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Fatalf("got %v, want %v (within %v)", got, want, tol)
	}
}

const office = `{
  "name": "Test House",
  "floors": [
    {"name": "B1", "level": "-3.5 m"},
    {"name": "G", "level": "0 m", "entrance": true},
    {"run": "1-12", "level": "4.5 m", "height": "3.6 m", "population": 80}
  ],
  "groups": [
    {"name": "A", "cars": 4, "serves": ["G", "1-12"], "load": "1275 kg", "speed": "2.5 m/s"}
  ]
}`

func TestReadAnOfficeWithDefaults(t *testing.T) {
	f, err := config.Parse([]byte(office))
	if err != nil {
		t.Fatal(err)
	}
	b := f.Building
	if b.Name != "Test House" || b.Units.Name != "si" || len(b.Floors) != 14 {
		t.Fatalf("%+v", b)
	}
	near(t, b.Floors[13].Level, 4.5+11*3.6, 1e-9)
	if b.Floors[13].Name != "12" || b.Floors[13].Population != 80 || !b.Floors[1].Entrance {
		t.Fatalf("top floor %+v", b.Floors[13])
	}
	g := b.Groups[0]
	if len(g.Serves) != 13 || g.Cars != 4 {
		t.Fatalf("%+v", g)
	}
	near(t, g.Drive.Accel, 1.0, 0)
	near(t, g.Drive.Jerk, config.DefaultJerk, 0)
	near(t, g.StartDelay, config.DefaultStartDelay, 0)
	if g.Door.Kind != door.Centre {
		t.Fatal("door kind")
	}
	near(t, g.Door.Width, 1.1, 0)
	r, err := b.UpPeak(&b.Groups[0])
	if err != nil {
		t.Fatal(err)
	}
	// 17 persons at 80 percent
	near(t, r.Passengers, 13.6, 1e-12)
}

func TestReadEverythingGiven(t *testing.T) {
	text := `{"name": "Hotel", "units": "us",
	  "floors": [{"name": "L", "level": "0 ft", "entrance": true},
	             {"run": "F2-F9", "level": "18 ft", "height": "10 ft", "population": 40}],
	  "groups": [{"cars": 2, "serves": ["all"], "load": "3500 lb", "width": "80 in", "depth": "55 in",
	    "speed": "350 fpm", "acceleration": "3 ft/s2", "jerk": "5 ft/s3",
	    "door": {"kind": "side", "width": "42 in", "open": "2.4 s", "close": "3.1 s"},
	    "startDelay": "0.3 s", "transfer": "1.3 s", "loading": 0.7, "home": "L"}]}`
	f, err := config.Parse([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	b := f.Building
	g := b.Groups[0]
	if b.Units.Name != "us" || g.Name != "A" || len(g.Serves) != 9 || b.Floors[8].Name != "F9" {
		t.Fatalf("%+v %+v", b.Units, g)
	}
	near(t, g.Car.Load, 3500*0.45359237, 1e-9)
	near(t, g.Drive.Speed, 350*0.3048/60, 1e-12)
	near(t, g.Drive.Accel, 3*0.3048, 1e-12)
	near(t, g.Door.Open, 2.4, 0)
	near(t, g.StartDelay, 0.3, 0)
	near(t, g.Transfer, 1.3, 0)
	if g.Door.Kind != door.Side || g.Loading != 0.7 || g.Home != "L" {
		t.Fatalf("%+v", g)
	}
}

func TestDefaultsByRatingAndSpeed(t *testing.T) {
	near(t, config.DefaultAccel(1.0), 0.8, 0)
	near(t, config.DefaultAccel(2.5), 1.0, 0)
	near(t, config.DefaultAccel(6), 1.2, 0)
	near(t, config.DefaultDoorWidth(1600), 1.1, 0)
	near(t, config.DefaultDoorWidth(800), 0.9, 0)
	near(t, config.DefaultDoorWidth(450), 0.8, 0)
	c := config.StandardCar(car.Car{Load: 1000})
	near(t, c.Width, 1.6, 0)
	given := config.StandardCar(car.Car{Load: 1000, Width: 1.1, Depth: 2.1})
	near(t, given.Width, 1.1, 0)
	odd := config.StandardCar(car.Car{Load: 1111})
	near(t, odd.Width, 0, 0)
}

func TestRuns(t *testing.T) {
	names, err := config.Run("L3-L5")
	if err != nil || strings.Join(names, ",") != "L3,L4,L5" {
		t.Fatalf("%v %v", names, err)
	}
	names, err = config.Run(" 9 - 10 ")
	if err != nil || strings.Join(names, ",") != "9,10" {
		t.Fatalf("%v %v", names, err)
	}
	for _, bad := range []string{"12-1", "L1-M4", "ground", "1-9999"} {
		if _, err := config.Run(bad); err == nil {
			t.Fatalf("%q was read", bad)
		}
	}
}

func TestMistakesNameTheirKey(t *testing.T) {
	cases := []struct {
		text string
		want string
	}{
		{``, "the file is empty"},
		{`{"floors": [`, "ends before its JSON does"},
		{"{\n\"floors\": [}\n", "line 2:"},
		{`{"floors": 3}`, "floors: wanted a []config.rawFloor"},
		{`{"flors": []}`, `unknown key "flors"`},
		{`{} {}`, "more than one JSON value"},
		{`{"units": "cubits"}`, "units: units \"cubits\""},
		{`{"floors": []}`, "floors: a building needs its floors"},
		{`{"floors": [{"name": "G"}]}`, "floors[0].level: is needed"},
		{`{"floors": [{"level": "0 m"}]}`, "floors[0].name: is needed"},
		{`{"floors": [{"name": "G", "level": "0"}]}`, "floors[0].level: \"0\" needs a unit"},
		{`{"floors": [{"name": "G", "level": "0 m", "population": -4}]}`, "floors[0].population: -4"},
		{`{"floors": [{"name": "G", "level": "0 m", "height": "3 m"}]}`, "only a run of floors takes a height"},
		{`{"floors": [{"name": "G", "run": "1-3", "level": "0 m"}]}`, "give a name or a run, not both"},
		{`{"floors": [{"run": "3-1", "level": "0 m", "height": "3 m"}]}`, "floors[0].run:"},
		{`{"floors": [{"run": "1-3", "level": "0 m"}]}`, "floors[0].height: is needed"},
		{`{"floors": [{"run": "1-3", "level": "0 m", "height": "0 m"}]}`, "floors[0].height: must be more than zero"},
		{`{"floors": [{"run": "1-3", "level": "0 m", "height": "-3 m"}]}`, "below zero"},
		{`{"floors": [{"run": "1-3", "level": "0 m", "height": "3 m"}]}`, "groups: a building needs at least one lift group"},
	}
	for _, c := range cases {
		_, err := config.Parse([]byte(c.text))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%s\ngot %v\nwant %q", c.text, err, c.want)
		}
	}
}

func TestGroupMistakesNameTheirKey(t *testing.T) {
	head := `{"floors": [{"name": "G", "level": "0 m", "entrance": true}, {"run": "1-6", "level": "4 m", "height": "3.5 m", "population": 60}], "groups": [`
	cases := []struct {
		group string
		want  string
	}{
		{`{"cars": 0}`, "groups[0].cars: 0 is not a number of cars"},
		{`{"cars": 2, "serves": ["roof"]}`, `groups[0].serves[0]: "roof" is not a floor`},
		{`{"cars": 2, "serves": ["7-9"], "load": "1000 kg", "speed": "1 m/s"}`, `serves floor "7"`},
		{`{"cars": 2, "serves": ["G", "1-6"]}`, "groups[0].load: is needed"},
		{`{"cars": 2, "serves": ["G", "1-6"], "load": "1000 kg", "width": "3 m", "depth": "3 m"}`, "groups[0].load: a car of 9.00 m2"},
		{`{"cars": 2, "serves": ["G", "1-6"], "load": "1000 kg"}`, "groups[0].speed: is needed"},
		{`{"cars": 2, "serves": ["G", "1-6"], "load": "1000 kg", "speed": "40 m/s"}`, "not the rated speed of a lift"},
		{`{"cars": 2, "serves": ["G", "1-6"], "load": "1000 kg", "speed": "1 m/s", "acceleration": "9 m/s2"}`, "groups[0].acceleration: 9 m/s2"},
		{`{"cars": 2, "serves": ["G", "1-6"], "load": "1000 kg", "speed": "1 m/s", "jerk": "0 m/s3"}`, "groups[0].jerk: 0 m/s3"},
		{`{"cars": 2, "serves": ["G", "1-6"], "load": "1000 kg", "speed": "1 m/s", "door": {"kind": "folding"}}`, "groups[0].door.kind:"},
		{`{"cars": 2, "serves": ["G", "1-6"], "load": "1000 kg", "speed": "1 m/s", "door": {"width": "3 m"}}`, "groups[0].door: no typical times"},
		{`{"cars": 2, "serves": ["G", "1-6"], "load": "1000 kg", "speed": "1 m/s", "door": {"open": "x"}}`, "groups[0].door.open:"},
		{`{"cars": 2, "serves": ["G", "1-6"], "load": "1000 kg", "speed": "1 m/s", "startDelay": "-1 s"}`, "groups[0].startDelay: -1 s is below zero"},
		{`{"cars": 2, "serves": ["G", "1-6"], "load": "1000 kg", "speed": "1 m/s", "transfer": "1 m"}`, "groups[0].transfer:"},
		{`{"cars": 2, "serves": ["G", "1-6"], "load": "1000 kg", "speed": "1 m/s", "loading": 2}`, "groups[0].loading: 2"},
		{`{"cars": 2, "serves": ["1-6"], "load": "1000 kg", "speed": "1 m/s"}`, "serves no entrance floor"},
	}
	for _, c := range cases {
		_, err := config.Parse([]byte(head + c.group + "]}"))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%s\ngot %v\nwant %q", c.group, err, c.want)
		}
	}
}

func TestLoadNamesTheFile(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "office.json")
	if err := os.WriteFile(good, []byte(office), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Load(good); err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(bad, []byte(`{"floors": []}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Load(bad); err == nil || !strings.Contains(err.Error(), "bad.json: floors") {
		t.Fatalf("got %v", err)
	}
	if _, err := config.Load(filepath.Join(dir, "missing.json")); err == nil {
		t.Fatal("a missing file was read")
	}
}

func TestTheFilesOwnTemplates(t *testing.T) {
	text := strings.Replace(office, `"groups": [`, `"templates": [
	  {"name": "Fire drill", "about": "everyone out", "periods": [{"minutes": 15, "rate": 30, "outgoing": 1}]}],
	"groups": [`, 1)
	f, err := config.Parse([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Templates) != 1 || f.Templates[0].Name != "Fire drill" || f.Templates[0].Periods[0].Mix.Outgoing != 1 {
		t.Fatalf("%+v", f.Templates)
	}
	drill, err := f.Template("fire drill")
	if err != nil || drill.Duration() != 900 {
		t.Fatalf("%+v %v", drill, err)
	}
	drill.Periods[0].Rate = 1
	if f.Templates[0].Periods[0].Rate != 30 {
		t.Fatal("changing a found template changed the file")
	}
	if lunch, err := f.Template("lunch"); err != nil || lunch.Name != "lunch" {
		t.Fatalf("built in template: %v", err)
	}
	if _, err := f.Template("brunch"); err == nil || !strings.Contains(err.Error(), "nor in the file (Fire drill)") {
		t.Fatalf("got %v", err)
	}
	plain, _ := config.Parse([]byte(office))
	if _, err := plain.Template("brunch"); err == nil || strings.Contains(err.Error(), "nor in the file") {
		t.Fatalf("got %v", err)
	}
}

func TestTemplateMistakes(t *testing.T) {
	cases := []struct {
		templates string
		want      string
	}{
		{`[{"periods": [{"minutes": 5, "rate": 5, "incoming": 1}]}]`, "templates[0].name: is needed"},
		{`[{"name": "x"}]`, "templates[0].periods: a template needs at least one period"},
		{`[{"name": "x", "periods": [{"minutes": 5, "rate": 5}]}]`, "templates[0]: template \"x\" period 1 has a mix"},
		{`[{"name": "x", "periods": [{"minutes": 0, "rate": 5, "incoming": 1}]}]`, "period 1 lasts 0 minutes"},
		{`[{"name": "x", "periods": [{"minutes": 5, "rate": 5, "incoming": 1}]}, {"name": "X", "periods": [{"minutes": 5, "rate": 5, "incoming": 1}]}]`,
			`templates[1].name: two templates are named "X"`},
	}
	for _, c := range cases {
		text := strings.Replace(office, `"groups": [`, `"templates": `+c.templates+`, "groups": [`, 1)
		_, err := config.Parse([]byte(text))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Fatalf("%s\ngot %v\nwant %q", c.templates, err, c.want)
		}
	}
}

func TestCriteriaInTheFile(t *testing.T) {
	plain, err := config.Parse([]byte(office))
	if err != nil {
		t.Fatal(err)
	}
	if plain.Criteria.Use != "office" || plain.Criteria.Interval != 30 {
		t.Fatalf("%+v", plain.Criteria)
	}
	text := strings.Replace(office, `"groups": [`, `"criteria": {"use": "hotel", "handling": 14, "interval": "35 s", "waiting": "0.5 min", "over60": 3, "minLoad": "2500 lb"}, "groups": [`, 1)
	f, err := config.Parse([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	c := f.Criteria
	if c.Use != "hotel" || c.Handling != 14 || c.Interval != 35 || c.Waiting != 30 || c.Over60 != 0.03 ||
		math.Abs(c.MinLoad-1133.98) > 0.01 {
		t.Fatalf("%+v", c)
	}
	cases := []struct {
		criteria string
		want     string
	}{
		{`{"use": "castle"}`, "criteria.use: no criteria for a \"castle\" building"},
		{`{"interval": "30"}`, "criteria.interval: \"30\" needs a unit"},
		{`{"waiting": "-3 s"}`, "criteria.waiting: -3 s is below zero"},
		{`{"handling": 0}`, "criteria: a handling capacity of 0%"},
		{`{"over60": 150}`, "criteria: a share of 1.5"},
		{`{"minLoad": "heavy"}`, "criteria.minLoad:"},
	}
	for _, k := range cases {
		text := strings.Replace(office, `"groups": [`, `"criteria": `+k.criteria+`, "groups": [`, 1)
		_, err := config.Parse([]byte(text))
		if err == nil || !strings.Contains(err.Error(), k.want) {
			t.Fatalf("%s: got %v, want %q", k.criteria, err, k.want)
		}
	}
}
