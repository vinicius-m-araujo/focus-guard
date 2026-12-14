# Frontend / Web UI Guide (`focusguard-ui/`)

> Read this guide (and [../ui-plan.md](../ui-plan.md) when altering screens or API interactions) before editing any code in `focusguard-ui/` or `cmd/focusguard-web/assets/`.

---

## 1. Purpose & Stack

The **React 18 + Vite + TypeScript + Tailwind v4** interface for FocusGuard, served by `focusguard-web` on `http://127.0.0.1:48902` (embedded into `focusguard-web.exe` via `go:embed all:assets`). Access is direct and passwordless on loopback (`ADR-11`).

---

## 2. Directory Structure

| Path | Purpose |
|---|---|
| `src/api/types.ts` | **Auto-generated mirror of the Go IPC contract** — never edit manually; regenerate via `make contract` (`go run ./scripts/gen-contract/main.go`). |
| `src/api/client.ts` | HTTP-to-IPC client: `action()`, `execAction()`, `pingDaemon()`, `authStatus()`. |
| `src/context/` | `auth-context.tsx` (local session state) and `data-context.tsx` (SSE `/api/events`, status/presets/stats, daemon health). |
| `src/App.tsx` | Main shell: desktop sidebar + mobile `Sheet` navigation (no login gate). |
| `src/screens/` | UI screens: Dashboard, Bloquear, Pomodoro, Agenda, Apps, Presets, Estatísticas, Segurança, Configurações. |
| `src/components/` | Custom components (`circular-timer.tsx`, `weekly-grid.tsx`, `theme-provider.tsx`, `screen.tsx`). |
| `src/components/ui/` | Radix/shadcn-style primitives (`button`, `card`, `dialog`, `sheet`, `tabs`, `sonner`, etc.). |
| `src/hooks/` | Custom hooks (`useCountdown.ts`, etc.). |
| `src/lib/utils.ts` | Shared utilities (`cn` for Tailwind class merging) and `toast.ts`. |

---

## 3. UI Rules & Conventions

1. **Strict TDD (Vitest FIRST)**: Write failing Vitest tests (`npm test`) before modifying or adding components, screens, hooks, or API client code.
2. **PT-BR User Strings / English Code**: All visible UI labels, buttons, toasts, and error messages must be in **Brazilian Portuguese (PT-BR)**; code, identifiers, and comments in **English**. Two-space indentation, PascalCase components, `use...` hooks.
3. **Never Assume State Client-Side**: Mutations (blocking, presets, pomodoro, goals, schedules) must inspect the daemon response (`success` / `message`) and surface `message` to the user. Never permit bypassing or shortening active blocks (e.g., `Bloquear.tsx` disables `Substituir` if duration would shorten an active block).
4. **Go ↔ JS Serialization Rules**:
   - Go `time.Duration` values (`goal`, elapsed time) arrive in **nanoseconds** (`ns / 1e9 / 60` for minutes).
   - Timestamps (`ExpiresAt`, `StartedAt`, `at`) arrive as **RFC3339** strings (`new Date(rfc3339)`).
   - Duration inputs sent to Go must be valid Go duration strings (`"30m"`, `"2h"`, `"45m"`).
5. **Domain-Level Blocking**: Blocks apply only to domains, hostnames, or presets (no URL path blocking).
6. **Daemon Offline Handling**: When `focusguard-web` returns HTTP `503` (or `pingDaemon()` fails), display the daemon-offline indicator and avoid stale cached state.
7. **Security**: Never use `dangerouslySetInnerHTML`. Rely on React escaping and backend CSP headers.
8. **IPC Contract Parity**: If Go IPC structs changed, run `make contract` and verify `go run ./scripts/gen-contract/main.go --check` before committing.
9. **Embed Assets After UI Changes**: Always rebuild and copy `dist/` into `cmd/focusguard-web/assets/` (never commit a stale embedded build when modifying `focusguard-ui/`).

---

## 4. Validation Commands

```powershell
Push-Location focusguard-ui
npm audit --audit-level=high   # Must report 0 high/critical vulnerabilities
npm test                       # Vitest unit/integration suite
npm run build                  # tsc --noEmit && vite build
Pop-Location

# Copy dist/ into cmd/focusguard-web/assets/ (keeping .gitkeep):
Get-ChildItem -Path "cmd\focusguard-web\assets" -Force -Exclude ".gitkeep" | Remove-Item -Recurse -Force
Copy-Item -Path "focusguard-ui\dist\*" -Destination "cmd\focusguard-web\assets" -Recurse -Force
```
