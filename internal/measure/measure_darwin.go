package measure

import (
	"os/exec"
	"strconv"
	"strings"
)

// Emulators lists running emulators with their phys_footprint, the figure
// Activity Monitor's Memory column shows. It falls back to RSS when the
// footprint tool is unavailable.
func Emulators() ([]Process, error) {
	out, err := exec.Command("ps", "-axo", "pid=,args=").Output()
	if err != nil {
		return nil, err
	}
	ps := ParsePS(string(out))
	for i := range ps {
		pid := strconv.Itoa(ps[i].PID)
		if fp, err := exec.Command("footprint", pid).Output(); err == nil {
			if b, ok := ParseFootprint(string(fp)); ok {
				ps[i].Bytes, ps[i].Source = b, "phys_footprint"
				continue
			}
		}
		if rss, err := exec.Command("ps", "-o", "rss=", "-p", pid).Output(); err == nil {
			if kb, err := strconv.ParseInt(strings.TrimSpace(string(rss)), 10, 64); err == nil {
				ps[i].Bytes, ps[i].Source = kb<<10, "rss"
			}
		}
	}
	return ps, nil
}
