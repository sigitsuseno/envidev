param(
    [string]$BinDir = "bin"
)

$ErrorActionPreference = "Stop"

# Pinned portable versions. Update checksums when bumping.
$items = @(
    @{ Name = "nginx";       Url = "https://nginx.org/download/nginx-1.27.4.zip";                      Zip = $true }
    @{ Name = "cloudflared"; Url = "https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-windows-amd64.exe"; Zip = $false; Out = "cloudflared.exe" }
    @{ Name = "node";        Url = "https://nodejs.org/dist/v20.18.1/node-v20.18.1-win-x64.zip";       Zip = $true }
    @{ Name = "php";         Url = "https://windows.php.net/downloads/releases/php-8.3.13-Win32-vs16-x64.zip"; Zip = $true }
    @{ Name = "redis";       Url = "https://github.com/tporadowski/redis/releases/download/v5.0.14.1/Redis-5.0.14.1-Windows-x64.zip"; Zip = $true }
)

if (-not (Test-Path $BinDir)) {
    New-Item -ItemType Directory -Path $BinDir | Out-Null
}

$tmp = Join-Path ([System.IO.Path]::GetTempPath()) "envidev-bootstrap"
New-Item -ItemType Directory -Path $tmp -Force | Out-Null

function Get-File($url, $dest) {
    if (Test-Path $dest) { Write-Host "  cached: $dest"; return }
    Write-Host "  downloading: $url"
    Invoke-WebRequest -Uri $url -OutFile $dest -UseBasicParsing
}

Write-Host "EnvDev bootstrap (portable binaries)"
Write-Host "Binaries dir: $BinDir"
Write-Host ""

foreach ($it in $items) {
    Write-Host "== $($it.Name) =="
    if ($it.Zip) {
        $zip = Join-Path $tmp ($it.Name + ".zip")
        Get-File $it.Url $zip
        $dest = Join-Path $BinDir $it.Name
        if (-not (Test-Path $dest)) {
            Write-Host "  extracting to $dest"
            Expand-Archive -Path $zip -DestinationPath $dest -Force
        } else {
            Write-Host "  exists: $dest (skipped)"
        }
    } else {
        $dest = Join-Path $BinDir $it.Out
        if (-not (Test-Path $dest)) {
            Get-File $it.Url $dest
        } else {
            Write-Host "  exists: $dest (skipped)"
        }
    }
}

Write-Host ""
Write-Host "PostgreSQL: download the official Windows binaries for your version, or install via EDB installer,"
Write-Host "then copy initdb.exe / pg_ctl.exe / psql.exe (plus required DLLs) into: $BinDir"
Write-Host "  https://www.postgresql.org/download/windows/  (pick matching PG 16.x)"
Write-Host ""
Write-Host "Bootstrap complete. Expected layout:"
Get-ChildItem $BinDir | Format-Table Name, Length -AutoSize | Out-String | Write-Host
