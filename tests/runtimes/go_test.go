package runtimes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"envidev/internal/runtimes"
)

func TestGoVersion(t *testing.T) {
	m := runtimes.NewGo("")
	v, err := m.Version()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(v, "go") {
		t.Fatalf("version = %s", v)
	}
}

func TestGoRun(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\nimport \"fmt\"\nfunc main(){fmt.Println(\"hi from go\")}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	m := runtimes.NewGo("")
	if err := m.ModInit(dir, "example.com/tmp"); err != nil {
		t.Fatal(err)
	}
	out, err := m.RunInDir(dir, ".")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "hi from go") {
		t.Fatalf("output = %s", out)
	}
}

func TestDetectGo(t *testing.T) {
	res := runtimes.DetectGo(nil)
	if len(res) == 0 {
		t.Fatal("no go detected")
	}
}
