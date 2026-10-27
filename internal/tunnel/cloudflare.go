package tunnel

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"envidev/internal/process"
	"envidev/internal/state"
)

// Config holds tunnel manager settings.
type Config struct {
	Binary string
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

// TunnelDir returns the per-tunnel directory.
func (m *Manager) TunnelDir(name string) string {
	return filepath.Join(m.cfg.DataDir, "tunnels", name)
}

// WriteConfig renders the per-tunnel cloudflared config file.
func (m *Manager) WriteConfig(t Tunnel) error {
	if t.ConfigPath == "" {
		return fmt.Errorf("config path not set")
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
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.tunnels[t.Name]; ok {
		return fmt.Errorf("tunnel already exists: %s", t.Name)
	}
	if t.Dir == "" {
		t.Dir = m.TunnelDir(t.Name)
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
		return fmt.Errorf("cloudflared binary not configured")
	}
	launcher := process.NewLauncher(t.Dir)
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
		// best-effort status update not implemented in state; ignore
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
		delete(m.launchers, name)
	}
	m.mu.Lock()
	t.Status = "stopped"
	m.tunnels[name] = t
	m.mu.Unlock()
	return nil
}

// Delete removes a tunnel (stops, deletes files, DB row).
func (m *Manager) Delete(name string) error {
	_ = m.Stop(name)
	m.mu.Lock()
	t, ok := m.tunnels[name]
	m.mu.Unlock()
	if ok {
		_ = os.RemoveAll(t.Dir)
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
