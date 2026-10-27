package nginx

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"text/template"
	"time"

	"envidev/internal/process"
	"envidev/internal/services"
)

// VHost describes a per-project virtual host.
type VHost struct {
	ServerName string
	Root       string
	Port       int
}

// Config holds nginx service settings.
type Config struct {
	Binary       string
	ConfPath     string
	TemplatePath string
	Port         int
	Root         string
}

// Service implements services.Service for nginx.
type Service struct {
	cfg     Config
	vhosts  []VHost
	mu      sync.Mutex
	running bool
	logs    string
}

// New creates an nginx service.
func New(cfg Config) *Service {
	if cfg.Port == 0 {
		cfg.Port = 80
	}
	if cfg.Root == "" {
		cfg.Root = "html"
	}
	return &Service{cfg: cfg}
}

// SetVHosts replaces the virtual host list.
func (s *Service) SetVHosts(vhosts []VHost) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.vhosts = vhosts
}

const defaultTemplate = `worker_processes  1;
events {
    worker_connections  1024;
}
http {
    include       mime.types;
    default_type  application/octet-stream;
    sendfile      on;
    keepalive_timeout  65;

    server {
        listen       {{.Port}};
        server_name  localhost;
        location / {
            root   {{.Root}};
            index  index.html index.htm;
        }
    }

{{range .VHosts}}    server {
        listen       {{if .Port}}{{.Port}}{{else}}80{{end}};
        server_name  {{.ServerName}};
        root         {{.Root}};
        location / {
            try_files $uri $uri/ =404;
        }
    }
{{end}}}
`

type templateData struct {
	Port   int
	Root   string
	VHosts []VHost
}

// GenerateConfig renders the nginx configuration to ConfPath.
func (s *Service) GenerateConfig() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tplSrc := defaultTemplate
	if s.cfg.TemplatePath != "" {
		b, err := os.ReadFile(s.cfg.TemplatePath)
		if err != nil {
			return err
		}
		tplSrc = string(b)
	}
	t, err := template.New("nginx").Parse(tplSrc)
	if err != nil {
		return err
	}
	if dir := filepath.Dir(s.cfg.ConfPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	f, err := os.Create(s.cfg.ConfPath)
	if err != nil {
		return err
	}
	defer f.Close()

	data := templateData{Port: s.cfg.Port, Root: s.cfg.Root, VHosts: s.vhosts}
	return t.Execute(f, data)
}

func (s *Service) Name() string { return "nginx" }

func (s *Service) Start() error {
	if err := s.GenerateConfig(); err != nil {
		return err
	}
	if s.cfg.Binary == "" {
		return fmt.Errorf("nginx binary not configured")
	}
	out, err := exec.Command(s.cfg.Binary, "-c", s.cfg.ConfPath).CombinedOutput()
	if err != nil {
		s.logs = string(out)
		return fmt.Errorf("nginx start: %w: %s", err, out)
	}
	s.running = true
	s.logs = string(out)
	return nil
}

func (s *Service) Stop() error {
	if s.cfg.Binary == "" {
		s.running = false
		return nil
	}
	out, err := exec.Command(s.cfg.Binary, "-s", "stop", "-c", s.cfg.ConfPath).CombinedOutput()
	if err != nil {
		s.logs = string(out)
		// fall through; mark stopped anyway
	}
	s.running = false
	return nil
}

func (s *Service) Restart() error {
	_ = s.Stop()
	return s.Start()
}

func (s *Service) Status() services.Status {
	s.mu.Lock()
	defer s.mu.Unlock()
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
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.logs
}
