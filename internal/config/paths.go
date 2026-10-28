package config

import (
	"os"
	"path/filepath"
	"strings"
)

// Paths holds resolved application directories.
type Paths struct {
	Root       string
	Bin        string
	Data       string
	Logs       string
	Projects   string
	Tunnels    string
	Pids       string
	ConfigFile string
	Portable   bool
}

// DetectMode decides where all EnvDev state lives. The app is portable by
// default, like Laragon: everything sits next to the executable so the folder
// can be copied to another PC.
//
// Order:
//  1. ENVDEV_HOME env var (explicit override, always portable).
//  2. The executable's directory when it is writable (portable).
//  3. %LOCALAPPDATA%\EnvDev when the exe dir is read-only (e.g. Program Files).
func DetectMode(exeDir string) (string, bool) {
	if v := strings.TrimSpace(os.Getenv("ENVDEV_HOME")); v != "" {
		if abs, err := filepath.Abs(v); err == nil {
			return abs, true
		}
		return v, true
	}
	if exeDir != "" && dirWritable(exeDir) {
		return exeDir, true
	}
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		// fall back to temp dir for non-Windows / tests
		local = os.TempDir()
	}
	return filepath.Join(local, "EnvDev"), false
}

// dirWritable reports whether new files can be created in dir (portable mode
// needs to write next to the exe).
func dirWritable(dir string) bool {
	f, err := os.CreateTemp(dir, ".envdev-write-test-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

// NewPaths resolves and creates all application directories for the given
// executable directory.
func NewPaths(exeDir string) (*Paths, error) {
	root, portable := DetectMode(exeDir)
	p := &Paths{
		Root:       root,
		Bin:        filepath.Join(root, "bin"),
		Data:       filepath.Join(root, "data"),
		Logs:       filepath.Join(root, "logs"),
		Projects:   filepath.Join(root, "projects"),
		Tunnels:    filepath.Join(root, "tunnels"),
		Pids:       filepath.Join(root, "pids"),
		ConfigFile: filepath.Join(root, "config.yaml"),
		Portable:   portable,
	}
	for _, d := range []string{p.Root, p.Bin, p.Data, p.Logs, p.Projects, p.Tunnels, p.Pids} {
		if err := os.MkdirAll(d, 0755); err != nil {
			return nil, err
		}
	}
	return p, nil
}

// DefaultPaths resolves paths using the current executable's directory.
func DefaultPaths() (*Paths, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	return NewPaths(filepath.Dir(exe))
}
