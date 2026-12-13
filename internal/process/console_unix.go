//go:build !windows

package process

import (
	"os"
	"os/exec"
)

// OpenConsole launches exe attached to the current terminal. Desktop Unix
// sessions do not have a single "new console" API, so this is best-effort.
func OpenConsole(exe string, args []string, dir string) error {
	cmd := exec.Command(exe, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Start()
}
