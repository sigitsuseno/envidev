package process

import (
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"envidev/internal/process"
)

func TestLaunchAndStop(t *testing.T) {
	dir := t.TempDir()
	l := process.NewLauncher(filepath.Join(dir, "pids"))

	var spec process.LaunchSpec
	if runtime.GOOS == "windows" {
		spec = process.LaunchSpec{Name: "pingtest", Exe: "ping", Args: []string{"-t", "127.0.0.1"}}
	} else {
		spec = process.LaunchSpec{Name: "sleeptest", Exe: "sleep", Args: []string{"60"}}
	}

	pid, err := l.Start(spec)
	if err != nil {
		t.Fatal(err)
	}
	if pid <= 0 {
		t.Fatalf("bad pid %d", pid)
	}
	if !l.IsRunning(spec.Name) {
		t.Fatal("expected running")
	}
	pid2, ok, err := l.PID(spec.Name)
	if err != nil || !ok || pid2 != pid {
		t.Fatalf("pid mismatch: %d %v %v", pid2, ok, err)
	}

	if err := l.Stop(spec.Name); err != nil {
		t.Fatal(err)
	}
	// give OS a moment
	time.Sleep(200 * time.Millisecond)
	if l.IsRunning(spec.Name) {
		t.Fatal("expected stopped")
	}
}

func TestTCPHealthFailure(t *testing.T) {
	err := process.TCPHealth("127.0.0.1:1", 200*time.Millisecond)
	if err == nil {
		t.Fatal("expected error")
	}
}
