package runtimes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"envidev/internal/runtimes"
)

func TestPHPVersion(t *testing.T) {
	m := runtimes.NewPHP("D:/xampp/php/php.exe")
	v, err := m.Version()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToLower(v), "php") {
		t.Fatalf("version = %s", v)
	}
}

func TestPHPRun(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "hello.php")
	if err := os.WriteFile(script, []byte("<?php echo 'hi from php';"), 0644); err != nil {
		t.Fatal(err)
	}
	m := runtimes.NewPHP("D:/xampp/php/php.exe")
	out, err := m.Run(script)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "hi from php") {
		t.Fatalf("output = %s", out)
	}
}

func TestDetectPHP(t *testing.T) {
	res := runtimes.DetectPHP([]string{"D:/xampp/php"})
	if len(res) == 0 {
		t.Fatal("no php detected")
	}
}
