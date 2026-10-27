package postgres

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"envidev/internal/process"
	"envidev/internal/services"
)

// Config holds PostgreSQL service settings.
type Config struct {
	Initdb string
	PgCtl  string
	Psql   string
	DataDir string
	Port   int
	User   string
	Database string
	LogFile string
}

// Service implements services.Service for PostgreSQL.
type Service struct {
	cfg     Config
	running bool
	logs    string
}

// New creates a PostgreSQL service.
func New(cfg Config) *Service {
	if cfg.Port == 0 {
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

func (s *Service) bin(name, configured string) string {
	if configured != "" {
		return configured
	}
	return name
}

func (s *Service) initialized() bool {
	_, err := os.Stat(filepath.Join(s.cfg.DataDir, "PG_VERSION"))
	return err == nil
}

func (s *Service) run(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (s *Service) Name() string { return "postgres" }

func (s *Service) Start() error {
	if s.cfg.DataDir == "" {
		return fmt.Errorf("data dir not configured")
	}
	if err := os.MkdirAll(s.cfg.DataDir, 0755); err != nil {
		return err
	}
	if !s.initialized() {
		out, err := s.run(s.bin("initdb", s.cfg.Initdb),
			"-D", s.cfg.DataDir,
			"-U", s.cfg.User,
			"-E", "UTF8",
			"--auth=trust",
		)
		s.logs = out
		if err != nil {
			return fmt.Errorf("initdb: %w: %s", err, out)
		}
	}
	out, err := s.run(s.bin("pg_ctl", s.cfg.PgCtl),
		"-D", s.cfg.DataDir,
		"-l", s.cfg.LogFile,
		"-o", fmt.Sprintf("-p %d", s.cfg.Port),
		"start",
	)
	s.logs = out
	if err != nil {
		return fmt.Errorf("pg_ctl start: %w: %s", err, out)
	}
	s.running = true
	// wait for readiness
	for i := 0; i < 20; i++ {
		if err := process.TCPHealth(fmt.Sprintf("127.0.0.1:%d", s.cfg.Port), 500*time.Millisecond); err == nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	return nil
}

func (s *Service) Stop() error {
	if s.cfg.DataDir == "" {
		s.running = false
		return nil
	}
	out, err := s.run(s.bin("pg_ctl", s.cfg.PgCtl),
		"-D", s.cfg.DataDir,
		"-m", "fast",
		"stop",
	)
	s.logs = out
	s.running = false
	if err != nil {
		// ignore "not running" style errors
		if !strings.Contains(strings.ToLower(out), "not running") {
			return fmt.Errorf("pg_ctl stop: %w: %s", err, out)
		}
	}
	return nil
}

func (s *Service) Restart() error {
	_ = s.Stop()
	return s.Start()
}

func (s *Service) Status() services.Status {
	if !s.running {
		return services.StatusStopped
	}
	if err := process.TCPHealth(fmt.Sprintf("127.0.0.1:%d", s.cfg.Port), 500*time.Millisecond); err != nil {
		return services.StatusError
	}
	return services.StatusRunning
}

func (s *Service) Health() error {
	return process.TCPHealth(fmt.Sprintf("127.0.0.1:%d", s.cfg.Port), 2*time.Second)
}

func (s *Service) Logs() string {
	return s.logs
}
