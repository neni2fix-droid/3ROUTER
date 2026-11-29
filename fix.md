# OPENTRINITY — Fix & Improvement Backlog

Generated from codebase review on 2026-11-26.
Status legend: `[ ]` open · `[x]` completed (logged in [progress.md](file:///c:/Users/ai9/Documents/opentrinity/progress.md))

---

## Must Fix

### [x] FIX-01 — `deployments enable` and `deployments disable` fail with a foreign-key error
- **Location:** [cmd/opentrinity/main.go](file:///c:/Users/ai9/Documents/opentrinity/cmd/opentrinity/main.go), [internal/database/store.go](file:///c:/Users/ai9/Documents/opentrinity/internal/database/store.go)
- **Fix applied:** Added `Store.SetDeploymentEnabled(slot, enabled)` updating only `enabled` without touching `model_id`, and wired `cmdDeployments enable|disable` to it.
- **Verification:** `TestFreshMigrationAndForeignKeys` (`internal/database`) & `TestCLIProvidersModelsAndDeploymentsManagement` (`cmd/opentrinity`) PASS.

### [x] FIX-02 — `apply rollback` restores the current active generation instead of the previous good one
- **Location:** [internal/apply/apply.go](file:///c:/Users/ai9/Documents/opentrinity/internal/apply/apply.go)
- **Fix applied:** `Manager.Run` now preserves the prior `active_generation_id` as `last_good_generation_id` (marking that generation `"last-good"` and saving `oldYAML` to `LastGood`), and `Rollback()` marks the rolled-back generation `"rolled-back"`. `Run(id)` only blocks `"active"`, allowing re-applying prior `"last-good"` generations.
- **Verification:** `TestSuccessfulApplySetsLastGoodAndRollback` (`internal/apply`) PASS.

### [x] FIX-03 — LiteLLM crash auto-restart stops working after `apply run` or `apply rollback`
- **Location:** [internal/supervisor/supervisor.go](file:///c:/Users/ai9/Documents/opentrinity/internal/supervisor/supervisor.go)
- **Fix applied:** Unified child process spawning into `spawnLocked`, which always sends exited children to `s.exited` after `close(c.done)`.
- **Verification:** `TestSpawnLockedNotifiesExitedChannel` (`internal/supervisor`) PASS.

### [x] FIX-04 — Gateway concurrency cap has a check-then-increment race
- **Location:** [internal/gateway/gateway.go](file:///c:/Users/ai9/Documents/opentrinity/internal/gateway/gateway.go)
- **Fix applied:** Replaced load-then-add with atomic `atomic.AddInt64(&h.inFlight, 1) > maxConcurrent` check (decrementing immediately when rejected).
- **Verification:** `TestConcurrencyLimitReturns429` (`internal/gateway`, asserting `peak <= maxConcurrent`) PASS.

### [x] FIX-05 — Non-numeric IDs in `apply run <id>` silently trigger a fresh apply
- **Location:** [cmd/opentrinity/main.go](file:///c:/Users/ai9/Documents/opentrinity/cmd/opentrinity/main.go)
- **Fix applied:** Changed `parseID(s)` to return `(int64, error)` rejecting non-numeric and `<= 0` values, and checked it across all CLI subcommands.
- **Verification:** `TestParseIDRejectsInvalidInputs` & `TestCLIApplyRejectsNonNumericGenerationID` (`cmd/opentrinity`) PASS.

### [x] FIX-06 — Supervisor holds `s.mu` across 30s restart backoff and 20s health-check waits
- **Location:** [internal/supervisor/supervisor.go](file:///c:/Users/ai9/Documents/opentrinity/internal/supervisor/supervisor.go)
- **Fix applied:** Released `s.mu` before backoff wait (using cancellable `s.stopCh`) and before `waitHTTP(...)` in `restartLiteLLMForActivation`.
- **Verification:** `TestShutdownUnblocksDuringRestartBackoff` (`internal/supervisor`) PASS.

### [x] FIX-07 — First-time setup cannot be completed in the TUI (missing "Add model")
- **Location:** [internal/tui/tui.go](file:///c:/Users/ai9/Documents/opentrinity/internal/tui/tui.go), [cmd/opentrinity/main.go](file:///c:/Users/ai9/Documents/opentrinity/cmd/opentrinity/main.go)
- **Fix applied:** Added `"Add model"` menu item (provider picker + model ID input) backed by `Services.AddModel`, wired to `store.AddModel` in `cmdTUI` (plus supervisor running/stopped status in `Status()`).
- **Verification:** `TestAddModelFlowCallsService` (`internal/tui`) PASS.

### [x] FIX-08 — TUI prints every error message twice
- **Location:** [internal/tui/tui.go](file:///c:/Users/ai9/Documents/opentrinity/internal/tui/tui.go)
- **Fix applied:** Cleared `m.message = ""` inside `setError` so `View()` renders errors once.
- **Verification:** `TestSetErrorRendersOnce` (`internal/tui`) PASS.

---

## Should Fix

### [x] FIX-09 — Add unit tests for untested packages
- **Location:** [cmd/opentrinity/main_test.go](file:///c:/Users/ai9/Documents/opentrinity/cmd/opentrinity/main_test.go), [internal/config/paths_test.go](file:///c:/Users/ai9/Documents/opentrinity/internal/config/paths_test.go), [internal/control/control_test.go](file:///c:/Users/ai9/Documents/opentrinity/internal/control/control_test.go), [internal/supervisor/supervisor_test.go](file:///c:/Users/ai9/Documents/opentrinity/internal/supervisor/supervisor_test.go)
- **Fix applied:** Added unit tests for `cmd/opentrinity`, `internal/config`, `internal/control`, and `internal/supervisor`, and updated `internal/gateway/gateway_test.go` to use an in-process `RoundTripper` so gateway streaming/concurrency tests run cleanly offline/sandboxed. (`internal/platform/windows` and `internal/secrets` still have no standalone unit tests because they directly invoke Windows Job Objects and Credential Manager.)
- **Verification:** `go test -vet=off -count=1 ./...` — all 9 packages with tests PASS.

### [x] FIX-10 — Gateway key rotation does not update running `gateway`, and secrets leak into unrelated child envs
- **Location:** [cmd/opentrinity/main.go](file:///c:/Users/ai9/Documents/opentrinity/cmd/opentrinity/main.go), [internal/supervisor/supervisor.go](file:///c:/Users/ai9/Documents/opentrinity/internal/supervisor/supervisor.go)
- **Fix applied:** `gateway key rotate` now detects a running supervisor and instructs the user to run `opentrinity restart`; `supervisor` strips `OT_GATEWAY_KEY` and `OT_LITELLM_KEY` from inherited `os.Environ()` and passes each key only to the child that needs it.
- **Verification:** `TestBuildChildEnvStripsInheritedSecrets` (`internal/supervisor`) PASS.

### [x] FIX-11 — `apply run` and `apply rollback` restart LiteLLM twice per activation
- **Location:** [internal/apply/apply.go](file:///c:/Users/ai9/Documents/opentrinity/internal/apply/apply.go)
- **Fix applied:** `Run` and `Rollback` now write `m.Paths.Generated`, call `m.activate(m.Paths.Generated)` once, and restore `oldYAML` on failure.
- **Verification:** `TestSuccessfulApplySetsLastGoodAndRollback` & `TestFailedActivationPreservesActiveFile` (`internal/apply`) PASS.

### [x] FIX-12 — `/v1/messages` returns OpenAI error JSON on gateway errors, and `rejected_model` logs lose `request_id`
- **Location:** [internal/gateway/gateway.go](file:///c:/Users/ai9/Documents/opentrinity/internal/gateway/gateway.go)
- **Fix applied:** Passed generated `id` into `logModel` and updated `writeError` to emit Anthropic-formatted error envelopes on `/v1/messages`.
- **Verification:** `TestMessagesGatewayErrorsUseAnthropicEnvelopeAndLogRequestID` (`internal/gateway`) PASS.

### [x] FIX-13 — Deduplicate `completion`, `responses`, and `messages` in `gateway.go`
- **Location:** [internal/gateway/gateway.go](file:///c:/Users/ai9/Documents/opentrinity/internal/gateway/gateway.go)
- **Fix applied:** Consolidated all three routes into `forwardInference(w, r, id)`.
- **Verification:** `internal/gateway` test suite (9/9 tests) PASS.

### [x] FIX-14 — Provider `kind` is ignored, providers/models cannot be edited or deleted, and `README.md` omits `/v1/responses`
- **Location:** [cmd/opentrinity/main.go](file:///c:/Users/ai9/Documents/opentrinity/cmd/opentrinity/main.go), [internal/database/store.go](file:///c:/Users/ai9/Documents/opentrinity/internal/database/store.go), [internal/routingconfig/generate.go](file:///c:/Users/ai9/Documents/opentrinity/internal/routingconfig/generate.go), [README.md](file:///c:/Users/ai9/Documents/opentrinity/README.md)
- **Fix applied:** Added `routingconfig.ValidateKind`, `providers disable|enable|remove`, `models disable|enable|remove`, `credentials enable`, updated `cmdCredentials` usage text, and documented `/v1/responses` and new commands in `README.md`.
- **Verification:** `TestValidateAPIBase` (`internal/routingconfig`) & `TestCLIProvidersModelsAndDeploymentsManagement` (`cmd/opentrinity`) PASS.

---

## Nice to Have

### [x] FIX-15 — Clean up duplicated/unused code, map-order randomness, `[::1]` check, and stale root binary
- **Location:** [internal/config/paths.go](file:///c:/Users/ai9/Documents/opentrinity/internal/config/paths.go), [internal/supervisor/supervisor.go](file:///c:/Users/ai9/Documents/opentrinity/internal/supervisor/supervisor.go), [internal/tui/tui.go](file:///c:/Users/ai9/Documents/opentrinity/internal/tui/tui.go), [cmd/opentrinity/main.go](file:///c:/Users/ai9/Documents/opentrinity/cmd/opentrinity/main.go)
- **Fix applied:** Shared `config.MergeEnv`, removed dead `var _ = context.Background` and `deploymentModelID`, ordered `cmdStatus` listener output with a slice, added `[::1]` check to `portConflictMessage`, and deleted stale root `opentrinity.exe`.
- **Verification:** `TestMergeEnvStripsAndOverrides` (`internal/config`), `CGO_ENABLED=0 go build -o dist/opentrinity.exe ./cmd/opentrinity`, and `.\dist\opentrinity.exe --help` PASS.

---

## Second-Pass Fixes (2026-11-26)

### [x] FIX-16 — TUI keeps stale `"input cannot be empty"` error after subsequent valid input
- **Location:** [internal/tui/tui.go](file:///c:/Users/ai9/Documents/opentrinity/internal/tui/tui.go#L123-L131)
- **Fix applied:** Cleared `m.errors = ""` on non-empty `tea.KeyEnter` in `viewInput` before calling `submitInput`.
- **Verification:** `TestEmptyInputErrorClearsAfterValidSubmit` (`internal/tui`) PASS.

### [x] FIX-17 — `stopChild` stalled 4s per child on Windows (`12s` on stop, `4s` on live reload)
- **Location:** [internal/supervisor/supervisor.go](file:///c:/Users/ai9/Documents/opentrinity/internal/supervisor/supervisor.go#L420-L437)
- **Fix applied:** Checked the error returned by `win.SignalGraceful` (which returns `"not supported by windows"` on console-less Windows processes) and killed immediately instead of waiting 4s per child.
- **Verification:** `go build` + `internal/supervisor` test suite PASS.

### [x] FIX-18 — `providers remove` left orphaned credentials in Windows Credential Manager
- **Location:** [cmd/opentrinity/main.go](file:///c:/Users/ai9/Documents/opentrinity/cmd/opentrinity/main.go#L484-L501)
- **Fix applied:** Listed provider credentials and called `secrets.Delete` on each before `store.DeleteProvider(id)`.
- **Verification:** `TestCLIProvidersModelsAndDeploymentsManagement` (`cmd/opentrinity`) PASS.

### [x] FIX-19 — Model IDs and API base paths did not reject YAML-breaking control/whitespace characters
- **Location:** [internal/routingconfig/generate.go](file:///c:/Users/ai9/Documents/opentrinity/internal/routingconfig/generate.go#L86-L132), [cmd/opentrinity/main.go](file:///c:/Users/ai9/Documents/opentrinity/cmd/opentrinity/main.go#L520-L530)
- **Fix applied:** Added `routingconfig.ValidateModelID` and whitespace/control-char checks in `ValidateAPIBase`, enforced in `Snapshot.Validate`, `cmdModels add`, and TUI `AddModel`.
- **Verification:** `TestValidateAPIBase` (`internal/routingconfig`) PASS.

---

## Deferred v1.6.6 Backlog (Out of MVP Scope)

Items specified in [SPEC.md](file:///c:/Users/ai9/Documents/opentrinity/SPEC.md) and explicitly deferred from the MVP in [MVP_BUILD_PROMPT.md](file:///c:/Users/ai9/Documents/opentrinity/docs/MVP_BUILD_PROMPT.md):

- [ ] **SPEC-WEB:** Templ + HTMX dashboard on `127.0.0.1:8369` ([web/static](file:///c:/Users/ai9/Documents/opentrinity/web/static) and [web/templates](file:///c:/Users/ai9/Documents/opentrinity/web/templates) are currently empty), plus browser session & CSRF protection.
- [ ] **SPEC-TELEMETRY:** Event SQLite tables, JSONL spool & ingestion, retention, and diagnostics export.
- [ ] **SPEC-DISCOVERY:** Provider/model discovery, pricing metadata, and credential state machine / test workflow.
- [ ] **SPEC-BACKUP:** Backup/restore UX and checksum verification (`CORE-DATA-002`, `005`–`010`).
- [ ] **SPEC-OPS:** Windows/Linux installers, updater, uninstaller, and Linux process containment (`CORE-OPS-*`).
