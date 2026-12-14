# FocusGuard Architecture & ADRs

> Read this guide before changing architectural boundaries, daemon lifecycle, IPC contracts, OS perimeters, or security guarantees.

---

## 1. Platform Exclusivity (Windows 10/11 Desktop)

FocusGuard exclusively supports **Windows 10/11** (`x86_64` and `ARM64`). All Linux (`iptables`, `systemd`) and Android code, workflows, and installers have been completely purged.

- **Strictly prohibited**: never reintroduce Linux/Android files (`*_linux*.go`, `*_darwin.go`, `android/`), POSIX syscalls (`syscall.Kill`, `SIGTERM`), Unix paths (`/etc/hosts`), or runtime OS switches for non-Windows platforms.
- **Native Windows perimeters**:
  - **Firewall**: `netsh advfirewall firewall ...` (`internal/infrastructure/enforcer`). Active domain blocks sinkhole routable IPs (`enforcer.FilterBlockableIPs` strips loopback/unspecified/link-local/multicast); orphan rules are swept on session expiry.
  - **Hosts file**: `C:\Windows\System32\drivers\etc\hosts` (`127.0.0.1` / `::1` sinkholing written atomically and guarded by `hostswatch`).
  - **Service Control Manager (SCM)**: `FocusGuard` (`focusguard-daemon`) and `FocusGuardWatchdog` (`focusguard-watchdog`) via `golang.org/x/sys/windows/svc`.
  - **Autostart**: `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` (tray user-space autostart).
  - **Process Guard**: distracting desktop apps terminated via Windows Toolhelp32 APIs (`internal/infrastructure/processguard`).
  - **Paths**: `%ProgramFiles%\FocusGuard` (binaries) and `%ProgramData%\FocusGuard` (state & logs).
  - **Windows Defender & Signing**: `focusguard doctor` inspects `Get-MpThreatDetection` (`SettingsModifier:Win32/HostsFileHijack`), exclusions (`Add-MpPreference`), `mpssvc` firewall status, and port 53 conflicts (`SharedAccess`); `scripts/sign-windows.ps1` handles Authenticode signing.

---

## 2. Architectural Decision Records (ADRs)

Every contributor and AI agent must adhere to these **11 core architectural decisions**:

### ADR-01: Exclusivity to Windows Platform
- **Decision**: Build exclusively for Windows desktop without cross-platform abstraction overhead.
- **Invariant**: All platform-specific code resides in `_windows.go` files or `internal/infrastructure/*`.

### ADR-02: Strict Separation of Privilege (Least Privilege)
- **Decision**: Only `focusguard-daemon` runs elevated (`LocalSystem` service with `requireAdministrator` manifest). All client components (`focusguard`, `focusguard-tray`, `focusguard-web`, `focusguard-watchdog`) run **strictly unelevated** in user space.
- **Invariant**: **NEVER** add an elevation manifest or request administrative privileges for `focusguard-tray` or `focusguard-web`.

### ADR-03: Authoritative State in RAM (RAM > Disk)
- **Decision**: The `Scheduler` in daemon memory is the single authoritative source of truth. `%ProgramData%\FocusGuard\state.json` is an asynchronous, atomic mirror.
- **Invariant**: Queries are served from memory; disk writes go to temp files then atomically rename. On divergence, RAM wins and disk is repaired (`Reconcile`).

### ADR-04: Cryptographic Self-Write Marking (Anti-Loop SHA-256)
- **Decision**: The daemon hashes legitimate writes to `hosts` and `state.json` via `MarkSelfWrite` before filesystem watchers (`HostsWatcher`, `StateWatcher`) process `fsnotify` events.
- **Invariant**: Any modification without a matching SHA-256 hash in memory is treated as external tampering, reverted immediately, and logged to `tamper.jsonl`.

### ADR-05: Zero-Backdoor / Strict Focus Policy
- **Decision**: There is **NO** manual unblock command, shortcut, bypass, or backdoor to terminate or shorten an active Pomodoro or hard block session before its scheduled expiration.
- **Invariant**: Never implement any feature, endpoint, or hidden parameter to unblock or shorten an active session early. `Scheduler.Block`, `BlockDomains`, and `--replace` reject/prevent shortening active blocks and preserve pre-existing blocks on `enforcer` rollback; `enforcer.FilterBlockableIPs` strips loopback/unspecified/link-local/multicast IPs so already-sinkholed `hosts` entries (`127.0.0.1` / `::1`) never trigger `netsh` invalid-IP errors.

### ADR-06: Independent Watchdog & Smart Recovery
- **Decision**: An independent Windows service (`focusguard-watchdog`) monitors daemon health via loopback IPC heartbeat.
- **Invariant**: When health checks repeatedly fail, the watchdog initiates Smart Recovery and rolls back `.exe` files to the previous stable backup.

### ADR-07: Single Source of Truth for IPC Contracts (Go AST → TypeScript)
- **Decision**: Go structs in `internal/transport/ipc` and domain packages define the canonical wire schema. `scripts/gen-contract` parses Go AST and generates `focusguard-ui/src/api/types.ts`.
- **Invariant**: Any change to IPC request/response types requires running `make contract` and committing both Go and TypeScript changes together.

### ADR-08: Monolithic Embedded Web UI
- **Decision**: The React 18 SPA is compiled into static assets and embedded into `focusguard-web.exe` via `go:embed all:assets`.
- **Invariant**: Always run `make ui` before compiling `focusguard-web`.

### ADR-09: Windows Executable Locking & Safe Binary Swapping
- **Decision**: Because Windows locks executing `.exe` files, updates stop companions (`tray`, `watchdog`), swap binaries via rename/move, and fall back to Win32 `MoveFileEx(MOVEFILE_DELAY_UNTIL_REBOOT)` if locked.
- **Invariant**: The daemon exits with code `1` after applying an update so SCM restarts it with the new binary (pending-restart/watcher mechanism was deliberately removed and must not be reintroduced).

### ADR-10: Best-Effort Non-Fatal OS Operations
- **Decision**: Failures in non-critical OS operations (toast notifications, secondary firewall sweep, autostart registration) log warnings and **never crash or panic the daemon**.

### ADR-11: Passwordless Local Web UI & Default-On Motivational Interceptor
- **Decision**: The loopback Web UI (`focusguard-web` on `httpapi.DefaultAddr`, `127.0.0.1:48902`) grants direct local access without a login/password screen (matching CLI and Tray loopback trust), and the Focus Interceptor Page (`:80`/`:443` static motivational block page) starts enabled by default unless explicitly opted out (`InterceptorDisabled` in `state.json`).
- **Invariant**: `httpapi` authorizes local requests without requiring a session cookie while keeping `user-verify` blocked from `/api/action`; `Scheduler` defaults `interceptorEnabled = true` unless `state.InterceptorDisabled` is true.

---

## 3. Data Flow & Component Model

```
CLI (focusguard) ────────┐
Tray (focusguard-tray) ──┼── IPC (loopback TCP / JSON: 48901) ──→ Daemon (focusguard-daemon)
Web (focusguard-web) ────┘                                                │
                                                                     [Scheduler]  ← Source of truth in RAM
                                                                  ┌────────┴────────┐
                                                             [Store]          [Enforcer]
                                                       (atomic state.json)   ┌────┴────┐
                                                                       hosts      Windows Firewall
                                                                  ┌────────┴────────┐
                                                           [HostsWatcher]    [StateWatcher]
                                                          (fsnotify + SHA-256 anti-tamper)
```

---

## 4. Glossary

- **Self-write**: A write to `hosts` or `state.json` initiated by the daemon itself, marked with a SHA-256 hash to prevent tamper false positives.
- **Reconcile**: Scheduler re-evaluates in-memory state and re-enforces active OS rules (hosts, DNS, firewall) to heal external drift.
- **RAM > Disk**: `state.json` mirrors scheduler memory; on divergence, RAM wins and disk is overwritten.
- **Tamper**: Any unauthorized external modification to `hosts` or `state.json`.
- **Best-effort**: Auxiliary operations whose failures log warnings without stopping the daemon.
- **Smart Recovery**: `focusguard-watchdog` rollback mechanism restoring working `.exe` backups when an update fails health checks.
