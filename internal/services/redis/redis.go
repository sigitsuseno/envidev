package redis

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"text/template"
	"time"

	"envidev/internal/process"
	"envidev/internal/services"
)

// Config holds Redis service settings.
type Config struct {
	Binary   string
	Cli      string
	ConfPath string
	PidDir   string
	Port     int
	DataDir  string
}

// Service implements services.Service for Redis.
type Service struct {
	cfg      Config
	launcher *process.Launcher
	mu       sync.Mutex
	running  bool
	logs     string
}

// New creates a Redis service.
func New(cfg Config) *Service {
	if cfg.Port == 0 {
		cfg.Port = 6379
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		cfg.Port = 6379
	}
	if cfg.PidDir == "" {
		cfg.PidDir = cfg.DataDir
	}
	if cfg.PidDir == "" {
		cfg.PidDir = os.TempDir()
	}
	if cfg.ConfPath == "" && cfg.DataDir != "" {
		cfg.ConfPath = filepath.Join(cfg.DataDir, "redis.conf")
	}
	return &Service{cfg: cfg, launcher: process.NewLauncher(cfg.PidDir)}
}

const redisTemplate = `port {{.Port}}
dir "{{.DataDir}}"
logfile "{{.LogFile}}"
dbfilename dump.rdb
`

type redisData struct {
	Port    int
	DataDir string
	LogFile string
}

func toSlash(p string) string {
	return strings.ReplaceAll(p, "\\", "/")
}

func (s *Service) snapshot() (Config, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg, s.running
}

func (s *Service) setRunning(v bool) {
	s.mu.Lock()
	s.running = v
	s.mu.Unlock()
}

func (s *Service) GenerateConfig() error {
	cfg, _ := s.snapshot()
	if cfg.ConfPath == "" {
		return fmt.Errorf("conf path not configured")
	}
	if err := os.MkdirAll(filepath.Dir(cfg.ConfPath), 0755); err != nil {
		return err
	}
	if cfg.DataDir != "" {
		if err := os.MkdirAll(cfg.DataDir, 0755); err != nil {
			return err
		}
	}
	logFile := ""
	if cfg.DataDir != "" {
		logFile = toSlash(filepath.Join(cfg.DataDir, "redis.log"))
	}
	t, err := template.New("redis").Parse(redisTemplate)
	if err != nil {
		return err
	}
	f, err := os.Create(cfg.ConfPath)
	if err != nil {
		return err
	}
	defer f.Close()
	return t.Execute(f, redisData{Port: cfg.Port, DataDir: toSlash(cfg.DataDir), LogFile: logFile})
}

func (s *Service) Name() string { return "redis" }

func (s *Service) Start() error {
	cfg, running := s.snapshot()
	if running && s.launcher.IsRunning("redis") {
		return fmt.Errorf("redis already running")
	}
	if running {
		// Stale flag.
		s.setRunning(false)
	}
	if s.launcher.IsRunning("redis") {
		return fmt.Errorf("redis already running")
	}
	if err := s.GenerateConfig(); err != nil {
		return err
	}
	if cfg.Binary == "" {
		return fmt.Errorf("redis-server not found (binary not configured).\n\nFix: put redis-server.exe in the Bin folder shown in Settings → Paths (subfolders are searched too) or add it to PATH, then restart the app")
	}
	if _, err := os.Stat(cfg.Binary); err != nil {
		return fmt.Errorf("redis-server not found at %s.\n\nFix: put redis-server.exe in the Bin folder shown in Settings → Paths (subfolders are searched too) or add it to PATH, then restart the app", cfg.Binary)
	}
	addr := fmt.Sprintf("127.0.0.1:%d", cfg.Port)
	if err := process.TCPHealth(addr, 300*time.Millisecond); err == nil {
		return fmt.Errorf("redis can't start: port %d is already in use.\n\nAnother Redis (or service) is probably running.\n\nOptions:\n1. Stop the other server and press Start again.\n2. Change the redis port in Settings → Service ports, save, then restart the app.", cfg.Port)
	}
	if _, err := s.launcher.Start(process.LaunchSpec{
		Name: "redis",
		Exe:  cfg.Binary,
		Args: []string{cfg.ConfPath},
	}); err != nil {
		return err
	}
	s.setRunning(true)
	ready := false
	for i := 0; i < 20; i++ {
		if err := process.TCPHealth(fmt.Sprintf("127.0.0.1:%d", cfg.Port), 500*time.Millisecond); err == nil {
			ready = true
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if !ready {
		s.setRunning(false)
		_ = s.launcher.Stop("redis")
		return fmt.Errorf("redis did not become ready on port %d", cfg.Port)
	}
	return nil
}

func (s *Service) Stop() error {
	cfg, _ := s.snapshot()
	if cfg.Cli != "" {
		if _, err := os.Stat(cfg.Cli); err == nil {
			_ = exec.Command(cfg.Cli, "-p", fmt.Sprintf("%d", cfg.Port), "shutdown", "nosave").Run()
		}
	}
	_ = s.launcher.Stop("redis")
	// Wait briefly for the port to close so the UI shows the real state
	// (SHUTDOWN is asynchronous).
	addr := fmt.Sprintf("127.0.0.1:%d", cfg.Port)
	for i := 0; i < 30; i++ {
		if err := process.TCPHealth(addr, 150*time.Millisecond); err != nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	// Also wait for the process to disappear, otherwise IsRunning() keeps
	// reporting a live PID and Status() stays "running" for a moment.
	for i := 0; i < 30; i++ {
		if !s.launcher.IsRunning("redis") {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	s.setRunning(false)
	return nil
}

func (s *Service) Restart() error {
	_ = s.Stop()
	time.Sleep(300 * time.Millisecond)
	return s.Start()
}

func (s *Service) Status() services.Status {
	cfg, running := s.snapshot()
	if !running {
		// Reconcile: if process actually running but flag cleared (e.g. restart),
		// report running.
		if s.launcher.IsRunning("redis") {
			return services.StatusRunning
		}
		return services.StatusStopped
	}
	if err := process.TCPHealth(fmt.Sprintf("127.0.0.1:%d", cfg.Port), 500*time.Millisecond); err != nil {
		// If process died, clear flag lazily.
		if !s.launcher.IsRunning("redis") {
			return services.StatusError
		}
		return services.StatusError
	}
	return services.StatusRunning
}

func (s *Service) Health() error {
	cfg, _ := s.snapshot()
	return process.TCPHealth(fmt.Sprintf("127.0.0.1:%d", cfg.Port), 2*time.Second)
}

func (s *Service) Logs() string {
	// Prefer on-disk log file when available.
	cfg, _ := s.snapshot()
	if cfg.DataDir != "" {
		if data, err := os.ReadFile(filepath.Join(cfg.DataDir, "redis.log")); err == nil && len(data) > 0 {
			if len(data) > 8000 {
				data = data[len(data)-8000:]
			}
			return string(data)
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.logs
}
