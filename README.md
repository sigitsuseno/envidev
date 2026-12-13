# EnvDev

Desktop bundle wrapper (Go + Fyne) yang berperilaku seperti Laragon: mengelola service lokal (nginx, PostgreSQL, Redis, Node.js) dan runtime (PHP, Go, Node.js), scaffolding project, serta menjalankan Cloudflare Tunnel terisolasi per-tunnel tanpa mengganggu connector lain.

## UI (Laragon-style)

Tampilan utama mengikuti Laragon:

- Header logo + tombol **Menu** (Home, Services & logs, Projects, Cloudflare tunnels, Preferences, About, Quit).
- Footer **Start All / Stop All**, **Web**, **Database**, **Terminal**, **Root**.
- **Preferences** (General / Services & Ports / Binaries / Runtimes / Paths) dengan opsi
  run at login, run minimized, Start All otomatis, Document Root, Data Dir,
  auto virtual hosts dan suffix hostname (`{name}.test`).
- Default Document Root: `<folder exe>\www` (bisa diganti di Preferences).

Catatan: logo EnvDev dibuat sendiri (bukan artwork Laragon).

## Status

Sedang dalam pengembangan. Lihat `PROGRESS.md` dan plan di `.hermes/plans/`.

## Build

```powershell
scripts\build.ps1                 # vet + test + build EnvDev.exe (GUI)
```

## Portabel (Laragon-style)

Aplikasi **portabel secara default**: semua state ada di folder yang sama dengan
`EnvDev.exe` — `bin\`, `data\`, `logs\`, `pids\`, `projects\`, `www\`,
`tunnels\`, `cloudflared\`, dan `config.yaml`. Tidak ada yang ditulis ke
`%LOCALAPPDATA%`, jadi folder bisa langsung di-copy ke PC lain (Windows x64) dan
dijalankan.

Kalau exe diletakkan di folder read-only (mis. `Program Files`), aplikasi otomatis
fallback ke `%LOCALAPPDATA%\EnvDev`. Override manual: set `ENVDEV_HOME`.

Buat folder distribusi bersih (opsional + ZIP):

```powershell
scripts\portable.ps1 -Build -WithBinaries           # dist\EnvDev siap copy
scripts\portable.ps1 -WithBinaries -WithData -Zip   # ikut DB/projects + ZIP
```

Path absolut di `nginx.conf`, `redis.conf`, dan config tunnel dibuat ulang saat
start, jadi pindah drive letter/user tetap jalan. `config.yaml` menyimpan port.

## Distribusi

Portable ZIP (tanpa MSI, karena Windows Installer rusak di mesin build). Lihat
`scripts/portable.ps1` dan `scripts/build.ps1`.
