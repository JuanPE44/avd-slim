package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// withEmulator starts a fake running redmi13 with the given installed and
// already-disabled packages.
func (e *env) withEmulator(installed, disabled []string) {
	e.t.Setenv("FAKE_ADB_DEVICES", "emulator-5554:redmi13")
	must(e.t, os.WriteFile(filepath.Join(e.state, "installed.txt"), []byte(strings.Join(installed, "\n")+"\n"), 0o644))
	must(e.t, os.WriteFile(filepath.Join(e.state, "disabled.txt"), []byte(strings.Join(disabled, "\n")+"\n"), 0o644))
}

func (e *env) disabled() string {
	b, _ := os.ReadFile(filepath.Join(e.state, "disabled.txt"))
	return strings.TrimSpace(string(b))
}

func (e *env) mutations() []string {
	b, _ := os.ReadFile(e.log)
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		if strings.Contains(l, "disable-user") || strings.Contains(l, " enable ") {
			out = append(out, l)
		}
	}
	return out
}

var installed = []string{
	"com.android.settings",
	"com.google.android.youtube",
	"com.google.android.apps.maps",
	"com.google.android.marvin.talkback",
	"com.example.userapp",
}

func TestDebloatDisablesInstalledCategoryPackages(t *testing.T) {
	e := newEnv(t)
	e.withEmulator(installed, []string{"com.example.userapp"})
	code, out, errOut := e.run("debloat")
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
	want := "  disabled  com.google.android.marvin.talkback (accessibility)\n" +
		"  disabled  com.google.android.apps.maps (google-apps)\n" +
		"  disabled  com.google.android.youtube (media)\n" +
		"emulator-5554 (redmi13): 3 disabled, 0 already off; undo with `avd-slim rebloat`\n"
	if out != want {
		t.Fatalf("stdout:\n%s\nwant:\n%s", out, want)
	}
	if got := e.disabled(); got != "com.example.userapp\ncom.google.android.apps.maps\ncom.google.android.marvin.talkback\ncom.google.android.youtube" {
		t.Fatalf("disabled packages:\n%s", got)
	}
	// Idempotent: a second run changes nothing.
	_, out, _ = e.run("debloat")
	if out != "emulator-5554 (redmi13): 0 disabled, 3 already off; undo with `avd-slim rebloat`\n" {
		t.Fatalf("second run:\n%s", out)
	}
}

func TestDebloatExceptKeepsCategories(t *testing.T) {
	e := newEnv(t)
	e.withEmulator(installed, nil)
	code, out, errOut := e.run("debloat", "--except", "media,accessibility")
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
	if e.disabled() != "com.google.android.apps.maps" || !strings.Contains(out, "1 disabled") {
		t.Fatalf("disabled=%q stdout=%q", e.disabled(), out)
	}
}

func TestDebloatUnknownCategoryChangesNothing(t *testing.T) {
	e := newEnv(t)
	e.withEmulator(installed, nil)
	code, out, errOut := e.run("debloat", "--except", "media,games")
	if code != 2 || out != "" || errOut != "avd-slim: unknown category \"games\" (run `avd-slim categories`)\n" {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out, errOut)
	}
	if e.disabled() != "" || len(e.mutations()) != 0 {
		t.Fatal("rejected input changed the emulator")
	}
}

func TestDebloatDryRunChangesNothing(t *testing.T) {
	e := newEnv(t)
	e.withEmulator(installed, nil)
	code, out, _ := e.run("debloat", "--dry-run")
	if code != 0 || !strings.Contains(out, "  would disable  com.google.android.youtube (media)\n") || !strings.Contains(out, "dry run") {
		t.Fatalf("code=%d stdout=%q", code, out)
	}
	if e.disabled() != "" || len(e.mutations()) != 0 {
		t.Fatal("dry run changed the emulator")
	}
}

func TestRebloatEnablesOnlyManagedPackages(t *testing.T) {
	e := newEnv(t)
	e.withEmulator(installed, []string{"com.example.userapp"})
	e.run("debloat")
	code, out, errOut := e.run("rebloat")
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
	if e.disabled() != "com.example.userapp" {
		t.Fatalf("rebloat touched a package it does not manage: %q", e.disabled())
	}
	if !strings.HasSuffix(out, "emulator-5554 (redmi13): 3 enabled\n") {
		t.Fatalf("stdout:\n%s", out)
	}
}

func TestDebloatNeedsARunningEmulator(t *testing.T) {
	e := newEnv(t)
	code, out, errOut := e.run("debloat")
	if code != 1 || out != "" || errOut != "avd-slim: no running emulator; boot one first\n" {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out, errOut)
	}
}

func TestDebloatAmbiguousEmulatorNeedsSerial(t *testing.T) {
	e := newEnv(t)
	e.withEmulator(installed, nil)
	t.Setenv("FAKE_ADB_DEVICES", "emulator-5554:redmi13,emulator-5556:pixel")
	code, _, errOut := e.run("debloat")
	if code != 2 || errOut != "avd-slim: 2 emulators running; pick one with --serial (emulator-5554, emulator-5556)\n" {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
	if len(e.mutations()) != 0 {
		t.Fatal("ambiguous target changed an emulator")
	}
	code, out, errOut := e.run("debloat", "--serial", "emulator-5554")
	if code != 0 || !strings.Contains(out, "emulator-5554 (redmi13): 3 disabled") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, out, errOut)
	}
}

func TestCategoriesListsEveryCategory(t *testing.T) {
	e := newEnv(t)
	code, out, _ := e.run("categories")
	if code != 0 {
		t.Fatal(code)
	}
	for _, c := range []string{"media", "google-apps", "assistant", "accessibility", "background"} {
		if !strings.Contains(out, "\n"+c+" ") && !strings.HasPrefix(out, c+" ") {
			t.Errorf("missing category %s in:\n%s", c, out)
		}
	}
	if !strings.Contains(out, "    com.google.android.youtube\n") {
		t.Errorf("packages not listed:\n%s", out)
	}
}
