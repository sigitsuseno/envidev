//go:build windows

// Package autostart manages the per-user Windows "run at login" entry used by
// Preferences → General. It never touches machine-wide/HKLM settings.
package autostart

import (
	"fmt"
	"os"
	"strconv"

	"golang.org/x/sys/windows/registry"
)

const (
	runKey  = `Software\Microsoft\Windows\CurrentVersion\Run`
	appName = "EnvDev"
)

// Set creates or removes the HKCU Run entry pointing at exe.
func Set(enabled bool, exe string) error {
	if !enabled {
		k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
		if err != nil {
			if err == registry.ErrNotExist {
				return nil
			}
			return fmt.Errorf("open HKCU run key: %w", err)
		}
		defer k.Close()
		if err := k.DeleteValue(appName); err != nil && err != registry.ErrNotExist {
			return fmt.Errorf("remove autostart entry: %w", err)
		}
		return nil
	}

	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("open HKCU run key: %w", err)
	}
	defer k.Close()

	if exe == "" {
		if exe, err = os.Executable(); err != nil {
			return fmt.Errorf("resolve executable: %w", err)
		}
	}
	// Quote the path so installs with spaces keep working.
	if err := k.SetStringValue(appName, strconv.Quote(exe)); err != nil {
		return fmt.Errorf("write autostart entry: %w", err)
	}
	return nil
}

// Enabled reports whether the HKCU Run entry exists.
func Enabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(appName)
	return err == nil
}
