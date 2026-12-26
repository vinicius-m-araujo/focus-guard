# Binaries & Entrypoints Guide (`cmd/`)

> Read this guide (along with [architecture.md](architecture.md)) before editing any binary entrypoint under `cmd/`.

---

## 1. Binary Inventory & Privilege Boundaries

| Binary | Role | Windows Resources & Privilege |
|---|---|---|
| `cmd/focusguard/` | CLI (no args launches `focusguard-web` / browser UI). One file per command + table in `commands.go`. | `versioninfo.json` (icon only, **no admin manifest**) |
| `cmd/focusguard-daemon/` | Privileged Windows Service (`FocusGuard` under `LocalSystem`), owns scheduler, enforcer, watchers, and `:80`/`:443` interceptor. | `packaging/versioninfo-daemon.json` + **`requireAdministrator`** manifest |
| `cmd/focusguard-watchdog/` | External health-check & Smart Recovery Windows service (`FocusGuardWatchdog`). | `versioninfo.json` (icon + version, **no admin manifest**) |
| `cmd/focusguard-web/` | Unelevated HTTP server embedding React UI via `go:embed all:assets` and opening the default browser (pass `-headless` to skip auto-open). Direct target of the Desktop shortcut. | Compiled with `-H windowsgui` (no console window); **no admin manifest** — never elevate |
| `cmd/focusguard-icon/` | Build-time pure-stdlib multi-size `.ico` and `.png` generator from `packaging/artwork/focusguard.png`. | — |
| `cmd/focusguard-tray-shim/` | Transitional no-op `focusguard-tray.exe` emitted **only** in the GoReleaser zip so pre-`v0.29.0` daemons can complete Web UI self-updates; deleted post-update by `update.CleanupStale`. Remove once `v0.28.x` upgrades are retired. | Compiled with `-H windowsgui`; **no admin manifest** |

---

## 2. Specific Conventions

1. **Strict TDD**: Write failing tests before adding or modifying CLI commands or lifecycle logic.
2. **Language Split**: User-facing CLI messages and prompts are in **Brazilian Portuguese (PT-BR)**; identifiers, code, and comments are in **English**.
3. **Never Elevate Tray or Web**: Only `focusguard-daemon` requires `requireAdministrator`. Never add elevation manifests to `focusguard-tray` or `focusguard-web`.
4. **Never Hand-Edit `.syso` or Icons**: Only regenerate via `make icon && make winres` whenever `packaging/artwork/focusguard.png` or `versioninfo.json` changes. Commit updated `.syso` files for CI.
5. **Embedded Web UI**: `focusguard-web` embeds `cmd/focusguard-web/assets/` via `go:embed all:assets`. Always compile and copy the frontend (`make ui`) before building `focusguard-web`.
6. **Stubbable Exit & OS Injection**:
   - Use `var osExit = os.Exit` in `main.go` files tested for exit behavior (`focusguard-web` uses `log.Fatalf`).
   - Inject browser spawning, process probing, daemon checks, and executable paths (`probeWebServerFn`, `spawnWebServerFn`, `daemonResponds`, `killDaemon`, `osExecutable`). Never spawn real browsers or SCM services in unit tests.
7. **Binary Co-Location**: `focusguard` discovers sibling binaries (`focusguard-web`, `-daemon`, `-tray`, `-watchdog`) alongside `os.Executable()`. Do not break this contract.
8. **File Logging**: Binaries log to `<name>.log` next to the executable via `internal/infrastructure/filelog` (1 MiB rotation, best-effort fallback to stderr).
9. **Update Restart Behavior**: Applying an update terminates active pomodoro sessions and exits the daemon with code `1` so SCM restarts it with the new binary.

---

## 3. Testing & Local Elevation Caveat

```powershell
# Unprivileged local test suites:
go test ./cmd/focusguard/... ./cmd/focusguard-icon/... ./cmd/focusguard-watchdog/... ./cmd/focusguard-web/... -count=1

# cmd/focusguard-daemon embeds a requireAdministrator .syso manifest:
# In an unelevated local shell, compile tests without running:
go test -c ./cmd/focusguard-daemon -o $env:TEMP\fg-daemon-test.exe
# In an elevated Administrator prompt (and in GitHub Actions windows-latest):
go test ./cmd/focusguard-daemon/... -count=1
```
