package cli

import (
	"fmt"

	"github.com/craftbyte-dev/hoistwright/building"
	"github.com/craftbyte-dev/hoistwright/config"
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
	return perGroup(e, "drive", args, driveOf)
}

func driveOf(e env, f *config.File, sys units.System, g *building.Group, asJSON bool) (map[string]any, bool, error) {
	b := &f.Building
	m := b.MachineOf(g)
	dm := m.Drive(g)
	s, err := drive.Size(dm)
	if err != nil {
		return nil, false, err
	}
	if asJSON {
		return map[string]any{"unbalance_n": round(s.Unbalance, 1), "full_up": s.FullUp,
			"moving_kg": round(s.MovingMass, 1), "running_w": round(s.Running, 0), "peak_w": round(s.Peak, 0),
			"regenerated_w": round(s.Regenerated, 0), "sheave_rpm": round(s.SheaveRPM, 1),
			"motor_rpm": round(s.MotorRPM, 1), "torque_nm": round(s.Torque, 1), "peak_torque_nm": round(s.PeakTorque, 1),
			"motor_w": s.Motor, "assumed": m.Assumed}, false, nil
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
	assumedLine(e, m.Assumed)
	return nil, false, nil
}
