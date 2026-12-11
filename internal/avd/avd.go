package avd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Home returns the directory that holds the AVDs, following the same
// variables the Android emulator honours.
func Home(getenv func(string) string) (string, error) {
	if d := getenv("ANDROID_AVD_HOME"); d != "" {
		return d, nil
	}
	if d := getenv("ANDROID_USER_HOME"); d != "" {
		return filepath.Join(d, "avd"), nil
	}
	if d := getenv("ANDROID_EMULATOR_HOME"); d != "" {
		return filepath.Join(d, "avd"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".android", "avd"), nil
}

// Device is one AVD on disk.
type Device struct {
	Name string
	Dir  string
}

// ConfigPath is the AVD's config.ini.
func (d Device) ConfigPath() string { return filepath.Join(d.Dir, "config.ini") }

// BackupPath is where avd-slim keeps the original config.ini.
func (d Device) BackupPath() string { return filepath.Join(d.Dir, "config.ini.avd-slim.bak") }

// Tuned reports whether avd-slim has changed this AVD.
func (d Device) Tuned() bool {
	_, err := os.Stat(d.BackupPath())
	return err == nil
}

// List returns every AVD under home, sorted by name. The <name>.ini pointer
// decides the directory, so AVDs stored elsewhere are found too.
func List(home string) ([]Device, error) {
	entries, err := os.ReadDir(home)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var out []Device
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".ini")
		if !ok || e.IsDir() {
			continue
		}
		dir := filepath.Join(home, name+".avd")
		if c, err := LoadConfig(filepath.Join(home, e.Name())); err == nil {
			if p := c.Get("path"); p != "" {
				if _, err := os.Stat(p); err == nil {
					dir = p
				}
			}
		}
		if _, err := os.Stat(filepath.Join(dir, "config.ini")); err != nil {
			continue
		}
		out = append(out, Device{Name: name, Dir: dir})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Find returns the AVD called name.
func Find(home, name string) (Device, error) {
	devs, err := List(home)
	if err != nil {
		return Device{}, err
	}
	for _, d := range devs {
		if d.Name == name {
			return d, nil
		}
	}
	return Device{}, fmt.Errorf("no AVD named %q in %s (run `avd-slim list`)", name, home)
}
