// Package measure finds running emulator processes and reports their host
// memory with the figure each OS's own task manager shows.
package measure

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Process is one running emulator.
type Process struct {
	PID    int
	AVD    string
	Bytes  int64
	Source string // phys_footprint, rss, VmRSS, working set
}

// isEmulator reports whether an executable path is the emulator's QEMU.
func isEmulator(exe string) bool {
	exe = strings.ToLower(filepath.Base(strings.ReplaceAll(exe, `\`, "/")))
	return strings.HasPrefix(exe, "qemu-system-")
}

// avdFromArgs returns the value of -avd (or @name) in an emulator command line.
func avdFromArgs(fields []string) string {
	for i, f := range fields {
		if (f == "-avd" || f == "--avd") && i+1 < len(fields) {
			return fields[i+1]
		}
		if strings.HasPrefix(f, "@") && len(f) > 1 {
			return f[1:]
		}
	}
	return "?"
}

// ParsePS parses `ps -axo pid=,args=` into emulator PIDs and AVD names.
// The executable path may contain spaces (an SDK under "/Users/John Doe"),
// so it is located by its qemu-system- basename instead of by field.
func ParsePS(out string) []Process {
	var ps []Process
	for _, l := range strings.Split(out, "\n") {
		pidStr, rest, ok := strings.Cut(strings.TrimSpace(l), " ")
		if !ok {
			continue
		}
		rest = strings.TrimSpace(rest)
		i := strings.Index(rest, "qemu-system-")
		if i < 0 || (i > 0 && rest[i-1] != '/') {
			continue
		}
		end := strings.IndexByte(rest[i:], ' ')
		var args []string
		if end >= 0 {
			args = strings.Fields(rest[i+end:])
		}
		// Everything before the basename must be the path, not an earlier argument.
		if strings.Contains(rest[:i], " -") {
			continue
		}
		pid, err := strconv.Atoi(pidStr)
		if err != nil {
			continue
		}
		ps = append(ps, Process{PID: pid, AVD: avdFromArgs(args)})
	}
	return ps
}

// Memory is the MEMORY column: the reading, or "unavailable" when no
// source could measure the process.
func (p Process) Memory() string {
	if p.Source == "" {
		return "unavailable"
	}
	return Human(p.Bytes)
}

var footprintLine = regexp.MustCompile(`(?m)^\s*phys_footprint:\s*([\d.]+)\s*([KMGT]?B)\b`)

// ParseFootprint reads phys_footprint from macOS `footprint <pid>` output.
func ParseFootprint(out string) (int64, bool) {
	m := footprintLine.FindStringSubmatch(out)
	if m == nil {
		return 0, false
	}
	v, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0, false
	}
	mult := map[string]float64{"B": 1, "KB": 1 << 10, "MB": 1 << 20, "GB": 1 << 30, "TB": 1 << 40}[m[2]]
	return int64(v * mult), true
}

// ParseProcStatus reads VmRSS from Linux /proc/<pid>/status.
func ParseProcStatus(out string) (int64, bool) {
	for _, l := range strings.Split(out, "\n") {
		if rest, ok := strings.CutPrefix(l, "VmRSS:"); ok {
			f := strings.Fields(rest)
			if len(f) >= 1 {
				kb, err := strconv.ParseInt(f[0], 10, 64)
				if err == nil {
					return kb << 10, true
				}
			}
		}
	}
	return 0, false
}

// ParseCim parses the tab-separated "pid, working set bytes, command line"
// lines the Windows PowerShell query prints.
func ParseCim(out string) []Process {
	var ps []Process
	for _, l := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		parts := strings.SplitN(l, "\t", 3)
		if len(parts) != 3 {
			continue
		}
		pid, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
		ws, err2 := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
		if err1 != nil || err2 != nil {
			continue
		}
		ps = append(ps, Process{PID: pid, AVD: avdFromArgs(strings.Fields(parts[2])), Bytes: ws, Source: "working set"})
	}
	return ps
}

// Human formats bytes the way Activity Monitor does (1024-based).
func Human(b int64) string {
	switch {
	case b >= 1<<30:
		return fmt.Sprintf("%.2f GB", float64(b)/(1<<30))
	case b >= 1<<20:
		return fmt.Sprintf("%.0f MB", float64(b)/(1<<20))
	default:
		return fmt.Sprintf("%d KB", b>>10)
	}
}
