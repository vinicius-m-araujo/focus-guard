# GEMINI.md — FocusGuard Repository Router

> **MANDATORY ROUTING RULE:** Before reading or editing code in any area,
> **first read the matching guide in [`docs/agents/`](docs/agents/)**.
> Keep `AGENTS.md`, `GEMINI.md`, and `docs/agents/*.md` updated whenever
> architecture, ADRs, conventions, IPC contracts, or workflows change, and run
> `make sync-rules` after editing any `GEMINI.md`.

---

## 0. Never Do Without Explicit Confirmation

- **Elevation**: Adding an admin/elevation manifest to `focusguard-tray` or `focusguard-web` (only `focusguard-daemon` is elevated).
- **Manual unblock / Bypass**: Adding any command, shortcut, endpoint, or parameter to unblock or shorten an active session early.
- **Pending restart**: Reintroducing the removed `pendingRestart`/watcher mechanism in updates.
- **Real OS binaries in tests**: Calling real `sc.exe`, `netsh`, `certutil`, or modifying real `hosts` in unit tests — always mock them.
- **Manual asset generation**: Hand-editing `.syso`, `.ico`/`.png`, or `versioninfo.json` — only use `make icon && make winres`.
- **Breaking IPC contract**: Changing `internal/transport/ipc` structs without running `make contract` (`focusguard-ui/src/api/types.ts`) in the same commit.
- **Unmigrated state changes**: Modifying `state.json` schema without backward compatibility.
- **PowerShell BOM**: Saving `scripts/install-daemon.ps1` without its UTF-8 BOM (`EF BB BF`).
- **Undocumented rule drift**: Changing architecture or rules without updating `docs/agents/*.md` (and `AGENTS.md` / `GEMINI.md` when routing or invariants change).

---

## 1. Core Invariants

- **Windows 10/11 Exclusive (`x86_64` & `ARM64`, Go `1.26.12`)**: Zero Linux/Android/POSIX code.
- **Strict TDD (Tests FIRST)**: Red → Green → Refactor in the same commit.
- **Authoritative RAM (`ADR-03`) & Anti-Loop SHA-256 (`ADR-04`)**: `Scheduler` RAM > `state.json`; self-writes register SHA-256 hashes.
- **Best-Effort Auxiliary OS Ops (`ADR-10`)**: Non-critical OS errors log warnings and never crash the daemon.
- **Language Split**: Code, comments, commits, and agent guides in **English**; user-facing UI/CLI strings and end-user docs in **PT-BR**.

---

## 2. Routing Table — Read Before Editing

| Area | Guide to read BEFORE editing |
|---|---|
| **Web UI / Frontend** (`focusguard-ui/`, `cmd/focusguard-web/assets`) | [docs/agents/ui.md](docs/agents/ui.md) (+ [docs/ui-plan.md](docs/ui-plan.md)) |
| **Backend / Core** (`internal/`) | [docs/agents/backend.md](docs/agents/backend.md) + [docs/agents/architecture.md](docs/agents/architecture.md) |
| **Binaries / CLI / Daemon / Tray** (`cmd/`) | [docs/agents/cmd.md](docs/agents/cmd.md) + [docs/agents/architecture.md](docs/agents/architecture.md) |
| **Scripts / Installers / Packaging** (`scripts/`, `packaging/`) | [docs/agents/scripts.md](docs/agents/scripts.md) |
| **Architecture / ADRs (01–11) / Windows Perimeters** | [docs/agents/architecture.md](docs/agents/architecture.md) |
| **CI, Security Audits, Commits, Session Logs & Releases** | [docs/agents/ci-and-release.md](docs/agents/ci-and-release.md) (+ [docs/release.md](docs/release.md)) |

---

## 3. Mandatory Pre-Flight Before Commit / Release

```powershell
pwsh -File scripts/validate-windows.ps1 -SkipInstall   # includes npm audit + govulncheck
$env:GOARCH = 'arm64'; $env:CGO_ENABLED = '0'; go build ./...
bash scripts/check-session-log.sh
bash scripts/check-session-log.sh --today
```

*(Locally without admin elevation, `cmd/focusguard-daemon` tests are verified via `go test -c ./cmd/focusguard-daemon`; GitHub Actions runs elevated and executes all packages.)*
