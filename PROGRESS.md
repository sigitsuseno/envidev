# EnvDev Progress Tracker

Project: `D:\project\envidev` (Go + Fyne desktop bundle wrapper)
Plan: `.hermes/plans/2026-10-27_202610-envdev-laragon-clone.md`

## Status legend
- [ ] not started
- [~] in progress
- [x] done
- [!] blocked

## Current focus
- 2026-10-28: **UI Laragon-style** — shell baru (header logo + Menu, footer Start/Stop All, Web, Database, Terminal, Root, status bar), home service cards, Preferences window bertab (General/Services & Ports/Binaries/Runtimes/Paths), theme flat light + Segoe UI, run-at-login (HKCU), run minimized, Start All otomatis, Document Root `<root>\www`, Data Dir, auto vhost + suffix hostname. `go build`, `go vet`, `go test ./internal/... ./tests/...` lolos; smoke run 6s tanpa panic.
- Audit 2026-10-28 selesai: bug/race diperbaiki, validasi path traversal, UI anti-freeze (async), vhost nginx otomatis, settings/runtime detect, bootstrap+build fungsional. `go vet` + `go test -count=1` lolos; `go build -o EnvDev.exe` lolos (Fyne 55MB). Next: smoke test UI manual + portable ZIP.
- 2026-10-28: Settings → Binaries jadi smart downloader (internal/dl): versi terbaru di-resolve dari API resmi tiap paket + progress bar + "Download all missing". PostgreSQL tetap manual (paket EDB besar + login).
- 2026-10-28: Semua paket masuk ke `%LOCALAPPDATA%\EnvDev\bin` (nginx 1.30.6, redis 5.0.14.1, node v24.22.1, php 8.5.12-1, go 1.27.3, cloudflared 2026.10.5, postgresql 18.4 via ZIP EDB tanpa login). Fix downloader: asset Redis (`Redis-x64-*.zip`) + URL fallback, regex PHP (`php-<ver>-<rev>-Win32-vs17-x64.zip`, absolut `downloads.php.net`), prioritas `ResolveBinary` (php.exe/redis-server.exe tidak lagi ketuker php-cgi/redis-cli). php.ini dibuat dari development + extension umum aktif.
- 2026-10-28: Fix service start: nginx.conf pakai path absolut + forward slash (`include conf/mime.types`, temp path di data dir); `nginx.exe`/`pg_ctl start` dijalankan detached (dulu `CombinedOutput` menggantung karena server tidak daemonize di Windows) + readiness probe + error.log tail; pesan ramah kalau port dipakai proses lain; redis Stop menunggu port/pid benar-benar hilang. Smoke test: nginx start 156ms/HTTP 200, redis PONG, postgres psql OK, semua Stop bersih.
- 2026-10-28: **Portable by default** (Laragon-style): root = folder exe (fallback `%LOCALAPPDATA%` hanya kalau read-only, override `ENVDEV_HOME`). Data lama dipindah ke folder repo (`bin`, `data`, `config.yaml`, dst). `scripts/portable.ps1` membuat bundle `dist\EnvDev` (+`-WithBinaries`, `-WithData`, `-Zip`). Path tunnel di-rebase & config ditulis ulang saat load; project disimpan relatif terhadap root dan vhost `<name>.test` dipulihkan saat startup. Smoke test dari folder portable: nginx 8081 HTTP 200 "EnvDev OK", redis, postgres OK.
- 2026-10-28: Cloudflare Tunnel tidak lagi menyentuh `~/.cloudflared`: cert app-only di `<root>\cloudflared\cert.pem` (`TUNNEL_ORIGIN_CERT`), `tunnel create --origincert --credentials-file` ke folder tunnel, `tunnel run --config --pidfile --logfile` per tunnel, `--no-autoupdate`; tombol "Import existing login" menyalin cert global tanpa mengubah aslinya; error jelas kalau nama tunnel sudah ada di akun.

## Tasks

### Phase 0 — Skeleton
- [x] Task 0: Init go.mod, .gitignore, README, git repo
- [x] Task 1: Service interface + supervisor (`internal/services/manager.go`, `internal/process/supervisor.go`)
- [x] Task 2: Config loader + paths (`internal/config`)
- [x] Task 3: SQLite state store (`internal/state`)

### Phase 1 — Process & Services
- [x] Task 4: PID/process launch helpers (Windows + Unix)
- [x] Task 5: nginx service
- [x] Task 6: PostgreSQL service
- [x] Task 7: Redis service

### Phase 2 — Runtimes
- [x] Task 8: Node.js runtime manager
- [x] Task 9: PHP runtime manager
- [x] Task 10: Go runtime manager

### Phase 3 — Cloudflare Tunnel (isolated)
- [x] Task 11: Tunnel manager core (per-tunnel config, no global mutation)
- [x] Task 12: Tunnel UI + ingress editor
- [x] Task 13: Tunnel auth/bootstrap flow

### Phase 4 — Projects & GUI
- [x] Task 14: Project scaffolder
- [x] Task 15: Project list UI
- [x] Task 16: Main window + tray (minimal main.go added)
- [x] Task 17: Settings UI

### Phase 5 — Bootstrap & Build
- [x] Task 18: Bootstrap script (portable binaries)
- [x] Task 19: Build script

## Session log
- 2026-10-27: Task 10 done — Go runtime manager (version, run, mod init, detect). Tests pass. Next Task 11.

## Notes / blockers
- gcc (MinGW-W64 16.2.0) tersedia di C:\mingw64\bin; PATH user + bash sudah diperbaiki (quote VirtualBox dihapus). Build Fyne (v2.8.2) dengan CGO lulus.
- UI tasks (12, 15, 16, 17) siap dikerjakan; integrasi Fyne ke go.mod belum ditambahkan.
