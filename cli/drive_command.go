package cli

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/hoistwright/drive"
	"github.com/craftbyte-dev/hoistwright/units"
)

func init() {
	register("drive", command{
		summary: "the force, power, torque and speed each group's machine must give",
		usage:   "hoistwright drive [--group NAME] [--json] [--units si|us] <building.json>",
		run:     runDrive,
	})
}

func runDrive(e env, args []string) error {
	fs := flags("drive")
	override := unitsFlag(fs)
	group := fs.String("group", "", "size only this group")
	asJSON := fs.Bool("json", false, "write the sizing as JSON, in SI units")
	path, err := parse(fs, args)
	if err != nil {
		return err
	}
	if err := checkUnits(*override); err != nil {
		return err
	}
	b, sys, err := load(path, *override)
	if err != nil {
		return err
	}
	groups, err := groupsOf(b, *group)
	if err != nil {
		return err
	}
	var docs []map[string]any
	for i, g := range groups {
		m := b.MachineOf(g)
		dm := m.Drive(g)
		s, err := drive.Size(dm)
		if err != nil {
			return fmt.Errorf("group %s: %w", g.Name, err)
		}
		if *asJSON {
			docs = append(docs, map[string]any{"group": g.Name, "unbalance_n": round(s.Unbalance, 1), "full_up": s.FullUp,
				"moving_kg": round(s.MovingMass, 1), "running_w": round(s.Running, 0), "peak_w": round(s.Peak, 0),
				"regenerated_w": round(s.Regenerated, 0), "sheave_rpm": round(s.SheaveRPM, 1),
				"motor_rpm": round(s.MotorRPM, 1), "torque_nm": round(s.Torque, 1), "peak_torque_nm": round(s.PeakTorque, 1),
				"motor_w": s.Motor, "assumed": m.Assumed})
			continue
		}
		if i > 0 {
			fmt.Fprintln(e.stdout)
		}
		fmt.Fprintf(e.stdout, "group %s: each machine moves %s at %s and %s, %s%% efficient\n", g.Name,
			sys.Write(dm.Load, units.Mass), sys.Write(dm.Speed, units.Speed), sys.Write(dm.Accel, units.Acceleration),
			number(100*dm.Efficiency, 0))
		worse := "the full car going up"
		if !s.FullUp {
			worse = "the empty car going down"
		}
		t := newRows(e.stdout)
		t.row("out of balance", fmt.Sprintf("%s with %s", sys.Write(s.Unbalance, units.Force), worse))
		t.row("running power", fmt.Sprintf("%s; the next standard motor is %s", sys.Write(s.Running, units.Power),
			sys.Write(s.Motor, units.Power)))
		t.row("peak power", sys.Write(s.Peak, units.Power)+" at the end of acceleration")
		t.row("given back", sys.Write(s.Regenerated, units.Power)+" running the heavier side down")
		gear := "gearless"
		if dm.Gear > 1 {
			gear = fmt.Sprintf("through a %s to 1 gear", number(dm.Gear, 1))
		}
		t.row("sheave", fmt.Sprintf("%s at %s rpm, the motor at %s rpm, %s", ropeSize(sys, dm.Sheave),
			number(s.SheaveRPM, 0), number(s.MotorRPM, 0), gear))
		t.row("torque at the sheave", fmt.Sprintf("%s N m running, %s N m accelerating", number(s.Torque, 0),
			number(s.PeakTorque, 0)))
		t.row("moving mass", sys.Write(s.MovingMass, units.Mass)+" with a tenth for the turning parts")
		t.flush()
		if len(m.Assumed) > 0 {
			fmt.Fprintf(e.stdout, "  assumed from usual practice: %s\n", strings.Join(m.Assumed, ", "))
		}
	}
	if *asJSON {
		return writeJSON(e, map[string]any{"name": b.Name, "groups": docs})
	}
	return nil
}
