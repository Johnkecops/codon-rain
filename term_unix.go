//go:build !windows

// Raw key input on macOS and Linux through the stty command (no dependency).
package main

import (
	"os"
	"os/exec"
	"strings"
)

func stty(args ...string) (string, error) {
	cmd := exec.Command("stty", args...)
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// rawMode turns off line buffering, echo and signal keys. Ctrl+C arrives as byte 3.
func rawMode() (func(), error) {
	saved, err := stty("-g")
	if err != nil {
		return nil, err
	}
	if _, err := stty("-icanon", "-echo", "-isig", "min", "1"); err != nil {
		return nil, err
	}
	return func() { stty(saved) }, nil
}
