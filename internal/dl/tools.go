package dl

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Tool describes one downloadable binary package.
type Tool struct {
	// ID is the install directory name under Bin and the install key.
	ID string
	// Label shown in the UI.
	Label string
	// Exes are the executable base names used for detection after install.
	Exes []string
	// Kind is "zip" or "exe".
	Kind string
	// Homepage is the vendor page (shown for manual installs).
	Homepage string
	// Manual, when true, means no reliable auto-download exists.
	Manual bool
	// ManualNote guides the user for manual installs.
	ManualNote string
}

// DownloadSpec is a resolved downloadable artifact.
type DownloadSpec struct {
	ToolID   string
	Version  string
	URL      string
	Filename string
	Size     int64
}

// Tools lists all managed binary packages in display order.
func Tools() []Tool {
	return []Tool{
		{ID: "nginx", Label: "nginx", Exes: []string{"nginx.exe", "nginx"}, Kind: "zip", Homepage: "https://nginx.org/en/download.html"},
		{ID: "redis", Label: "redis-server", Exes: []string{"redis-server.exe", "redis-server", "redis-cli.exe"}, Kind: "zip", Homepage: "https://github.com/tporadowski/redis/releases"},
		{ID: "postgres", Label: "PostgreSQL", Exes: []string{"initdb.exe", "pg_ctl.exe", "psql.exe"}, Kind: "zip", Homepage: "https://www.enterprisedb.com/downloads/postgres-postgresql-downloads",
			Manual:     true,
			ManualNote: "Unduh paket binaries ZIP Windows 64-bit dari EDB (butuh login gratis), lalu ekstrak initdb.exe, pg_ctl.exe, psql.exe + DLL ke folder Bin. Ukuran ~200MB+, jadi tidak diunduh otomatis."},
		{ID: "node", Label: "Node.js (LTS)", Exes: []string{"node.exe", "node"}, Kind: "zip", Homepage: "https://nodejs.org/en/download"},
		{ID: "php", Label: "PHP (Windows)", Exes: []string{"php.exe", "php-cgi.exe", "php"}, Kind: "zip", Homepage: "https://windows.php.net/download/"},
		{ID: "go", Label: "Go toolchain", Exes: []string{"go.exe", "go"}, Kind: "zip", Homepage: "https://go.dev/dl/"},
		{ID: "cloudflared", Label: "cloudflared", Exes: []string{"cloudflared.exe", "cloudflared"}, Kind: "exe", Homepage: "https://developers.cloudflare.com/cloudflare-one/connections/connect-networks/downloads/"},
	}
}

// ToolByID returns the tool definition or nil.
func ToolByID(id string) *Tool {
	for _, t := range Tools() {
		if t.ID == id {
			t := t
			return &t
		}
	}
	return nil
}

// Pinned fallbacks used when the network/API is unavailable.
var pinned = map[string]DownloadSpec{
	"nginx":       {ToolID: "nginx", Version: "1.26.2 (pinned)", URL: "https://nginx.org/download/nginx-1.26.2.zip", Filename: "nginx-1.26.2.zip"},
	"redis":       {ToolID: "redis", Version: "5.0.14.1 (pinned)", URL: "https://github.com/tporadowski/redis/releases/download/v5.0.14.1/Redis-x64-5.0.14.1.zip", Filename: "Redis-x64-5.0.14.1.zip"},
	"node":        {ToolID: "node", Version: "v20.18.1 (pinned)", URL: "https://nodejs.org/dist/v20.18.1/node-v20.18.1-win-x64.zip", Filename: "node-v20.18.1-win-x64.zip"},
	"php":         {ToolID: "php", Version: "8.5.12-1 (pinned)", URL: "https://downloads.php.net/~windows/releases/php-8.5.12-1-Win32-vs17-x64.zip", Filename: "php-8.5.12-1-Win32-vs17-x64.zip"},
	"go":          {ToolID: "go", Version: "go1.27.3 (pinned)", URL: "https://dl.google.com/go/go1.27.3.windows-amd64.zip", Filename: "go1.27.3.windows-amd64.zip"},
	"cloudflared": {ToolID: "cloudflared", Version: "latest", URL: "https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-windows-amd64.exe", Filename: "cloudflared-windows-amd64.exe"},
}

// ResolveDownload determines the download URL for a tool by querying its
// official source. Falls back to pinned URLs on network/API failure.
func ResolveDownload(ctx context.Context, id string) (DownloadSpec, error) {
	t := ToolByID(id)
	if t == nil {
		return DownloadSpec{}, fmt.Errorf("unknown tool: %s", id)
	}
	if t.Manual {
		return DownloadSpec{}, fmt.Errorf("%s needs manual install: %s", t.Label, t.ManualNote)
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var spec DownloadSpec
	var err error
	switch id {
	case "nginx":
		spec, err = resolveNginx(ctx)
	case "node":
		spec, err = resolveNode(ctx)
	case "go":
		spec, err = resolveGo(ctx)
	case "php":
		spec, err = resolvePHP(ctx)
	case "redis":
		spec, err = resolveRedis(ctx)
	case "cloudflared":
		spec = pinned["cloudflared"]
	default:
		err = fmt.Errorf("no resolver for %s", id)
	}
	if err != nil {
		if p, ok := pinned[id]; ok {
			p.Version += " — auto-detect failed, using fallback"
			return p, nil
		}
		return DownloadSpec{}, err
	}
	return spec, nil
}

// --- nginx (source: https://nginx.org, official; the github mirror has no binaries) ---

var nginxRe = regexp.MustCompile(`nginx-(\d+\.\d+\.\d+)\.zip`)

// ParseNginxStable extracts the stable version from the nginx download page.
// It prefers the "Stable version" section, falling back to the first match.
func ParseNginxStable(html string) (version string, err error) {
	idx := strings.Index(strings.ToLower(html), "stable version")
	search := html
	if idx >= 0 {
		search = html[idx:]
	}
	m := nginxRe.FindStringSubmatch(search)
	if m == nil {
		m = nginxRe.FindStringSubmatch(html)
	}
	if m == nil {
		return "", fmt.Errorf("no nginx zip link found")
	}
	return m[1], nil
}

func resolveNginx(ctx context.Context) (DownloadSpec, error) {
	html, err := fetchText(ctx, "https://nginx.org/en/download.html")
	if err != nil {
		return DownloadSpec{}, err
	}
	ver, err := ParseNginxStable(html)
	if err != nil {
		return DownloadSpec{}, err
	}
	file := "nginx-" + ver + ".zip"
	return DownloadSpec{ToolID: "nginx", Version: ver, URL: "https://nginx.org/download/" + file, Filename: file}, nil
}

// --- node (source: https://nodejs.org/dist/index.json) ---

type nodeEntry struct {
	Version string   `json:"version"`
	LTS     any      `json:"lts"`
	Files   []string `json:"files"`
}

// ParseNodeLTS returns the newest LTS version + win-x64 zip URL.
func ParseNodeLTS(data []byte) (version, url string, err error) {
	var entries []nodeEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return "", "", err
	}
	for _, e := range entries {
		if !isTruthyLTS(e.LTS) {
			continue
		}
		hasZip := false
		for _, f := range e.Files {
			if f == "win-x64-zip" {
				hasZip = true
				break
			}
		}
		if !hasZip || e.Version == "" {
			continue
		}
		// Actual artifact: node-v20.18.1-win-x64.zip (keeps the v prefix).
		file := "node-" + e.Version + "-win-x64.zip"
		return e.Version, "https://nodejs.org/dist/" + e.Version + "/" + file, nil
	}
	return "", "", fmt.Errorf("no LTS node release found")
}

func isTruthyLTS(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		s := strings.ToLower(strings.TrimSpace(t))
		return s != "" && s != "false"
	default:
		return false
	}
}

func resolveNode(ctx context.Context) (DownloadSpec, error) {
	req, err := httpNewGet(ctx, "https://nodejs.org/dist/index.json")
	if err != nil {
		return DownloadSpec{}, err
	}
	resp, err := apiClient.Do(req)
	if err != nil {
		return DownloadSpec{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return DownloadSpec{}, fmt.Errorf("nodejs index: HTTP %d", resp.StatusCode)
	}
	dec, err := ioReadAll(resp.Body, 8<<20)
	if err != nil {
		return DownloadSpec{}, err
	}
	ver, url, err := ParseNodeLTS(dec)
	if err != nil {
		return DownloadSpec{}, err
	}
	return DownloadSpec{ToolID: "node", Version: ver + " (LTS)", URL: url, Filename: "node-" + ver + "-win-x64.zip"}, nil
}

// --- go (source: https://go.dev/dl/?mode=json) ---

type goFile struct {
	Filename string `json:"filename"`
	OS       string `json:"os"`
	Arch     string `json:"arch"`
	Kind     string `json:"kind"`
}
type goEntry struct {
	Version string   `json:"version"`
	Stable  bool     `json:"stable"`
	Files   []goFile `json:"files"`
}

// ParseGoStable returns the windows/amd64 archive filename of the newest stable.
func ParseGoStable(data []byte) (filename string, err error) {
	var entries []goEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return "", err
	}
	for _, e := range entries {
		if !e.Stable {
			continue
		}
		for _, f := range e.Files {
			if f.OS == "windows" && f.Arch == "amd64" && f.Kind == "archive" {
				return f.Filename, nil
			}
		}
		return "", fmt.Errorf("stable go release has no windows/amd64 archive")
	}
	return "", fmt.Errorf("no stable go release found")
}

func resolveGo(ctx context.Context) (DownloadSpec, error) {
	var entries []goEntry
	if err := fetchJSON(ctx, "https://go.dev/dl/?mode=json", &entries); err != nil {
		return DownloadSpec{}, err
	}
	raw, _ := json.Marshal(entries)
	file, err := ParseGoStable(raw)
	if err != nil {
		return DownloadSpec{}, err
	}
	return DownloadSpec{ToolID: "go", Version: fileVersion(file), URL: "https://dl.google.com/go/" + file, Filename: file}, nil
}

func fileVersion(file string) string {
	// go1.27.3.windows-amd64.zip -> go1.27.3
	for _, marker := range []string{".windows", ".linux", ".darwin"} {
		if i := strings.Index(file, marker); i > 0 {
			return file[:i]
		}
	}
	if i := strings.LastIndex(file, "."); i > 0 {
		return file[:i]
	}
	return file
}

// --- php (source: https://windows.php.net/download, official windows builds) ---

var phpRe = regexp.MustCompile(`(?:https?://[^"'\s<>]+|/[^"'\s<>]+)?(php-(\d+\.\d+\.\d+(?:-\d+)?)-Win32-vs\d+-x64\.zip)`)

// ParsePHPZip picks the newest x64 release zip link from a download page.
// Links may be absolute (https://downloads.php.net/...), site-relative
// (/downloads/releases/...) or bare file names.
// Thread-safe (non-NTS) builds are preferred; NTS archives do not match phpRe.
func ParsePHPZip(html string) (file, url string, err error) {
	matches := phpRe.FindAllStringSubmatch(html, -1)
	if len(matches) == 0 {
		return "", "", fmt.Errorf("no php x64 zip link found")
	}
	best := 0
	for i, m := range matches {
		if compareSemver(m[2], matches[best][2]) > 0 {
			best = i
		}
	}
	m := matches[best]
	file = m[1]   // php-<ver>-Win32-vsNN-x64.zip
	link := m[0]  // may include the full href or a site-relative path
	u := link
	switch {
	case strings.HasPrefix(link, "http"):
		// already absolute
	case strings.HasPrefix(link, "/"):
		u = "https://windows.php.net" + link
	default:
		u = "https://windows.php.net/downloads/releases/" + file
	}
	return file, u, nil
}

func compareSemver(a, b string) int {
	av, ar := parsePHPVersion(a)
	bv, br := parsePHPVersion(b)
	for i := 0; i < 3; i++ {
		if av[i] != bv[i] {
			if av[i] > bv[i] {
				return 1
			}
			return -1
		}
	}
	if ar != br {
		if ar > br {
			return 1
		}
		return -1
	}
	return 0
}

// parsePHPVersion splits "8.5.12-1" into numeric parts and a revision.
func parsePHPVersion(v string) ([3]int, int) {
	var nums [3]int
	rev := 0
	if i := strings.Index(v, "-"); i >= 0 {
		rev, _ = strconv.Atoi(v[i+1:])
		v = v[:i]
	}
	for i, p := range strings.Split(v, ".") {
		if i >= 3 {
			break
		}
		n, _ := strconv.Atoi(p)
		nums[i] = n
	}
	return nums, rev
}

func resolvePHP(ctx context.Context) (DownloadSpec, error) {
	html, err := fetchText(ctx, "https://windows.php.net/download")
	if err != nil {
		return DownloadSpec{}, err
	}
	file, url, err := ParsePHPZip(html)
	if err != nil {
		return DownloadSpec{}, err
	}
	return DownloadSpec{ToolID: "php", Version: file, URL: url, Filename: file}, nil
}

// --- redis + cloudflared via GitHub releases ---

type ghAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}
type ghRelease struct {
	TagName string    `json:"tag_name"`
	Assets  []ghAsset `json:"assets"`
}

// FindGithubAsset picks the first asset whose name contains all needles
// (case-insensitive).
func FindGithubAsset(data []byte, needles ...string) (url string, err error) {
	var rel ghRelease
	if err := json.Unmarshal(data, &rel); err != nil {
		return "", err
	}
	for _, a := range rel.Assets {
		ok := true
		for _, n := range needles {
			if !strings.Contains(strings.ToLower(a.Name), strings.ToLower(n)) {
				ok = false
				break
			}
		}
		if ok && a.BrowserDownloadURL != "" {
			return a.BrowserDownloadURL, nil
		}
	}
	return "", fmt.Errorf("no matching asset (%v) in release %s", needles, rel.TagName)
}

func resolveRedis(ctx context.Context) (DownloadSpec, error) {
	var rel ghRelease
	if err := fetchJSON(ctx, "https://api.github.com/repos/tporadowski/redis/releases/latest", &rel); err != nil {
		return DownloadSpec{}, err
	}
	raw, _ := json.Marshal(rel)
	// Assets are named like Redis-x64-5.0.14.1.zip (the .msi must be skipped).
	url, err := FindGithubAsset(raw, "x64", ".zip")
	if err != nil {
		url, err = FindGithubAsset(raw, ".zip")
	}
	if err != nil {
		return DownloadSpec{}, err
	}
	file := url[strings.LastIndex(url, "/")+1:]
	return DownloadSpec{ToolID: "redis", Version: rel.TagName, URL: url, Filename: file}, nil
}

// --- install ---

// Install resolves, downloads and extracts a tool into binDir.
// zip kinds go to binDir/<id>/, exe kinds land directly in binDir.
// Returns the detected executable path (may be "" if detection fails,
// check with config.ResolveBinary after app restart).
func Install(ctx context.Context, binDir, id string, status StatusFunc, prog ProgressFunc) (string, error) {
	t := ToolByID(id)
	if t == nil {
		return "", fmt.Errorf("unknown tool: %s", id)
	}
	if t.Manual {
		return "", fmt.Errorf("%s needs manual install: %s", t.Label, t.ManualNote)
	}
	say := func(s string) {
		if status != nil {
			status(s)
		}
	}
	say("Resolving latest " + t.Label + "…")
	spec, err := ResolveDownload(ctx, id)
	if err != nil {
		return "", err
	}
	say(fmt.Sprintf("Downloading %s (%s)…", t.Label, spec.Version))
	tmpDir, err := os.MkdirTemp("", "envidev-dl-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmpDir)
	archive := filepath.Join(tmpDir, spec.Filename)
	if err := DownloadFile(ctx, spec.URL, archive, prog); err != nil {
		return "", fmt.Errorf("download failed: %w", err)
	}
	if t.Kind == "exe" {
		target := filepath.Join(binDir, spec.Filename)
		if len(t.Exes) > 0 {
			target = filepath.Join(binDir, t.Exes[0])
		}
		if err := os.MkdirAll(binDir, 0755); err != nil {
			return "", err
		}
		if err := os.Rename(archive, target); err != nil {
			// Cross-device fallback.
			if err := copyFile(archive, target); err != nil {
				return "", err
			}
		}
		say(t.Label + " installed.")
		return target, nil
	}
	dest := filepath.Join(binDir, t.ID)
	say("Extracting " + t.Label + "…")
	// Fresh dir to avoid mixing versions.
	_ = os.RemoveAll(dest)
	if err := ExtractZip(archive, dest, prog); err != nil {
		return "", fmt.Errorf("extract failed: %w", err)
	}
	say(t.Label + " installed.")
	return dest, nil
}

// SortedToolsForUI returns tools with manuals last.
func SortedToolsForUI() []Tool {
	ts := Tools()
	sort.SliceStable(ts, func(i, j int) bool {
		if ts[i].Manual != ts[j].Manual {
			return !ts[i].Manual
		}
		return ts[i].ID < ts[j].ID
	})
	return ts
}
