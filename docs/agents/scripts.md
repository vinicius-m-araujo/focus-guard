# Scripts, Installers & Packaging Guide (`scripts/`, `packaging/`)

> Read this guide before modifying PowerShell scripts, shell scripts, WiX MSI templates, signing scripts, or icon/manifest resources.

---

## 1. File Inventory

| File / Path | Purpose |
|---|---|
| `scripts/install-daemon.ps1` | Windows installer: copies binaries to `%ProgramFiles%\FocusGuard`, registers SCM services (`FocusGuard`, `FocusGuardWatchdog`), Defender exclusions, and desktop shortcut targeting `focusguard-web.exe`. |
| `scripts/validate-windows.ps1` | Full Windows validation suite (platform policy, rule mirrors, PowerShell syntax, BOM, `gofmt`, IPC contract, npm audit/test/build, Go build/vet/test, 4 `.exe` builds, `verifyicon`, `govulncheck`). |
| `scripts/test-windows-platform.ps1` | Enforces Windows-only policy (no Linux artifacts, no `*_linux*.go`, no `android/`). |
| `scripts/sign-windows.ps1` | Authenticode signing (`-TestCert`, `-CertThumbprint`, PFX, `Set-AuthenticodeSignature` fallback). |
| `scripts/build-msi.sh` & `scripts/msi/` | Builds `focusguard[-server]-<v>-<arch>.msi` via `go-msi` + WiX 3.10+ (`wix.json`, `wix-server.json`, `product.wxs`). |
| `scripts/check-session-log.sh` | Validates `docs/session-log/*.md` naming and section structure (`--today` for local DoD). |
| `scripts/gen-contract/main.go` | Generates/checks (`--check`) `focusguard-ui/src/api/types.ts` from Go AST. |
| `scripts/verifyicon/main.go` | Verifies embedded icon resources match `packaging/focusguard.ico`. |
| `packaging/` | Canonical artwork (`artwork/focusguard.png`), `focusguard.ico`, `versioninfo-daemon.json`, manifests, `server.role`. |

---

## 2. Specific Rules & Gotchas

1. **CRITICAL — UTF-8 BOM on `scripts/install-daemon.ps1`**:
   `scripts/install-daemon.ps1` **MUST** retain its UTF-8 BOM (`0xEF, 0xBB, 0xBF`). Saving without a BOM breaks accented PT-BR output in PowerShell 5.1 and fails CI.
2. **LF Line Endings for `*.sh`**: All `.sh` scripts must keep LF endings (`.gitattributes`).
3. **PowerShell AST Cleanliness**: All `scripts/*.ps1` files must parse with zero errors under `[System.Management.Automation.Language.Parser]::ParseFile`.
4. **Idempotent Installers & Best-Effort Steps**: Re-running `install-daemon.ps1` must cleanly update services/shortcuts; non-critical steps (shortcut, tray autostart, Defender exclusions) must warn and continue on failure.
5. **Windows Process Locks in MSI Upgrades**: Running tray/web processes lock `.exe` files; WiX hooks stop processes before `InstallValidate`. Immediate `when: "install"` hooks (such as launching `focusguard-tray.exe` with `Impersonate="yes"`) **must** run `After="InstallFinalize"` in `scripts/msi/product.wxs` so files are actually on disk (deferred actions run at `InstallFinalize`, not at `InstallServices`). Service recovery actions in `install-daemon.ps1`, `msi/wix.json`, and `internal/infrastructure/autostart` must stay aligned.
6. **Unified MSI `UpgradeCode`**: Desktop and Server editions share the same `UpgradeCode` (`AllowSameVersionUpgrades="yes"`). Keep temporary WiX build artifacts on the same drive as the repo.
7. **GoReleaser Hooks**: `.goreleaser.yaml` hooks run `sh -c` explicitly because GoReleaser does not invoke hooks inside a subshell. The `tray-shim-windows` target emits a transitional no-op `focusguard-tray.exe` in the release zip only (not in MSI or `install-daemon.ps1`) to unblock self-updates from pre-`v0.29.0` daemons.

---

## 3. Validation

```powershell
# PowerShell AST check & installer BOM check:
Get-ChildItem scripts -Filter '*.ps1' | ForEach-Object {
  $pe = $null
  [void][System.Management.Automation.Language.Parser]::ParseFile($_.FullName, [ref]$null, [ref]$pe)
  if ($pe) { throw ($pe -join "`n") }
}
$bytes = [IO.File]::ReadAllBytes('scripts/install-daemon.ps1')
if (($bytes[0..2] -join ',') -ne '239,187,191') { throw 'Missing UTF-8 BOM' }

# Shell syntax & platform policy:
bash -n scripts/build-msi.sh scripts/check-session-log.sh
& .\scripts\test-windows-platform.ps1
go run ./scripts/verifyicon/main.go
```
