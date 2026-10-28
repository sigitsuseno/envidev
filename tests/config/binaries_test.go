package config

import (
	"os"
	"path/filepath"
	"testing"

	"envidev/internal/config"
)

// testBin creates bin/<tool>/<nested>/<name> and returns the bin dir.
func testBin(t *testing.T, layout map[string][]string) string {
	t.Helper()
	bin := t.TempDir()
	for sub, names := range layout {
		dir := filepath.Join(bin, sub)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, n := range names {
			if err := os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o755); err != nil {
				t.Fatal(err)
			}
		}
	}
	return bin
}

// The caller's name order must win over directory walk order, otherwise
// redis-server gets shadowed by redis-cli and php.exe by php-cgi.exe.
func TestResolveBinaryPriority(t *testing.T) {
	bin := testBin(t, map[string][]string{
		"redis": {"redis-benchmark.exe", "redis-cli.exe", "redis-server.exe"},
		"php":   {"php-cgi.exe", "php.exe"},
	})
	if got := config.ResolveBinary(bin, "redis-server.exe", "redis-server", "redis-cli.exe"); filepath.Base(got) != "redis-server.exe" {
		t.Fatalf("redis resolved to %q", got)
	}
	if got := config.ResolveBinary(bin, "php.exe", "php-cgi.exe", "php"); filepath.Base(got) != "php.exe" {
		t.Fatalf("php resolved to %q", got)
	}
}

// Nested layouts (bin/<tool>/<name>-<ver>/<exe>) must still be found.
func TestResolveBinaryNested(t *testing.T) {
	bin := testBin(t, map[string][]string{
		filepath.Join("nginx", "nginx-1.30.6"): {"nginx.exe"},
	})
	if got := config.ResolveBinary(bin, "nginx.exe", "nginx"); got == "" {
		t.Fatal("nested nginx.exe not found")
	}
	if got := config.ResolveBinary(bin, "missing.exe"); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}
