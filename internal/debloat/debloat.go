// Package debloat disables background apps an emulator does not need for
// development, and enables them again.
package debloat

import (
	"fmt"
	"sort"
	"strings"
)

// Category groups packages that are safe to disable together.
type Category struct {
	ID          string
	Description string
	Packages    []string
}

// Categories is the reviewed allowlist, sorted by ID. Only these packages are
// ever disabled or enabled. Play Services, Chrome, WebView, the launcher, the
// keyboard and Messages stay on: logins, Expo, web views and SMS codes use them.
var Categories = []Category{
	{"accessibility", "TalkBack screen reader", []string{
		"com.google.android.marvin.talkback",
	}},
	{"assistant", "Google app, Android System Intelligence and text-to-speech", []string{
		"com.google.android.googlequicksearchbox",
		"com.google.android.as",
		"com.google.android.as.oss",
		"com.google.android.tts",
	}},
	{"background", "Wellbeing, Android Auto, feedback, setup and restore helpers", []string{
		"com.google.android.apps.wellbeing",
		"com.google.android.projection.gearhead",
		"com.google.android.feedback",
		"com.google.android.partnersetup",
		"com.google.android.printservice.recommendation",
		"com.google.android.apps.restore",
	}},
	{"google-apps", "Maps, Gmail, Drive, Calendar, Meet and Keep", []string{
		"com.google.android.apps.maps",
		"com.google.android.gm",
		"com.google.android.apps.docs",
		"com.google.android.calendar",
		"com.google.android.apps.tachyon",
		"com.google.android.keep",
	}},
	{"media", "YouTube, YouTube Music, Photos and Play Movies", []string{
		"com.google.android.youtube",
		"com.google.android.apps.youtube.music",
		"com.google.android.apps.photos",
		"com.google.android.videos",
		"com.google.android.music",
	}},
}

// Target is one package to act on.
type Target struct {
	Package, Category string
}

// Select returns the packages of every category except the listed ones.
func Select(except []string) ([]Target, error) {
	skip := map[string]bool{}
	for _, id := range except {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		found := false
		for _, c := range Categories {
			if c.ID == id {
				found = true
			}
		}
		if !found {
			return nil, fmt.Errorf("unknown category %q (run `avd-slim categories`)", id)
		}
		skip[id] = true
	}
	var out []Target
	for _, c := range Categories {
		if skip[c.ID] {
			continue
		}
		for _, p := range c.Packages {
			out = append(out, Target{Package: p, Category: c.ID})
		}
	}
	return out, nil
}

// Shell runs a command on one device and returns its stdout.
type Shell func(args ...string) (string, error)

// Packages parses `pm list packages` output into a set.
func Packages(sh Shell, flags ...string) (map[string]bool, error) {
	out, err := sh(append([]string{"shell", "pm", "list", "packages"}, flags...)...)
	if err != nil {
		return nil, err
	}
	set := map[string]bool{}
	for _, l := range strings.Split(out, "\n") {
		if p, ok := strings.CutPrefix(strings.TrimSpace(l), "package:"); ok {
			set[p] = true
		}
	}
	return set, nil
}

// Plan splits targets into those to change and those already in the wanted
// state; packages the image does not ship are dropped.
func Plan(sh Shell, targets []Target, wantDisabled bool) (todo []Target, already int, err error) {
	installed, err := Packages(sh)
	if err != nil {
		return nil, 0, err
	}
	disabled, err := Packages(sh, "-d")
	if err != nil {
		return nil, 0, err
	}
	for _, t := range targets {
		if !installed[t.Package] && !disabled[t.Package] {
			continue
		}
		if disabled[t.Package] == wantDisabled {
			already++
			continue
		}
		todo = append(todo, t)
	}
	sort.SliceStable(todo, func(i, j int) bool { return todo[i].Category < todo[j].Category })
	return todo, already, nil
}

// Disable turns one package off for the primary user.
func Disable(sh Shell, pkg string) error {
	_, err := sh("shell", "pm", "disable-user", "--user", "0", pkg)
	return err
}

// Enable turns one package back on for the primary user.
func Enable(sh Shell, pkg string) error {
	_, err := sh("shell", "pm", "enable", "--user", "0", pkg)
	return err
}
