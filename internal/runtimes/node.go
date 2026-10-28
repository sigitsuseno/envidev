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

// NodeRuntime describes a detected Node.js installation.
type NodeRuntime struct {
	Path    string
	Version string
}

// NodeManager manages a selected Node.js runtime.
type NodeManager struct {
	Binary string
}

// NewNode creates a manager for the given node binary (or "node" if empty).
func NewNode(binary string) *NodeManager {
	if binary == "" {
		binary = "node"
	}
	return &NodeManager{Binary: binary}
}

// Version returns the node version string (5s timeout).
func (m *NodeManager) Version() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, m.Binary, "--version").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("node version: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

// Run executes a Node.js script and returns combined output (30s timeout).
func (m *NodeManager) Run(scriptPath string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmdArgs := append([]string{scriptPath}, args...)
	cmd := exec.CommandContext(ctx, m.Binary, cmdArgs...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("node run: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// DetectNode searches the given directories (and PATH) for node binaries.
func DetectNode(binDirs []string) []NodeRuntime {
	seen := map[string]bool{}
	out := []NodeRuntime{}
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
		out = append(out, NodeRuntime{Path: path, Version: strings.TrimSpace(string(o))})
	}

	nodeName := "node"
	if runtime.GOOS == "windows" {
		nodeName = "node.exe"
	}
	for _, dir := range binDirs {
		if dir == "" {
			continue
		}
		check(filepath.Join(dir, nodeName))
	}
	if p, err := exec.LookPath("node"); err == nil {
		check(p)
	}
	// also try node.exe on windows path
	if runtime.GOOS == "windows" {
		if p, err := exec.LookPath("node.exe"); err == nil {
			check(p)
		}
	}
	return out
}
