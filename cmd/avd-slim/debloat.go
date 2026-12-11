package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/JuanPE44/avd-slim/internal/adb"
	"github.com/JuanPE44/avd-slim/internal/debloat"
)

// pickEmulator returns the emulator named by --serial, or the only one running.
func pickEmulator(serial string) (adb.Client, adb.Emulator, error) {
	bin, err := adb.Path(os.Getenv)
	if err != nil {
		return adb.Client{}, adb.Emulator{}, err
	}
	c := adb.Client{Bin: bin}
	emus, err := c.Emulators()
	if err != nil {
		return c, adb.Emulator{}, err
	}
	if serial != "" {
		for _, e := range emus {
			if e.Serial == serial {
				return c, e, nil
			}
		}
		return c, adb.Emulator{}, fmt.Errorf("no running emulator %s", serial)
	}
	switch len(emus) {
	case 0:
		return c, adb.Emulator{}, fmt.Errorf("no running emulator; boot one first")
	case 1:
		return c, emus[0], nil
	}
	serials := make([]string, len(emus))
	for i, e := range emus {
		serials[i] = e.Serial
	}
	return c, adb.Emulator{}, usageError{fmt.Sprintf("%d emulators running; pick one with --serial (%s)", len(emus), strings.Join(serials, ", "))}
}

func shellFor(c adb.Client, serial string) debloat.Shell {
	return func(args ...string) (string, error) {
		return c.Run(append([]string{"-s", serial}, args...)...)
	}
}

func cmdCategories(stdout io.Writer) error {
	for i, c := range debloat.Categories {
		if i > 0 {
			fmt.Fprintln(stdout)
		}
		fmt.Fprintf(stdout, "%s  %s\n", c.ID, c.Description)
		for _, p := range c.Packages {
			fmt.Fprintf(stdout, "    %s\n", p)
		}
	}
	return nil
}

func cmdDebloat(args []string, stdout io.Writer) error {
	fs := newFlagSet("debloat")
	serial := fs.String("serial", "", "")
	except := fs.String("except", "", "")
	dryRun := fs.Bool("dry-run", false, "")
	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 0 {
		return usageError{"usage: avd-slim debloat [--serial S] [--except a,b] [--dry-run]"}
	}
	targets, err := debloat.Select(strings.Split(*except, ","))
	if err != nil {
		return usageError{err.Error()}
	}
	c, emu, err := pickEmulator(*serial)
	if err != nil {
		return err
	}
	sh := shellFor(c, emu.Serial)
	todo, already, err := debloat.Plan(sh, targets, true)
	if err != nil {
		return err
	}
	verb := "disabled"
	if *dryRun {
		verb = "would disable"
	}
	for _, t := range todo {
		if !*dryRun {
			if err := debloat.Disable(sh, t.Package); err != nil {
				return err
			}
		}
		fmt.Fprintf(stdout, "  %s  %s (%s)\n", verb, t.Package, t.Category)
	}
	if *dryRun {
		fmt.Fprintf(stdout, "%s (%s): dry run, %d would be disabled, %d already off\n", emu.Serial, emu.AVD, len(todo), already)
		return nil
	}
	fmt.Fprintf(stdout, "%s (%s): %d disabled, %d already off; undo with `avd-slim rebloat`\n", emu.Serial, emu.AVD, len(todo), already)
	return nil
}

func cmdRebloat(args []string, stdout io.Writer) error {
	fs := newFlagSet("rebloat")
	serial := fs.String("serial", "", "")
	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 0 {
		return usageError{"usage: avd-slim rebloat [--serial S]"}
	}
	targets, _ := debloat.Select(nil)
	c, emu, err := pickEmulator(*serial)
	if err != nil {
		return err
	}
	sh := shellFor(c, emu.Serial)
	todo, _, err := debloat.Plan(sh, targets, false)
	if err != nil {
		return err
	}
	for _, t := range todo {
		if err := debloat.Enable(sh, t.Package); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "  enabled  %s (%s)\n", t.Package, t.Category)
	}
	fmt.Fprintf(stdout, "%s (%s): %d enabled\n", emu.Serial, emu.AVD, len(todo))
	return nil
}
