package projects

import (
	"os"
	"path/filepath"
	"testing"

	"envidev/internal/projects"
)

func TestScaffoldPHP(t *testing.T) {
	dir := t.TempDir()
	p, err := projects.Scaffold(dir, "myphp", projects.TypePHP)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(p, "index.php")); err != nil {
		t.Fatal(err)
	}
}

func TestScaffoldGo(t *testing.T) {
	dir := t.TempDir()
	p, err := projects.Scaffold(dir, "mygo", projects.TypeGo)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"main.go", "go.mod"} {
		if _, err := os.Stat(filepath.Join(p, f)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestScaffoldNode(t *testing.T) {
	dir := t.TempDir()
	p, err := projects.Scaffold(dir, "mynode", projects.TypeNode)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"index.js", "package.json"} {
		if _, err := os.Stat(filepath.Join(p, f)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestScaffoldUnknownType(t *testing.T) {
	dir := t.TempDir()
	if _, err := projects.Scaffold(dir, "x", projects.Type("nope")); err == nil {
		t.Fatal("expected error")
	}
}
