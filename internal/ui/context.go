package ui

import (
	"path/filepath"
	"strconv"
	"strings"

	"envidev/internal/config"
	"envidev/internal/services"
	"envidev/internal/state"
	"envidev/internal/tunnel"

	"fyne.io/fyne/v2"
)

// Context holds shared application state for UI views.
type Context struct {
	Paths    *config.Paths
	Config   *config.Config
	DB       *state.DB
	Services *services.Manager
	Tunnels  *tunnel.Manager
	App      fyne.App
	Window   fyne.Window
}

// DocumentRoot resolves Preferences → General → Document Root, falling back
// to <root>\projects (the portable default).
func (c *Context) DocumentRoot() string {
	if c == nil || c.Paths == nil {
		return ""
	}
	if c.Config != nil {
		if v := strings.TrimSpace(c.Config.General.DocumentRoot); v != "" {
			return c.Paths.ResolvePath(v)
		}
	}
	return c.Paths.Projects
}

// HostnameFor applies the configured virtual-host suffix to a project name.
func (c *Context) HostnameFor(name string) string {
	suffix := ".test"
	if c != nil && c.Config != nil {
		if s := strings.TrimSpace(c.Config.General.HostnameSuffix); s != "" {
			suffix = s
		}
	}
	return name + suffix
}

// AutoVHosts reports whether project creation should register a vhost.
func (c *Context) AutoVHosts() bool {
	if c == nil || c.Config == nil {
		return true
	}
	return c.Config.General.AutoVHosts
}

// NginxPort returns the configured nginx port (default 80).
func (c *Context) NginxPort() int {
	if c != nil && c.Config != nil {
		if sc, ok := c.Config.Services["nginx"]; ok && sc.Port >= 1 && sc.Port <= 65535 {
			return sc.Port
		}
	}
	return 80
}

// WebURL is the local URL served by nginx.
func (c *Context) WebURL() string {
	port := c.NginxPort()
	if port == 80 {
		return "http://localhost"
	}
	return "http://localhost:" + strconv.Itoa(port)
}

// ResolveProjectPath turns a stored project path into an absolute path.
func (c *Context) ResolveProjectPath(p string) string {
	if p == "" || c == nil || c.Paths == nil {
		return p
	}
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(c.Paths.Root, p)
}
