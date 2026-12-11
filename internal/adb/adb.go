// Package adb finds the Android SDK tools and talks to running emulators.
package adb

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

// SDKRoot returns the Android SDK directory, or "" when none is found.
func SDKRoot(getenv func(string) string) string {
	for _, v := range []string{"ANDROID_HOME", "ANDROID_SDK_ROOT"} {
		if d := getenv(v); d != "" {
			return d
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	var d string
	switch runtime.GOOS {
	case "darwin":
		d = filepath.Join(home, "Library", "Android", "sdk")
	case "windows":
		local := getenv("LOCALAPPDATA")
		if local == "" {
			local = filepath.Join(home, "AppData", "Local")
		}
		d = filepath.Join(local, "Android", "Sdk")
	default:
		d = filepath.Join(home, "Android", "Sdk")
	}
	if _, err := os.Stat(d); err != nil {
		return ""
	}
	return d
}

// Path returns the adb executable: AVD_SLIM_ADB, the SDK's platform-tools, then PATH.
func Path(getenv func(string) string) (string, error) {
	if p := getenv("AVD_SLIM_ADB"); p != "" {
		return p, nil
	}
	exe := "adb"
	if runtime.GOOS == "windows" {
		exe = "adb.exe"
	}
	if sdk := SDKRoot(getenv); sdk != "" {
		p := filepath.Join(sdk, "platform-tools", exe)
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	if p, err := exec.LookPath(exe); err == nil {
		return p, nil
	}
	return "", fmt.Errorf("adb not found: install Android SDK platform-tools, set ANDROID_HOME, or put adb on PATH")
}

// EmulatorPath returns the emulator launcher: AVD_SLIM_EMULATOR, the SDK's
// emulator directory, then PATH.
func EmulatorPath(getenv func(string) string) (string, error) {
	if p := getenv("AVD_SLIM_EMULATOR"); p != "" {
		return p, nil
	}
	exe := "emulator"
	if runtime.GOOS == "windows" {
		exe = "emulator.exe"
	}
	if sdk := SDKRoot(getenv); sdk != "" {
		p := filepath.Join(sdk, "emulator", exe)
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	if p, err := exec.LookPath(exe); err == nil {
		return p, nil
	}
	return "", fmt.Errorf("emulator not found: install the Android Emulator from the SDK, set ANDROID_HOME, or put emulator on PATH")
}

// Client runs adb commands.
type Client struct {
	Bin string
}

// Run executes adb with args and returns trimmed stdout.
func (c Client) Run(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	var out, errb bytes.Buffer
	cmd := exec.CommandContext(ctx, c.Bin, args...)
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errb.String())
		if msg == "" {
			msg = strings.TrimSpace(out.String())
		}
		return "", fmt.Errorf("adb %s: %v: %s", strings.Join(args, " "), err, msg)
	}
	return strings.TrimSpace(strings.ReplaceAll(out.String(), "\r\n", "\n")), nil
}

// Emulator is one running emulator.
type Emulator struct {
	Serial string
	AVD    string
}

// Emulators lists running emulators and the AVD each one runs.
func (c Client) Emulators() ([]Emulator, error) {
	out, err := c.Run("devices")
	if err != nil {
		return nil, err
	}
	var emus []Emulator
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) < 2 || !strings.HasPrefix(f[0], "emulator-") || f[1] != "device" {
			continue
		}
		name, err := c.Run("-s", f[0], "emu", "avd", "name")
		if err != nil {
			continue
		}
		first, _, _ := strings.Cut(name, "\n")
		emus = append(emus, Emulator{Serial: f[0], AVD: strings.TrimSpace(first)})
	}
	sort.Slice(emus, func(i, j int) bool { return emus[i].Serial < emus[j].Serial })
	return emus, nil
}
