# EnvDev — Desktop Bundle Wrapper (Go + Fyne) Implementation Plan

> **For Hermes:** Use subagent-driven-development skill to implement this plan task-by-task.

**Goal:** Build a Windows-first desktop application (Go + Fyne) that acts like Laragon: manages local services (nginx, PostgreSQL, Redis, Node.js) and runtimes (PHP, Go, Node.js), scaffolds projects, and runs isolated Cloudflare tunnels without disturbing other connectors.

**Architecture:** Single Fyne GUI process acting as a supervisor. Each managed service is a child process tracked by PID file + health check. Configuration and state live in `%LOCALAPPDATA%\EnvDev` (portable mode supported). Cloudflare tunnels are run as separate `cloudflared` processes with per-tunnel config files and credentials, never touching the global `~/.cloudflared` default or other connectors. OS-specific process handling is isolated behind an `internal/process` abstraction so the core stays cross-platform.

**Tech Stack:** Go 1.27, Fyne v2.5+, YAML config (gopkg.in/yaml.v3), SQLite for app state (modernc.org/sqlite, pure Go), slog logging, testify for tests. External binaries: nginx, PostgreSQL, Redis, cloudflared, Node.js, PHP (portable zips).

---

## 0. Assumptions & Constraints

- Target OS: Windows 10/11 (Server 2016 compatible where possible). macOS/Linux later via same abstractions.
- No MSI installer available on build machine (Windows Installer broken). Distribution = portable ZIP + optional NSIS portable installer. All install steps must be idempotent and re-runnable.
- No global service registration (Windows Service / systemd). Processes run under the user session to avoid SCM 30s kill and session-0 issues (consistent with existing `windows-node-deploy` notes).
- Binaries are NOT committed to git; downloaded by a bootstrap script into `bin/` (gitignored) or user-supplied paths.
- Cloudflare account auth is interactive (`cloudflared tunnel login`); app only orchestrates, never stores tokens in plaintext beyond cloudflared's own cert.

## 1. Repository Layout

```
D:\project\envidev\
├── go.mod
├── main.go
├── internal/
│   ├── app/            # Fyne app bootstrap, window, menus
│   ├── config/         # settings, paths, yaml load/save
│   ├── state/          # sqlite: projects, tunnels, service state
│   ├── process/        # supervisor, pid files, health checks
│   ├── services/
│   │   ├── nginx/
│   │   ├── postgres/
│   │   ├── redis/
│   │   └── manager.go  # common Service interface
│   ├── runtimes/       # php, go, node detection + version switch
│   ├── projects/       # scaffold templates
│   ├── tunnel/         # cloudflare isolated tunnels
│   └── ui/             # Fyne widgets per feature
├── assets/             # icons, templates
├── scripts/
│   ├── bootstrap.ps1   # download portable binaries
│   └── build.ps1
├── bin/                # (gitignored) portable binaries
├── .hermes/plans/
└── tests/
```

## 2. Core Interfaces

### Task 1: Define Service interface and supervisor

**Objective:** Create the contract every managed service implements.

**Files:**
- Create: `internal/services/manager.go`
- Create: `internal/process/supervisor.go`
- Test: `tests/services/manager_test.go`

**Step 1: Write failing test**

```go
package services

import "testing"

func TestServiceInterfaceCompiles(t *testing.T) {
    var _ Service = (*fakeService)(nil)
}

type fakeService struct{}
func (f *fakeService) Name() string { return "fake" }
func (f *fakeService) Start() error { return nil }
func (f *fakeService) Stop() error { return nil }
func (f *fakeService) Status() Status { return StatusStopped }
func (f *fakeService) Health() error { return nil }
```

**Step 2: Run to verify failure** — `go test ./tests/services/...` → FAIL (Service undefined).

**Step 3: Implement**

```go
package services

type Status string
const (
    StatusStopped Status = "stopped"
    StatusRunning Status = "running"
    StatusError   Status = "error"
)

type Service interface {
    Name() string
    Start() error
    Stop() error
    Restart() error
    Status() Status
    Health() error
    Logs() string
}
```

Supervisor holds `map[string]Service`, persists state, exposes `StartAll/StopAll`.

**Step 4: Run tests** → PASS.

**Step 5: Commit** `feat: service interface and supervisor`

## 3. Configuration & Paths

### Task 2: Config loader with portable-mode detection

**Objective:** Resolve app data dir and load/save YAML settings.

**Files:**
- Create: `internal/config/paths.go`
- Create: `internal/config/config.go`
- Test: `tests/config/paths_test.go`

Behavior:
- If `./data` exists next to exe → portable mode (use it).
- Else use `%LOCALAPPDATA%\EnvDev`.
- Subdirs: `bin`, `data`, `logs`, `projects`, `tunnels`, `pids`.
- Config file: `config.yaml` with service ports, paths, selected runtime versions.

### Task 3: SQLite state store

**Objective:** Track projects and tunnels across restarts.

**Files:**
- Create: `internal/state/db.go`
- Create: `internal/state/migrations.go`
- Test: `tests/state/db_test.go`

Tables: `projects(id, name, path, type, created_at)`, `tunnels(id, name, hostname, service, port, status, config_path, creds_path)`.

## 4. Process Supervisor (cross-platform)

### Task 4: PID file + start/stop helpers

**Objective:** Launch detached child processes, write PID, stop by PID, handle Windows console hiding.

**Files:**
- Create: `internal/process/launch_windows.go` (build tag windows)
- Create: `internal/process/launch_unix.go`
- Create: `internal/process/health.go`
- Test: `tests/process/launch_test.go`

Notes:
- Use `syscall.SysProcAttr{HideWindow: true, CreationFlags: CREATE_NEW_PROCESS_GROUP}` on Windows.
- Store PID in `<data>/pids/<name>.pid`.
- Health checks: TCP dial for postgres/redis/nginx; HTTP for node apps.

## 5. Services

### Task 5: nginx service

**Objective:** Generate nginx.conf from template (vhosts per project), start/stop nginx.

**Files:**
- Create: `internal/services/nginx/nginx.go`
- Create: `assets/templates/nginx.conf.tmpl`
- Test: `tests/services/nginx_test.go`

### Task 6: PostgreSQL service

**Objective:** Init data dir (`initdb`), start `pg_ctl`, create default db/user, stop.

**Files:**
- Create: `internal/services/postgres/postgres.go`
- Test: `tests/services/postgres_test.go`

### Task 7: Redis service

**Objective:** Start `redis-server` with config, stop via `redis-cli shutdown` or PID.

**Files:**
- Create: `internal/services/redis/redis.go`

### Task 8: Node.js runtime manager

**Objective:** Detect installed Node versions, allow switching default, run scripts.

**Files:**
- Create: `internal/runtimes/node.go`

### Task 9: PHP runtime manager (via XAMPP or portable)

**Objective:** Detect PHP, support php-fpm or mod_php under nginx (fastcgi).

**Files:**
- Create: `internal/runtimes/php.go`

### Task 10: Go runtime manager

**Objective:** Detect Go toolchain, run `go run` for projects.

**Files:**
- Create: `internal/runtimes/golang.go`

## 6. Cloudflare Tunnel (isolated connectors)

### Task 11: Tunnel manager core

**Objective:** Create/list/delete named tunnels using `cloudflared`, store config per tunnel.

**Files:**
- Create: `internal/tunnel/cloudflare.go`
- Create: `internal/tunnel/config.go`
- Test: `tests/tunnel/cloudflare_test.go`

Design for isolation:
- Each tunnel gets its own directory: `<data>/tunnels/<name>/`.
- Files: `config.yml`, `<uuid>.json` credentials (from cloudflared), `pid`.
- Invoke: `cloudflared tunnel --config <path> run <name>` (or `run --token` for token-based).
- Never call `cloudflared service install` (would create global Windows service and conflict).
- Never overwrite `~/.cloudflared/config.yml`; always pass `--config`.
- Environment: set `TUNNEL_ORIGIN_CERT`? Keep default cert path but read-only; if user has existing tunnels, our named tunnels coexist because each run specifies config.
- Support multiple concurrent tunnels: one process per tunnel, separate PID files.
- Status: parse `cloudflared` metrics endpoint (127.0.0.1:port/metrics) or process liveness + HTTP probe of public hostname.
- "tidak menggangu konektor lain": documented guarantee — no shared config, no service install, no global env mutation, unique process per tunnel.

### Task 12: Tunnel UI + ingress editor

**Objective:** Fyne form to add hostname → local service mapping, start/stop tunnel, show status.

**Files:**
- Create: `internal/ui/tunnel_view.go`

### Task 13: Tunnel bootstrap/auth flow

**Objective:** Run `cloudflared tunnel login` on first use, detect cert.pem, guide user.

**Files:**
- Create: `internal/tunnel/auth.go`

## 7. Projects

### Task 14: Project scaffolder

**Objective:** Create project folders from templates (PHP/Go/Node) and register vhost.

**Files:**
- Create: `internal/projects/scaffold.go`
- Create: `assets/templates/php/*`, `go/*`, `node/*`

### Task 15: Project list UI

**Objective:** Fyne table of projects with open-folder, open-browser, start/stop.

**Files:**
- Create: `internal/ui/projects_view.go`

## 8. GUI Shell

### Task 16: Main window + tray

**Objective:** Fyne app with tabs: Dashboard, Services, Projects, Tunnels, Settings; system tray.

**Files:**
- Create: `internal/app/app.go`
- Create: `internal/ui/dashboard.go`
- Modify: `main.go`

### Task 17: Settings UI

**Objective:** Edit ports, binary paths, auto-start toggles.

**Files:**
- Create: `internal/ui/settings_view.go`

## 9. Bootstrap & Build

### Task 18: Bootstrap script (portable binaries)

**Objective:** PowerShell script downloading nginx, postgres, redis, cloudflared, node zips into `bin/`.

**Files:**
- Create: `scripts/bootstrap.ps1`

### Task 19: Build script

**Objective:** `go build -ldflags -H windowsgui` producing `EnvDev.exe`.

**Files:**
- Create: `scripts/build.ps1`

## 10. Validation

- `go build ./...`
- `go test ./...`
- Manual: start all services, create PHP/Go/Node project, open browser, create tunnel, verify public URL, stop tunnel doesn't affect others.
- Verify no global `~/.cloudflared/config.yml` modification (hash before/after).
- Verify processes survive app close? Decision: stop on app exit by default (configurable).

## 11. Risks & Open Questions

1. Fyne + Windows GUI subsystem: ensure `-H windowsgui` to hide console.
2. PostgreSQL init on Windows needs `initdb` with locale; test on Server 2016.
3. cloudflared version drift: pin version in bootstrap.
4. Multiple tunnels: cloudflared may rate-limit; document.
5. MSI broken → rely on portable ZIP; provide `install-portable.ps1` that only copies files (no MSI).
6. Antivirus may flag bundled binaries; code-sign recommended (out of scope).
7. Go 1.27 is newer than typical; Fyne compatibility check required.

## 12. Suggested First Milestone (MVP)

Week 1-2: Tasks 1-4 (skeleton + supervisor + config).
Week 3: Tasks 5-7 (nginx/postgres/redis).
Week 4: Tasks 11-13 (cloudflare isolated tunnels) — core differentiator.
Week 5: Tasks 14-17 (projects + UI).
Week 6: polish, bootstrap, build.

---

**Bisa tidak?** Ya, bisa. Go + Fyne sangat cocok untuk wrapper desktop seperti Laragon. Bagian paling kritis adalah isolasi cloudflared (per-tunnel config + process) dan manajemen proses di Windows tanpa service. Rencana di atas memecah jadi task 2-5 menit. Mau Paijo mulai eksekusi dari Task 1 (buat go.mod + skeleton) sekarang?
", "path": ".hermes/plans/2026-10-27_202610-envdev-laragon-clone.md"}