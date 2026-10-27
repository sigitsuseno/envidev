# EnvDev Progress Tracker

Project: `D:\project\envidev` (Go + Fyne desktop bundle wrapper)
Plan: `.hermes/plans/2026-10-27_202610-envdev-laragon-clone.md`

## Status legend
- [ ] not started
- [~] in progress
- [x] done
- [!] blocked

## Current focus
- None yet. Next: Task 1 (Service interface + supervisor).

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
- [!] Task 12: Tunnel UI + ingress editor (blocked: needs Fyne + gcc)
- [x] Task 13: Tunnel auth/bootstrap flow

### Phase 4 — Projects & GUI
- [x] Task 14: Project scaffolder
- [!] Task 15: Project list UI (blocked: needs Fyne + gcc)
- [!] Task 16: Main window + tray (blocked: needs Fyne + gcc; minimal main.go added)
- [!] Task 17: Settings UI (blocked: needs Fyne + gcc)

### Phase 5 — Bootstrap & Build
- [x] Task 18: Bootstrap script (portable binaries)
- [x] Task 19: Build script

## Session log
- 2026-10-27: Task 10 done — Go runtime manager (version, run, mod init, detect). Tests pass. Next Task 11.

## Notes / blockers
- (fill as needed)
