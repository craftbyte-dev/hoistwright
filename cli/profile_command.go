package cli

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/hoistwright/config"
	"github.com/craftbyte-dev/hoistwright/motion"
	"github.com/craftbyte-dev/hoistwright/svg"
	"github.com/craftbyte-dev/hoistwright/units"
)

func init() {
	register("profile", command{
		summary: "the speed and acceleration of a car through one run",
		usage: "hoistwright profile --distance D --speed V [--accel A] [--jerk J] [--step S] [--svg FILE] [--json]\n" +
			"       hoistwright profile --from FLOOR --to FLOOR [--group NAME] [--step S] [--svg FILE] [--json] <building.json>",
		run: runProfile,
	})
}

// profileRun is the drive and distance a profile is drawn for, read from the options or
// a building file.
type profileRun struct {
	drive    motion.Drive
	distance float64
	sys      units.System
	title    string
}

func profileFrom(fs *profileFlags, files []string) (profileRun, error) {
	if len(files) > 1 {
		return profileRun{}, usagef("give one building file, not %d", len(files))
	}
	if err := checkUnits(*fs.units); err != nil {
		return profileRun{}, err
	}
	if len(files) == 0 {
		return profileGiven(fs)
	}
	if *fs.distance != "" || *fs.speed != "" {
		return profileRun{}, usagef("with a building file give --from and --to, not --distance or --speed")
	}
	b, sys, err := load(files[0], *fs.units)
	if err != nil {
		return profileRun{}, err
	}
	g, err := groupNamed(b, *fs.group)
	if err != nil {
		return profileRun{}, err
	}
	if *fs.from == "" || *fs.to == "" {
		return profileRun{}, usagef("give the floors with --from and --to")
	}
	levels := map[string]float64{}
	for _, f := range servedFloors(b, g) {
		levels[strings.ToLower(f.Name)] = f.Level
	}
	a, okA := levels[strings.ToLower(*fs.from)]
	z, okZ := levels[strings.ToLower(*fs.to)]
	if !okA || !okZ {
		return profileRun{}, usagef("group %s does not serve both %q and %q", g.Name, *fs.from, *fs.to)
	}
	return profileRun{drive: g.Drive, distance: z - a, sys: sys,
		title: fmt.Sprintf("group %s from %s to %s", g.Name, *fs.from, *fs.to)}, nil
}

func profileGiven(fs *profileFlags) (profileRun, error) {
	sys, _ := units.SystemNamed(*fs.units)
	if *fs.distance == "" || *fs.speed == "" {
		return profileRun{}, usagef("give --distance and --speed, or a building file")
	}
	var r profileRun
	var err error
	if r.distance, err = units.Parse(*fs.distance, units.Length); err != nil {
		return r, usagef("--distance: %v", err)
	}
	if r.drive.Speed, err = units.Positive(*fs.speed, units.Speed); err != nil {
		return r, usagef("--speed: %v", err)
	}
	r.drive.Accel = config.DefaultAccel(r.drive.Speed)
	if *fs.accel != "" {
		if r.drive.Accel, err = units.Positive(*fs.accel, units.Acceleration); err != nil {
			return r, usagef("--accel: %v", err)
		}
	}
	r.drive.Jerk = config.DefaultJerk
	if *fs.jerk != "" {
		if r.drive.Jerk, err = units.Positive(*fs.jerk, units.Jerk); err != nil {
			return r, usagef("--jerk: %v", err)
		}
	}
	r.sys = sys
	r.title = "a run of " + sys.Write(r.distance, units.Length)
	return r, nil
}

type profileFlags struct {
	units, distance, speed, accel, jerk, group, from, to, svg *string
	step                                                      *float64
	asJSON                                                    *bool
}

func runProfile(e env, args []string) error {
	set := flags("profile")
	fs := &profileFlags{
		units:    unitsFlag(set),
		distance: set.String("distance", "", "the length of the run, such as 40 m"),
		speed:    set.String("speed", "", "the rated speed, such as 2.5 m/s"),
		accel:    set.String("accel", "", "the acceleration; typical for the speed if not given"),
		jerk:     set.String("jerk", "", "the jerk; 1.5 m/s3 if not given"),
		group:    set.String("group", "", "the group, when the building has more than one"),
		from:     set.String("from", "", "the floor the run starts at"),
		to:       set.String("to", "", "the floor the run ends at"),
		step:     set.Float64("step", 0.5, "seconds between the rows of the profile"),
		svg:      set.String("svg", "", "also draw the speed and acceleration into this SVG file"),
		asJSON:   set.Bool("json", false, "write the profile as JSON, in SI units"),
	}
	files, err := manyFiles(set, args)
	if err != nil {
		return err
	}
	if !(*fs.step >= 0.01) {
		return usagef("--step: %v is under the 0.01 s the profile can be written at", *fs.step)
	}
	r, err := profileFrom(fs, files)
	if err != nil {
		return err
	}
	p, err := r.drive.Run(r.distance)
	if err != nil {
		return err
	}
	samples := p.Samples(*fs.step)
	if *fs.svg != "" {
		sys := r.sys
		chart := svg.Profile(p, r.title, sys.Speed, units.In(1, units.Speed, sys.Speed), sys.Acceleration,
			units.In(1, units.Acceleration, sys.Acceleration))
		if err := writeFile(*fs.svg, chart); err != nil {
			return err
		}
	}
	if *fs.asJSON {
		rows := make([]map[string]float64, len(samples))
		for i, s := range samples {
			rows[i] = map[string]float64{"t_s": round(s.T, 3), "position_m": round(s.Pos, 4),
				"speed_m_s": round(s.Vel, 4), "acceleration_m_s2": round(s.Acc, 4)}
		}
		return writeJSON(e, map[string]any{"distance_m": round(p.Distance, 3), "time_s": round(p.Total, 3),
			"peak_m_s": round(p.Peak, 4), "peak_acceleration_m_s2": round(p.PeakAcc, 4),
			"jerk_s": round(p.Jerk, 3), "hold_s": round(p.Hold, 3), "cruise_s": round(p.Cruise, 3),
			"samples": rows})
	}
	sys := r.sys
	fmt.Fprintf(e.stdout, "%s: %s, peaking at %s and %s\n", r.title, seconds2(p.Total),
		sys.Write(p.Peak, units.Speed), sys.Write(p.PeakAcc, units.Acceleration))
	fmt.Fprintf(e.stdout, "  each end: jerk %s, hold %s, jerk %s; cruise %s\n", seconds2(p.Jerk),
		seconds2(p.Hold), seconds2(p.Jerk), seconds2(p.Cruise))
	t := newTable(e.stdout, "time", "position", "speed", "acceleration")
	for _, s := range samples {
		t.row(seconds2(s.T), sys.Write(s.Pos, units.Length), sys.Write(s.Vel, units.Speed),
			sys.Write(s.Acc, units.Acceleration))
	}
	t.flush()
	return nil
}
