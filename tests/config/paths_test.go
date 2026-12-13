package config

import (
	"os"
	"path/filepath"
	"testing"

	"envidev/internal/config"
)

func TestDetectPortableMode(t *testing.T) {
	// Portable by default: a writable exe dir is used as-is, no marker needed.
	root := t.TempDir()
	gotRoot, portable := config.DetectMode(root)
	if !portable {
		t.Fatal("expected portable mode for a writable exe dir")
	}
	if gotRoot != root {
		t.Fatalf("root = %s, want %s", gotRoot, root)
	}

	// Not writable (e.g. Program Files): fall back to LOCALAPPDATA.
	local := t.TempDir()
	t.Setenv("LOCALAPPDATA", local)
	missing := filepath.Join(t.TempDir(), "no-such-dir")
	gotRoot2, portable2 := config.DetectMode(missing)
	if portable2 {
		t.Fatal("expected standard mode for an unwritable exe dir")
	}
	if gotRoot2 != filepath.Join(local, "EnvDev") {
		t.Fatalf("root = %s, want %s", gotRoot2, filepath.Join(local, "EnvDev"))
	}
}

func TestDetectModeHomeOverride(t *testing.T) {
	custom := t.TempDir()
	t.Setenv("ENVDEV_HOME", custom)
	gotRoot, portable := config.DetectMode(t.TempDir())
	if !portable {
		t.Fatal("ENVDEV_HOME should be portable")
	}
	if gotRoot != custom {
		t.Fatalf("root = %s, want %s", gotRoot, custom)
	}
}

func TestNewPathsCreatesSubdirs(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "data"), 0755); err != nil {
		t.Fatal(err)
	}
	p, err := config.NewPaths(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{p.Bin, p.Data, p.Logs, p.Projects, p.Tunnels, p.Pids} {
		info, err := os.Stat(d)
		if err != nil || !info.IsDir() {
			t.Fatalf("missing dir %s: %v", d, err)
		}
	}
	if p.ConfigFile != filepath.Join(root, "config.yaml") {
		t.Fatalf("config file = %s", p.ConfigFile)
	}
}

func TestApplyDataDir(t *testing.T) {
	root := t.TempDir()
	p, err := config.NewPaths(root)
	if err != nil {
		t.Fatal(err)
	}
	custom := filepath.Join(t.TempDir(), "state")
	if err := p.ApplyDataDir(custom); err != nil {
		t.Fatal(err)
	}
	if p.Data != custom {
		t.Fatalf("data = %s, want %s", p.Data, custom)
	}
	if p.Logs != filepath.Join(root, "logs") {
		t.Fatalf("logs should stay beside the exe, got %s", p.Logs)
	}
	if _, err := os.Stat(p.Data); err != nil {
		t.Fatalf("data dir: %v", err)
	}
	// Relative paths are resolved against the portable root.
	if err := p.ApplyDataDir("state2"); err != nil {
		t.Fatal(err)
	}
	if p.Data != filepath.Join(root, "state2") {
		t.Fatalf("relative data = %s", p.Data)
	}
}
