package dl

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"envidev/internal/dl"
)

func TestParseNodeLTS(t *testing.T) {
	data := []byte(`[
		{"version":"v26.12.1","lts":false,"files":["win-x64-zip"]},
		{"version":"v24.22.1","lts":"Krypton","files":["win-x64-zip"]},
		{"version":"v22.23.4","lts":"Jod","files":["win-x64-zip"]}
	]`)
	ver, url, err := dl.ParseNodeLTS(data)
	if err != nil {
		t.Fatal(err)
	}
	if ver != "v24.22.1" {
		t.Fatalf("version = %s", ver)
	}
	if !strings.Contains(url, "v24.22.1") || !strings.Contains(url, "node-v24.22.1-win-x64.zip") {
		t.Fatalf("url = %s", url)
	}
}

func TestParseNodeLTSNone(t *testing.T) {
	data := []byte(`[{"version":"v26.12.1","lts":false,"files":["win-x64-zip"]}]`)
	if _, _, err := dl.ParseNodeLTS(data); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseGoStable(t *testing.T) {
	data := []byte(`[
		{"version":"go1.27.3","stable":true,"files":[
			{"filename":"go1.27.3.src.tar.gz","os":"","arch":"","kind":"source"},
			{"filename":"go1.27.3.windows-amd64.zip","os":"windows","arch":"amd64","kind":"archive"}
		]},
		{"version":"go1.26.10","stable":false,"files":[]}
	]`)
	file, err := dl.ParseGoStable(data)
	if err != nil {
		t.Fatal(err)
	}
	if file != "go1.27.3.windows-amd64.zip" {
		t.Fatalf("file = %s", file)
	}
}

func TestParseNginxStable(t *testing.T) {
	html := `<h4>Mainline version</h4><a href="/download/nginx-1.29.1.zip">nginx-1.29.1</a>
	<h4>Stable version</h4><a href="/download/nginx-1.26.2.zip">nginx-1.26.2</a>`
	ver, err := dl.ParseNginxStable(html)
	if err != nil {
		t.Fatal(err)
	}
	if ver != "1.26.2" {
		t.Fatalf("version = %s (want stable, not mainline)", ver)
	}
}

func TestParsePHPZipPicksNewest(t *testing.T) {
	html := `<a href="/downloads/releases/php-8.3.13-Win32-vs16-x64.zip">zip</a>
	<a href="/downloads/releases/php-8.4.5-Win32-vs17-x64.zip">zip</a>`
	file, url, err := dl.ParsePHPZip(html)
	if err != nil {
		t.Fatal(err)
	}
	if file != "php-8.4.5-Win32-vs17-x64.zip" {
		t.Fatalf("file = %s", file)
	}
	if !strings.HasPrefix(url, "https://windows.php.net") {
		t.Fatalf("url = %s", url)
	}
}

func TestParsePHPZipRevisionAndNTS(t *testing.T) {
	// Current naming on windows.php.net: version plus a build revision, and
	// an NTS variant that must not be chosen for php.exe/php-cgi.exe.
	html := `<a href="https://downloads.php.net/~windows/releases/archives/php-8.5.12-1-nts-Win32-vs17-x64.zip">NTS</a>
	<a href="https://downloads.php.net/~windows/releases/archives/php-8.5.11-1-Win32-vs17-x64.zip">zip</a>
	<a href="https://downloads.php.net/~windows/releases/archives/php-8.5.12-1-Win32-vs17-x64.zip">zip</a>`
	file, url, err := dl.ParsePHPZip(html)
	if err != nil {
		t.Fatal(err)
	}
	if file != "php-8.5.12-1-Win32-vs17-x64.zip" {
		t.Fatalf("file = %s", file)
	}
	if url != "https://downloads.php.net/~windows/releases/archives/"+file {
		t.Fatalf("url = %s", url)
	}
}

func TestFindGithubAsset(t *testing.T) {
	data := []byte(`{"tag_name":"v5.0.14.1","assets":[
		{"name":"Redis-5.0.14.1-Windows-x64.zip","browser_download_url":"https://example.com/redis.zip"},
		{"name":"source.tar.gz","browser_download_url":"https://example.com/src.tgz"}
	]}`)
	url, err := dl.FindGithubAsset(data, "windows", "x64", ".zip")
	if err != nil {
		t.Fatal(err)
	}
	if url != "https://example.com/redis.zip" {
		t.Fatalf("url = %s", url)
	}
}

func TestFindGithubAssetRedisLayout(t *testing.T) {
	// tporadowski/redis assets are named Redis-x64-<ver>.zip plus an .msi.
	data := []byte(`{"tag_name":"v5.0.14.1","assets":[
		{"name":"Redis-x64-5.0.14.1.msi","browser_download_url":"https://example.com/redis.msi"},
		{"name":"Redis-x64-5.0.14.1.zip","browser_download_url":"https://example.com/redis.zip"}
	]}`)
	url, err := dl.FindGithubAsset(data, "x64", ".zip")
	if err != nil {
		t.Fatal(err)
	}
	if url != "https://example.com/redis.zip" {
		t.Fatalf("url = %s", url)
	}
}

func TestExtractZipSlipBlocked(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "evil.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	for _, name := range []string{"ok.txt", "../escape.txt", "/abs.txt", "sub/../../escape2.txt"} {
		fw, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = fw.Write([]byte("x"))
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	f.Close()

	dest := filepath.Join(dir, "out")
	if err := dl.ExtractZip(zipPath, dest, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dest, "ok.txt")); err != nil {
		t.Fatalf("ok.txt missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "escape.txt")); !os.IsNotExist(err) {
		t.Fatal("zip-slip escape.txt was written!")
	}
	if _, err := os.Stat(filepath.Join(dest, "escape2.txt")); !os.IsNotExist(err) {
		t.Fatal("traversal file was written!")
	}
}
