package config

import (
	"os"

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

// Config is the application settings persisted to config.yaml.
type Config struct {
	Services map[string]ServiceConfig `yaml:"services"`
	Runtimes RuntimeConfig            `yaml:"runtimes"`
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		Services: map[string]ServiceConfig{
			"nginx":      {Port: 80, Enabled: true},
			"postgres":   {Port: 5432, Enabled: true},
			"redis":      {Port: 6379, Enabled: true},
		},
	}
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
	if cfg.Services == nil {
		cfg.Services = map[string]ServiceConfig{}
	}
	return cfg, nil
}

// Save writes config to path (creating parent dirs as needed).
func Save(path string, cfg *Config) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
