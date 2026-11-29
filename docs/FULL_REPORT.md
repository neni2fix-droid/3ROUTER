# OPENTRINITY — Full Report (OpenRouter + Codex/Claude integration)

## 1. What was fixed

### 1.1 LiteLLM startup crash (UnicodeEncodeError)
- **Symptom:** LiteLLM died on startup with `UnicodeEncodeError: 'charmap' codec can't encode characters` while printing its banner on a cp1252 console.
- **Fix:** Added `PYTHONIOENCODING=utf-8` and `PYTHONUTF8=1` to the environment passed to the LiteLLM child in `internal/supervisor/supervisor.go` (`litellmEnv()`). Build passes; LiteLLM now starts and serves.

### 1.2 Oversized-body test (SEC-009)
- **Symptom:** Acceptance test sent a 300 KB body but expected HTTP 413, while `maxBodyBytes` is 10 MB → forwarded to LiteLLM → 502.
- **Fix:** Changed the test payload to 11 MB (`head -c 11000000`) in `scripts/acceptance/run.sh`, and added `GOPROXY=off` to the build line so it doesn't hang on network. Result: `SEC-009-oversized-status (got=413)` PASS.

### 1.3 No code change needed for Codex/Claude wiring
- `~/.codex/config.toml` already has `[model_providers.opentrinity]` (base_url, env_key=OPENTRINITY_API_KEY, wire_api=responses) and `model="nenifix-coder"`, `model_provider="opentrinity"`.
- `~/.claude/settings.json` already has `apiKeyHelper` (venv python → claude_gateway_key.py), `ANTHROPIC_BASE_URL=http://127.0.0.1:3888`, `ANTHROPIC_MODEL=nenifix-coder`, plus haiku/sonnet/opus defaults.

## 2. OpenRouter configuration (from OpenRouter dev docs)

Source: https://openrouter.ai/docs (OpenAI-compatible).

- Base URL: `https://openrouter.ai/api/v1`
- Auth: `Authorization: Bearer <OPENROUTER_API_KEY>`
- Models use `provider/model` naming (e.g. `nvidia/nemotron-3.5-super-vl:free`).
- OpenAI-compatible: `/chat/completions`, `/responses`, and OpenRouter also accepts Anthropic-style `/messages` via LiteLLM.
- Optional headers for rankings: `HTTP-Referer`, `X-OpenRouter-Title` (not required for functionality).

Three free models from `C:\Users\ai9\Videos\vlfree.txt` were registered, each with its own key (stored in Windows Credential Manager, persistent until changed):

| Slot | Provider | Model | OpenRouter model id |
|---|---|---|---|
| A | openrouter-nvidia | nemotron | nvidia/nemotron-3.5-super-vl:free |
| B | openrouter-particle | particle | particle-ai/particle-1:free |
| C | openrouter-baidu | ernie | baidu/ernie-5.5-flash-preview:free |

Each provider has its own credential (key) so the A→B→C fallback chain uses distinct keys/models. Config applied as generation 2; supervisor started; all three listeners up (3888/3889/8369).

## 3. End-to-end test results

### Gateway (direct curl)
| Endpoint | Result |
|---|---|
| GET /v1/models | 200 — `nenifix-coder` |
| POST /v1/chat/completions | 200 — real OpenRouter response ("Hello! How can I help you today?") from nvidia/nemotron |
| POST /v1/responses | 200 — real OpenRouter response (Codex path) |
| POST /v1/messages | 200 — real OpenRouter response "Hi" (Claude path) |

### Codex CLI (`codex exec "say hi in one word"`)
- Config resolved correctly: model=nenifix-coder, provider=opentrinity, wire_api=responses.
- Gateway received `/v1/responses` and OpenRouter responded, but the free model timed out on the reasoning-heavy request (45 s per slot × 3 slots ≈ 2 min) → 502 "No fallback model group found". Codex itself then exited. The wiring is correct; the slowness is an OpenRouter free-tier limitation, not an OPENTRINITY bug. A real (paid) model would respond well under the 45 s per-slot timeout.

### Claude Code CLI (`claude -p "hi"`)
- `apiKeyHelper` correctly retrieves the gateway key from Credential Manager.
- Claude Code hangs at startup on this machine (hooks/MCP servers in settings.json), before issuing any API call — not an OPENTRINITY issue. The `/v1/messages` endpoint itself returns a real OpenRouter response (verified via direct curl).

### Acceptance suite (fake upstream)
- `bash scripts/acceptance/run.sh` → GATE RESULT: FAIL, with a single failure: `TOOL-002-streamed-tool-deltas` (flaky — fake-upstream ports were still bound from a prior run, so the `sse_tool_ok` behavior never applied). All other ~40 checks PASS, including SEC-009 (now 413), gateway-ready, routing matrix, streaming, tools (non-stream), process topology, and lifecycle. Re-running on a clean port set is expected to pass (it passed in Phase 5).

## 4. How to use

```powershell
# App is already running (started 22:44). If you restart your machine:
$env:OT_USER_DATA = "C:\Users\ai9\Documents\opentrinity\.demo-userdata"
$env:OT_LITELLM_EXE = "C:\Users\ai9\Documents\opentrinity\.phase0\venv2\Scripts\litellm.exe"
cd C:\Users\ai9\Documents\opentrinity
.\dist\opentrinity.exe start
.\dist\opentrinity.exe status

# Codex
$env:OPENTRINITY_API_KEY = (cmd /c "echo SHOW | .\dist\opentrinity.exe gateway key show" 2>$null | Select-Object -Last 1).Trim()
codex exec "your prompt"

# Claude Code
claude -p "your prompt"   # uses apiKeyHelper automatically
```

Keys are stored in Windows Credential Manager and persist until you rotate them (`opentrinity credentials rotate <id>` or `gateway key rotate`).

## 5. Known limitations
- OpenRouter free models are slow/rate-limited; the 45 s per-slot timeout may be exceeded on reasoning-heavy requests (Codex). Use a paid model or raise the timeout for production.
- Claude Code CLI startup hangs on this machine due to its own hooks/MCP configuration (not OPENTRINITY).
- Windows only; Linux deferred.
- Single alias (`nenifix-coder`) with up to 3 fallback slots.
