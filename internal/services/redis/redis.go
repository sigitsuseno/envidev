package redis

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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
	running  bool
	logs     string
}

// New creates a Redis service.
func New(cfg Config) *Service {
	if cfg.Port == 0 {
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
dir {{.DataDir}}
logfile {{.LogFile}}
`

type redisData struct {
	Port    int
	DataDir string
	LogFile string
}

func (s *Service) GenerateConfig() error {
	if s.cfg.ConfPath == "" {
		return fmt.Errorf("conf path not configured")
	}
	if err := os.MkdirAll(filepath.Dir(s.cfg.ConfPath), 0755); err != nil {
		return err
	}
	if s.cfg.DataDir != "" {
		if err := os.MkdirAll(s.cfg.DataDir, 0755); err != nil {
			return err
		}
	}
	logFile := ""
	if s.cfg.DataDir != "" {
		logFile = filepath.Join(s.cfg.DataDir, "redis.log")
	}
	t, err := template.New("redis").Parse(redisTemplate)
	if err != nil {
		return err
	}
	f, err := os.Create(s.cfg.ConfPath)
	if err != nil {
		return err
	}
	defer f.Close()
	return t.Execute(f, redisData{Port: s.cfg.Port, DataDir: s.cfg.DataDir, LogFile: logFile})
}

func (s *Service) Name() string { return "redis" }

func (s *Service) Start() error {
	if err := s.GenerateConfig(); err != nil {
		return err
	}
	if s.cfg.Binary == "" {
		return fmt.Errorf("redis binary not configured")
	}
	if _, err := s.launcher.Start(process.LaunchSpec{
		Name: "redis",
		Exe:  s.cfg.Binary,
		Args: []string{s.cfg.ConfPath},
	}); err != nil {
		return err
	}
	s.running = true
	for i := 0; i < 20; i++ {
		if err := process.TCPHealth(fmt.Sprintf("127.0.0.1:%d", s.cfg.Port), 500*time.Millisecond); err == nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	return nil
}

func (s *Service) Stop() error {
	if s.cfg.Cli != "" {
		_ = exec.Command(s.cfg.Cli, "-p", fmt.Sprintf("%d", s.cfg.Port), "shutdown").Run()
	}
	_ = s.launcher.Stop("redis")
	s.running = false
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
