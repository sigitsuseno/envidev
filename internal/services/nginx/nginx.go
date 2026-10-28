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
	if cfg.Port < 1 || cfg.Port > 65535 {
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
	s.vhosts = append([]VHost(nil), vhosts...)
}

// VHosts returns a copy of the virtual host list.
func (s *Service) VHosts() []VHost {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]VHost(nil), s.vhosts...)
}

// AddVHost appends a vhost (replacing same ServerName) and regenerates config.
// Best-effort: config generation errors are returned.
func (s *Service) AddVHost(v VHost) error {
	s.mu.Lock()
	replaced := false
	for i, e := range s.vhosts {
		if e.ServerName == v.ServerName {
			s.vhosts[i] = v
			replaced = true
			break
		}
	}
	if !replaced {
		s.vhosts = append(s.vhosts, v)
	}
	s.mu.Unlock()
	return s.GenerateConfig()
}

// RemoveVHost removes a vhost by ServerName.
func (s *Service) RemoveVHost(serverName string) error {
	s.mu.Lock()
	out := s.vhosts[:0]
	for _, e := range s.vhosts {
		if e.ServerName != serverName {
			out = append(out, e)
		}
	}
	s.vhosts = out
	s.mu.Unlock()
	return s.GenerateConfig()
}

func (s *Service) snapshot() (Config, []VHost, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg, append([]VHost(nil), s.vhosts...), s.running
}

func (s *Service) setRunning(v bool) {
	s.mu.Lock()
	s.running = v
	s.mu.Unlock()
}

func (s *Service) appendLog(msg string) {
	s.mu.Lock()
	if s.logs != "" && len(s.logs) < 8000 {
		s.logs += "\n" + msg
	} else if s.logs == "" {
		s.logs = msg
	} else {
		// Cap log size: keep tail.
		if len(msg) > 8000 {
			msg = msg[:8000]
		}
		s.logs = s.logs[len(s.logs)-6000:] + "\n" + msg
	}
	s.mu.Unlock()
}

const defaultTemplate = `worker_processes  1;
error_log  "{{.LogFile}}" warn;
pid        "{{.PidFile}}";
events {
    worker_connections  1024;
}
http {
    include       mime.types;
    default_type  application/octet-stream;
    sendfile      on;
    keepalive_timeout  65;
    access_log  "{{.AccessLog}}";

    server {
        listen       {{.Port}};
        server_name  localhost;
        location / {
            root   "{{.Root}}";
            index  index.html index.htm;
        }
    }

{{range .VHosts}}    server {
        listen       {{if .Port}}{{.Port}}{{else}}80{{end}};
        server_name  {{.ServerName}};
        root         "{{.Root}}";
        location / {
            try_files $uri $uri/ =404;
        }
    }
{{end}}}`

type templateData struct {
	Port      int
	Root      string
	VHosts    []VHost
	PidFile   string
	LogFile   string
	AccessLog string
}

// GenerateConfig renders the nginx configuration to ConfPath.
func (s *Service) GenerateConfig() error {
	cfg, vhosts, _ := s.snapshot()

	tplSrc := defaultTemplate
	if cfg.TemplatePath != "" {
		b, err := os.ReadFile(cfg.TemplatePath)
		if err != nil {
			return err
		}
		tplSrc = string(b)
	}
	t, err := template.New("nginx").Parse(tplSrc)
	if err != nil {
		return err
	}
	if dir := filepath.Dir(cfg.ConfPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	dir := filepath.Dir(cfg.ConfPath)
	if dir == "" || dir == "." {
		dir = "."
	}
	f, err := os.Create(cfg.ConfPath)
	if err != nil {
		return err
	}
	defer f.Close()

	data := templateData{
		Port:      cfg.Port,
		Root:      cfg.Root,
		VHosts:    vhosts,
		PidFile:   filepath.Join(dir, "nginx.pid"),
		LogFile:   filepath.Join(dir, "error.log"),
		AccessLog: filepath.Join(dir, "access.log"),
	}
	return t.Execute(f, data)
}

func (s *Service) Name() string { return "nginx" }

func (s *Service) Start() error {
	cfg, _, running := s.snapshot()
	if running {
		// Already marked running; verify health.
		if err := process.TCPHealth(fmt.Sprintf("127.0.0.1:%d", cfg.Port), 500*time.Millisecond); err == nil {
			return fmt.Errorf("nginx already running")
		}
		// Stale flag: clear and continue.
		s.setRunning(false)
	}
	if err := s.GenerateConfig(); err != nil {
		return err
	}
	if cfg.Binary == "" {
		return fmt.Errorf("nginx.exe not found (binary not configured).\n\nFix: put nginx.exe in the Bin folder shown in Settings → Paths (subfolders are searched too) or add it to PATH, then restart the app")
	}
	if _, err := os.Stat(cfg.Binary); err != nil {
		return fmt.Errorf("nginx.exe not found at %s.\n\nFix: put nginx.exe in the Bin folder shown in Settings → Paths (subfolders are searched too) or add it to PATH, then restart the app", cfg.Binary)
	}
	// Ensure root exists so nginx can serve.
	_ = os.MkdirAll(cfg.Root, 0755)
	prefix := filepath.Dir(cfg.Binary)
	out, err := exec.Command(cfg.Binary, "-p", prefix, "-c", cfg.ConfPath).CombinedOutput()
	s.mu.Lock()
	s.logs = string(out)
	s.mu.Unlock()
	if err != nil {
		return fmt.Errorf("nginx start: %w: %s", err, out)
	}
	s.setRunning(true)
	// Best-effort readiness probe (don't fail start if slow).
	for i := 0; i < 10; i++ {
		if err := process.TCPHealth(fmt.Sprintf("127.0.0.1:%d", cfg.Port), 300*time.Millisecond); err == nil {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	return nil
}

func (s *Service) Stop() error {
	cfg, _, _ := s.snapshot()
	if cfg.Binary == "" {
		s.setRunning(false)
		return nil
	}
	prefix := ""
	if cfg.Binary != "" {
		prefix = filepath.Dir(cfg.Binary)
	}
	var out []byte
	if prefix != "" {
		out, _ = exec.Command(cfg.Binary, "-p", prefix, "-c", cfg.ConfPath, "-s", "stop").CombinedOutput()
	} else {
		out, _ = exec.Command(cfg.Binary, "-s", "stop", "-c", cfg.ConfPath).CombinedOutput()
	}
	s.mu.Lock()
	if len(out) > 0 {
		s.logs = string(out)
	}
	s.mu.Unlock()
	s.setRunning(false)
	return nil
}

func (s *Service) Restart() error {
	_ = s.Stop()
	time.Sleep(300 * time.Millisecond)
	return s.Start()
}

func (s *Service) Status() services.Status {
	cfg, _, running := s.snapshot()
	if !running {
		return services.StatusStopped
	}
	if err := process.TCPHealth(fmt.Sprintf("127.0.0.1:%d", cfg.Port), 500*time.Millisecond); err != nil {
		return services.StatusError
	}
	return services.StatusRunning
}

func (s *Service) Health() error {
	cfg, _, _ := s.snapshot()
	return process.TCPHealth(fmt.Sprintf("127.0.0.1:%d", cfg.Port), 2*time.Second)
}

func (s *Service) Logs() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.logs
}
