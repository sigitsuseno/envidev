<#
.SYNOPSIS
  Builds a self-contained portable EnvDev folder that can be copied to another
  Windows PC (Laragon-style: no installer, no %LOCALAPPDATA% writes).

.EXAMPLE
  scripts\portable.ps1 -Build -WithBinaries
      Rebuild EnvDev.exe and include all downloaded runtimes in dist\EnvDev.

.EXAMPLE
  scripts\portable.ps1 -WithBinaries -WithData -Zip
      Bundle the current bin\ + data\ (DB, projects, PG cluster) and zip it.
#>
param(
    [string]$OutDir = "dist\EnvDev",
    [switch]$WithBinaries,
    [switch]$WithData,
    [switch]$Zip,
    [switch]$Build
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
Push-Location $root
try {
    if ($Build) {
        & (Join-Path $PSScriptRoot "build.ps1") -Output "EnvDev.exe"
        if ($LASTEXITCODE -ne 0) { throw "build failed" }
    }

    $exe = Join-Path $root "EnvDev.exe"
    if (-not (Test-Path $exe)) {
        throw "EnvDev.exe not found. Run with -Build or scripts\build.ps1 first."
    }

    $out = Join-Path $root $OutDir
    if (Test-Path $out) { Remove-Item -Recurse -Force $out }
    New-Item -ItemType Directory -Force -Path $out | Out-Null
    Copy-Item $exe $out

    foreach ($d in @("bin", "data", "logs", "pids", "projects", "www", "tunnels", "cloudflared")) {
        New-Item -ItemType Directory -Force -Path (Join-Path $out $d) | Out-Null
    }

    if ($WithBinaries) {
        $srcBin = Join-Path $root "bin"
        if (Test-Path $srcBin) {
            robocopy $srcBin (Join-Path $out "bin") /E /NFL /NDL /NJH /NJS /NP | Out-Null
            if ($LASTEXITCODE -ge 8) { throw "robocopy bin failed ($LASTEXITCODE)" }
        }
        # Keep the bundled Go toolchain out of the app module's package graph.
        if (-not (Test-Path (Join-Path $out "bin\go.mod"))) {
            "module envidev/tools`n`ngo 1.21`n" | Set-Content -Path (Join-Path $out "bin\go.mod") -Encoding utf8
        }
    }

    if ($WithData) {
        $srcData = Join-Path $root "data"
        if (Test-Path $srcData) {
            robocopy $srcData (Join-Path $out "data") /E /NFL /NDL /NJH /NJS /NP | Out-Null
            if ($LASTEXITCODE -ge 8) { throw "robocopy data failed ($LASTEXITCODE)" }
        }
        if (Test-Path (Join-Path $root "config.yaml")) {
            Copy-Item (Join-Path $root "config.yaml") $out
        }
        $srcWww = Join-Path $root "www"
        if (Test-Path $srcWww) {
            robocopy $srcWww (Join-Path $out "www") /E /NFL /NDL /NJH /NJS /NP | Out-Null
            if ($LASTEXITCODE -ge 8) { throw "robocopy www failed ($LASTEXITCODE)" }
        }
    }

    # nginx needs a document root; ship a tiny landing page.
    $www = Join-Path $out "www"
    New-Item -ItemType Directory -Force -Path $www | Out-Null
    if (-not (Test-Path (Join-Path $www "index.html"))) {
        '<!doctype html><meta charset="utf-8"><title>EnvDev</title><h1>EnvDev is running</h1>' |
            Set-Content -Path (Join-Path $www "index.html") -Encoding utf8
    }

    @"
EnvDev portable
===============
1. Copy this whole folder to the other PC (Windows x64).
2. Run EnvDev.exe.
3. bin\ sudah berisi nginx/redis/php/node/go/cloudflared/postgres bila bundle
   dibuat dengan -WithBinaries; kalau kosong, unduh lewat Settings -> Binaries.
4. Semua state (config.yaml, data, logs, projects, tunnels) ada di folder ini.
   Tidak ada yang ditulis ke %LOCALAPPDATA%.
5. Path absolut di nginx.conf / redis.conf / tunnel config dibuat ulang saat
   aplikasi start, jadi pindah drive letter atau user lain tetap jalan.
Catatan: port default nginx 80; kalau di PC tujuan sudah dipakai (IIS/XAMPP),
ubah di Settings -> Service ports.
"@ | Set-Content -Path (Join-Path $out "PORTABLE.txt") -Encoding utf8

    Write-Host "Portable folder: $out"
    if ($Zip) {
        $zip = Join-Path $root ("dist\" + (Split-Path $OutDir -Leaf) + "-portable.zip")
        if (Test-Path $zip) { Remove-Item $zip -Force }
        Compress-Archive -Path (Join-Path $out "*") -DestinationPath $zip
        Write-Host "ZIP: $zip"
    }
}
finally {
    Pop-Location
}
