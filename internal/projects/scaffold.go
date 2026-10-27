package projects

import (
	"fmt"
	"os"
	"path/filepath"
)

// Type identifies a project template.
type Type string

const (
	TypePHP  Type = "php"
	TypeGo   Type = "go"
	TypeNode Type = "node"
)

// Scaffold creates a project folder from a template under rootDir and returns
// the project path.
func Scaffold(rootDir, name string, ptype Type) (string, error) {
	if name == "" {
		return "", fmt.Errorf("project name required")
	}
	if rootDir == "" {
		return "", fmt.Errorf("root dir required")
	}
	projectDir := filepath.Join(rootDir, name)
	if err := os.MkdirAll(projectDir, 0755); err != nil {
		return "", err
	}

	switch ptype {
	case TypePHP:
		if err := os.WriteFile(filepath.Join(projectDir, "index.php"), []byte("<?php\n// "+name+"\necho \"Hello from "+name+"\";\n"), 0644); err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(projectDir, ".env.example"), []byte("APP_NAME="+name+"\n"), 0644); err != nil {
			return "", err
		}
	case TypeGo:
		if err := os.WriteFile(filepath.Join(projectDir, "go.mod"), []byte("module "+name+"\n\ngo 1.27\n"), 0644); err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(projectDir, "main.go"), []byte("package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Hello from "+name+"\")\n}\n"), 0644); err != nil {
			return "", err
		}
	case TypeNode:
		if err := os.WriteFile(filepath.Join(projectDir, "package.json"), []byte("{\n  \"name\": \""+name+"\",\n  \"version\": \"1.0.0\",\n  \"main\": \"index.js\",\n  \"scripts\": { \"start\": \"node index.js\" }\n}\n"), 0644); err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(projectDir, "index.js"), []byte("console.log('Hello from "+name+"');\n"), 0644); err != nil {
			return "", err
		}
	default:
		return "", fmt.Errorf("unknown project type: %s", ptype)
	}
	return projectDir, nil
}
