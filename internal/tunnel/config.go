package tunnel

import (
	"bytes"
	"text/template"
)

// RenderConfig returns the cloudflared config.yml content for a tunnel.
func RenderConfig(t Tunnel) (string, error) {
	tpl := `tunnel: {{.Name}}
credentials-file: {{.CredsPath}}

ingress:
  - hostname: {{.Hostname}}
    service: http://127.0.0.1:{{.Port}}
  - service: http_status:404
`
	tmpl, err := template.New("tunnel").Parse(tpl)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, t); err != nil {
		return "", err
	}
	return buf.String(), nil
}
