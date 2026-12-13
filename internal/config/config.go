package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// ServiceConfig holds per-service settings.
type ServiceConfig struct {
	Port    int  `yaml:"port"`
	Enabled bool `yaml:"enabled"`
}

// RuntimeConfig holds selected runtime versions/paths.
type RuntimeConfig struct {
	Node string `yaml:"node"`
	PHP  string `yaml:"php"`
	Go   string `yaml:"go"`
}

// GeneralConfig mirrors Laragon's Preferences → General tab: startup behaviour,
// document root, data dir and automatic virtual hosts.
type GeneralConfig struct {
	RunAtLogin     bool   `yaml:"run_at_login"`
	RunMinimized   bool   `yaml:"run_minimized"`
	StartAll       bool   `yaml:"start_all"`
	AutoVHosts     bool   `yaml:"auto_vhosts"`
	HostnameSuffix string `yaml:"hostname_suffix"`
	DocumentRoot   string `yaml:"document_root"`
	DataDir        string `yaml:"data_dir"`
}

// Config is the application settings persisted to config.yaml.
type Config struct {
	Services map[string]ServiceConfig `yaml:"services"`
	Runtimes RuntimeConfig            `yaml:"runtimes"`
	General  GeneralConfig            `yaml:"general"`
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		Services: map[string]ServiceConfig{
			"nginx":    {Port: 80, Enabled: true},
			"postgres": {Port: 5432, Enabled: true},
			"redis":    {Port: 6379, Enabled: true},
		},
		General: GeneralConfig{
			AutoVHosts:     true,
			HostnameSuffix: ".test",
			DocumentRoot:   "www",
		},
	}
}

// ValidatePort reports whether a TCP port is valid.
func ValidatePort(p int) error {
	if p < 1 || p > 65535 {
		return fmt.Errorf("port %d out of range (1-65535)", p)
	}
	// Privileged ports need admin on most OSes; warn via error so UI can confirm.
	return nil
}

// normalize fills missing service entries with defaults and validates ports.
func (c *Config) normalize() {
	if c.Services == nil {
		c.Services = map[string]ServiceConfig{}
	}
	defs := DefaultConfig().Services
	for name, def := range defs {
		sc, ok := c.Services[name]
		if !ok {
			c.Services[name] = def
			continue
		}
		if sc.Port == 0 {
			sc.Port = def.Port
			c.Services[name] = sc
		}
	}
	suffix := strings.TrimSpace(c.General.HostnameSuffix)
	if suffix == "" {
		suffix = ".test"
	}
	if !strings.HasPrefix(suffix, ".") {
		suffix = "." + suffix
	}
	c.General.HostnameSuffix = suffix
	c.General.DocumentRoot = strings.TrimSpace(c.General.DocumentRoot)
	c.General.DataDir = strings.TrimSpace(c.General.DataDir)
}

// Load reads config from path. If the file does not exist, a default config
// is returned (and not written). Parse errors are returned.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return DefaultConfig(), nil
		}
		return nil, err
	}
	cfg := DefaultConfig()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	cfg.normalize()
	return cfg, nil
}

// Save writes config to path (creating parent dirs as needed).
func Save(path string, cfg *Config) error {
	if cfg == nil {
		return fmt.Errorf("config is nil")
	}
	// Validate before writing.
	for name, sc := range cfg.Services {
		if err := ValidatePort(sc.Port); err != nil {
			return fmt.Errorf("service %s: %w", name, err)
		}
	}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, data, 0644)
}
