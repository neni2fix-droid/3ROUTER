# OPENTRINITY — Progress Log

Every completed task is recorded here in chronological order (newest at the bottom) with date, scope, changed files, and verification results.

---

## Baseline — 2026-11-26

### Completed: Repository audit & tracking setup (`fix.md` and `progress.md`)
- **Scope:**
  - Verified build completeness against [MVP_BUILD_PROMPT.md](file:///c:/Users/ai9/Documents/opentrinity/docs/MVP_BUILD_PROMPT.md) (implemented) and [SPEC.md](file:///c:/Users/ai9/Documents/opentrinity/SPEC.md) v1.6.6 (v1.6.6 dashboard/telemetry/discovery/ops features deferred).
  - Documented all 15 verified issues and improvements (`FIX-01` through `FIX-15`) plus the deferred v1.6.6 backlog in [fix.md](file:///c:/Users/ai9/Documents/opentrinity/fix.md).
  - Created this [progress.md](file:///c:/Users/ai9/Documents/opentrinity/progress.md) ledger to track all completed tasks going forward.
- **Files created:**
  - [fix.md](file:///c:/Users/ai9/Documents/opentrinity/fix.md)
  - [progress.md](file:///c:/Users/ai9/Documents/opentrinity/progress.md)
- **Verification baseline observed at handoff:**
  - `go test -vet=off -v ./...`: `internal/apply`, `internal/database`, `internal/routingconfig`, `internal/tui` PASS; `internal/gateway` had 5 PASS and 3 loopback-proxy failures due to sandbox blocking `httptest.NewServer` loopback TCP connections; 6 packages had no test files yet.

---

## Fixes Batch (`FIX-01` through `FIX-15`) — 2026-11-26

### Completed: Database & CLI deployment toggle + provider/model/credential lifecycle (`FIX-01`, `FIX-05`, `FIX-14`)
- **Scope:**
  - Added `Store.SetDeploymentEnabled`, `Store.SetProviderEnabled`, `Store.DeleteProvider`, `Store.SetModelEnabled`, `Store.DeleteModel`.
  - Changed `parseID` to return `(int64, error)` and checked it across all CLI subcommands so invalid IDs fail instead of defaulting to `0`.
  - Added `routingconfig.ValidateKind`, `providers disable|enable|remove`, `models disable|enable|remove`, `credentials enable`, and documented `/v1/responses` and new CLI commands in [README.md](file:///c:/Users/ai9/Documents/opentrinity/README.md).
- **Files changed:**
  - [internal/database/store.go](file:///c:/Users/ai9/Documents/opentrinity/internal/database/store.go)
  - [internal/database/store_test.go](file:///c:/Users/ai9/Documents/opentrinity/internal/database/store_test.go)
  - [internal/routingconfig/generate.go](file:///c:/Users/ai9/Documents/opentrinity/internal/routingconfig/generate.go)
  - [internal/routingconfig/generate_test.go](file:///c:/Users/ai9/Documents/opentrinity/internal/routingconfig/generate_test.go)
  - [cmd/opentrinity/main.go](file:///c:/Users/ai9/Documents/opentrinity/cmd/opentrinity/main.go)
  - [README.md](file:///c:/Users/ai9/Documents/opentrinity/README.md)

### Completed: Atomic apply & last-good rollback semantics (`FIX-02`, `FIX-11`)
- **Scope:**
  - Preserved the prior active generation ID and YAML as `last_good_generation_id` / `LastGood` when applying a new generation, demoted prior generation to `"last-good"` (and rolled-back generation to `"rolled-back"`), and eliminated the double LiteLLM restart per apply/rollback.
- **Files changed:**
  - [internal/apply/apply.go](file:///c:/Users/ai9/Documents/opentrinity/internal/apply/apply.go)
  - [internal/apply/apply_test.go](file:///c:/Users/ai9/Documents/opentrinity/internal/apply/apply_test.go)

### Completed: Supervisor crash recovery, lock discipline & secret env scoping (`FIX-03`, `FIX-06`, `FIX-10`, `FIX-15`)
- **Scope:**
  - Unified child spawning into `spawnLocked` so activation-restarted LiteLLM processes report exits to `s.exited`.
  - Released `s.mu` across restart backoff (cancellable via `s.stopCh`) and `waitHTTP` readiness polling.
  - Stripped `OT_GATEWAY_KEY` / `OT_LITELLM_KEY` from inherited child env unless explicitly passed to the child that needs them, and warned on `gateway key rotate` when supervisor is running.
  - Shared `config.MergeEnv`, ordered `cmdStatus` listener output, added `[::1]` to `portConflictMessage`, and removed dead code + stale root `opentrinity.exe`.
- **Files changed:**
  - [internal/config/paths.go](file:///c:/Users/ai9/Documents/opentrinity/internal/config/paths.go)
  - [internal/supervisor/supervisor.go](file:///c:/Users/ai9/Documents/opentrinity/internal/supervisor/supervisor.go)
  - [cmd/opentrinity/main.go](file:///c:/Users/ai9/Documents/opentrinity/cmd/opentrinity/main.go)

### Completed: Gateway concurrency race, error envelopes, log IDs & deduplication (`FIX-04`, `FIX-12`, `FIX-13`)
- **Scope:**
  - Consolidated `completion`, `responses`, and `messages` into `forwardInference` with atomic `AddInt64` concurrency enforcement, Anthropic error envelopes on `/v1/messages`, and `request_id` correlation in `logModel`.
- **Files changed:**
  - [internal/gateway/gateway.go](file:///c:/Users/ai9/Documents/opentrinity/internal/gateway/gateway.go)
  - [internal/gateway/gateway_test.go](file:///c:/Users/ai9/Documents/opentrinity/internal/gateway/gateway_test.go)

### Completed: TUI "Add model" workflow & error deduplication (`FIX-07`, `FIX-08`)
- **Scope:**
  - Added `"Add model"` menu flow wired to `store.AddModel`, fixed `setError` double-rendering, removed unused `deploymentModelID`, and added supervisor status to TUI `Status()`.
- **Files changed:**
  - [internal/tui/tui.go](file:///c:/Users/ai9/Documents/opentrinity/internal/tui/tui.go)
  - [internal/tui/tui_test.go](file:///c:/Users/ai9/Documents/opentrinity/internal/tui/tui_test.go)
  - [cmd/opentrinity/main.go](file:///c:/Users/ai9/Documents/opentrinity/cmd/opentrinity/main.go)

### Completed: Unit tests for untested packages & binary rebuild (`FIX-09`)
- **Scope:**
  - Extracted `control.newHandler` and added tests for `cmd/opentrinity`, `internal/config`, `internal/control`, and `internal/supervisor` (`internal/platform/windows` and `internal/secrets` remain host-OS/Wincred integration-only).
  - Rebuilt [dist/opentrinity.exe](file:///c:/Users/ai9/Documents/opentrinity/dist/opentrinity.exe) with `CGO_ENABLED=0`.
- **Files created/changed:**
  - [internal/control/control.go](file:///c:/Users/ai9/Documents/opentrinity/internal/control/control.go)
  - [internal/control/control_test.go](file:///c:/Users/ai9/Documents/opentrinity/internal/control/control_test.go)
  - [internal/config/paths_test.go](file:///c:/Users/ai9/Documents/opentrinity/internal/config/paths_test.go)
  - [internal/supervisor/supervisor_test.go](file:///c:/Users/ai9/Documents/opentrinity/internal/supervisor/supervisor_test.go)
  - [cmd/opentrinity/main_test.go](file:///c:/Users/ai9/Documents/opentrinity/cmd/opentrinity/main_test.go)
  - [dist/opentrinity.exe](file:///c:/Users/ai9/Documents/opentrinity/dist/opentrinity.exe)
- **Verification:**
  - `CGO_ENABLED=0 GOPROXY=off go build -o dist/opentrinity.exe ./cmd/opentrinity`: exit code 0.
  - `go test -vet=off -count=1 ./...`: PASS across all 9 tested packages (`cmd/opentrinity`, `internal/apply`, `internal/config`, `internal/control`, `internal/database`, `internal/gateway`, `internal/routingconfig`, `internal/supervisor`, `internal/tui`).
  - `.\dist\opentrinity.exe --help`: exit code 0.

---

## Second-Pass Fixes (`FIX-16` through `FIX-19`) — 2026-11-26

### Completed: Second-pass audit fixes & rebuild (`FIX-16`–`FIX-19`)
- **Scope:**
  - Cleared `m.errors` on valid `viewInput` Enter in [internal/tui/tui.go](file:///c:/Users/ai9/Documents/opentrinity/internal/tui/tui.go) (`FIX-16`).
  - Checked `win.SignalGraceful` error in `stopChild` so Windows console-less processes terminate immediately instead of stalling 4s per child (`FIX-17`).
  - Deleted associated Windows Credential Manager entries before `DeleteProvider` in [cmd/opentrinity/main.go](file:///c:/Users/ai9/Documents/opentrinity/cmd/opentrinity/main.go) (`FIX-18`).
  - Added `routingconfig.ValidateModelID` and control/whitespace character checks in `ValidateAPIBase` (`FIX-19`).
  - Rebuilt [dist/opentrinity.exe](file:///c:/Users/ai9/Documents/opentrinity/dist/opentrinity.exe) (`CGO_ENABLED=0`).
- **Files changed:**
  - [internal/tui/tui.go](file:///c:/Users/ai9/Documents/opentrinity/internal/tui/tui.go)
  - [internal/tui/tui_test.go](file:///c:/Users/ai9/Documents/opentrinity/internal/tui/tui_test.go)
  - [internal/supervisor/supervisor.go](file:///c:/Users/ai9/Documents/opentrinity/internal/supervisor/supervisor.go)
  - [internal/routingconfig/generate.go](file:///c:/Users/ai9/Documents/opentrinity/internal/routingconfig/generate.go)
  - [internal/routingconfig/generate_test.go](file:///c:/Users/ai9/Documents/opentrinity/internal/routingconfig/generate_test.go)
  - [cmd/opentrinity/main.go](file:///c:/Users/ai9/Documents/opentrinity/cmd/opentrinity/main.go)
  - [dist/opentrinity.exe](file:///c:/Users/ai9/Documents/opentrinity/dist/opentrinity.exe)
- **Verification:**
  - `CGO_ENABLED=0 GOPROXY=off go build -o dist/opentrinity.exe ./cmd/opentrinity`: exit code 0.
  - `go test -vet=off -count=1 ./...`: PASS across all 9 tested packages (`cmd/opentrinity`, `internal/apply`, `internal/config`, `internal/control`, `internal/database`, `internal/gateway`, `internal/routingconfig`, `internal/supervisor`, `internal/tui`).

---

## OPENTRINITY desktop dashboard (Wails GUI) — 2026-12-03

### Completed: Native desktop dashboard with the OPENTRINITY O logo
- **Scope:**
  - Built a Wails v2 desktop app for the OPENTRINITY gateway, moving past the
    plan-only state recorded in [PLAN_GUI_SETUP.md](file:///c:/Users/ai9/Documents/opentrinity/PLAN_GUI_SETUP.md).
  - New shared Go binding layer `internal/guiapi` wraps the existing store,
    validators and Windows Credential Manager handling, so the dashboard and the
    CLI cannot drift apart. Secrets are never returned to the frontend.
  - Dashboard covers the full scope: provider cards (add/remove, enable
    toggle, API key entry, model registration), A/B/C slot assignment, live
    status, health checks, log viewer, and Start / Stop / Restart / Apply
    gateway controls.
  - Brand: the O logo from `brand/` is the window icon, the dashboard header
    mark and the favicon.
- **Files created:**
  - [internal/guiapi/api.go](file:///c:/Users/ai9/Documents/opentrinity/internal/guiapi/api.go)
  - [internal/guiapi/providers.go](file:///c:/Users/ai9/Documents/opentrinity/internal/guiapi/providers.go)
  - [internal/guiapi/models.go](file:///c:/Users/ai9/Documents/opentrinity/internal/guiapi/models.go)
  - [internal/guiapi/process.go](file:///c:/Users/ai9/Documents/opentrinity/internal/guiapi/process.go)
  - [gui/main.go](file:///c:/Users/ai9/Documents/opentrinity/gui/main.go)
  - [gui/app.go](file:///c:/Users/ai9/Documents/opentrinity/gui/app.go)
  - [gui/wails.json](file:///c:/Users/ai9/Documents/opentrinity/gui/wails.json)
  - [gui/go.mod](file:///c:/Users/ai9/Documents/opentrinity/gui/go.mod)
  - [gui/frontend/dist/index.html](file:///c:/Users/ai9/Documents/opentrinity/gui/frontend/dist/index.html)
  - [gui/frontend/dist/app.css](file:///c:/Users/ai9/Documents/opentrinity/gui/frontend/dist/app.css)
  - [gui/frontend/dist/app.js](file:///c:/Users/ai9/Documents/opentrinity/gui/frontend/dist/app.js)
  - [gui/build/appicon.png](file:///c:/Users/ai9/Documents/opentrinity/gui/build/appicon.png)
  - [gui/README.md](file:///c:/Users/ai9/Documents/opentrinity/gui/README.md)
  - [brand/opentrinity-o-mark.svg](file:///c:/Users/ai9/Documents/opentrinity/brand/opentrinity-o-mark.svg)
  - [brand/opentrinity-o-icon.png](file:///c:/Users/ai9/Documents/opentrinity/brand/opentrinity-o-icon.png)
- **Files changed:**
  - [progress.md](file:///c:/Users/ai9/Documents/opentrinity/progress.md)
  - [.gitignore](file:///c:/Users/ai9/Documents/opentrinity/.gitignore)
- **Verification:**
  - `go build ./internal/guiapi/`: exit code 0.
  - `go build -C gui ./...`: exit code 0.
  - `wails build -tags native_webview2loader -o opentrinity-gui`: built
    `gui/build/bin/opentrinity-gui.exe` (15,638,016 bytes).
  - Launched the built exe and confirmed the `OPENTRINITY` window renders the
    dashboard with the O logo, the three configured providers, the A/B/C slot
    assignments and live port status.
  - **Known constraint:** the `native_webview2loader` build tag is required on
    this machine. With Wails' default loader, WebView2 aborts startup with
    `error creating controller with 8000ffff: Catastrophic failure`. See
    [gui/README.md](file:///c:/Users/ai9/Documents/opentrinity/gui/README.md).
