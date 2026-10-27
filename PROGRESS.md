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
- [ ] Task 2: Config loader + paths (`internal/config`)
- [ ] Task 3: SQLite state store (`internal/state`)

### Phase 1 — Process & Services
- [ ] Task 4: PID/process launch helpers (Windows + Unix)
- [ ] Task 5: nginx service
- [ ] Task 6: PostgreSQL service
- [ ] Task 7: Redis service

### Phase 2 — Runtimes
- [ ] Task 8: Node.js runtime manager
- [ ] Task 9: PHP runtime manager
- [ ] Task 10: Go runtime manager

### Phase 3 — Cloudflare Tunnel (isolated)
- [ ] Task 11: Tunnel manager core (per-tunnel config, no global mutation)
- [ ] Task 12: Tunnel UI + ingress editor
- [ ] Task 13: Tunnel auth/bootstrap flow

### Phase 4 — Projects & GUI
- [ ] Task 14: Project scaffolder
- [ ] Task 15: Project list UI
- [ ] Task 16: Main window + tray
- [ ] Task 17: Settings UI

### Phase 5 — Bootstrap & Build
- [ ] Task 18: Bootstrap script (portable binaries)
- [ ] Task 19: Build script

## Session log
- 2026-10-27: Task 1 done — Service interface, Status, Manager (register/startall/stopall), process package placeholder. Tests pass. Next Task 2.

## Notes / blockers
- (fill as needed)
