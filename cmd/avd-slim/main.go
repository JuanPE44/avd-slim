// Command avd-slim cuts the host memory an Android emulator uses.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/JuanPE44/avd-slim/internal/adb"
	"github.com/JuanPE44/avd-slim/internal/avd"
	"github.com/JuanPE44/avd-slim/internal/measure"
)

const usage = `avd-slim: cut the memory an Android emulator uses

Usage:
  avd-slim list                      AVDs with their hardware profile
  avd-slim tune <avd> [flags]        write a lighter hardware profile (AVD must be off)
      --ram MB          guest RAM (default 2048)
      --width PX        screen width (default 720)
      --height PX       screen height (default 1600)
      --density DPI     screen density (default 320)
      --cores N         virtual CPU cores (default 2)
      --snapshot-boot   keep Quick Boot snapshots instead of cold boot
      --dry-run         print the changes without writing them
  avd-slim restore <avd>             put the original config.ini back
  avd-slim boot <avd> [flags] [-- emulator args]
                                     start the emulator with a small guest RAM
      --ram MB          guest RAM, below the emulator's own minimum (default 1536)
      --gpu MODE        emulator -gpu mode (default host)
      --headless        no window (-no-window)
      --port N          console port, 5554-5682 (default: the emulator picks one)
      --dry-run         print the emulator command without running it
  avd-slim categories                apps debloat can turn off, by category
  avd-slim debloat [flags]           disable those apps on a running emulator
      --serial S        emulator to use (default: the only one running)
      --except a,b      keep these categories enabled
      --dry-run         print what would be disabled
  avd-slim rebloat [--serial S]      enable every app debloat manages again
  avd-slim measure                   host memory of each running emulator
  avd-slim help                      this text

The first tune saves config.ini.avd-slim.bak next to config.ini; restore uses it.
boot runs the emulator in the foreground with -lowram, which lifts the minimum
RAM the emulator otherwise enforces (2560 MB on Android 14 images).
debloat only touches the packages listed by "avd-slim categories"; rebloat reverts them.
`

// usageError is a mistake in the command line: exit code 2.
type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	var err error
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	case "list":
		err = cmdList(stdout)
	case "tune":
		err = cmdTune(args[1:], stdout, stderr)
	case "restore":
		err = cmdRestore(args[1:], stdout, stderr)
	case "boot":
		err = cmdBoot(args[1:], stdout, stderr)
	case "categories":
		err = cmdCategories(stdout)
	case "measure":
		err = cmdMeasure(stdout)
	case "debloat":
		err = cmdDebloat(args[1:], stdout)
	case "rebloat":
		err = cmdRebloat(args[1:], stdout)
	default:
		err = usageError{fmt.Sprintf("unknown command %q (run `avd-slim help`)", args[0])}
	}
	if err == nil {
		return 0
	}
	fmt.Fprintf(stderr, "avd-slim: %v\n", err)
	var ue usageError
	if errors.As(err, &ue) {
		return 2
	}
	return 1
}

// parseInterspersed parses flags that may come before or after positionals.
func parseInterspersed(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, usageError{err.Error()}
		}
		args = fs.Args()
		if len(args) == 0 {
			return pos, nil
		}
		pos = append(pos, args[0])
		args = args[1:]
	}
}

func newFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	return fs
}

func oneAVD(pos []string, cmd string) (avd.Device, error) {
	if len(pos) != 1 {
		return avd.Device{}, usageError{fmt.Sprintf("usage: avd-slim %s <avd>", cmd)}
	}
	home, err := avd.Home(os.Getenv)
	if err != nil {
		return avd.Device{}, err
	}
	return avd.Find(home, pos[0])
}

// ensureStopped refuses to edit an AVD the emulator is running, since it
// only reads config.ini at boot and rewrites hardware-qemu.ini from it.
func ensureStopped(d avd.Device, stderr io.Writer) error {
	bin, err := adb.Path(os.Getenv)
	if err != nil {
		fmt.Fprintf(stderr, "avd-slim: warning: %v; cannot check whether %s is running\n", err, d.Name)
		return nil
	}
	emus, err := adb.Client{Bin: bin}.Emulators()
	if err != nil {
		fmt.Fprintf(stderr, "avd-slim: warning: %v; cannot check whether %s is running\n", err, d.Name)
		return nil
	}
	for _, e := range emus {
		if e.AVD == d.Name {
			return fmt.Errorf("%s is running as %s; shut it down first (config.ini is read at boot)", d.Name, e.Serial)
		}
	}
	return nil
}

func cmdList(stdout io.Writer) error {
	home, err := avd.Home(os.Getenv)
	if err != nil {
		return err
	}
	devs, err := avd.List(home)
	if err != nil {
		return err
	}
	if len(devs) == 0 {
		fmt.Fprintf(stdout, "no AVDs in %s\n", home)
		return nil
	}
	w := 4
	for _, d := range devs {
		w = max(w, len(d.Name))
	}
	row := fmt.Sprintf("%%-%ds  %%-7s  %%-5s  %%-14s  %%-8s  %%s\n", w)
	fmt.Fprintf(stdout, row, "NAME", "RAM", "CORES", "SCREEN", "BOOT", "TUNED")
	for _, d := range devs {
		c, err := avd.LoadConfig(d.ConfigPath())
		if err != nil {
			return err
		}
		boot := "snapshot"
		if c.Get("fastboot.forceColdBoot") == "yes" {
			boot = "cold"
		}
		tuned := "no"
		if d.Tuned() {
			tuned = "yes"
		}
		screen := fmt.Sprintf("%sx%s@%s", c.Get("hw.lcd.width"), c.Get("hw.lcd.height"), c.Get("hw.lcd.density"))
		fmt.Fprintf(stdout, row, d.Name, c.Get("hw.ramSize")+" MB", c.Get("hw.cpu.ncore"), screen, boot, tuned)
	}
	return nil
}

func cmdTune(args []string, stdout, stderr io.Writer) error {
	p := avd.DefaultProfile
	fs := newFlagSet("tune")
	fs.IntVar(&p.RAMMB, "ram", p.RAMMB, "")
	fs.IntVar(&p.Width, "width", p.Width, "")
	fs.IntVar(&p.Height, "height", p.Height, "")
	fs.IntVar(&p.Density, "density", p.Density, "")
	fs.IntVar(&p.Cores, "cores", p.Cores, "")
	snapshot := fs.Bool("snapshot-boot", false, "")
	dryRun := fs.Bool("dry-run", false, "")
	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return err
	}
	p.ColdBoot = !*snapshot
	if err := p.Validate(); err != nil {
		return usageError{err.Error()}
	}
	d, err := oneAVD(pos, "tune")
	if err != nil {
		return err
	}
	if !*dryRun {
		if err := ensureStopped(d, stderr); err != nil {
			return err
		}
	}
	changes, err := avd.Tune(d, p, *dryRun)
	if err != nil {
		return err
	}
	if len(changes) == 0 {
		fmt.Fprintf(stdout, "%s: already matches the profile, nothing to change\n", d.Name)
		return nil
	}
	for _, c := range changes {
		from := c.From
		if from == "" {
			from = "(unset)"
		}
		fmt.Fprintf(stdout, "  %s: %s -> %s\n", c.Key, from, c.To)
	}
	if *dryRun {
		fmt.Fprintf(stdout, "%s: dry run, nothing written\n", d.Name)
		return nil
	}
	fmt.Fprintf(stdout, "%s: tuned (original saved to %s)\n", d.Name, d.BackupPath())
	for _, c := range changes {
		if c.Key == "hw.ramSize" && !p.ColdBoot {
			fmt.Fprintln(stdout, "note: the existing Quick Boot snapshot no longer matches the RAM size; the next boot is a cold boot")
		}
	}
	if p.RAMMB < emulatorRAMFloorMB {
		fmt.Fprintf(stdout, "note: the emulator raises RAM below its own minimum (%d MB on Android 14 images) back up; `avd-slim boot %s` lifts that minimum\n", emulatorRAMFloorMB, d.Name)
	}
	return nil
}

func cmdMeasure(stdout io.Writer) error {
	ps, err := measure.Emulators()
	if err != nil {
		return err
	}
	if len(ps) == 0 {
		return fmt.Errorf("no running emulator process found")
	}
	w := 3
	for _, p := range ps {
		w = max(w, len(p.AVD))
	}
	row := fmt.Sprintf("%%-7s  %%-%ds  %%-9s  %%s\n", w)
	fmt.Fprintf(stdout, row, "PID", "AVD", "MEMORY", "SOURCE")
	for _, p := range ps {
		fmt.Fprintf(stdout, row, fmt.Sprint(p.PID), p.AVD, p.Memory(), p.Source)
	}
	return nil
}

func cmdRestore(args []string, stdout, stderr io.Writer) error {
	pos, err := parseInterspersed(newFlagSet("restore"), args)
	if err != nil {
		return err
	}
	d, err := oneAVD(pos, "restore")
	if err != nil {
		return err
	}
	if err := ensureStopped(d, stderr); err != nil {
		return err
	}
	if err := avd.Restore(d); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "%s: config.ini restored to its original\n", d.Name)
	return nil
}
