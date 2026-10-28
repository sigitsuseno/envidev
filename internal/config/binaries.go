package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ResolveBinary finds an executable by checking, in order:
//  1. exact path (if it exists)
//  2. <binDir>/<name> directly
//  3. recursive search under binDir (max 3 levels, e.g. bootstrap extracts to bin/<tool>/...)
//  4. PATH via exec.LookPath
//
// Returns "" when not found. names should include both "foo.exe" and "foo".
func ResolveBinary(binDir string, names ...string) string {
	for _, n := range names {
		if n == "" {
			continue
		}
		if isFile(n) {
			return n
		}
	}
	if binDir != "" {
		for _, n := range names {
			if n == "" {
				continue
			}
			candidate := filepath.Join(binDir, filepath.Base(n))
			if isFile(candidate) {
				return candidate
			}
		}
		if found := searchTree(binDir, names, 3); len(found) > 0 {
			// Respect the caller's priority order: names[0] wins even when
			// another wanted binary sorts first on disk (e.g. php.exe vs
			// php-cgi.exe, redis-server.exe vs redis-cli.exe).
			for _, n := range names {
				if n == "" {
					continue
				}
				if p := found[strings.ToLower(filepath.Base(n))]; p != "" {
					return p
				}
			}
		}	}
	for _, n := range names {
		if n == "" {
			continue
		}
		if p, err := exec.LookPath(n); err == nil && isFile(p) {
			return p
		}
		// Also try base name (handles absolute candidate inputs).
		base := filepath.Base(n)
		if base != n {
			if p, err := exec.LookPath(base); err == nil && isFile(p) {
				return p
			}
		}
	}
	return ""
}

func isFile(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

// searchTree looks for any of names (matched by base name, case-insensitive
// on Windows) up to maxDepth levels under root. It returns every wanted binary
// it found, keyed by lower-case base name.
func searchTree(root string, names []string, maxDepth int) map[string]string {
	want := map[string]bool{}
	for _, n := range names {
		want[strings.ToLower(filepath.Base(n))] = true
	}
	found := map[string]string{}
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		if rel != "." && len(strings.Split(rel, string(filepath.Separator))) > maxDepth+1 {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.IsDir() {
			key := strings.ToLower(d.Name())
			if want[key] {
				if _, ok := found[key]; !ok {
					found[key] = path
				}
			}
		}
		return nil
	})
	return found
}

// MissingBinaryHint builds a user-friendly message pointing at the bin dir
// and bootstrap script.
func MissingBinaryHint(binDir, exe string) string {
	if binDir == "" {
		binDir = "(bin dir unknown)"
	}
	return exe + " not found.\n\nLooked in:\n- " + binDir + " (including subfolders)\n- PATH\n\nFix:\n1. Run: scripts\\bootstrap.ps1 -BinDir \"" + binDir + "\"\n2. Or copy " + exe + " into that folder.\n3. Then press Refresh / try Start again."
}
