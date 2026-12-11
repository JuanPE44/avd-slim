//go:build !darwin && !linux && !windows

package measure

import (
	"fmt"
	"runtime"
)

// Emulators is not implemented on this OS.
func Emulators() ([]Process, error) {
	return nil, fmt.Errorf("measure is not supported on %s", runtime.GOOS)
}
