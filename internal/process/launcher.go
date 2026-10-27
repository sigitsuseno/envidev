package process

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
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

func (l *Launcher) pidPath(name string) string {
	return filepath.Join(l.PidDir, name+".pid")
}

// Start launches the process detached, writes a PID file, and returns the PID.
func (l *Launcher) Start(spec LaunchSpec) (int, error) {
	if err := os.MkdirAll(l.PidDir, 0755); err != nil {
		return 0, err
	}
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

	if err := os.WriteFile(l.pidPath(spec.Name), []byte(strconv.Itoa(pid)), 0644); err != nil {
		_ = cmd.Process.Kill()
		return 0, err
	}
	return pid, nil
}

// PID returns the stored PID and whether a PID file exists.
func (l *Launcher) PID(name string) (int, bool, error) {
	data, err := os.ReadFile(l.pidPath(name))
	if err != nil {
		if os.IsNotExist(err) {
			return 0, false, nil
		}
		return 0, false, err
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0, true, err
	}
	return pid, true, nil
}

// IsRunning reports whether the named process is currently running.
func (l *Launcher) IsRunning(name string) bool {
	pid, ok, err := l.PID(name)
	if err != nil || !ok {
		return false
	}
	return isProcessRunning(pid)
}

// Stop terminates the named process and removes its PID file.
func (l *Launcher) Stop(name string) error {
	pid, ok, err := l.PID(name)
	if err != nil {
		return err
	}
	if ok && pid > 0 && isProcessRunning(pid) {
		p, err := os.FindProcess(pid)
		if err != nil {
			return err
		}
		if err := p.Kill(); err != nil {
			return err
		}
	}
	// Best-effort cleanup of pid file.
	_ = os.Remove(l.pidPath(name))
	return nil
}

// StopAll is a convenience (not used yet).
func (l *Launcher) StopAll(names []string) error {
	var first error
	for _, n := range names {
		if err := l.Stop(n); err != nil && first == nil {
			first = err
		}
	}
	return first
}
