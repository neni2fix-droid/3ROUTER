
# OPENTRINITY — Tech Stack & Features

> [!summary]
> A complete technical reference for **OPENTRINITY**, the Windows-first, local-only
> OpenAI-compatible gateway by **Nenifix**. It holds three provider API keys in slots
> **A → B → C** and routes every request through them in automatic fallback order, so
> AI usage never stops. Go-only backend, LiteLLM inference routing, three user
> surfaces (CLI, terminal UI, native desktop dashboard), secrets held in Windows
> Credential Manager.

**Spec:** v1.6.6 · **Date:** 2026-12-04
**Repo:** `C:\Users\ai9\Documents\opentrinity`
**Related:** [OPENTRINITY — O Logo & GUI Dashboard](OPENTRINITY_GUI_DASHBOARD_REPORT.md) · [OPENTRINITY — Performance & Defect Report](../OPENTRINITY_PERFORMANCE_REPORT.md)

![OPENTRINITY O logo](../brand/opentrinity-o-logo.png)

---

## 1. Architecture

Three local services, one public alias, no cloud dependency.

```mermaid
graph LR
    C[Client: Codex / Claude Code / curl] -->|http://127.0.0.1:3888/v1| G[Gateway :3888]
    G --> L[LiteLLM :3889]
    L -->|A then B then C| P1[Provider 1]
    L --> P2[Provider 2]
    L --> P3[Provider 3]
    S[Supervisor] --> G
    S --> L
    S --> C2[Control :8369]
    D[Dashboard :8369] --> C2
```

| Service | Port | Role |
| --- | --- | --- |
| **Gateway** | 3888 | Public OpenAI-compatible API. The only endpoint clients talk to. |
| **LiteLLM** | 3889 | Private inference router. Holds the generated provider/fallback config. |
| **Control** | 8369 | Read-only status API + the dashboard surface. |
| Supervisor | — | Owns the three services, restarts children, applies config live. |

Public model alias: `nenifix-coder` — one name every client uses, regardless of which provider actually serves the request.

---

## 2. Tech stack

### 2.1 Runtime

| Layer | Choice | Version | Notes |
| --- | --- | --- | --- |
| Language | **Go** | `go 1.26.0` in go.mod, toolchain **1.26.3** | CGO-free build (`CGO_ENABLED=0`); single static binary |
| Inference router | **LiteLLM** | 1.74.15 | Python 3.11.9 venv at `.phase0\venv2` |
| Database | **SQLite** (pure Go) | modernc.org/sqlite v1.62.0 | WAL journal, 5 s busy timeout, foreign keys on — no CGO, no external DB |
| Secrets | **Windows Credential Manager** | danieljoos/wincred v1.2.3 | The DB stores *references* only, never secret values |
| Terminal UI | **Bubble Tea** + **Lip Gloss** | bubbletea v1.3.10, lipgloss v1.1.0 | Plus bubbletea/x/{ansi,cellbuf,term}, termenv, uniseg, coninput |
| Desktop UI | **Wails v2** | wails/v2 **v2.17.1** | go-webview2 **v1.0.22**; WebView2 runtime **157.0.4341.60** |
| Font tooling | **golang.org/x/image** | v0.31.0 | `sfnt` — used only by the brand outlining tool |
| UUIDs | google/uuid | v1.6.0 | |
| Platform | **Windows 11** (build 26100) | — | Win32 Job Objects for process containment; Linux designed in but not implemented |

### 2.2 Toolchain

| Tool | Version | Role |
| --- | --- | --- |
| Go | 1.26.3 | Build everything (CLI, supervisor, GUI) |
| Python | 3.11.9 | LiteLLM runtime, in a project venv |
| Wails CLI | v2.17.1 | Desktop app packaging, icon generation, bindings |
| Chrome (headless) | — | Rasterising the brand SVG to PNG (dev-only) |
| Node | 24.14.1 | Present on the machine, but **not required** — the dashboard frontend has no npm toolchain |

---

## 3. Repository layout

```
cmd/opentrinity/         CLI entry point (Windows build tag)
internal/
  apply/                 config generation lifecycle: validate, run, rollback
  config/                paths, process state, env merging
  control/               :8369 read-only status HTTP listener
  database/              SQLite store — providers, credentials, models, deployments
  gateway/               :3888 OpenAI-compatible proxy, SSE streaming
  guiapi/                shared bindings for the dashboard (new)
  platform/windows/      Win32 process helpers, Job Object containment
  routingconfig/         LiteLLM YAML generation + input validators
  secrets/               Windows Credential Manager access
  supervisor/            process supervisor, lock file, live activation
  tui/                   Bubble Tea terminal UI
gui/                     Wails desktop app (nested Go module)
  main.go                window, webview options, embedded assets
  app.go                 bound App struct, data-directory resolution
  frontend/dist/         dashboard HTML/CSS/JS (embedded at compile time)
  build/appicon.png      app icon -> build/windows/icon.ico
  tools/text2path/       outlines text to SVG paths for brand assets
brand/                   logo master SVG + rasters
docs/                    reports
scripts/                 diagnostics and acceptance helpers
tests/fakeupstream/      deterministic upstream fixture for benchmarking
```

The dashboard lives in a **nested Go module** (`gui/go.mod`) with a `replace`
back to the parent, so it can import `internal/` packages directly while keeping
its own dependency graph.

---

## 4. Features

### 4.1 CLI

```
opentrinity init | start | stop | restart | status | doctor
opentrinity providers   list | add <name> <api-base> [kind] | enable/disable <id> | remove <id>
opentrinity models      list | add <provider-id> <model-id> [label] | enable/disable <id> | remove <id>
opentrinity credentials list | add <provider-id> [label] | stdin <provider-id> | rotate <id> | enable/disable <id>
opentrinity deployments list | set <slot> <model-id> | enable/disable <slot>
opentrinity apply       validate | run [generation-id] | history | rollback
opentrinity gateway     key rotate | show
opentrinity tui
```

- `doctor` runs health checks: database exists, database integrity, gateway key in Credential Manager, LiteLLM key in Credential Manager, LiteLLM executable found, active generated config present.
- `gateway key show` requires typing `SHOW` before the key is printed — it never appears by accident.
- Secrets are accepted on stdin, never as command-line arguments.

### 4.2 Terminal UI (Bubble Tea)

Interactive setup and status: provider/credential/model management, slot assignment, apply, and a live status view. A tabbed redesign (tabs, colour theme, pickers, wizard on first run, breadcrumb status bar) is specified in `ui_improvement_plan.md`.

### 4.3 Desktop dashboard (Wails)

Native Windows app, `opentrinity-gui.exe`, sharing the CLI's own packages through `internal/guiapi`.

| Surface | Capability |
| --- | --- |
| **Providers** | Add / remove, enable toggle, paste an API key into Credential Manager, register models |
| **Slot assignment** | Choose the model for slot A, B, C; toggle each slot independently |
| **Status** | State, active slot, public alias, config generation, per-service port probe, data dir, CLI path |
| **Health** | The same checks as `doctor`, rendered as pass/fail rows |
| **Logs** | Tails of the supervisor, gateway, LiteLLM and control logs |
| **Toolbar** | Start · Stop · Restart · Apply config |

The dashboard follows the tree that actually has a **live supervisor lock**, so it always shows the same configuration as the running gateway rather than a stale sibling tree. `OT_USER_DATA` overrides this.

### 4.4 HTTP APIs

**Gateway (:3888)** — OpenAI-compatible:

| Route | Method | Purpose |
| --- | --- | --- |
| `/v1/models` | GET | Lists the public alias |
| `/v1/chat/completions` | POST | Chat completions |
| `/v1/messages` | POST | Anthropic-style messages |
| `/v1/responses` | POST | Responses API |
| SSE | — | Server-sent event streaming |

**Control (:8369)** — read-only status:

| Route | Purpose |
| --- | --- |
| `/health` | Liveness |
| `/api/v1/status` | Initialised flag, ports, LiteLLM readiness, generation, PIDs |
| `/api/v1/generations` | Recent config generations |

Both listeners bind to 127.0.0.1 only and reject requests whose Host header is not 127.0.0.1.

### 4.5 Configuration model

| Entity | Purpose |
| --- | --- |
| Provider | Name, API base URL, kind (openai-compatible / anthropic / gemini), enabled |
| Credential | A provider key — **reference only**; the value lives in Credential Manager |
| Model | A model ID registered against a provider, with an optional display label |
| Deployment | Which model serves slot A, B or C, and whether that slot is enabled |
| Generation | A versioned routing config, identified by SHA-256 |
| ApplyRun | The outcome of activating a generation |

**Fallback order:** slot A first, then B, then C, skipping disabled slots. A provider that errors, rate-limits or goes down is bypassed automatically and the next slot takes the request.

**Apply lifecycle:** `validate` checks the config, `run` writes a new generation and activates it — live if the supervisor is up, otherwise on next start — and `rollback` restores the last known-good generation.

---

## 5. Security model

- **Secrets never touch the database.** Credential rows hold a reference string; the value lives in Windows Credential Manager, keyed per provider.
- **Keys are never printed by default.** The gateway key requires an interactive `SHOW` confirmation; rotations report success without displaying the value.
- **Loopback only.** Gateway, LiteLLM and control bind to 127.0.0.1; the control listener additionally rejects non-loopback Host headers.
- **No cloud dependency.** Providers are reached directly; nothing is proxied through a third-party service.
- **Process containment.** The supervisor runs children inside a Windows Job Object with kill-on-close, so a crash cannot orphan processes.
- **PID reuse safety.** The supervisor lock stores the PID and verifies the process creation time before signalling it.
- **Read-only control API.** No state-changing endpoints are exposed over HTTP.

---

## 6. Data directories

| Path | Contents |
| --- | --- |
| `%AppData%\Nenifix\OpenTrinity` | Default tree when `OT_USER_DATA` is unset |
| `.acceptance-userdata` | The configured fixture tree (fake-a/b/c providers) used for benchmarking |
| `.demo-userdata` | The tree holding the real openrouter providers |

Each tree contains `opentrinity.db`, `state.json`, `generated/`, `logs/` and `run/`. Override the location with `OT_USER_DATA`; the CLI wrapper at `C:\Users\ai9\bin\opentrinity.bat` sets it automatically.

---

## 7. Build & run

```powershell
# CLI
$env:CGO_ENABLED = "0"
go build -o dist/opentrinity.exe ./cmd/opentrinity

# Desktop dashboard
cd gui
wails build -tags native_webview2loader -o opentrinity-gui
```

```powershell
$env:OT_USER_DATA = "C:\Users\ai9\Documents\opentrinity\.acceptance-userdata"
.\opentrinity-gui.exe
```

The window appears about 8–10 seconds after launch while WebView2 initialises its profile.

---

## 8. Known constraints

> [!warning] The `native_webview2loader` build tag is required on this machine
> With Wails' default loader, WebView2 aborts startup immediately with
> `error creating controller with 8000ffff: Catastrophic failure`.
> Wails flags this itself and points at
> `https://github.com/wailsapp/wails/issues/2004`. Downgrading to Wails v2.9.2
> with go-webview2 v1.0.19 was also tried and did not open a window.

> [!note] The wordmark is outlined
> The brand SVG ships the wordmark and caption as **vector paths**, converted from
> Trebuchet MS Bold/Regular by `gui/tools/text2path` (built on
> `golang.org/x/image/font/sfnt`). No installed font is required to render it.

> [!info] Model-rendered logo still blocked
> The image-generation route returns `err_code: 402` — the account needs at least
> 100 credits of **purchased** allowance, and free check-in credits normally cannot
> fund image generation. The raster logo was produced from the hand-authored SVG
> instead; the model request is saved at `brand/o-logo-image-request.json`.

---

## 9. Related notes

- [OPENTRINITY — O Logo & GUI Dashboard](OPENTRINITY_GUI_DASHBOARD_REPORT.md) — brand and desktop dashboard
- [OPENTRINITY — Performance & Defect Report](../OPENTRINITY_PERFORMANCE_REPORT.md) — measured benchmark and defect analysis
- Vault index: PROJECT_INDEX — vault project index
