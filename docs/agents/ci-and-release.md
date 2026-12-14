# CI, Validation, Commits & Release Guide

> Read this guide before running final validation, creating commits, updating session logs, or cutting a release.

---

## 1. GitHub Actions Zero-Failure Protocol (18 CI Checks)

CI workflows (`.github/workflows/test.yml` and `release.yml`) run on `windows-latest` for tags `v*`, published releases, and manual `workflow_dispatch`. Every change must satisfy all 18 checks:

| # | Check | Prevention Rule |
|---|---|---|
| 1 | **Platform policy** (`test-windows-platform.ps1`) | Pure Windows codebase; no Linux/Android targets or files. |
| 2 | **Rule mirrors** (`GEMINI.md` ↔ `AGENT.md`) | Run `make sync-rules` after editing any `GEMINI.md`. |
| 3 | **PowerShell syntax** | All `scripts/*.ps1` must pass PowerShell AST parsing. |
| 4 | **Installer UTF-8 BOM** | Preserve `0xEF, 0xBB, 0xBF` BOM on `scripts/install-daemon.ps1`. |
| 5 | **Go formatting** | Run `gofmt -w cmd internal scripts`. |
| 6 | **IPC contract** (`gen-contract --check`) | Run `make contract` after changing Go IPC structs. |
| 7 | **UI dependencies & security audit** | `npm ci` and `npm audit --audit-level=high` in `focusguard-ui/` must report 0 high/critical vulnerabilities. |
| 8 | **UI unit tests** | `npm test` (Vitest) must pass. |
| 9 | **UI production build** | `npm run build` (`tsc --noEmit && vite build`) must succeed. |
| 10 | **Embed UI assets** | Copy `focusguard-ui/dist/` into `cmd/focusguard-web/assets/`. |
| 11 | **Go build & vet** | `go build ./...` and `go vet ./...` must succeed cleanly. |
| 12 | **Go unit tests & coverage** | Mock all OS binaries (`netsh`, `sc.exe`, `hosts`); `go test ./... -count=1 -timeout=120s` must pass. |
| 13 | **Windows executables** | All 5 binaries (`focusguard`, `-daemon`, `-web`, `-tray`, `-watchdog`) must compile. |
| 14 | **Embedded tray icon** | `go run ./scripts/verifyicon/main.go` must pass (`make icon && make winres` if changed). |
| 15 | **Go vulnerability audit** | `go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./...` must report 0 affecting vulnerabilities. |
| 16 | **Session log structure** | `bash scripts/check-session-log.sh` must pass on all `docs/session-log/*.md` files. |
| 17 | **Windows ARM64 build** | `GOARCH=arm64 CGO_ENABLED=0 go build ./...` must compile cleanly. |
| 18 | **Windows race detector** (`windows-race`) | `go test -race ./... -count=1 -timeout=600s` under MSYS2/MinGW UCRT64 must pass. |

---

## 2. Mandatory Pre-Flight Checklist (Before Commit / Release)

Never skip security audits (`npm audit`, `govulncheck`), ARM64 build, or session-log validation:

```powershell
# 1. Full Windows validation (includes npm audit, Vitest, Vite build, gofmt, contract, go vet/test, 5 exes, verifyicon, govulncheck):
pwsh -File scripts/validate-windows.ps1 -SkipInstall

# Note: In an unelevated local shell, cmd/focusguard-daemon tests fail to launch due to the requireAdministrator manifest.
# Verify all other packages + compile daemon tests locally (GitHub Actions runner is elevated and runs all packages):
$pkgs = go list ./... | Where-Object { $_ -ne 'focusguard/cmd/focusguard-daemon' }
go test $pkgs -count=1 -timeout=120s
go test -c ./cmd/focusguard-daemon -o $env:TEMP\fg-daemon-test.exe

# 2. Windows ARM64 cross-compile:
$env:GOARCH = 'arm64'; $env:CGO_ENABLED = '0'; go build ./...
Remove-Item Env:GOARCH; Remove-Item Env:CGO_ENABLED

# 3. Rule mirrors & session logs:
foreach ($d in @('.', 'cmd', 'focusguard-ui', 'internal', 'scripts')) {
  if ((Get-FileHash "$d/GEMINI.md").Hash -ne (Get-FileHash "$d/AGENT.md").Hash) { throw "Rule drift in $d" }
}
bash scripts/check-session-log.sh
bash scripts/check-session-log.sh --today
```

---

## 3. Commit & Session-Log Conventions

### Conventional Commits (English, with scope)
```
<type>(<scope>): <short imperative description>
```
- **Types**: `feat`, `fix`, `perf`, `docs`, `test`, `ci`, `chore`.
- **Common scopes**: `ui`, `install`, `icon`, `tray`, `update`, `store`, `scheduler`, `enforcer`, `watchers`, `daemon`, `ipc`, `autostart`, `dns`, `session`, `security`, `rules`, `changelog`.
- **Rules**: Keep subject ≤ 72 chars in lowercase imperative mood; **never** add automated tool footers (`Generated with...`, `Co-Authored-By:...`, enforced by `.githooks/commit-msg`).

### Daily Session Log (`docs/session-log/YYYY-MM-DD.md`)
Update today's log before finishing any work session using this exact structure:
```markdown
# Sessão — YYYY-MM-DD

## O que foi feito
- ...

## Em andamento / pendências
- ...

## Validação
- ...
```

---

## 4. Releases

Follow [../release.md](../release.md) step-by-step:
1. Update `CHANGELOG.md` (move `[Não publicado]` items into `## [X.Y.Z] - YYYY-MM-DD`).
2. Run the full Mandatory Pre-Flight Checklist above.
3. Commit changes, create annotated tag `git tag -a vX.Y.Z -m "Release vX.Y.Z"`, and push `origin main` + `origin vX.Y.Z` (triggers `.github/workflows/release.yml` + `test.yml`).
