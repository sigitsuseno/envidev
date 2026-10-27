package config

import (
	"os"
	"path/filepath"
	"testing"

	"envidev/internal/config"
)

func TestDetectPortableMode(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "data"), 0755); err != nil {
		t.Fatal(err)
	}
	gotRoot, portable := config.DetectMode(root)
	if !portable {
		t.Fatal("expected portable mode")
	}
	if gotRoot != root {
		t.Fatalf("root = %s, want %s", gotRoot, root)
	}

	root2 := t.TempDir()
	local := t.TempDir()
	t.Setenv("LOCALAPPDATA", local)
	gotRoot2, portable2 := config.DetectMode(root2)
	if portable2 {
		t.Fatal("expected standard mode")
	}
	if gotRoot2 != filepath.Join(local, "EnvDev") {
		t.Fatalf("root = %s, want %s", gotRoot2, filepath.Join(local, "EnvDev"))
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
