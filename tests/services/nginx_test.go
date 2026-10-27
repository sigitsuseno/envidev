package services

import (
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
