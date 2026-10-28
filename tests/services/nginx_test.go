package services

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"envidev/internal/services"
	"envidev/internal/services/nginx"
)

func TestGenerateConfig(t *testing.T) {
	dir := t.TempDir()
	conf := filepath.Join(dir, "nginx.conf")
	svc := nginx.New(nginx.Config{ConfPath: conf, Port: 8080, Root: "/var/www"})
	if err := svc.GenerateConfig(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(conf)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "listen       8080;") {
		t.Fatalf("missing listen: %s", data)
	}
}

func TestNginxServiceInterfaceCompiles(t *testing.T) {
	var _ services.Service = (*nginx.Service)(nil)
}

// nginx treats backslashes as escapes and resolves relative includes against
// its prefix, so generated configs must contain absolute forward-slash paths.
func TestGenerateConfigAbsoluteSlashPaths(t *testing.T) {
	dir := t.TempDir()
	binDir := filepath.Join(dir, "nginx")
	if err := os.MkdirAll(filepath.Join(binDir, "conf"), 0o755); err != nil {
		t.Fatal(err)
	}
	mime := filepath.Join(binDir, "conf", "mime.types")
	if err := os.WriteFile(mime, []byte("types { }"), 0o644); err != nil {
		t.Fatal(err)
	}
	conf := filepath.Join(dir, "data", "nginx.conf")
	svc := nginx.New(nginx.Config{
		Binary:   filepath.Join(binDir, "nginx.exe"),
		ConfPath: conf,
		Port:     8080,
		Root:     filepath.Join(dir, "www"),
	})
	if err := svc.GenerateConfig(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(conf)
	if err != nil {
		t.Fatal(err)
	}
	got := string(data)
	if !strings.Contains(got, `include       "`+filepath.ToSlash(mime)+`"`) {
		t.Fatalf("mime.types not included by absolute path:\n%s", got)
	}
	if strings.Contains(got, `\`) {
		t.Fatalf("config must not contain backslashes:\n%s", got)
	}
	if !strings.Contains(got, `client_body_temp_path "`+filepath.ToSlash(filepath.Join(dir, "data", "nginx-temp"))+`/client_body"`) {
		t.Fatalf("temp path not pinned to data dir:\n%s", got)
	}
	for _, sub := range []string{"client_body", "proxy", "fastcgi", "uwsgi", "scgi"} {
		if _, err := os.Stat(filepath.Join(dir, "data", "nginx-temp", sub)); err != nil {
			t.Fatalf("temp subdir %s missing: %v", sub, err)
		}
	}
}

// Starting on a port owned by another server must fail with an actionable
// message instead of nginx's cryptic bind() error.
func TestStartPortInUseMessage(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port

	dir := t.TempDir()
	bin := filepath.Join(dir, "nginx.exe")
	if err := os.WriteFile(bin, []byte("stub"), 0o755); err != nil {
		t.Fatal(err)
	}
	svc := nginx.New(nginx.Config{
		Binary:   bin,
		ConfPath: filepath.Join(dir, "nginx.conf"),
		Port:     port,
		Root:     filepath.Join(dir, "www"),
	})
	err = svc.Start()
	if err == nil || !strings.Contains(err.Error(), "already in use") {
		t.Fatalf("expected port-in-use error, got %v", err)
	}
}
