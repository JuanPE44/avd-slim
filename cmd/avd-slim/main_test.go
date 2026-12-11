package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// TestMain lets the test binary act as a fake adb when AVD_SLIM_FAKE_ADB=1,
// so every command is exercised end to end through the real CLI.
func TestMain(m *testing.M) {
	if os.Getenv("AVD_SLIM_FAKE_ADB") == "1" {
		if len(os.Args) > 1 && os.Args[1] == "-avd" {
			os.Exit(fakeEmulator(os.Args[1:]))
		}
		os.Exit(fakeADB(os.Args[1:]))
	}
	os.Exit(m.Run())
}

// fakeADB models `adb devices`, `emu avd name`, and pm enable/disable state.
// FAKE_ADB_DEVICES is "serial:avd,serial:avd"; FAKE_ADB_STATE is a directory
// holding installed.txt and disabled.txt (one package per line).
func fakeADB(args []string) int {
	state := os.Getenv("FAKE_ADB_STATE")
	if log := os.Getenv("FAKE_ADB_LOG"); log != "" {
		f, _ := os.OpenFile(log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		fmt.Fprintln(f, strings.Join(args, " "))
		f.Close()
	}
	devs := map[string]string{}
	for _, d := range strings.Split(os.Getenv("FAKE_ADB_DEVICES"), ",") {
		if s, n, ok := strings.Cut(d, ":"); ok {
			devs[s] = n
		}
	}
	if len(args) == 1 && args[0] == "devices" {
		fmt.Println("List of devices attached")
		for s := range devs {
			fmt.Printf("%s\tdevice\n", s)
		}
		return 0
	}
	if len(args) < 3 || args[0] != "-s" {
		fmt.Fprintln(os.Stderr, "fake adb: unsupported", args)
		return 1
	}
	serial, rest := args[1], args[2:]
	if _, ok := devs[serial]; !ok {
		fmt.Fprintf(os.Stderr, "adb: device '%s' not found\n", serial)
		return 1
	}
	read := func(name string) []string {
		b, _ := os.ReadFile(filepath.Join(state, name))
		return strings.Fields(string(b))
	}
	has := func(list []string, p string) bool {
		for _, x := range list {
			if x == p {
				return true
			}
		}
		return false
	}
	writeDisabled := func(list []string) {
		sort.Strings(list)
		os.WriteFile(filepath.Join(state, "disabled.txt"), []byte(strings.Join(list, "\n")+"\n"), 0o644)
	}
	cmd := strings.Join(rest, " ")
	switch {
	case cmd == "emu avd name":
		fmt.Printf("%s\r\nOK\r\n", devs[serial])
	case cmd == "shell pm list packages":
		for _, p := range read("installed.txt") {
			fmt.Printf("package:%s\r\n", p)
		}
	case cmd == "shell pm list packages -d":
		for _, p := range read("disabled.txt") {
			fmt.Printf("package:%s\r\n", p)
		}
	case len(rest) == 6 && rest[0] == "shell" && rest[1] == "pm" && rest[2] == "disable-user":
		p := rest[5]
		if !has(read("installed.txt"), p) {
			fmt.Printf("Error: Unknown package: %s\n", p)
			return 255
		}
		d := read("disabled.txt")
		if !has(d, p) {
			d = append(d, p)
		}
		writeDisabled(d)
		fmt.Printf("Package %s new state: disabled-user\n", p)
	case len(rest) == 6 && rest[0] == "shell" && rest[1] == "pm" && rest[2] == "enable":
		p := rest[5]
		var d []string
		for _, x := range read("disabled.txt") {
			if x != p {
				d = append(d, x)
			}
		}
		writeDisabled(d)
		fmt.Printf("Package %s new state: enabled\n", p)
	default:
		fmt.Fprintln(os.Stderr, "fake adb: unsupported", args)
		return 1
	}
	return 0
}

const stockConfig = `AvdId=redmi13
avd.ini.encoding=UTF-8
fastboot.forceColdBoot=no
fastboot.forceFastBoot=yes
hw.cpu.ncore=4
hw.lcd.density=440
hw.lcd.height=2400
hw.lcd.width=1080
hw.ramSize=4096
skin.name=1080x2400
skin.path=_no_skin
`

type env struct {
	t       *testing.T
	avdHome string
	state   string
	log     string
}

// newEnv creates an AVD home with one stock AVD and a fake adb with no
// running emulators.
func newEnv(t *testing.T) *env {
	t.Helper()
	home := t.TempDir()
	dir := filepath.Join(home, "redmi13.avd")
	must(t, os.MkdirAll(dir, 0o755))
	must(t, os.WriteFile(filepath.Join(dir, "config.ini"), []byte(stockConfig), 0o644))
	must(t, os.WriteFile(filepath.Join(home, "redmi13.ini"), []byte("path="+dir+"\ntarget=android-34\n"), 0o644))
	state := t.TempDir()
	self, err := os.Executable()
	must(t, err)
	t.Setenv("ANDROID_AVD_HOME", home)
	t.Setenv("AVD_SLIM_ADB", self)
	t.Setenv("AVD_SLIM_FAKE_ADB_CHILD", "")
	t.Setenv("FAKE_ADB_STATE", state)
	t.Setenv("FAKE_ADB_DEVICES", "")
	e := &env{t: t, avdHome: home, state: state, log: filepath.Join(state, "calls.log")}
	t.Setenv("FAKE_ADB_LOG", e.log)
	return e
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// run executes the CLI; the child adb processes see AVD_SLIM_FAKE_ADB=1.
func (e *env) run(args ...string) (code int, stdout, stderr string) {
	e.t.Helper()
	os.Setenv("AVD_SLIM_FAKE_ADB", "1")
	defer os.Unsetenv("AVD_SLIM_FAKE_ADB")
	var out, errb bytes.Buffer
	code = run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func (e *env) config() string {
	b, err := os.ReadFile(filepath.Join(e.avdHome, "redmi13.avd", "config.ini"))
	must(e.t, err)
	return string(b)
}

func (e *env) backupExists() bool {
	_, err := os.Stat(filepath.Join(e.avdHome, "redmi13.avd", "config.ini.avd-slim.bak"))
	return err == nil
}

func TestTuneWritesDefaultProfileAndBacksUp(t *testing.T) {
	e := newEnv(t)
	code, out, errOut := e.run("tune", "redmi13")
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
	cfg := e.config()
	for _, want := range []string{
		"hw.ramSize=2048", "hw.lcd.width=720", "hw.lcd.height=1600", "hw.lcd.density=320",
		"hw.cpu.ncore=2", "fastboot.forceColdBoot=yes", "fastboot.forceFastBoot=no", "skin.name=720x1600",
		"AvdId=redmi13", "skin.path=_no_skin",
	} {
		if !strings.Contains(cfg, want+"\n") {
			t.Errorf("config.ini missing %q:\n%s", want, cfg)
		}
	}
	if !strings.Contains(out, "hw.ramSize: 4096 -> 2048") || !strings.Contains(out, "skin.name: 1080x2400 -> 720x1600") {
		t.Errorf("stdout does not list the changes:\n%s", out)
	}
	if !e.backupExists() {
		t.Fatal("no backup written")
	}
}

func TestTuneFlagsOverrideProfile(t *testing.T) {
	e := newEnv(t)
	code, _, errOut := e.run("tune", "redmi13", "--ram", "3072", "--width", "1080", "--height", "2400", "--density", "440", "--cores", "3", "--snapshot-boot")
	if code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
	cfg := e.config()
	for _, want := range []string{"hw.ramSize=3072", "hw.lcd.width=1080", "hw.cpu.ncore=3", "fastboot.forceColdBoot=no", "fastboot.forceFastBoot=yes", "skin.name=1080x2400"} {
		if !strings.Contains(cfg, want+"\n") {
			t.Errorf("config.ini missing %q:\n%s", want, cfg)
		}
	}
}

func TestTuneRejectsInvalidValueWithoutWriting(t *testing.T) {
	e := newEnv(t)
	code, out, errOut := e.run("tune", "redmi13", "--ram", "256")
	if code != 2 || out != "" || errOut != "avd-slim: --ram must be between 1024 and 65536 MB, got 256\n" {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out, errOut)
	}
	if e.config() != stockConfig || e.backupExists() {
		t.Fatal("rejected input changed the AVD")
	}
}

func TestTuneRefusesRunningEmulator(t *testing.T) {
	e := newEnv(t)
	t.Setenv("FAKE_ADB_DEVICES", "emulator-5554:redmi13")
	code, out, errOut := e.run("tune", "redmi13")
	if code != 1 || out != "" || errOut != "avd-slim: redmi13 is running as emulator-5554; shut it down first (config.ini is read at boot)\n" {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out, errOut)
	}
	if e.config() != stockConfig || e.backupExists() {
		t.Fatal("refused tune changed the AVD")
	}
}

func TestTuneDryRunWritesNothing(t *testing.T) {
	e := newEnv(t)
	code, out, _ := e.run("tune", "redmi13", "--dry-run")
	if code != 0 || !strings.Contains(out, "hw.ramSize: 4096 -> 2048") || !strings.Contains(out, "dry run") {
		t.Fatalf("code=%d stdout=%q", code, out)
	}
	if e.config() != stockConfig || e.backupExists() {
		t.Fatal("dry run changed the AVD")
	}
}

func TestRetuneKeepsOriginalBackupAndRestoreReturnsStock(t *testing.T) {
	e := newEnv(t)
	if code, _, errOut := e.run("tune", "redmi13"); code != 0 {
		t.Fatal(errOut)
	}
	if code, _, errOut := e.run("tune", "redmi13", "--ram", "3072"); code != 0 {
		t.Fatal(errOut)
	}
	code, out, errOut := e.run("restore", "redmi13")
	if code != 0 || errOut != "" || out != "redmi13: config.ini restored to its original\n" {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out, errOut)
	}
	if e.config() != stockConfig || e.backupExists() {
		t.Fatalf("restore did not return the stock config:\n%s", e.config())
	}
}

func TestRestoreWithoutBackupFails(t *testing.T) {
	e := newEnv(t)
	code, out, errOut := e.run("restore", "redmi13")
	if code != 1 || out != "" || errOut != "avd-slim: this AVD has no avd-slim backup; nothing to restore\n" {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out, errOut)
	}
	if e.config() != stockConfig {
		t.Fatal("config changed")
	}
}

func TestUnknownAVD(t *testing.T) {
	e := newEnv(t)
	code, _, errOut := e.run("tune", "pixel9")
	want := fmt.Sprintf("avd-slim: no AVD named \"pixel9\" in %s (run `avd-slim list`)\n", e.avdHome)
	if code != 1 || errOut != want {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
}

func TestListShowsProfileAndState(t *testing.T) {
	e := newEnv(t)
	code, out, _ := e.run("list")
	if code != 0 {
		t.Fatal(code)
	}
	want := "NAME     RAM      CORES  SCREEN          BOOT      TUNED\n" +
		"redmi13  4096 MB  4      1080x2400@440   snapshot  no\n"
	if out != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out, want)
	}
	e.run("tune", "redmi13")
	_, out, _ = e.run("list")
	if !strings.Contains(out, "redmi13  2048 MB  2      720x1600@320    cold      yes\n") {
		t.Fatalf("after tune:\n%s", out)
	}
}

func TestUsage(t *testing.T) {
	e := newEnv(t)
	code, out, errOut := e.run()
	if code != 2 || out != "" || !strings.HasPrefix(errOut, "avd-slim: cut the memory an Android emulator uses\n") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out, errOut)
	}
	code, out, _ = e.run("help")
	if code != 0 || !strings.Contains(out, "tune <avd>") {
		t.Fatalf("help: code=%d stdout=%q", code, out)
	}
	code, _, errOut = e.run("frobnicate")
	if code != 2 || errOut != "avd-slim: unknown command \"frobnicate\" (run `avd-slim help`)\n" {
		t.Fatalf("unknown: code=%d stderr=%q", code, errOut)
	}
}
