package tunnel

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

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
			ConfigPath: filepath.Join(m.TunnelDir(st.Name), "config.yml"),
			CredsPath:  filepath.Join(m.TunnelDir(st.Name), "creds.json"),
			Status:     st.Status,
		}
		// Never trust stored absolute paths: derive them from the current data
		// dir so a copied/moved portable folder keeps working, then rewrite the
		// config with the new paths.
		_ = m.WriteConfig(t)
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
	if m.cfg.DataDir != "" && !withinDir(m.cfg.DataDir, t.CredsPath) {
		return fmt.Errorf("credentials path escapes data dir: %s", t.CredsPath)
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
	if _, err := os.Stat(t.CredsPath); err != nil {
		return fmt.Errorf("tunnel %q is not provisioned yet (missing credentials file).\n\nClick Provision first (needs Cloudflare login).", name)
	}
	launcher := process.NewLauncher(t.Dir)
	if launcher.IsRunning("cloudflared") {
		return fmt.Errorf("tunnel already running: %s", name)
	}
	pidFile := filepath.Join(t.Dir, "cloudflared-runtime.pid")
	logFile := filepath.Join(t.Dir, "cloudflared.log")
	if _, err := launcher.Start(process.LaunchSpec{
		Name: "cloudflared",
		Exe:  m.cfg.Binary,
		Args: runArgs(t.ConfigPath, pidFile, logFile, name),
	}); err != nil {
		return err
	}
	// cloudflared exits quickly on bad config/credentials; surface the real
	// error instead of leaving a stale "running" row.
	time.Sleep(1200 * time.Millisecond)
	if !launcher.IsRunning("cloudflared") {
		m.mu.Lock()
		t.Status = "error"
		m.tunnels[name] = t
		m.mu.Unlock()
		if m.db != nil {
			_ = m.db.UpdateTunnelStatus(name, "error")
		}
		return fmt.Errorf("cloudflared exited immediately.%s", logTail(logFile))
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
//
// Everything stays inside the app data dir: the origin cert is passed with
// --origincert and the credentials are written with --credentials-file, so an
// existing ~/.cloudflared setup on the same PC is never touched.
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
	if err := m.EnsureCert(); err != nil {
		return err
	}
	if m.cfg.DataDir != "" && !withinDir(m.cfg.DataDir, t.CredsPath) {
		return fmt.Errorf("credentials path escapes data dir: %s", t.CredsPath)
	}
	if _, err := os.Stat(t.CredsPath); err == nil {
		return fmt.Errorf("tunnel %q is already provisioned (%s exists).\n\nDelete the credentials file to re-provision, or use another tunnel name.", name, t.CredsPath)
	}
	if err := os.MkdirAll(filepath.Dir(t.CredsPath), 0755); err != nil {
		return err
	}

	cmd := exec.Command(binary, createArgs(m.CertPath(), t.CredsPath, name)...)
	out, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(out))
	if err != nil {
		if strings.Contains(strings.ToLower(text), "already exists") {
			return fmt.Errorf("a tunnel named %q already exists in your Cloudflare account.\n\nTunnel names are account-wide, so pick a different name here (EnvDev will not reuse another installation's tunnel).\n\ncloudflared: %s", name, text)
		}
		return fmt.Errorf("cloudflared tunnel create: %w: %s", err, text)
	}
	id := credsTunnelID(t.CredsPath)
	if id == "" {
		// Fallback: parse the UUID from the CLI output.
		re := regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)
		id = re.FindString(text)
	}
	if id == "" {
		return fmt.Errorf("could not determine tunnel id from output: %s", text)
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

// createArgs builds the cloudflared arguments for provisioning. The cert and
// credentials paths are explicit so no global ~/.cloudflared file is used.
func createArgs(certPath, credsPath, name string) []string {
	return []string{
		"tunnel",
		"--origincert", certPath,
		"--no-autoupdate",
		"create",
		"--credentials-file", credsPath,
		name,
	}
}

// runArgs builds the cloudflared arguments for running a tunnel. Config, PID
// and log files all live in the per-tunnel directory.
func runArgs(confPath, pidFile, logFile, name string) []string {
	return []string{
		"tunnel",
		"--config", confPath,
		"--no-autoupdate",
		"--pidfile", pidFile,
		"--logfile", logFile,
		"run", name,
	}
}

// credsTunnelID reads the tunnel UUID from a cloudflared credentials file.
func credsTunnelID(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var c struct {
		TunnelID string `json:"TunnelID"`
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return ""
	}
	return strings.TrimSpace(c.TunnelID)
}

// logTail returns the tail of a log file for error messages.
func logTail(path string) string {
	b, err := os.ReadFile(path)
	if err != nil || len(b) == 0 {
		return ""
	}
	const max = 1500
	if len(b) > max {
		b = b[len(b)-max:]
	}
	return "\n\ncloudflared.log:\n" + strings.TrimSpace(string(b))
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
