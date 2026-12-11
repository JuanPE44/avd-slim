package main

import (
	"errors"
	"flag"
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

const (
	// defaultBootRAMMB is the smallest guest RAM we measured as usable on an
	// Android 14 image with Google Play Services (about 450 MB available
	// after boot). Smaller sizes are untested there.
	defaultBootRAMMB = 1536
	// minBootRAMMB and maxBootRAMMB only reject typos; they are not
	// emulator limits.
	minBootRAMMB = 512
	maxBootRAMMB = 16384
	// The emulator accepts console ports in this range.
	minConsolePort = 5554
	maxConsolePort = 5682
)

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
	ram := fs.Int("ram", defaultBootRAMMB, "")
	gpu := fs.String("gpu", "host", "")
	headless := fs.Bool("headless", false, "")
	port := fs.Int("port", 0, "")
	dryRun := fs.Bool("dry-run", false, "")
	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return err
	}
	if *ram < minBootRAMMB || *ram > maxBootRAMMB {
		return usageError{fmt.Sprintf("--ram must be between %d and %d MB", minBootRAMMB, maxBootRAMMB)}
	}
	portSet := false
	fs.Visit(func(f *flag.Flag) { portSet = portSet || f.Name == "port" })
	if portSet && (*port < minConsolePort || *port > maxConsolePort) {
		return usageError{fmt.Sprintf("--port must be between %d and %d", minConsolePort, maxConsolePort)}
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
	if portSet {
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
		if exit.ExitCode() < 0 {
			// Killed by a signal (Ctrl-C, an OOM kill): name it.
			return fmt.Errorf("emulator stopped: %s", exit.ProcessState)
		}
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
