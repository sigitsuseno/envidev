# EnvDev

Desktop bundle wrapper (Go + Fyne) yang berperilaku seperti Laragon: mengelola service lokal (nginx, PostgreSQL, Redis, Node.js) dan runtime (PHP, Go, Node.js), scaffolding project, serta menjalankan Cloudflare Tunnel terisolasi per-tunnel tanpa mengganggu connector lain.

## Status

Sedang dalam pengembangan. Lihat `PROGRESS.md` dan plan di `.hermes/plans/`.

## Build

```powershell
go build ./...
go test ./...
```

## Distribusi

Portable ZIP (tanpa MSI, karena Windows Installer rusak di mesin build). Lihat `scripts/bootstrap.ps1` dan `scripts/build.ps1` (akan ditambahkan pada task selanjutnya).
