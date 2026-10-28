package projects

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Type identifies a project template.
type Type string

const (
	TypePHP  Type = "php"
	TypeGo   Type = "go"
	TypeNode Type = "node"
)

var validName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

// reserved Windows file names (case-insensitive).
var reservedNames = map[string]bool{
	"con": true, "prn": true, "aux": true, "nul": true,
	"com1": true, "com2": true, "com3": true, "com4": true, "com5": true,
	"com6": true, "com7": true, "com8": true, "com9": true,
	"lpt1": true, "lpt2": true, "lpt3": true, "lpt4": true, "lpt5": true,
	"lpt6": true, "lpt7": true, "lpt8": true, "lpt9": true,
}

// ValidateName checks a project name for filesystem + template safety.
func ValidateName(name string) error {
	if name == "" {
		return fmt.Errorf("project name required")
	}
	if len(name) > 64 {
		return fmt.Errorf("project name too long (max 64)")
	}
	if strings.ContainsAny(name, `/\:.?*"<>| `) || strings.Contains(name, "..") {
		return fmt.Errorf("invalid project name: %s (use letters, numbers, - _)", name)
	}
	if !validName.MatchString(name) {
		return fmt.Errorf("invalid project name: %s (must start with letter/digit, only [A-Za-z0-9_-])", name)
	}
	if reservedNames[strings.ToLower(name)] {
		return fmt.Errorf("project name is reserved on Windows: %s", name)
	}
	if strings.HasSuffix(name, ".") {
		return fmt.Errorf("project name cannot end with a dot")
	}
	return nil
}

// Scaffold creates a project folder from a template under rootDir and returns
// the project path.
func Scaffold(rootDir, name string, ptype Type) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", err
	}
	if rootDir == "" {
		return "", fmt.Errorf("root dir required")
	}
	switch ptype {
	case TypePHP, TypeGo, TypeNode:
		// ok
	default:
		return "", fmt.Errorf("unknown project type: %s", ptype)
	}
	projectDir := filepath.Join(rootDir, name)
	if info, err := os.Stat(projectDir); err == nil {
		if info.IsDir() {
			return "", fmt.Errorf("project already exists: %s", projectDir)
		}
		return "", fmt.Errorf("path exists and is not a directory: %s", projectDir)
	} else if !os.IsNotExist(err) {
		return "", err
	}
	if err := os.MkdirAll(projectDir, 0755); err != nil {
		return "", err
	}
	// On any template failure, remove the empty dir to avoid litter.
	writeFile := func(path, content string) error {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			_ = os.RemoveAll(projectDir)
			return err
		}
		return nil
	}

	switch ptype {
	case TypePHP:
		if err := writeFile(filepath.Join(projectDir, "index.php"), "<?php\n// "+name+"\necho \"Hello from "+name+"\";\n"); err != nil {
			return "", err
		}
		if err := writeFile(filepath.Join(projectDir, ".env.example"), "APP_NAME="+name+"\n"); err != nil {
			return "", err
		}
	case TypeGo:
		if err := writeFile(filepath.Join(projectDir, "go.mod"), "module "+name+"\n\ngo 1.27\n"); err != nil {
			return "", err
		}
		if err := writeFile(filepath.Join(projectDir, "main.go"), "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"Hello from "+name+"\")\n}\n"); err != nil {
			return "", err
		}
	case TypeNode:
		// name already validated: safe to embed in JSON.
		if err := writeFile(filepath.Join(projectDir, "package.json"), "{\n  \"name\": \""+name+"\",\n  \"version\": \"1.0.0\",\n  \"main\": \"index.js\",\n  \"scripts\": { \"start\": \"node index.js\" }\n}\n"); err != nil {
			return "", err
		}
		if err := writeFile(filepath.Join(projectDir, "index.js"), "console.log('Hello from "+name+"');\n"); err != nil {
			return "", err
		}
	}
	return projectDir, nil
}
