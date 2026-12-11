package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/JuanPE44/avd-slim/internal/adb"
	"github.com/JuanPE44/avd-slim/internal/avd"
)

// emulatorRAMFloorMB is the minimum the emulator enforces on Android 14
// images unless it is started with -lowram.
const emulatorRAMFloorMB = 2560

// cmdBoot starts the emulator in the foreground with the launch flags that
// config.ini cannot express: -lowram lifts the emulator's RAM minimum so
// -memory is honored, and -gpu host avoids software rendering.
func cmdBoot(args []string, stdout, stderr io.Writer) error {
	var extra []string
	for i, a := range args {
		if a == "--" {
			args, extra = args[:i], args[i+1:]
			break
		}
	}
	fs := newFlagSet("boot")
	ram := fs.Int("ram", 1536, "")
	gpu := fs.String("gpu", "host", "")
	headless := fs.Bool("headless", false, "")
	port := fs.Int("port", 0, "")
	dryRun := fs.Bool("dry-run", false, "")
	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return err
	}
	if *ram < 512 || *ram > 16384 {
		return usageError{"--ram must be between 512 and 16384 MB"}
	}
	d, err := oneAVD(pos, "boot")
	if err != nil {
		return err
	}
	bin, err := adb.EmulatorPath(os.Getenv)
	if err != nil {
		return err
	}
	emuArgs := []string{"-avd", d.Name, "-memory", strconv.Itoa(*ram), "-lowram", "-gpu", *gpu, "-no-boot-anim", "-no-audio"}
	if *headless {
		emuArgs = append(emuArgs, "-no-window")
	}
	if *port != 0 {
		emuArgs = append(emuArgs, "-port", strconv.Itoa(*port))
	}
	emuArgs = append(emuArgs, extra...)
	if *dryRun {
		fmt.Fprintf(stdout, "%s %s\n", bin, strings.Join(emuArgs, " "))
		return nil
	}
	if serial := runningSerial(d); serial != "" {
		return fmt.Errorf("%s is already running as %s", d.Name, serial)
	}
	cmd := exec.Command(bin, emuArgs...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, stdout, stderr
	err = cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return fmt.Errorf("emulator exited with status %d", exit.ExitCode())
	}
	return err
}

// runningSerial returns the serial of the emulator running d, or "" when it
// is not running or adb cannot tell.
func runningSerial(d avd.Device) string {
	bin, err := adb.Path(os.Getenv)
	if err != nil {
		return ""
	}
	emus, err := adb.Client{Bin: bin}.Emulators()
	if err != nil {
		return ""
	}
	for _, e := range emus {
		if e.AVD == d.Name {
			return e.Serial
		}
	}
	return ""
}
