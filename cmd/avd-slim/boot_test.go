package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// fakeEmulator records its arguments in FAKE_EMU_LOG and exits with
// FAKE_EMU_EXIT, standing in for the SDK's emulator launcher.
func fakeEmulator(args []string) int {
	if log := os.Getenv("FAKE_EMU_LOG"); log != "" {
		f, _ := os.OpenFile(log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		fmt.Fprintln(f, strings.Join(args, " "))
		f.Close()
	}
	fmt.Println("fake emulator up")
	if os.Getenv("FAKE_EMU_EXIT") == "signal" && fakeEmuSignal != nil {
		fakeEmuSignal()
	}
	code, _ := strconv.Atoi(os.Getenv("FAKE_EMU_EXIT"))
	return code
}

// fakeEmuSignal makes the fake emulator die from a signal; set on Unix only.
var fakeEmuSignal func()

// bootEnv adds a fake emulator to the usual test environment.
func bootEnv(t *testing.T) (e *env, self, emuLog string) {
	t.Helper()
	e = newEnv(t)
	self, err := os.Executable()
	must(t, err)
	emuLog = filepath.Join(e.state, "emulator.log")
	t.Setenv("AVD_SLIM_EMULATOR", self)
	t.Setenv("FAKE_EMU_LOG", emuLog)
	t.Setenv("FAKE_EMU_EXIT", "0")
	return e, self, emuLog
}

func emuCalls(t *testing.T, log string) string {
	t.Helper()
	b, err := os.ReadFile(log)
	if os.IsNotExist(err) {
		return ""
	}
	must(t, err)
	return string(b)
}

func TestBootStartsEmulatorWithSlimFlags(t *testing.T) {
	e, _, log := bootEnv(t)
	code, out, errOut := e.run("boot", "redmi13")
	if code != 0 || errOut != "" || !strings.Contains(out, "fake emulator up") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out, errOut)
	}
	want := "-avd redmi13 -memory 1536 -lowram -gpu host -no-boot-anim -no-audio\n"
	if got := emuCalls(t, log); got != want {
		t.Fatalf("emulator args:\n got %q\nwant %q", got, want)
	}
}

func TestBootFlagsAndPassthroughArgs(t *testing.T) {
	e, _, log := bootEnv(t)
	code, _, errOut := e.run("boot", "redmi13", "--ram", "2048", "--gpu", "auto", "--headless", "--port", "5556", "--", "-wipe-data", "-no-snapshot")
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
	want := "-avd redmi13 -memory 2048 -lowram -gpu auto -no-boot-anim -no-audio -no-window -port 5556 -wipe-data -no-snapshot\n"
	if got := emuCalls(t, log); got != want {
		t.Fatalf("emulator args:\n got %q\nwant %q", got, want)
	}
}

func TestBootDryRunPrintsCommandAndStartsNothing(t *testing.T) {
	e, self, log := bootEnv(t)
	code, out, errOut := e.run("boot", "redmi13", "--dry-run")
	want := self + " -avd redmi13 -memory 1536 -lowram -gpu host -no-boot-anim -no-audio\n"
	if code != 0 || out != want || errOut != "" {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out, errOut)
	}
	if calls := emuCalls(t, log); calls != "" {
		t.Fatalf("dry run started the emulator: %q", calls)
	}
}

func TestBootRefusesAVDAlreadyRunning(t *testing.T) {
	e, _, log := bootEnv(t)
	t.Setenv("FAKE_ADB_DEVICES", "emulator-5554:redmi13")
	code, out, errOut := e.run("boot", "redmi13")
	if code != 1 || out != "" || errOut != "avd-slim: redmi13 is already running as emulator-5554\n" {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out, errOut)
	}
	if calls := emuCalls(t, log); calls != "" {
		t.Fatalf("refused boot started the emulator: %q", calls)
	}
}

func TestBootRejectsRAMOutOfRange(t *testing.T) {
	e, _, log := bootEnv(t)
	code, out, errOut := e.run("boot", "redmi13", "--ram", "256")
	if code != 2 || out != "" || errOut != "avd-slim: --ram must be between 512 and 16384 MB\n" {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out, errOut)
	}
	if calls := emuCalls(t, log); calls != "" {
		t.Fatalf("rejected boot started the emulator: %q", calls)
	}
}

func TestBootReportsEmulatorFailure(t *testing.T) {
	e, _, _ := bootEnv(t)
	t.Setenv("FAKE_EMU_EXIT", "3")
	code, _, errOut := e.run("boot", "redmi13")
	if code != 1 || errOut != "avd-slim: emulator exited with status 3\n" {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
}

func TestTuneWarnsAboutEmulatorRAMFloor(t *testing.T) {
	e := newEnv(t)
	code, out, _ := e.run("tune", "redmi13")
	note := "note: the emulator raises RAM below its own minimum (2560 MB on Android 14 images) back up; `avd-slim boot redmi13` lifts that minimum\n"
	if code != 0 || !strings.HasSuffix(out, note) {
		t.Fatalf("code=%d stdout=%q", code, out)
	}
	e2 := newEnv(t)
	_, out, _ = e2.run("tune", "redmi13", "--ram", "3072")
	if strings.Contains(out, "note: the emulator raises RAM") {
		t.Fatalf("note printed for RAM above the floor: %q", out)
	}
}

func TestBootRejectsPortOutOfRange(t *testing.T) {
	for _, port := range []string{"0", "-1", "99999"} {
		e, _, log := bootEnv(t)
		code, out, errOut := e.run("boot", "redmi13", "--port", port)
		if code != 2 || out != "" || errOut != "avd-slim: --port must be between 5554 and 5682\n" {
			t.Fatalf("port %s: code=%d stdout=%q stderr=%q", port, code, out, errOut)
		}
		if calls := emuCalls(t, log); calls != "" {
			t.Fatalf("port %s: rejected boot started the emulator: %q", port, calls)
		}
	}
}
