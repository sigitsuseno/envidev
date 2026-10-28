package process

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// LaunchSpec describes a process to launch.
type LaunchSpec struct {
	Name string
	Exe  string
	Args []string
	Dir  string
	Env  []string
}

// Launcher manages detached child processes via PID files.
type Launcher struct {
	PidDir string
}

// NewLauncher creates a launcher that stores PID files in pidDir.
func NewLauncher(pidDir string) *Launcher {
	return &Launcher{PidDir: pidDir}
}

var validName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*$`)

func sanitizeName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("process name required")
	}
	if !validName.MatchString(name) || strings.Contains(name, "..") {
		return "", fmt.Errorf("invalid process name: %q", name)
	}
	return name, nil
}

func (l *Launcher) pidPath(name string) string {
	return filepath.Join(l.PidDir, name+".pid")
}

// Detach makes cmd run independently of the parent process: no console window,
// its own process group, and discarded stdio. Servers such as nginx run in the
// foreground instead of daemonizing, so callers must not wait on them.
func Detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = platformSysProcAttr()
	cmd.Stdin = nil
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
}

// Start launches the process detached, writes a PID file, and returns the PID.
// It refuses to start when a live process is already tracked (prevents orphans).
// Stale PID files from dead processes are cleaned up automatically.
func (l *Launcher) Start(spec LaunchSpec) (int, error) {
	name, err := sanitizeName(spec.Name)
	if err != nil {
		return 0, err
	}
	if spec.Exe == "" {
		return 0, errors.New("executable not configured")
	}
	if l.PidDir == "" {
		return 0, errors.New("pid dir not configured")
	}
	if err := os.MkdirAll(l.PidDir, 0755); err != nil {
		return 0, err
	}
	if l.IsRunning(name) {
		return 0, fmt.Errorf("process already running: %s", name)
	}
	// Clean stale pid file if present.
	_ = os.Remove(l.pidPath(name))

	cmd := exec.Command(spec.Exe, spec.Args...)
	if spec.Dir != "" {
		cmd.Dir = spec.Dir
	}
	if len(spec.Env) > 0 {
		cmd.Env = append(os.Environ(), spec.Env...)
	}
	cmd.SysProcAttr = platformSysProcAttr()
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard

	if err := cmd.Start(); err != nil {
		return 0, err
	}
	pid := cmd.Process.Pid

	// Reap in background to avoid zombies on Unix.
	go func() { _ = cmd.Wait() }()

	if err := os.WriteFile(l.pidPath(name), []byte(strconv.Itoa(pid)), 0644); err != nil {
		_ = cmd.Process.Kill()
		return 0, err
	}
	return pid, nil
}

// PID returns the stored PID and whether a PID file exists.
func (l *Launcher) PID(name string) (int, bool, error) {
	name, err := sanitizeName(name)
	if err != nil {
		return 0, false, err
	}
	data, err := os.ReadFile(l.pidPath(name))
	if err != nil {
		if os.IsNotExist(err) {
			return 0, false, nil
		}
		return 0, false, err
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		// Corrupt pid file: remove it so next Start can proceed.
		_ = os.Remove(l.pidPath(name))
		return 0, false, fmt.Errorf("corrupt pid file for %s: %w", name, err)
	}
	if pid <= 0 {
		_ = os.Remove(l.pidPath(name))
		return 0, false, fmt.Errorf("invalid pid %d for %s", pid, name)
	}
	return pid, true, nil
}

// IsRunning reports whether the named process is currently running.
// Stale PID files are removed as a side effect.
func (l *Launcher) IsRunning(name string) bool {
	clean, err := sanitizeName(name)
	if err != nil {
		return false
	}
	pid, ok, err := l.PID(clean)
	if err != nil || !ok {
		return false
	}
	if !isProcessRunning(pid) {
		_ = os.Remove(l.pidPath(clean))
		return false
	}
	return true
}

// Stop terminates the named process and removes its PID file.
// It is idempotent: stopping a non-running process succeeds.
func (l *Launcher) Stop(name string) error {
	clean, err := sanitizeName(name)
	if err != nil {
		return err
	}
	pid, ok, err := l.PID(clean)
	if err != nil {
		// Corrupt/missing pid already cleaned by PID(); ensure removal.
		_ = os.Remove(l.pidPath(clean))
		return nil
	}
	if ok && pid > 0 && isProcessRunning(pid) {
		p, err := os.FindProcess(pid)
		if err != nil {
			return err
		}
		if err := p.Kill(); err != nil {
			// Already exited is fine.
			if !strings.Contains(strings.ToLower(err.Error()), "exited") &&
				!strings.Contains(strings.ToLower(err.Error()), "not found") {
				return err
			}
		}
	}
	// Best-effort cleanup of pid file.
	_ = os.Remove(l.pidPath(clean))
	return nil
}

// StopAll stops several processes, returning the first error encountered.
func (l *Launcher) StopAll(names []string) error {
	var first error
	for _, n := range names {
		if err := l.Stop(n); err != nil && first == nil {
			first = err
		}
	}
	return first
}
