# Plan: Simpler Install + GUI Dashboard for OPENTRINITY

## Current State
- Go CLI at `cmd/opentrinity/main.go` (Windows-only build tag)
- SQLite store (`internal/database`) with Providers, Credentials, Models, Deployments
- Secrets in Windows Credential Manager (`internal/secrets`)
- Gateway (3888), LiteLLM (3889), Control (8369) servers
- Manual CLI setup: `init`, `providers add`, `credentials add`, `models add`, `deployments set`, `apply run`, `start`
- No `.exe` in repo (gitignored), no installer, no GUI

## Goal
1. **PowerShell one-click installer** (`setup.ps1`) — installs Go, Python, LiteLLM, builds the app, creates shortcut
2. **Wails GUI desktop app** — visual dashboard to configure 3 providers/API keys, assign A→B→C slots, start/stop gateway, view status
3. **Test** the full flow
4. **Push to GitHub** (3ROUTER repo)

## Architecture

### 1. PowerShell Installer (`setup.ps1`)
- Check/install Go 1.26+ (winget or direct download)
- Check/install Python 3.11 (winget or direct download)
- Create `.venv` in project dir, `pip install litellm==1.74.15`
- Build both CLI and GUI binaries into `dist/`
- Create desktop + start menu shortcuts
- Launch GUI app on finish

### 2. Wails GUI Dashboard (`cmd/opentrinity-gui/` + `gui/`)
- New Wails v2 project sharing `internal/` packages with the CLI
- Backend Go methods (Wails bindings) wrapping existing DB/secrets operations:
  - `Init()` — run `init` logic
  - `ListProviders()`, `AddProvider(name, base)`, `SetProviderEnabled(id, enabled)`
  - `AddCredential(providerID, label, secret)` — secret goes to Credential Manager
  - `ListModels()`, `AddModel(providerID, modelID)`, `SetModelEnabled(id, enabled)`
  - `ListDeployments()`, `SetDeployment(slot, modelID)`
  - `StartGateway()`, `StopGateway()`, `Status()`
  - `Doctor()` — health checks
- Frontend (HTML/JS, no framework needed for MVP):
  - **3 Provider cards** (OpenAI, Anthropic, Gemini) with:
    - API base URL field (prefilled)
    - API key password input (masked)
    - Model name field (prefilled: gpt-4o-mini, claude-3-haiku, gemini-pro)
    - Enable toggle
  - **A → B → C slot assignment** (dropdown per slot)
  - **Test Connection** per provider
  - **Start / Stop** gateway buttons
  - **Status panel** (running/stopped, ports, active slot)
  - **Logs** viewer

### 3. Testing
- Run `setup.ps1` on Windows 11
- Open GUI dashboard
- Add 3 providers + keys + models via GUI
- Assign slots A, B, C
- Start gateway
- Verify `http://127.0.0.1:3888/v1/health` responds
- Verify fallback behavior (conceptual test)

### 4. GitHub Update
- Commit `setup.ps1`, `cmd/opentrinity-gui/`, `gui/`, updated README
- Push to `neni2fix-droid/3ROUTER`

## Trade-offs Considered

| Approach | Pros | Cons |
|----------|------|------|
| **Wails GUI** | True desktop .exe, reuses Go backend, professional look | Adds Node.js build dependency, Wails CLI needed |
| **Local web server + browser** | No Node, simpler build | Not a "real" desktop app, needs open port |
| **Fyne (pure Go GUI)** | Single Go module, no Node | Windows look-and-feel is poor, fewer components |
| **PowerShell WinForms** | Native Windows, no extra deps | Ugly, limited, hard to maintain |

**Decision: Wails** — best desktop experience for Windows users, reuses all existing Go backend code.

## Files to Create

```
setup.ps1                          # PowerShell one-click installer
cmd/opentrinity-gui/main.go        # Wails app entry point
gui/wails.json                     # Wails config
gui/frontend/index.html            # Dashboard HTML
gui/frontend/style.css             # Dashboard styles
gui/frontend/app.js                # Dashboard frontend logic
internal/guiapi/                   # Go bindings for Wails (wraps DB/secrets)
  providers.go
  credentials.go
  models.go
  deployments.go
  gateway.go
  status.go
```

## Files to Modify
- `README.md` — Add GUI install instructions (already updated, will add GUI section)
- `.gitignore` — Add `gui/frontend/node_modules/`, `dist/`, `*.exe`

---

Proceed with implementation? I'll start with the PowerShell installer, then the Wails GUI.