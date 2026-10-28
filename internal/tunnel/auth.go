package tunnel

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// GlobalCertPath is the cert.pem used by a system-wide cloudflared install
// (~/.cloudflared/cert.pem). EnvDev never writes there: it only reads this file
// when the user explicitly imports an existing login.
func GlobalCertPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = os.TempDir()
	}
	return filepath.Join(home, ".cloudflared", "cert.pem")
}

// HasGlobalCert reports whether another cloudflared login exists on this PC.
func HasGlobalCert() bool {
	_, err := os.Stat(GlobalCertPath())
	return err == nil
}

// CertDir is EnvDev's private cloudflared home. Keeping our own cert here means
// a login done from EnvDev never replaces the PC's existing ~/.cloudflared.
func (m *Manager) CertDir() string {
	return filepath.Join(m.cfg.DataDir, "cloudflared")
}

// CertPath returns the app-private origin certificate path.
func (m *Manager) CertPath() string {
	return filepath.Join(m.CertDir(), "cert.pem")
}

// HasCert reports whether EnvDev's own origin cert exists.
func (m *Manager) HasCert() bool {
	_, err := os.Stat(m.CertPath())
	return err == nil
}

func (m *Manager) binary() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cfg.Binary == "" {
		return "cloudflared"
	}
	return m.cfg.Binary
}

// LoginCapture runs `cloudflared tunnel login` writing the cert into the app
// directory (TUNNEL_ORIGIN_CERT), leaving ~/.cloudflared untouched.
// It waits up to 5 minutes for the browser flow.
func (m *Manager) LoginCapture() (string, error) {
	cert := m.CertPath()
	if err := os.MkdirAll(filepath.Dir(cert), 0o700); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, m.binary(), "tunnel", "login")
	// cloudflared honours TUNNEL_ORIGIN_CERT for the cert location.
	cmd.Env = append(os.Environ(), "TUNNEL_ORIGIN_CERT="+cert)
	out, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(out))
	if ctx.Err() == context.DeadlineExceeded {
		return text, fmt.Errorf("cloudflared tunnel login timed out after 5m (complete the browser step and retry): %s", text)
	}
	if err != nil {
		return text, fmt.Errorf("cloudflared tunnel login: %w: %s", err, text)
	}
	if !m.HasCert() {
		return text, fmt.Errorf("login finished but %s was not created", cert)
	}
	return text, nil
}

// ImportCert copies an existing ~/.cloudflared/cert.pem into the app directory.
// The original file is left untouched.
func (m *Manager) ImportCert() error {
	src := GlobalCertPath()
	data, err := os.ReadFile(src)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("no existing cloudflared login found at %s", src)
		}
		return err
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return fmt.Errorf("existing cert at %s is empty", src)
	}
	if err := os.MkdirAll(m.CertDir(), 0o700); err != nil {
		return err
	}
	return os.WriteFile(m.CertPath(), data, 0o600)
}

// EnsureCert returns a helpful error when no app-private cert is available.
func (m *Manager) EnsureCert() error {
	if m.HasCert() {
		return nil
	}
	hint := ""
	if HasGlobalCert() {
		hint = "\n\nAn existing login was found at " + GlobalCertPath() +
			"; use \"Import existing login\" to reuse it without touching that file."
	}
	return fmt.Errorf("cloudflared is not logged in for EnvDev (expected %s).%s\n\nRun login in the Tunnels tab first.", m.CertPath(), hint)
}
