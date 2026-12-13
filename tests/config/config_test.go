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

func TestGeneralDefaults(t *testing.T) {
	cfg := config.DefaultConfig()
	if !cfg.General.AutoVHosts {
		t.Fatal("auto virtual hosts should default to true")
	}
	if cfg.General.HostnameSuffix != ".test" {
		t.Fatalf("suffix = %q", cfg.General.HostnameSuffix)
	}
	if cfg.General.DocumentRoot != "www" {
		t.Fatalf("document root = %q", cfg.General.DocumentRoot)
	}
}

func TestGeneralNormalizeSuffix(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	raw := "general:\n  hostname_suffix: localhost\n  auto_vhosts: false\n"
	if err := os.WriteFile(path, []byte(raw), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.General.HostnameSuffix != ".localhost" {
		t.Fatalf("suffix = %q, want .localhost", cfg.General.HostnameSuffix)
	}
	if cfg.General.AutoVHosts {
		t.Fatal("auto_vhosts false should be preserved")
	}
}
