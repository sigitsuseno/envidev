package tunnel

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"envidev/internal/process"
	"envidev/internal/state"
)

// Config holds tunnel manager settings.
type Config struct {
	Binary  string
	DataDir string
}

// Tunnel describes a single isolated Cloudflare tunnel.
type Tunnel struct {
	Name       string
	Hostname   string
	Service    string
	Port       int
	Dir        string
	ConfigPath string
	CredsPath  string
	Status     string
}

// Manager manages isolated per-tunnel cloudflared processes.
type Manager struct {
	cfg       Config
	db        *state.DB
	mu        sync.Mutex
	tunnels   map[string]Tunnel
	launchers map[string]*process.Launcher
}

// NewManager creates a tunnel manager.
func NewManager(cfg Config) *Manager {
	return &Manager{
		cfg:       cfg,
		tunnels:   make(map[string]Tunnel),
		launchers: make(map[string]*process.Launcher),
	}
}

// SetDB attaches a state store for persistence.
func (m *Manager) SetDB(db *state.DB) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.db = db
}

// LoadFromDB populates in-memory tunnels from persisted rows (best-effort).
func (m *Manager) LoadFromDB(tunnels []state.Tunnel) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, st := range tunnels {
		if err := ValidateTunnelName(st.Name); err != nil {
			continue
		}
		t := Tunnel{
			Name:       st.Name,
			Hostname:   st.Hostname,
			Service:    st.Service,
			Port:       st.Port,
			Dir:        m.TunnelDir(st.Name),
			ConfigPath: st.ConfigPath,
			CredsPath:  st.CredsPath,
			Status:     st.Status,
		}
		if t.ConfigPath == "" {
			t.ConfigPath = filepath.Join(t.Dir, "config.yml")
		}
		if t.CredsPath == "" {
			t.CredsPath = filepath.Join(t.Dir, "creds.json")
		}
		// Reconcile persisted status with actual process liveness.
		if process.NewLauncher(t.Dir).IsRunning("cloudflared") {
			t.Status = "running"
			m.launchers[t.Name] = process.NewLauncher(t.Dir)
		} else {
			t.Status = "stopped"
		}
		m.tunnels[st.Name] = t
	}
}

// Binary returns the configured cloudflared binary path.
func (m *Manager) Binary() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cfg.Binary
}

var validTunnelName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

// ValidateTunnelName rejects empty names, path traversal and unsafe chars.
func ValidateTunnelName(name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("tunnel name required")
	}
	if len(name) > 64 {
		return fmt.Errorf("tunnel name too long (max 64)")
	}
	if !validTunnelName.MatchString(name) {
		return fmt.Errorf("invalid tunnel name %q (use letters, numbers, - _)", name)
	}
	return nil
}

// withinDir reports whether target is inside base (prevents directory escape).
func withinDir(base, target string) bool {
	absBase, err1 := filepath.Abs(base)
	absTarget, err2 := filepath.Abs(target)
	if err1 != nil || err2 != nil {
		return false
	}
	rel, err := filepath.Rel(absBase, absTarget)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// TunnelDir returns the per-tunnel directory.
func (m *Manager) TunnelDir(name string) string {
	return filepath.Join(m.cfg.DataDir, "tunnels", name)
}

// IsRunning reports whether the tunnel process is alive.
func (m *Manager) IsRunning(name string) bool {
	m.mu.Lock()
	t, ok := m.tunnels[name]
	launcher, hasLauncher := m.launchers[name]
	m.mu.Unlock()
	if !ok {
		return false
	}
	if hasLauncher && launcher != nil {
		return launcher.IsRunning("cloudflared")
	}
	// Manager recreated (e.g. after restart): check pid file directly.
	return process.NewLauncher(t.Dir).IsRunning("cloudflared")
}

// WriteConfig renders the per-tunnel cloudflared config file.
func (m *Manager) WriteConfig(t Tunnel) error {
	if err := ValidateTunnelName(t.Name); err != nil {
		return err
	}
	if t.ConfigPath == "" {
		return fmt.Errorf("config path not set")
	}
	if m.cfg.DataDir != "" && !withinDir(m.cfg.DataDir, t.ConfigPath) {
		return fmt.Errorf("config path escapes data dir: %s", t.ConfigPath)
	}
	if err := os.MkdirAll(filepath.Dir(t.ConfigPath), 0755); err != nil {
		return err
	}
	f, err := os.Create(t.ConfigPath)
	if err != nil {
		return err
	}
	defer f.Close()
	content, err := RenderConfig(t)
	if err != nil {
		return err
	}
	_, err = f.WriteString(content)
	return err
}

// Create registers a new tunnel (filesystem + optional DB).
func (m *Manager) Create(t Tunnel) error {
	if err := ValidateTunnelName(t.Name); err != nil {
		return err
	}
	if strings.TrimSpace(t.Hostname) == "" {
		return fmt.Errorf("hostname required")
	}
	if t.Port < 1 || t.Port > 65535 {
		return fmt.Errorf("invalid port %d (1-65535)", t.Port)
	}
	if t.Service == "" {
		t.Service = "http"
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.tunnels[t.Name]; ok {
		return fmt.Errorf("tunnel already exists: %s", t.Name)
	}
	if t.Dir == "" {
		t.Dir = m.TunnelDir(t.Name)
	}
	if !withinDir(m.cfg.DataDir, t.Dir) {
		return fmt.Errorf("tunnel dir escapes data dir: %s", t.Dir)
	}
	if t.ConfigPath == "" {
		t.ConfigPath = filepath.Join(t.Dir, "config.yml")
	}
	if t.CredsPath == "" {
		t.CredsPath = filepath.Join(t.Dir, "creds.json")
	}
	if t.Status == "" {
		t.Status = "stopped"
	}
	if err := os.MkdirAll(t.Dir, 0755); err != nil {
		return err
	}
	if err := m.WriteConfig(t); err != nil {
		return err
	}
	m.tunnels[t.Name] = t
	if m.db != nil {
		_ = m.db.CreateTunnel(state.Tunnel{
			Name:       t.Name,
			Hostname:   t.Hostname,
			Service:    t.Service,
			Port:       t.Port,
			Status:     t.Status,
			ConfigPath: t.ConfigPath,
			CredsPath:  t.CredsPath,
		})
	}
	return nil
}

// Get returns a tunnel by name.
func (m *Manager) Get(name string) (Tunnel, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.tunnels[name]
	return t, ok
}

// List returns all tunnels.
func (m *Manager) List() []Tunnel {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Tunnel, 0, len(m.tunnels))
	for _, t := range m.tunnels {
		out = append(out, t)
	}
	return out
}

// Start launches cloudflared for the named tunnel.
func (m *Manager) Start(name string) error {
	m.mu.Lock()
	t, ok := m.tunnels[name]
	m.mu.Unlock()
	if !ok {
		return fmt.Errorf("tunnel not found: %s", name)
	}
	if m.cfg.Binary == "" {
		return fmt.Errorf("cloudflared not found (binary not configured).\n\nFix: put cloudflared.exe in the Bin folder shown in Settings → Paths or add it to PATH, then restart the app")
	}
	if _, err := os.Stat(m.cfg.Binary); err != nil {
		// Might still resolve via PATH at exec time; let launcher try.
		// But give a clear message if it is clearly a missing file path.
		if filepath.IsAbs(m.cfg.Binary) {
			return fmt.Errorf("cloudflared not found at %s.\n\nFix: put cloudflared.exe in the Bin folder shown in Settings → Paths or add it to PATH, then restart the app", m.cfg.Binary)
		}
	}
	launcher := process.NewLauncher(t.Dir)
	if launcher.IsRunning("cloudflared") {
		return fmt.Errorf("tunnel already running: %s", name)
	}
	if _, err := launcher.Start(process.LaunchSpec{
		Name: "cloudflared",
		Exe:  m.cfg.Binary,
		Args: []string{"tunnel", "--config", t.ConfigPath, "run", name},
	}); err != nil {
		return err
	}
	m.mu.Lock()
	m.launchers[name] = launcher
	t.Status = "running"
	m.tunnels[name] = t
	m.mu.Unlock()
	if m.db != nil {
		_ = m.db.UpdateTunnelStatus(name, "running")
	}
	return nil
}

// Stop stops cloudflared for the named tunnel.
func (m *Manager) Stop(name string) error {
	m.mu.Lock()
	launcher, hasLauncher := m.launchers[name]
	t, ok := m.tunnels[name]
	m.mu.Unlock()
	if !ok {
		return fmt.Errorf("tunnel not found: %s", name)
	}
	if hasLauncher {
		_ = launcher.Stop("cloudflared")
	}
	// Stop by PID file even if manager was recreated (e.g. after app restart).
	_ = process.NewLauncher(t.Dir).Stop("cloudflared")
	m.mu.Lock()
	t.Status = "stopped"
	m.tunnels[name] = t
	delete(m.launchers, name)
	m.mu.Unlock()
	if m.db != nil {
		_ = m.db.UpdateTunnelStatus(name, "stopped")
	}
	return nil
}

// Provision creates the tunnel in Cloudflare (requires cert + network) and
// stores the resulting credentials file in the tunnel directory. It updates
// the tunnel config afterwards.
func (m *Manager) Provision(name string) error {
	m.mu.Lock()
	t, ok := m.tunnels[name]
	binary := m.cfg.Binary
	m.mu.Unlock()
	if !ok {
		return fmt.Errorf("tunnel not found: %s", name)
	}
	if binary == "" {
		return fmt.Errorf("cloudflared binary not configured")
	}
	cmd := exec.Command(binary, "tunnel", "create", name)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("cloudflared tunnel create: %w: %s", err, strings.TrimSpace(string(out)))
	}
	text := string(out)
	re := regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)
	match := re.FindString(text)
	if match == "" {
		return fmt.Errorf("could not parse tunnel id from output: %s", strings.TrimSpace(text))
	}
	// cloudflared writes credentials to ~/.cloudflared/<uuid>.json
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	src := filepath.Join(home, ".cloudflared", match+".json")
	data, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("credentials file not found: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(t.CredsPath), 0755); err != nil {
		return err
	}
	if err := os.WriteFile(t.CredsPath, data, 0600); err != nil {
		return err
	}
	m.mu.Lock()
	m.tunnels[name] = t
	m.mu.Unlock()
	if err := m.WriteConfig(t); err != nil {
		return err
	}
	if m.db != nil {
		_ = m.db.UpdateTunnelStatus(name, t.Status)
	}
	return nil
}

// Status returns the stored status for a tunnel.
func (m *Manager) Status(name string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.tunnels[name]
	if !ok {
		return "", fmt.Errorf("tunnel not found: %s", name)
	}
	if t.Status == "" {
		return "stopped", nil
	}
	return t.Status, nil
}
func (m *Manager) Delete(name string) error {
	if err := ValidateTunnelName(name); err != nil {
		return err
	}
	_ = m.Stop(name)
	m.mu.Lock()
	t, ok := m.tunnels[name]
	m.mu.Unlock()
	if ok {
		// Safety: only delete inside the data dir.
		if t.Dir != "" && withinDir(m.cfg.DataDir, t.Dir) {
			_ = os.RemoveAll(t.Dir)
		}
	}
	m.mu.Lock()
	delete(m.tunnels, name)
	delete(m.launchers, name)
	m.mu.Unlock()
	if m.db != nil {
		_ = m.db.DeleteTunnel(name)
	}
	return nil
}
