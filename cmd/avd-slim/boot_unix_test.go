//go:build !windows

package main

import (
	"os"
	"syscall"
	"testing"
)

func init() {
	fakeEmuSignal = func() { syscall.Kill(os.Getpid(), syscall.SIGTERM) }
}

func TestBootNamesTheSignalThatStoppedTheEmulator(t *testing.T) {
	e, _, _ := bootEnv(t)
	t.Setenv("FAKE_EMU_EXIT", "signal")
	code, _, errOut := e.run("boot", "redmi13")
	if code != 1 || errOut != "avd-slim: emulator stopped: signal: terminated\n" {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
}
