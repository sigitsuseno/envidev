package tunnel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"envidev/internal/state"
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

// The cloudflared cert must live inside the app data dir, never in
// ~/.cloudflared (which belongs to any other cloudflared install on the PC).
func TestCertPathIsAppPrivate(t *testing.T) {
	dir := t.TempDir()
	m := tunnel.NewManager(tunnel.Config{DataDir: dir})
	cert := m.CertPath()
	if !strings.HasPrefix(cert, dir) {
		t.Fatalf("cert path %q must be inside %q", cert, dir)
	}
	if strings.Contains(strings.ToLower(cert), ".cloudflared") {
		t.Fatalf("cert path must not use ~/.cloudflared: %q", cert)
	}
	if m.HasCert() {
		t.Fatal("fresh manager should not report a cert")
	}
}

func TestImportCertCopiesGlobalCert(t *testing.T) {
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	global := filepath.Join(home, ".cloudflared", "cert.pem")
	if err := os.MkdirAll(filepath.Dir(global), 0o700); err != nil {
		t.Fatal(err)
	}
	const token = "-----BEGIN ARGO TUNNEL TOKEN-----\nabc\n-----END ARGO TUNNEL TOKEN-----\n"
	if err := os.WriteFile(global, []byte(token), 0o600); err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	m := tunnel.NewManager(tunnel.Config{DataDir: dir})
	if err := m.ImportCert(); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(m.CertPath())
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != token {
		t.Fatalf("imported cert mismatch: %q", got)
	}
	// The original must be untouched.
	orig, err := os.ReadFile(global)
	if err != nil || string(orig) != token {
		t.Fatalf("global cert was modified: %v", err)
	}
}

// A moved portable folder must get fresh absolute paths in tunnel configs.
func TestLoadFromDBRebasesPaths(t *testing.T) {
	dir := t.TempDir()
	m := tunnel.NewManager(tunnel.Config{DataDir: dir})
	m.LoadFromDB([]state.Tunnel{{
		Name:       "moved",
		Hostname:   "app.example.com",
		Port:       8081,
		ConfigPath: `C:\OldPlace\EnvDev\tunnels\moved\config.yml`,
		CredsPath:  `C:\OldPlace\EnvDev\tunnels\moved\creds.json`,
	}})
	tn, ok := m.Get("moved")
	if !ok {
		t.Fatal("tunnel not loaded")
	}
	wantDir := filepath.Join(dir, "tunnels", "moved")
	if tn.ConfigPath != filepath.Join(wantDir, "config.yml") || tn.CredsPath != filepath.Join(wantDir, "creds.json") {
		t.Fatalf("paths not rebased: %+v", tn)
	}
	data, err := os.ReadFile(tn.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), filepath.ToSlash(filepath.Join(wantDir, "creds.json"))) {
		t.Fatalf("config not rewritten with new creds path:\n%s", data)
	}
	if strings.Contains(string(data), "OldPlace") {
		t.Fatalf("config still references the old location:\n%s", data)
	}
}
