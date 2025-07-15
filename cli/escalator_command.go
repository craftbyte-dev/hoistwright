package cli

import (
	"fmt"

	"github.com/craftbyte-dev/hoistwright/escalator"
	"github.com/craftbyte-dev/hoistwright/units"
)

func init() {
	register("escalator", command{
		summary: "the capacity, size and ride of an escalator, and how many carry a demand",
		usage:   "hoistwright escalator --rise R [--width 600|800|1000] [--speed 0.5|0.65|0.75] [--angle 30|35] [--flat N] [--demand PERSONS] [--json] [--units si|us]",
		run:     runEscalator,
	})
}

func runEscalator(e env, args []string) error {
	fs := flags("escalator")
	override := unitsFlag(fs)
	rise := fs.String("rise", "", "the height between the floors, such as 4.5 m")
	width := fs.Int("width", 1000, "the nominal step width, mm")
	speed := fs.Float64("speed", 0.5, "the speed, m/s")
	angle := fs.Float64("angle", 30, "the angle of the slope, degrees")
	flat := fs.Int("flat", 3, "flat steps at each end")
	demand := fs.Float64("demand", 0, "people to carry in one direction in five minutes")
	asJSON := fs.Bool("json", false, "write the result as JSON, in SI units")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(files) > 0 {
		return usagef("the escalator command takes no file")
	}
	if err := checkUnits(*override); err != nil {
		return err
	}
	sys, _ := units.SystemNamed(*override)
	if *rise == "" {
		return usagef("give the rise with --rise")
	}
	r, err := units.Positive(*rise, units.Length)
	if err != nil {
		return usagef("--rise: %v", err)
	}
	esc := escalator.Escalator{Width: *width, Speed: *speed, Rise: r, Angle: *angle, Flat: *flat}
	if err := esc.Check(); err != nil {
		return usagef("%v", err)
	}
	needed, err := esc.Needed(*demand)
	if err != nil {
		return usagef("--demand: %v", err)
	}
	if *asJSON {
		return writeJSON(e, map[string]any{"width_mm": esc.Width, "speed_m_s": esc.Speed, "rise_m": round(esc.Rise, 3),
			"angle_deg": esc.Angle, "theoretical_per_hour": round(esc.Theoretical(), 0),
			"practical_per_hour": esc.Practical(), "incline_m": round(esc.Incline(), 3), "run_m": round(esc.Run(), 3),
			"ride_s": round(esc.Ride(), 1), "demand_5min": *demand, "needed": needed})
	}
	nominal := fmt.Sprintf("%d mm", esc.Width)
	if sys.Name == "us" {
		// the trade names the widths in inches there: 24, 32 and 40
		nominal = fmt.Sprintf("%d in", map[int]int{600: 24, 800: 32, 1000: 40}[esc.Width])
	}
	fmt.Fprintf(e.stdout, "a %s escalator at %s rising %s at %s degrees\n", nominal, sys.Write(esc.Speed, units.Speed),
		sys.Write(esc.Rise, units.Length), number(esc.Angle, 0))
	t := newRows(e.stdout)
	t.row("capacity", fmt.Sprintf("%s persons an hour in practice, %s in theory", number(esc.Practical(), 0),
		number(esc.Theoretical(), 0)))
	t.row("size", fmt.Sprintf("%s of slope, %s in plan from comb to comb with %d flat steps each end",
		sys.Write(esc.Incline(), units.Length), sys.Write(esc.Run(), units.Length), esc.Flat))
	t.row("ride", seconds(esc.Ride())+" standing")
	if *demand > 0 {
		t.row("demand", fmt.Sprintf("%s persons in five minutes need %d escalators each way", number(*demand, 0), needed))
	}
	t.flush()
	return nil
}
