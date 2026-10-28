package runtimes

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// GoRuntime describes a detected Go installation.
type GoRuntime struct {
	Path    string
	Version string
}

// GoManager manages a selected Go toolchain.
type GoManager struct {
	Binary string
}

// NewGo creates a manager for the given go binary (or "go" if empty).
func NewGo(binary string) *GoManager {
	if binary == "" {
		binary = "go"
	}
	return &GoManager{Binary: binary}
}

// Version returns the go version string (10s timeout).
func (m *GoManager) Version() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, m.Binary, "version").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("go version: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

// Run executes `go run` on the given target/package and returns combined output.
func (m *GoManager) Run(target string, args ...string) (string, error) {
	return m.RunInDir("", target, args...)
}

// RunInDir executes `go run` with the given working directory (60s timeout).
func (m *GoManager) RunInDir(dir, target string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmdArgs := append([]string{"run", target}, args...)
	cmd := exec.CommandContext(ctx, m.Binary, cmdArgs...)
	if dir != "" {
		cmd.Dir = dir
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("go run: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// ModInit runs `go mod init` in dir if no go.mod exists (15s timeout).
func (m *GoManager) ModInit(dir, module string) error {
	if module == "" {
		return fmt.Errorf("module name required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, m.Binary, "mod", "init", module)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("go mod init: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// DetectGo searches the given directories (and PATH) for go binaries.
func DetectGo(binDirs []string) []GoRuntime {
	seen := map[string]bool{}
	out := []GoRuntime{}
	check := func(path string) {
		if path == "" || seen[path] {
			return
		}
		seen[path] = true
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, path, "version")
		o, err := cmd.CombinedOutput()
		if err != nil {
			return
		}
		out = append(out, GoRuntime{Path: path, Version: strings.TrimSpace(string(o))})
	}

	binName := "go"
	if runtime.GOOS == "windows" {
		binName = "go.exe"
	}
	for _, dir := range binDirs {
		if dir == "" {
			continue
		}
		check(filepath.Join(dir, binName))
	}
	if p, err := exec.LookPath("go"); err == nil {
		check(p)
	}
	if runtime.GOOS == "windows" {
		if p, err := exec.LookPath("go.exe"); err == nil {
			check(p)
		}
	}
	return out
}
