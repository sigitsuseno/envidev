package config

import (
	"os"
	"path/filepath"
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

// DetectMode decides whether to run in portable mode (data dir next to the
// executable) or standard mode (%LOCALAPPDATA%\EnvDev). exeDir is the
// directory containing the executable.
func DetectMode(exeDir string) (string, bool) {
	if info, err := os.Stat(filepath.Join(exeDir, "data")); err == nil && info.IsDir() {
		return exeDir, true
	}
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		// fall back to temp dir for non-Windows / tests
		local = os.TempDir()
	}
	return filepath.Join(local, "EnvDev"), false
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
