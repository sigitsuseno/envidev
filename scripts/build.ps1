param(
    [string]$Output = "EnvDev.exe"
)

$ErrorActionPreference = "Stop"

# Fyne/CGO needs gcc (MinGW-w64). Try common locations if not on PATH.
if (-not (Get-Command gcc -ErrorAction SilentlyContinue)) {
    foreach ($p in @("C:\mingw64\bin", "C:\msys64\mingw64\bin")) {
        if (Test-Path (Join-Path $p "gcc.exe")) {
            $env:PATH = "$p;" + $env:PATH
            break
        }
    }
}
if (-not (Get-Command gcc -ErrorAction SilentlyContinue)) {
    throw "gcc not found. Install MinGW-w64 and ensure gcc is on PATH."
}
$env:CGO_ENABLED = "1"

$outDir = Split-Path $Output -Parent
if ($outDir -and -not (Test-Path $outDir)) {
    New-Item -ItemType Directory -Path $outDir | Out-Null
}

# Keep downloaded toolchains (bin\go\...) out of the main module's package
# graph, otherwise `go test ./...` walks into GOROOT sources.
$binDir = Join-Path (Split-Path -Parent $PSScriptRoot) "bin"
if ((Test-Path $binDir) -and -not (Test-Path (Join-Path $binDir "go.mod"))) {
    "module envidev/tools`n`ngo 1.21`n" | Set-Content -Path (Join-Path $binDir "go.mod") -Encoding utf8
}

# bin\ now lives inside the portable folder and contains the Go toolchain
# itself, so ./... would try to lint GOROOT sources. Use explicit packages.
go vet . ./internal/... ./tests/...
if ($LASTEXITCODE -ne 0) { throw "go vet failed" }

go test ./internal/... ./tests/...
if ($LASTEXITCODE -ne 0) { throw "go test failed" }

# -H windowsgui hides the console window for the GUI build.
go build -trimpath -ldflags "-H windowsgui" -o $Output .
if ($LASTEXITCODE -ne 0) { throw "go build failed" }

Write-Host "Built $Output"
