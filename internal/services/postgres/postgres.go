package postgres

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"envidev/internal/process"
	"envidev/internal/services"
)

// Config holds PostgreSQL service settings.
type Config struct {
	Initdb   string
	PgCtl    string
	Psql     string
	DataDir  string
	Port     int
	User     string
	Database string
	LogFile  string
}

// Service implements services.Service for PostgreSQL.
type Service struct {
	cfg     Config
	mu      sync.Mutex
	running bool
	logs    string
}

// New creates a PostgreSQL service.
func New(cfg Config) *Service {
	if cfg.Port == 0 {
		cfg.Port = 5432
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		cfg.Port = 5432
	}
	if cfg.User == "" {
		cfg.User = "postgres"
	}
	if cfg.Database == "" {
		cfg.Database = "postgres"
	}
	if cfg.LogFile == "" && cfg.DataDir != "" {
		cfg.LogFile = filepath.Join(cfg.DataDir, "postgres.log")
	}
	return &Service{cfg: cfg}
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

func (s *Service) setLogs(out string) {
	s.mu.Lock()
	if len(out) > 8000 {
		out = out[:8000]
	}
	s.logs = out
	s.mu.Unlock()
}

func (s *Service) bin(name, configured string) string {
	if configured != "" {
		return configured
	}
	return name
}

func (s *Service) initialized() bool {
	cfg, _ := s.snapshot()
	if cfg.DataDir == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(cfg.DataDir, "PG_VERSION"))
	return err == nil
}

func (s *Service) run(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (s *Service) Name() string { return "postgres" }

func (s *Service) Start() error {
	cfg, running := s.snapshot()
	if running {
		if err := process.TCPHealth(fmt.Sprintf("127.0.0.1:%d", cfg.Port), 500*time.Millisecond); err == nil {
			return fmt.Errorf("postgres already running")
		}
		s.setRunning(false)
	}
	if cfg.DataDir == "" {
		return fmt.Errorf("data dir not configured")
	}
	if cfg.PgCtl != "" {
		if _, err := os.Stat(cfg.PgCtl); err != nil {
			return fmt.Errorf("pg_ctl not found at %s.\n\nFix: copy PostgreSQL binaries (initdb.exe, pg_ctl.exe, psql.exe + DLLs) into the Bin folder shown in Settings → Paths, then restart the app", cfg.PgCtl)
		}
	} else {
		return fmt.Errorf("pg_ctl not found (binary not configured).\n\nFix: copy PostgreSQL binaries (initdb.exe, pg_ctl.exe, psql.exe + DLLs) into the Bin folder shown in Settings → Paths or add them to PATH, then restart the app")
	}
	if err := os.MkdirAll(cfg.DataDir, 0755); err != nil {
		return err
	}
	if !s.initialized() {
		if cfg.Initdb == "" {
			return fmt.Errorf("initdb not found (binary not configured).\n\nFix: copy PostgreSQL binaries into the Bin folder shown in Settings → Paths, then restart the app")
		}
		if _, err := os.Stat(cfg.Initdb); err != nil {
			return fmt.Errorf("initdb not found at %s.\n\nFix: copy PostgreSQL binaries into the Bin folder shown in Settings → Paths, then restart the app", cfg.Initdb)
		}
		out, err := s.run(s.bin("initdb", cfg.Initdb),
			"-D", cfg.DataDir,
			"-U", cfg.User,
			"-E", "UTF8",
			"--auth=trust",
		)
		s.setLogs(out)
		if err != nil {
			return fmt.Errorf("initdb: %w: %s", err, out)
		}
	}

	addr := fmt.Sprintf("127.0.0.1:%d", cfg.Port)
	if err := process.TCPHealth(addr, 300*time.Millisecond); err == nil {
		return fmt.Errorf("postgres can't start: port %d is already in use.\n\nAnother PostgreSQL (or service) is probably running.\n\nOptions:\n1. Stop the other server and press Start again.\n2. Change the postgres port in Settings → Service ports, save, then restart the app.", cfg.Port)
	}

	// pg_ctl start leaves the postmaster running in the background; the child
	// inherits stdio, so CombinedOutput() would block forever. Detach it and
	// poll the port instead.
	cmd := exec.Command(s.bin("pg_ctl", cfg.PgCtl),
		"-D", cfg.DataDir,
		"-l", cfg.LogFile,
		"-o", fmt.Sprintf("-p %d", cfg.Port),
		"start",
	)
	process.Detach(cmd)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("pg_ctl start: %w", err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	deadline := time.Now().Add(30 * time.Second)
	for {
		if err := process.TCPHealth(addr, 400*time.Millisecond); err == nil {
			s.setRunning(true)
			return nil
		}
		select {
		case err := <-done:
			if err != nil {
				return fmt.Errorf("pg_ctl start: %w%s", err, s.serverLogTail())
			}
			// pg_ctl exited cleanly but the server is still starting up.
		default:
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("postgres did not become ready on port %d.%s", cfg.Port, s.serverLogTail())
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// serverLogTail returns the tail of the postmaster log for diagnostics.
func (s *Service) serverLogTail() string {
	cfg, _ := s.snapshot()
	if cfg.LogFile == "" {
		return ""
	}
	b, err := os.ReadFile(cfg.LogFile)
	if err != nil || len(b) == 0 {
		return ""
	}
	const max = 1200
	if len(b) > max {
		b = b[len(b)-max:]
	}
	return "\n\npostgres.log:\n" + strings.TrimSpace(string(b))
}

func (s *Service) Stop() error {
	cfg, _ := s.snapshot()
	if cfg.DataDir == "" {
		s.setRunning(false)
		return nil
	}
	ctl := s.bin("pg_ctl", cfg.PgCtl)
	out, err := s.run(ctl,
		"-D", cfg.DataDir,
		"-m", "fast",
		"stop",
	)
	s.setLogs(out)
	s.setRunning(false)
	if err != nil {
		// ignore "not running" style errors
		if !strings.Contains(strings.ToLower(out), "not running") &&
			!strings.Contains(strings.ToLower(out), "no server running") {
			return fmt.Errorf("pg_ctl stop: %w: %s", err, out)
		}
	}
	return nil
}

func (s *Service) Restart() error {
	_ = s.Stop()
	time.Sleep(500 * time.Millisecond)
	return s.Start()
}

func (s *Service) Status() services.Status {
	cfg, running := s.snapshot()
	if !running {
		return services.StatusStopped
	}
	if err := process.TCPHealth(fmt.Sprintf("127.0.0.1:%d", cfg.Port), 500*time.Millisecond); err != nil {
		return services.StatusError
	}
	return services.StatusRunning
}

func (s *Service) Health() error {
	cfg, _ := s.snapshot()
	return process.TCPHealth(fmt.Sprintf("127.0.0.1:%d", cfg.Port), 2*time.Second)
}

func (s *Service) Logs() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.logs
}
