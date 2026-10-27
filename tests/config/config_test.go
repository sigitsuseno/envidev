package config

import (
	"os"
	"path/filepath"
	"testing"

	"envidev/internal/config"
)

func TestConfigLoadSaveRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	cfg := config.DefaultConfig()
	cfg.Services["nginx"] = config.ServiceConfig{Port: 8080, Enabled: true}
	if err := config.Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	loaded, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Services["nginx"].Port != 8080 {
		t.Fatalf("port = %d", loaded.Services["nginx"].Port)
	}

	// missing file returns default
	missing := filepath.Join(dir, "nope.yaml")
	def, err := config.Load(missing)
	if err != nil {
		t.Fatal(err)
	}
	if def == nil {
		t.Fatal("nil default")
	}
	_ = os.Remove(path)
}
