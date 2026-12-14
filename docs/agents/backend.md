# Backend Guide (`internal/`)

> Read this guide (along with [architecture.md](architecture.md)) before editing any Go code in `internal/`.

---

## 1. Purpose & 4-Layer Architecture

`internal/` contains **34 packages** consumed by the binaries in `cmd/`. Packages are organized in 4 layers ([../reorg-plan.md](../reorg-plan.md)):

### Domain (`internal/domain/` — Pure Go business logic)
| Package | Responsibility |
|---|---|
| `analytics` | Session history (JSONL), focus streaks, stats, CSV/JSON/HTML export |
| `apps` | Process denylist (`apps.json`) for process guard protection |
| `blocks` | Domain handlers for `block` and `block-all` actions (`Blocker`/`Catalog`) |
| `clockguard` | Wall-clock tamper protection (detects forward/backward jumps via NTP/wall clock) |
| `goal` | Daily focus goal tracking (`goal.json`) |
| `interceptor` | Focus Interceptor Page domain handlers (`interceptor-set`/`interceptor-status`) |
| `ipcerr` | Canonical IPC error codes (`Error`) matching `ipc/codes.go` |
| `policy` | `Block` domain model (`IsActive`, `CanUnblock`, `RemainingTime`) |
| `pomodoro` | Work/rest/cycle state machine, persisted preferences, session summaries |
| `preset` | Builtin categories (`social`, `video`, `news`, `games`) and custom catalogs |
| `presets` | Domain handlers for preset management (`presets`, `preset-add`, `preset-remove`) |
| `recovery` | Smart Recovery: `FindRecentBackup`, `ShouldRollBack`, `RestoreFromBackup` |
| `reports` | Scheduled/manual report configuration and generation |
| `schedule` | Recurring schedule rules (days/hours, overnight windows, iCal parsing) |
| `scheduler` | Authoritative block lifecycle: `Block`, `BlockDomains`, `ExtendBlock`, `Reconcile`, expiry, IP refresh (15m) |
| `user` | Account and bcrypt password hash store |
| `users` | Domain handlers for `user-*` IPC actions |

*(Note: `achievements` also lives in `internal/domain/`.)*

### Infrastructure (`internal/infrastructure/` — Windows OS I/O)
| Package | Responsibility |
|---|---|
| `autostart` | Windows SCM service installation, tray autostart, desktop shortcuts |
| `dns` / `dnsserver` | DNS sinkhole management & embedded DNS server (port 53, `miekg/dns`) |
| `enforcer` | OS block enforcer: `hosts` file + Windows Firewall (`netsh advfirewall`) |
| `filelog` | Shared append & 1 MiB rotating file logging next to executables |
| `fsutil` | Cryptographic SHA-256 hashing for anti-tamper self-write marking |
| `hostswatch` | `hosts` file monitor (`fsnotify` + SHA-256 anti-loop); reverts external changes |
| `icon` | Dynamic multi-size icon rasterizer for `.ico` and `.png` |
| `interceptor` | HTTP (`:80`) / HTTPS (`:443`) static motivational block page listener |
| `lru` | Bounded LRU cache (used for SNI TLS certificates) |
| `ntp` | NTP time lookup supporting `clockguard` |
| `processguard` | Toolhelp32 process monitor terminating denylisted apps during active blocks |
| `statewatch` | `state.json` watcher restoring disk state directly from scheduler RAM |
| `store` | Atomic JSON persistence (`state.json`) with hardware-bound AES-256-GCM replica |
| `tamper` | Append-only JSONL log (`tamper.jsonl`) of detected/reverted tamper attempts |
| `tlsca` | Local TLS CA generation & Windows trust store installation (`certutil`) |
| `update` | Atomic multi-binary self-update (`UpdateToAll`) with rollback |

### Transport (`internal/transport/` — IPC, HTTP & Metrics)
| Package | Responsibility |
|---|---|
| `eventhub` | In-process pub/sub event bus (ring buffer + SSE long-polling) |
| `httpapi` | Web UI HTTP server: IPC proxy + static assets + passwordless local access |
| `ipc` | Loopback TCP (`127.0.0.1:48901`), `SendWithTimeout`, action registry (`spec.go`) |
| `metrics` | Per-action latency registry (ring buffer + percentiles) |

### System (`internal/system/` — Process Lifecycle)
| Package | Responsibility |
|---|---|
| `daemon` | Daemon lifecycle: `Run(ctx) error` and ordered shutdown |
| `tray` | Systray icon controller: menus, tooltips, Pomodoro/update polling, non-blocking IPC |

---

## 2. Backend Rules & Invariants

1. **Strict TDD (Tests FIRST)**: Write failing unit tests before implementing production logic (Red → Green → Refactor).
2. **Authoritative RAM**: Never treat `state.json` as source of truth. `Reconcile` restores RAM to disk and OS rules. Never alter `state.json` schema without backward compatibility for legacy files.
3. **Active-Block Protection (ADR-05)**: `Block`, `BlockDomains`, and `--replace` must never shorten an active block or delete pre-existing blocks on `store`/`enforcer` rollback. `enforcer.FilterBlockableIPs` must strip loopback (`127.0.0.0/8`, `::1`), unspecified (`0.0.0.0`, `::`), link-local, and multicast IPs before `netsh` execution.
4. **Atomic Writes & Anti-Loop Hashes**: Write to temp files then rename; register self-writes via `MarkSelfWrite` before watchers react.
5. **Best-Effort OS Ops**: Non-critical OS errors (toast, secondary firewall sweep, autostart) log warnings and **never crash the daemon**.
6. **Non-Blocking IPC**: Client calls (`tray`, `httpapi`) must use `SendWithTimeout` (5s max for UI/tray responsiveness).
7. **IPC Registry & Contract**: Register actions via `server.Register` and `internal/transport/ipc/spec.go` (no monolithic switch). After changing any IPC struct, run `make contract` and commit Go + `focusguard-ui/src/api/types.ts` together.
8. **Mock the OS in Tests**: **NEVER** run real `netsh`, `sc.exe`, `certutil`, or edit real `hosts` in unit tests. Mock via `execCommand` / `execCommandContext`, `os.Stat`, interfaces, and `t.TempDir()`.
9. **Append-Only JSONL**: `analytics` and `tamper` append safely and skip corrupt lines on read.
10. **Lock Discipline & Goroutine Teardown**: Never hold mutexes over slow disk/network I/O on hot paths. Ensure `Stop()` / `context` cleanly stops background tickers and goroutines.
11. **Canonical Web Port**: Use `httpapi.DefaultAddr` (`127.0.0.1:48902`); do not hardcode port literals across packages.

---

## 3. Known Hardening & Regression Checklist

- See [../bug-hunt-plan.md](../bug-hunt-plan.md) — preserve regressions for orphan firewall sweep, batch `BlockDomains` preserving existing blocks, refresh goroutine shutdown, ICS overnight `+1h` windows, and `store.Save` rollback.

---

## 4. Testing

```powershell
go test ./internal/... -count=1 -timeout=120s
# Run race detector (MSYS2/MinGW UCRT64) when touching scheduler, pomodoro, eventhub, or processguard:
go test -race ./internal/domain/scheduler/... ./internal/domain/pomodoro/... ./internal/transport/eventhub/... ./internal/infrastructure/processguard/... -count=1
# Fuzz tests:
go test ./internal/domain/schedule -fuzz=FuzzParseICS -fuzztime=10s
```
