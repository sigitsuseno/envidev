package runtimes

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"envidev/internal/process"
)

// PHPRuntime describes a detected PHP installation.
type PHPRuntime struct {
	Path    string
	Version string
}

// PHPManager manages a selected PHP runtime.
type PHPManager struct {
	Binary   string
	CGIBin   string
	PidDir   string
	launcher *process.Launcher
}

// NewPHP creates a manager for the given php binary (or "php" if empty).
func NewPHP(binary string) *PHPManager {
	if binary == "" {
		binary = "php"
	}
	pidDir := os.TempDir()
	return &PHPManager{Binary: binary, CGIBin: "php-cgi", PidDir: pidDir, launcher: process.NewLauncher(pidDir)}
}

// SetPidDir redirects FastCGI PID files (e.g. to the app pids dir).
func (m *PHPManager) SetPidDir(dir string) {
	m.PidDir = dir
	m.launcher = process.NewLauncher(dir)
}

// Version returns the php version string (5s timeout, first line only).
func (m *PHPManager) Version() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, m.Binary, "--version").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("php version: %w: %s", err, strings.TrimSpace(string(out)))
	}
	// first line only
	line := strings.TrimSpace(string(out))
	if idx := strings.IndexByte(line, '\n'); idx >= 0 {
		line = line[:idx]
	}
	return line, nil
}

// Run executes a PHP script and returns combined output (30s timeout).
func (m *PHPManager) Run(scriptPath string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmdArgs := append([]string{scriptPath}, args...)
	cmd := exec.CommandContext(ctx, m.Binary, cmdArgs...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("php run: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// StartFastCGI launches php-cgi listening on 127.0.0.1:port.
func (m *PHPManager) StartFastCGI(name string, port int) error {
	if m.CGIBin == "" {
		return fmt.Errorf("php-cgi binary not configured")
	}
	if port < 1 || port > 65535 {
		return fmt.Errorf("invalid fastcgi port %d", port)
	}
	if m.launcher.IsRunning(name) {
		return fmt.Errorf("fastcgi already running: %s", name)
	}
	if _, err := m.launcher.Start(process.LaunchSpec{
		Name: name,
		Exe:  m.CGIBin,
		Args: []string{"-b", fmt.Sprintf("127.0.0.1:%d", port)},
	}); err != nil {
		return err
	}
	return nil
}

// StopFastCGI stops a previously launched php-cgi.
func (m *PHPManager) StopFastCGI(name string) error {
	return m.launcher.Stop(name)
}

// DetectPHP searches the given directories (and PATH) for php binaries.
func DetectPHP(binDirs []string) []PHPRuntime {
	seen := map[string]bool{}
	out := []PHPRuntime{}
	check := func(path string) {
		if path == "" || seen[path] {
			return
		}
		seen[path] = true
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, path, "--version")
		o, err := cmd.CombinedOutput()
		if err != nil {
			return
		}
		line := strings.TrimSpace(string(o))
		if idx := strings.IndexByte(line, '\n'); idx >= 0 {
			line = line[:idx]
		}
		out = append(out, PHPRuntime{Path: path, Version: line})
	}

	nodeName := "php"
	if runtime.GOOS == "windows" {
		nodeName = "php.exe"
	}
	for _, dir := range binDirs {
		if dir == "" {
			continue
		}
		check(filepath.Join(dir, nodeName))
	}
	if p, err := exec.LookPath("php"); err == nil {
		check(p)
	}
	if runtime.GOOS == "windows" {
		if p, err := exec.LookPath("php.exe"); err == nil {
			check(p)
		}
	}
	return out
}
