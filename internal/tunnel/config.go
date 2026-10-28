package tunnel

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"
)

// RenderConfig returns the cloudflared config.yml content for a tunnel.
func RenderConfig(t Tunnel) (string, error) {
	if strings.TrimSpace(t.Name) == "" {
		return "", fmt.Errorf("tunnel name required")
	}
	if t.Port < 1 || t.Port > 65535 {
		return "", fmt.Errorf("invalid port %d", t.Port)
	}
	service := strings.TrimSpace(t.Service)
	var upstream string
	switch {
	case strings.HasPrefix(service, "http://") || strings.HasPrefix(service, "https://"):
		upstream = service
	default:
		upstream = fmt.Sprintf("http://127.0.0.1:%d", t.Port)
	}
	// Quote paths: Windows paths contain backslashes and drive colons.
	data := struct {
		Name      string
		CredsPath string
		Hostname  string
		Upstream  string
	}{
		Name:      t.Name,
		CredsPath: strings.ReplaceAll(t.CredsPath, "\\", "/"),
		Hostname:  t.Hostname,
		Upstream:  upstream,
	}
	tpl := `tunnel: {{.Name}}
credentials-file: "{{.CredsPath}}"

ingress:
  - hostname: {{.Hostname}}
    service: {{.Upstream}}
  - service: http_status:404
`
	tmpl, err := template.New("tunnel").Parse(tpl)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
