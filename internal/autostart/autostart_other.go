//go:build !windows

package autostart

// Set is a no-op outside Windows (the app targets Windows first).
func Set(enabled bool, exe string) error { return nil }

// Enabled always reports false outside Windows.
func Enabled() bool { return false }
