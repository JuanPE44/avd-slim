package measure

import "os/exec"

const cimQuery = "Get-CimInstance Win32_Process -Filter \"Name like 'qemu-system-%'\" | " +
	"ForEach-Object { \"$($_.ProcessId)`t$($_.WorkingSetSize)`t$($_.CommandLine)\" }"

// Emulators lists running emulators with their working set, the figure
// Task Manager's Details tab shows.
func Emulators() ([]Process, error) {
	out, err := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", cimQuery).Output()
	if err != nil {
		return nil, err
	}
	return ParseCim(string(out)), nil
}
