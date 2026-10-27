param(
    [string]$BinDir = "bin"
)

$ErrorActionPreference = "Stop"

if (-not (Test-Path $BinDir)) {
    New-Item -ItemType Directory -Path $BinDir | Out-Null
}

$required = @("nginx", "postgres", "redis", "node", "php", "go", "cloudflared")
Write-Host "EnvDev bootstrap (portable mode)"
Write-Host "Binaries are expected under: $BinDir"
Write-Host ""
Write-Host "Please place the following executables (or add to PATH):"
foreach ($b in $required) {
    Write-Host "  - $b"
}
Write-Host ""
Write-Host "Suggested portable sources:"
Write-Host "  nginx        : https://nginx.org/en/download.html"
Write-Host "  postgresql   : https://www.postgresql.org/download/windows/"
Write-Host "  redis        : https://github.com/tporadowski/redis/releases"
Write-Host "  node         : https://nodejs.org/en/download"
Write-Host "  php          : https://windows.php.net/download/"
Write-Host "  go           : https://go.dev/dl/"
Write-Host "  cloudflared  : https://developers.cloudflare.com/cloudflare-one/connections/connect-networks/downloads/"
Write-Host ""
Write-Host "Bootstrap complete (directories ensured)."
