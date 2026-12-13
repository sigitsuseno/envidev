package nginx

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

// SetRoot changes the default document root and regenerates nginx.conf.
func (s *Service) SetRoot(root string) error {
	if strings.TrimSpace(root) == "" {
		return fmt.Errorf("document root is empty")
	}
	s.mu.Lock()
	s.cfg.Root = root
	s.mu.Unlock()
	return s.GenerateConfig()
}

// Root returns the current default document root.
func (s *Service) Root() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg.Root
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
{{if .MimeTypes}}    include       "{{.MimeTypes}}";
{{end}}    default_type  application/octet-stream;
    sendfile      on;
    keepalive_timeout  65;
    access_log  "{{.AccessLog}}";

    # Keep nginx temp files inside the app data dir: the extracted binary
    # folder may not be writable, and paths must not depend on the prefix.
    client_body_temp_path "{{.TempDir}}/client_body";
    proxy_temp_path       "{{.TempDir}}/proxy";
    fastcgi_temp_path     "{{.TempDir}}/fastcgi";
    uwsgi_temp_path       "{{.TempDir}}/uwsgi";
    scgi_temp_path        "{{.TempDir}}/scgi";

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
	MimeTypes string
	TempDir   string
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
	// nginx treats backslash as an escape character inside quoted strings, so
	// every Windows path in the config must use forward slashes. Relative
	// includes are also resolved against nginx's prefix, which breaks when the
	// conf lives in the data dir — hence absolute paths everywhere.
	mimeTypes := ""
	if cfg.Binary != "" {
		binDir := filepath.Dir(cfg.Binary)
		for _, candidate := range []string{
			filepath.Join(binDir, "conf", "mime.types"),
			filepath.Join(binDir, "mime.types"),
		} {
			if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
				mimeTypes = candidate
				break
			}
		}
	}
	tempDir := filepath.Join(dir, "nginx-temp")
	for _, sub := range []string{"client_body", "proxy", "fastcgi", "uwsgi", "scgi"} {
		if err := os.MkdirAll(filepath.Join(tempDir, sub), 0755); err != nil {
			return err
		}
	}

	f, err := os.Create(cfg.ConfPath)
	if err != nil {
		return err
	}
	defer f.Close()

	slashVHosts := make([]VHost, len(vhosts))
	for i, v := range vhosts {
		v.Root = filepath.ToSlash(v.Root)
		slashVHosts[i] = v
	}

	data := templateData{
		Port:      cfg.Port,
		Root:      filepath.ToSlash(cfg.Root),
		VHosts:    slashVHosts,
		PidFile:   filepath.ToSlash(filepath.Join(dir, "nginx.pid")),
		LogFile:   filepath.ToSlash(filepath.Join(dir, "error.log")),
		AccessLog: filepath.ToSlash(filepath.Join(dir, "access.log")),
		MimeTypes: filepath.ToSlash(mimeTypes),
		TempDir:   filepath.ToSlash(tempDir),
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
	if cfg.Binary == "" {
		return fmt.Errorf("nginx.exe not found (binary not configured).\n\nFix: put nginx.exe in the Bin folder shown in Settings → Paths (subfolders are searched too) or add it to PATH, then restart the app")
	}
	if _, err := os.Stat(cfg.Binary); err != nil {
		return fmt.Errorf("nginx.exe not found at %s.\n\nFix: put nginx.exe in the Bin folder shown in Settings → Paths (subfolders are searched too) or add it to PATH, then restart the app", cfg.Binary)
	}
	if err := s.GenerateConfig(); err != nil {
		return err
	}
	// Ensure root exists so nginx can serve.
	_ = os.MkdirAll(cfg.Root, 0755)
	addr := fmt.Sprintf("127.0.0.1:%d", cfg.Port)

	// Fail fast when another web server already owns the port (XAMPP/Apache,
	// IIS, ...). nginx would only report a cryptic bind() error.
	if err := process.TCPHealth(addr, 300*time.Millisecond); err == nil {
		return fmt.Errorf("nginx can't start: port %d is already in use.\n\nOther web servers (XAMPP/Apache, IIS, ...) are probably running.\n\nOptions:\n1. Stop the other server and press Start again.\n2. Change the nginx port in Settings → Service ports (e.g. 8080), save, then restart the app.", cfg.Port)
	}

	// nginx on Windows does not daemonize: it keeps running in the foreground.
	// Launch it detached and probe the port instead of waiting for it to exit.
	prefix := filepath.Dir(cfg.Binary)
	cmd := exec.Command(cfg.Binary, "-p", prefix, "-c", cfg.ConfPath)
	cmd.Dir = prefix
	process.Detach(cmd)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("nginx start: %w", err)
	}
	exited := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(exited)
	}()

	deadline := time.Now().Add(8 * time.Second)
	for {
		if err := process.TCPHealth(addr, 300*time.Millisecond); err == nil {
			s.setRunning(true)
			return nil
		}
		select {
		case <-exited:
			// nginx validates its config at startup; the reason is in error.log.
			return fmt.Errorf("nginx failed to start (port %d).%s", cfg.Port, s.errorLogTail())
		default:
		}
		if time.Now().After(deadline) {
			_ = cmd.Process.Kill()
			return fmt.Errorf("nginx did not open port %d within 8s.%s", cfg.Port, s.errorLogTail())
		}
		time.Sleep(150 * time.Millisecond)
	}
}

// errorLogTail returns the tail of nginx's error log for diagnostics.
func (s *Service) errorLogTail() string {
	cfg, _, _ := s.snapshot()
	path := filepath.Join(filepath.Dir(cfg.ConfPath), "error.log")
	b, err := os.ReadFile(path)
	if err != nil || len(b) == 0 {
		return ""
	}
	const max = 1200
	if len(b) > max {
		b = b[len(b)-max:]
	}
	return "\n\nerror.log:\n" + strings.TrimSpace(string(b))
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
