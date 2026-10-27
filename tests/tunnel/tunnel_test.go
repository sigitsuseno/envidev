package tunnel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"envidev/internal/tunnel"
)

func TestTunnelConfigGeneration(t *testing.T) {
	dir := t.TempDir()
	m := tunnel.NewManager(tunnel.Config{DataDir: dir})
	tun := tunnel.Tunnel{Name: "mytunnel", Hostname: "example.com", Service: "nginx", Port: 80}
	if err := m.Create(tun); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "tunnels", "mytunnel", "config.yml"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	for _, want := range []string{"tunnel: mytunnel", "hostname: example.com", "http://127.0.0.1:80"} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in:\n%s", want, s)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "tunnels", "mytunnel")); err != nil {
		t.Fatal(err)
	}
}

func TestTunnelDelete(t *testing.T) {
	dir := t.TempDir()
	m := tunnel.NewManager(tunnel.Config{DataDir: dir})
	tun := tunnel.Tunnel{Name: "t2", Hostname: "h", Port: 80}
	if err := m.Create(tun); err != nil {
		t.Fatal(err)
	}
	if err := m.Delete("t2"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "tunnels", "t2")); !os.IsNotExist(err) {
		t.Fatalf("dir still exists: %v", err)
	}
}
