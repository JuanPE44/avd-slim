package avd

import (
	"errors"
	"fmt"
	"os"
	"regexp"
)

// Profile is the hardware profile avd-slim writes into config.ini.
type Profile struct {
	RAMMB    int
	Width    int
	Height   int
	Density  int
	Cores    int
	ColdBoot bool
}

// DefaultProfile is enough for day-to-day app development and roughly
// halves the host memory of a stock 4 GB, 1080p AVD.
var DefaultProfile = Profile{RAMMB: 2048, Width: 720, Height: 1600, Density: 320, Cores: 2, ColdBoot: true}

// Validate rejects values the emulator cannot boot with.
func (p Profile) Validate() error {
	switch {
	case p.RAMMB < 1024 || p.RAMMB > 65536:
		return fmt.Errorf("--ram must be between 1024 and 65536 MB, got %d", p.RAMMB)
	case p.Width < 320 || p.Width > 4096:
		return fmt.Errorf("--width must be between 320 and 4096, got %d", p.Width)
	case p.Height < 320 || p.Height > 4096:
		return fmt.Errorf("--height must be between 320 and 4096, got %d", p.Height)
	case p.Density < 120 || p.Density > 640:
		return fmt.Errorf("--density must be between 120 and 640, got %d", p.Density)
	case p.Cores < 1 || p.Cores > 16:
		return fmt.Errorf("--cores must be between 1 and 16, got %d", p.Cores)
	}
	return nil
}

// Change is one key whose value Tune rewrote.
type Change struct {
	Key, From, To string
}

var skinSize = regexp.MustCompile(`^\d+x\d+$`)

// Apply writes p into c and returns what changed.
func (p Profile) Apply(c *Config) []Change {
	boolStr := func(b bool) string {
		if b {
			return "yes"
		}
		return "no"
	}
	want := []Change{
		{Key: "hw.ramSize", To: fmt.Sprint(p.RAMMB)},
		{Key: "hw.lcd.width", To: fmt.Sprint(p.Width)},
		{Key: "hw.lcd.height", To: fmt.Sprint(p.Height)},
		{Key: "hw.lcd.density", To: fmt.Sprint(p.Density)},
		{Key: "hw.cpu.ncore", To: fmt.Sprint(p.Cores)},
		{Key: "fastboot.forceColdBoot", To: boolStr(p.ColdBoot)},
		{Key: "fastboot.forceFastBoot", To: boolStr(!p.ColdBoot)},
	}
	// A WxH skin overrides hw.lcd.*, so it has to follow the new resolution.
	if s := c.Get("skin.name"); skinSize.MatchString(s) {
		want = append(want, Change{Key: "skin.name", To: fmt.Sprintf("%dx%d", p.Width, p.Height)})
	}
	var changed []Change
	for _, w := range want {
		from := c.Get(w.Key)
		if from == w.To {
			continue
		}
		c.Set(w.Key, w.To)
		changed = append(changed, Change{Key: w.Key, From: from, To: w.To})
	}
	return changed
}

// Tune backs up the original config.ini (only the first time, so restore
// always returns to stock) and writes the profile.
func Tune(d Device, p Profile, dryRun bool) ([]Change, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(d.ConfigPath())
	if err != nil {
		return nil, err
	}
	c := ParseConfig(string(raw))
	changes := p.Apply(c)
	if dryRun || len(changes) == 0 {
		return changes, nil
	}
	if !d.Tuned() {
		if err := os.WriteFile(d.BackupPath(), raw, 0o644); err != nil {
			return nil, fmt.Errorf("backing up config.ini: %w", err)
		}
	}
	if err := os.WriteFile(d.ConfigPath(), []byte(c.String()), 0o644); err != nil {
		return nil, err
	}
	return changes, nil
}

// ErrNotTuned means there is no avd-slim backup to restore.
var ErrNotTuned = errors.New("this AVD has no avd-slim backup; nothing to restore")

// Restore puts the original config.ini back and removes the backup.
func Restore(d Device) error {
	raw, err := os.ReadFile(d.BackupPath())
	if errors.Is(err, os.ErrNotExist) {
		return ErrNotTuned
	}
	if err != nil {
		return err
	}
	if err := os.WriteFile(d.ConfigPath(), raw, 0o644); err != nil {
		return err
	}
	return os.Remove(d.BackupPath())
}
