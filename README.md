# OPENTRINITY by NENIFIX — Manage Your 3 Model API Keys for Non-Stop AI Usage

OPENTRINITY is a Windows-first, local-only gateway that lets you manage and rotate across **up to three model API keys** (OpenAI, Anthropic, Gemini, or any OpenAI-compatible provider) so your AI tools never stop working when one key hits rate limits, quota, or goes down.

Developed by **Nenifix** — tested on **Windows 11** (build 26100). No administrator rights required.

## What it does

- Store up to **3 provider API keys** securely in Windows Credential Manager
- Map them to slots **A → B → C** with automatic ordered fallback
- Route all requests through a single local endpoint: `http://127.0.0.1:3888/v1`
- Use one model alias (`nenifix-coder`) across Codex CLI, Claude Code, curl, or any OpenAI-compatible client
- If provider A fails or rate-limits, the request automatically falls back to B, then C — non-stop AI usage

## Installation

### Prerequisites

- **Windows 11** (tested on build 26100)
- **Go 1.26.3** (to build from source) — or use the prebuilt `dist/opentrinity.exe`
- **LiteLLM 1.74.15** in a CPython 3.11 virtual environment (the inference router)

### Build from source

```bash
cd C:/Users/ai9/Documents/opentrinity
CGO_ENABLED=0 go build -o dist/opentrinity.exe ./cmd/opentrinity
```

Pinned Go dependencies are in `go.mod`/`go.sum`:
- `modernc.org/sqlite` 1.62.0 — CGO-free configuration database
- `github.com/charmbracelet/bubbletea` 1.3.10 — terminal UI
- `github.com/danieljoos/wincred` 1.2.3 — Windows Credential Manager
- `golang.org/x/term` 0.48.0 — masked terminal input
- `golang.org/x/sys` 0.50.0 — Windows Job Object containment

### First-time setup

```bash
# Point to your LiteLLM executable
set OT_LITELLM_EXE=C:\Users\ai9\Documents\opentrinity\.phase0\venv2\Scripts\litellm.exe

# Initialize the gateway
dist\opentrinity.exe init

# Add your 3 providers (slots A, B, C)
dist\opentrinity.exe providers add openai https://api.openai.com/v1
dist\opentrinity.exe providers add anthropic https://api.anthropic.com
dist\opentrinity.exe providers add gemini https://generativelanguage.googleapis.com/v1

# Add your API keys (masked input, stored in Windows Credential Manager)
dist\opentrinity.exe credentials add 1   # slot A key
dist\opentrinity.exe credentials add 2   # slot B key
dist\opentrinity.exe credentials add 3   # slot C key

# Add models for each provider
dist\opentrinity.exe models add 1 gpt-4o-mini
dist\opentrinity.exe models add 2 claude-3-haiku
dist\opentrinity.exe models add 3 gemini-pro

# Assign providers to fallback slots A → B → C
dist\opentrinity.exe deployments set A 1
dist\opentrinity.exe deployments set B 2
dist\opentrinity.exe deployments set C 3

# Apply and start
dist\opentrinity.exe apply run
dist\opentrinity.exe start
dist\opentrinity.exe status
```

Secrets are never accepted as command-line arguments. They are stored only in Windows Credential Manager.

## Usage

### With curl

```bash
curl http://127.0.0.1:3888/v1/chat/completions \
  -H "Authorization: Bearer <gateway-key>" \
  -H "Content-Type: application/json" \
  -d "{\"model\":\"nenifix-coder\",\"messages\":[{\"role\":\"user\",\"content\":\"Hello\"}]}"
```

Get your gateway key with:
```bash
dist\opentrinity.exe gateway key show
```

### With Codex CLI

Add to `~/.codex/config.toml`:

```toml
model = "nenifix-coder"
model_provider = "opentrinity"

[model_providers.opentrinity]
name = "OPENTRINITY local gateway"
base_url = "http://127.0.0.1:3888/v1"
env_key = "OPENTRINITY_API_KEY"
wire_api = "responses"
```

### With Claude Code

Use `apiKeyHelper` with `scripts/claude_gateway_key.py`, set `ANTHROPIC_BASE_URL=http://127.0.0.1:3888` and `ANTHROPIC_MODEL=nenifix-coder`.

### Interactive TUI

```bash
dist\opentrinity.exe tui
```

Status, provider/credential/model setup, A/B/C deployment assignment, apply/rollback, help and quit — all from a terminal UI.

## How fallback works

Requests go to slot A first. If A fails (rate limit, error, down), the request automatically falls back to B, then C. This keeps your AI tools running without interruption — even when one provider has issues.

## Security

- API keys stored only in **Windows Credential Manager** — never in plain text files, env vars, argv, logs, or source control
- SQLite stores key references, never values
- All listeners bind to `127.0.0.1` only (gateway 3888, LiteLLM 3889, control 8369)
- No remote administration, tunnel, LAN binding, or UPnP
- Supervisor uses a Windows Job Object so child processes cannot outlive it

## Known limitations

- Windows only; Linux support deferred
- Tested on Windows 11 build 26100
- No web dashboard, installer, or auto-updater

---

Developed by **Nenifix** — https://nenifix.com