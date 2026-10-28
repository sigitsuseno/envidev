package tunnel

import (
	"strings"
	"testing"
)

// createArgs must pin both the origin cert and the credentials file so an
// existing ~/.cloudflared setup is never read or written.
func TestCreateArgsIsolated(t *testing.T) {
	args := createArgs(`D:\EnvDev\cloudflared\cert.pem`, `D:\EnvDev\tunnels\t1\creds.json`, "t1")
	joined := strings.Join(args, " ")
	for _, want := range []string{
		"tunnel --origincert D:\\EnvDev\\cloudflared\\cert.pem",
		"create --credentials-file D:\\EnvDev\\tunnels\\t1\\creds.json t1",
		"--no-autoupdate",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %q in %q", want, joined)
		}
	}
	if strings.Contains(joined, ".cloudflared") {
		t.Fatalf("args must not reference the global dir: %q", joined)
	}
}

// runArgs must use the per-tunnel config and keep pid/log inside it.
func TestRunArgsIsolated(t *testing.T) {
	args := runArgs(
		`D:\EnvDev\tunnels\t1\config.yml`,
		`D:\EnvDev\tunnels\t1\cloudflared-runtime.pid`,
		`D:\EnvDev\tunnels\t1\cloudflared.log`,
		"t1",
	)
	joined := strings.Join(args, " ")
	for _, want := range []string{
		"--config D:\\EnvDev\\tunnels\\t1\\config.yml",
		"--pidfile D:\\EnvDev\\tunnels\\t1\\cloudflared-runtime.pid",
		"--logfile D:\\EnvDev\\tunnels\\t1\\cloudflared.log",
		"run t1",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %q in %q", want, joined)
		}
	}
}
