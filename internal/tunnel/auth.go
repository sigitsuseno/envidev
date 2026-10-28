package tunnel

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// CertPath returns the default cloudflared cert.pem location.
func CertPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = os.TempDir()
	}
	if runtime.GOOS == "windows" {
		return filepath.Join(home, ".cloudflared", "cert.pem")
	}
	return filepath.Join(home, ".cloudflared", "cert.pem")
}

// HasCert reports whether the cloudflared origin cert exists.
func HasCert() bool {
	_, err := os.Stat(CertPath())
	return err == nil
}

// Login runs `cloudflared tunnel login` interactively.
func Login(binary string) error {
	_, err := LoginCapture(binary)
	return err
}

// LoginCapture runs `cloudflared tunnel login` and returns its output.
// It waits up to 5 minutes (browser flow) before timing out.
func LoginCapture(binary string) (string, error) {
	if binary == "" {
		binary = "cloudflared"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, "tunnel", "login")
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return string(out), fmt.Errorf("cloudflared tunnel login timed out after 5m (complete the browser step and retry): %s", strings.TrimSpace(string(out)))
	}
	if err != nil {
		return string(out), fmt.Errorf("cloudflared tunnel login: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// EnsureCert guides: returns an error if cert missing.
func EnsureCert() error {
	if !HasCert() {
		return fmt.Errorf("cloudflared cert not found at %s; run tunnel login first", CertPath())
	}
	return nil
}
