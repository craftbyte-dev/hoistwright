package firefighting_test

import (
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/hoistwright/firefighting"
	"github.com/craftbyte-dev/hoistwright/motion"
)

var lift = firefighting.Lift{
	Drive: motion.Drive{Speed: 2.5, Accel: 1, Jerk: 1.5}, StartDelay: 0.5, Run: 120,
	Load: 1000, Width: 1.1, Depth: 2.1, DoorWidth: 0.9, ServesAll: true, Stretcher: true,
}

func TestAFirefightersLiftThatPasses(t *testing.T) {
	fs, err := firefighting.Check(lift)
	if err != nil {
		t.Fatal(err)
	}
	if len(fs) != 5 {
		t.Fatalf("%+v", fs)
	}
	for _, f := range fs {
		if !f.Met {
			t.Fatalf("%+v", f)
		}
	}
	if !strings.Contains(fs[0].Have, "over 120.0 m") || !strings.Contains(fs[1].Need, "a stretcher") {
		t.Fatalf("%+v", fs[:2])
	}
}

func TestASlowLiftInATallBuildingIsTooLate(t *testing.T) {
	slow := lift
	slow.Run = 200
	fs, _ := firefighting.Check(slow)
	if fs[0].Met {
		t.Fatalf("200 m at 2.5 m/s within a minute: %+v", fs[0])
	}
	// 2.5 m/s covers a little under 145 m in the minute with the start and stop
	run := firefighting.FastestRun(slow.Drive, 0.5)
	if run < 140 || run > 147 {
		t.Fatalf("%v m", run)
	}
	if math.Abs(0.5+slow.Drive.Time(run)-60) > 1e-6 {
		t.Fatal("the fastest run is not a minute")
	}
	if firefighting.FastestRun(motion.Drive{}, 0) != 0 || firefighting.FastestRun(slow.Drive, 61) != 0 {
		t.Fatal("a drive that cannot move has a run")
	}
}

func TestASmallCarAndASkippedFloorMiss(t *testing.T) {
	small := lift
	small.Load, small.Depth, small.DoorWidth = 800, 1.4, 0.75
	small.ServesAll, small.MissingFloors = false, []string{"B2", "11"}
	fs, _ := firefighting.Check(small)
	met := map[string]bool{}
	for _, f := range fs {
		met[f.Need] = f.Met
	}
	if met["a rated load of at least 1000 kg for a stretcher"] || met["a car at least 1.10 by 2.10 m inside"] ||
		met["doors at least 800 mm clear"] || met["stop at every floor"] {
		t.Fatalf("%+v", fs)
	}
	if !strings.Contains(fs[4].Have, "B2") {
		t.Fatalf("%+v", fs[4])
	}
	gear := small
	gear.Stretcher = false
	fs, _ = firefighting.Check(gear)
	if !fs[1].Met || !strings.Contains(fs[1].Need, "630 kg") {
		t.Fatalf("%+v", fs[1])
	}
	unsized := lift
	unsized.Width, unsized.Depth = 0, 0
	if fs, _ := firefighting.Check(unsized); len(fs) != 4 {
		t.Fatalf("an unsized car still checked for size: %+v", fs)
	}
}

func TestCheckRefusals(t *testing.T) {
	bad := lift
	bad.Run = 0
	if _, err := firefighting.Check(bad); err == nil {
		t.Fatal("a run of nothing")
	}
	bad = lift
	bad.Drive = motion.Drive{}
	if _, err := firefighting.Check(bad); err == nil {
		t.Fatal("a drive that cannot move")
	}
}
