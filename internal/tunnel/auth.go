package tunnel

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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
	if binary == "" {
		binary = "cloudflared"
	}
	cmd := exec.Command(binary, "tunnel", "login")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("cloudflared tunnel login: %w", err)
	}
	return nil
}

// EnsureCert guides: returns an error if cert missing.
func EnsureCert() error {
	if !HasCert() {
		return fmt.Errorf("cloudflared cert not found at %s; run tunnel login first", CertPath())
	}
	return nil
}
