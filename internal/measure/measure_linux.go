package measure

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Emulators lists running emulators with their VmRSS from /proc.
func Emulators() ([]Process, error) {
	dirs, err := filepath.Glob("/proc/[0-9]*")
	if err != nil {
		return nil, err
	}
	var ps []Process
	for _, d := range dirs {
		raw, err := os.ReadFile(filepath.Join(d, "cmdline"))
		if err != nil || len(raw) == 0 {
			continue
		}
		args := strings.Split(strings.TrimRight(string(raw), "\x00"), "\x00")
		if !isEmulator(args[0]) {
			continue
		}
		pid, err := strconv.Atoi(filepath.Base(d))
		if err != nil {
			continue
		}
		p := Process{PID: pid, AVD: avdFromArgs(args[1:])}
		if st, err := os.ReadFile(filepath.Join(d, "status")); err == nil {
			if b, ok := ParseProcStatus(string(st)); ok {
				p.Bytes, p.Source = b, "VmRSS"
			}
		}
		ps = append(ps, p)
	}
	return ps, nil
}
