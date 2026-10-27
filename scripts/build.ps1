param(
    [string]$Output = "bin/EnvDev.exe"
)

$ErrorActionPreference = "Stop"

if (-not (Test-Path "bin")) {
    New-Item -ItemType Directory -Path "bin" | Out-Null
}

go build -trimpath -ldflags "-H windowsgui" -o $Output .
if ($LASTEXITCODE -ne 0) {
    throw "go build failed"
}

Write-Host "Built $Output"
