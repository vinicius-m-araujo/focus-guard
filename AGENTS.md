# FocusGuard — Agent & Developer Guidelines (`AGENTS.md`)

> **MANDATORY ROUTING RULE:** Before reading or editing code in any area, **first read the matching guide in [`docs/agents/`](docs/agents/)** below. Whenever you change architecture, ADRs, conventions, IPC contracts, or workflows, document it in the corresponding `docs/agents/*.md` guide (and update this router / `GEMINI.md` if routing or invariants change).

---

## 1. Non-Negotiable Invariants

1. **Windows 10/11 Only (`x86_64` & `ARM64`, Go `1.26.12`)**: Zero Linux, Android, or POSIX code (`*_linux*.go`, `/etc/hosts`, `syscall.Kill`, `SIGTERM`).
2. **Least Privilege (`ADR-02`)**: ONLY `focusguard-daemon` runs elevated (`requireAdministrator`). NEVER add elevation manifests to `focusguard-tray` or `focusguard-web`.
3. **Zero-Backdoor Focus Policy (`ADR-05`)**: NEVER add an early unblock, bypass, or duration-shortening path (`Block`, `BlockDomains`, `--replace`), nor delete active blocks on `enforcer` failure.
4. **RAM > Disk & Anti-Loop (`ADR-03`, `ADR-04`)**: `Scheduler` RAM is authoritative; `store` writes atomically and registers SHA-256 `MarkSelfWrite`.
5. **Strict TDD (Tests FIRST)**: Write failing tests before production code. NEVER call real `netsh`, `sc.exe`, or `hosts` in unit tests — mock OS interactions.
6. **Language Split**: Code, identifiers, comments, commits, and agent guides in **English**; user-facing UI/CLI strings and end-user docs (`CHANGELOG.md`, session logs) in **Brazilian Portuguese (PT-BR)**.
7. **Full CI Pre-Flight**: Before every commit or release tag, run `./scripts/validate-windows.ps1 -SkipInstall` (including `npm audit --audit-level=high` and `govulncheck ./...`), `GOARCH=arm64 CGO_ENABLED=0 go build ./...`, `make sync-rules-check`, and `bash scripts/check-session-log.sh --today`.

---

## 2. Routing Table — Read Before Editing

| Area you are working on | Required reading BEFORE editing |
|---|---|
| **Web UI / Frontend** (`focusguard-ui/`, `cmd/focusguard-web/assets`) | [docs/agents/ui.md](docs/agents/ui.md) (+ [docs/ui-plan.md](docs/ui-plan.md) for screens/contracts) |
| **Backend / Core** (`internal/domain`, `infrastructure`, `transport`, `system`) | [docs/agents/backend.md](docs/agents/backend.md) + [docs/agents/architecture.md](docs/agents/architecture.md) |
| **Binaries / CLI / Daemon / Tray** (`cmd/`) | [docs/agents/cmd.md](docs/agents/cmd.md) + [docs/agents/architecture.md](docs/agents/architecture.md) |
| **Scripts / Installers / Icons / MSI** (`scripts/`, `packaging/`) | [docs/agents/scripts.md](docs/agents/scripts.md) |
| **Architecture / ADRs (01–11) / IPC / Windows Perimeters** | [docs/agents/architecture.md](docs/agents/architecture.md) |
| **CI, Security Audits, Commits, Session Logs & Releases** | [docs/agents/ci-and-release.md](docs/agents/ci-and-release.md) (+ [docs/release.md](docs/release.md) for releases) |

---

## 3. Never Do Without Explicit User Confirmation

- Add `requireAdministrator` / elevation to `focusguard-tray` or `focusguard-web`.
- Add any manual unblock, bypass, or duration-shortening backdoor.
- Reintroduce the removed `pendingRestart` / watcher update mechanism.
- Invoke real OS binaries (`sc.exe`, `netsh`, etc.) in unit tests.
- Hand-edit `.syso`, `.ico`/`.png`, or `versioninfo.json` (use `make icon && make winres`).
- Change `internal/transport/ipc` structs without running `make contract` and updating `focusguard-ui/src/api/types.ts` in the same commit.
- Change `state.json` schema without backward-compatible migration.
- Save `scripts/install-daemon.ps1` without its UTF-8 BOM (`0xEF, 0xBB, 0xBF`).
- Edit any `GEMINI.md` without syncing `AGENT.md` (`make sync-rules`).

---

## 4. Quick Repository Map

```
├── AGENTS.md / GEMINI.md   # Lean routers (AGENT.md is byte-identical mirror of GEMINI.md)
├── cmd/                    # 6 binaries: focusguard, -daemon, -tray, -watchdog, -web, -icon
├── internal/               # 34 packages: domain/, infrastructure/, transport/, system/
├── focusguard-ui/          # React 18 + Vite + TS frontend (embedded in focusguard-web)
├── packaging/ & scripts/   # Icons, manifests, installers, WiX MSI, CI validators
└── docs/
    ├── agents/             # Specialist guides (ui, backend, cmd, scripts, architecture, ci-and-release)
    └── session-log/        # Daily handoffs (YYYY-MM-DD.md)
```
