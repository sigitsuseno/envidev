package runtimes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"envidev/internal/runtimes"
)

func TestNodeVersion(t *testing.T) {
	m := runtimes.NewNode("")
	v, err := m.Version()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(v, "v") {
		t.Fatalf("version = %s", v)
	}
}

func TestNodeRun(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "hello.js")
	if err := os.WriteFile(script, []byte("console.log('hi from node');"), 0644); err != nil {
		t.Fatal(err)
	}
	m := runtimes.NewNode("")
	out, err := m.Run(script)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "hi from node") {
		t.Fatalf("output = %s", out)
	}
}

func TestDetectNode(t *testing.T) {
	res := runtimes.DetectNode(nil)
	if len(res) == 0 {
		t.Fatal("no node detected")
	}
}
