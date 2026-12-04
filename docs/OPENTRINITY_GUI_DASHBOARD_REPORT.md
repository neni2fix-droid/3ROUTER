# OPENTRINITY — O Logo & GUI Dashboard

> Report generated 2026-12-04. Repo: `C:\Users\ai9\Documents\opentrinity`

> [!summary]
> The O logo is now the **OPENTRINITY app logo** — the Windows exe icon, the window
> icon and the dashboard header mark. The **native desktop dashboard** (Wails v2) is
> built, installed and running, showing live configuration, slot assignment, health
> checks and full gateway start/stop control.

**Date:** 2026-12-03 → 2026-12-04
**Repo:** `C:\Users\ai9\Documents\opentrinity`
**App:** `opentrinity-gui.exe` — 15,638,528 bytes, installed at the repo root

---

## 1. What was delivered

| Deliverable | Status |
| --- | --- |
| O logo as vector master (SVG) + transparent PNG | Done |
| O logo as the app/exe icon (`icon.ico`) | Done |
| Native Wails desktop dashboard | Done — built, installed, running |
| Shared Go binding layer (`internal/guiapi`) | Done |
| Dashboard covers full config + start/stop | Done |
| Ledger entry in `progress.md`, build notes in `gui/README.md` | Done |

---

## 2. The O logo

### 2.1 Design

The mark is a **letter O built as one continuous ring of three seamlessly joined
arcs** — one arc per provider slot, flowing A → B → C and back to cyan at the
closure, so the loop reads as unbroken. Three small glowing nodes sit at the arc
junctions, marking the three slots. At the centre, a bright haloed core reads as
the single local endpoint that all traffic passes through, ringed by a thin
electric-blue accent.

The concept maps directly onto the product: three providers, one continuous
rotation, one endpoint.

### 2.2 Palette

| Role | Value |
| --- | --- |
| Arc A (cyan) | `#8be9fd` |
| Arc B (teal) | `#3fe0c4` |
| Arc C (green) | `#50fa7b` |
| Electric blue accent | `#3aa6ff` |
| Backdrop | `#0a0e12` (near-black charcoal) |
| Wordmark | `#fafafa` |
| Caption (NENIFIX) | `#8b959d` |

### 2.3 Files

| File | Purpose |
| --- | --- |
| `brand/opentrinity-o-logo.svg` | Full lockup — vector master |
| `brand/opentrinity-o-logo.png` | Full lockup — 1024×1024 raster |
| `brand/opentrinity-o-mark.svg` | Mark only — vector, transparent |
| `brand/opentrinity-o-icon.png` | Mark only — 512×512 RGBA transparent |
| `gui/build/appicon.png` | Build input; Wails converts it to `build/windows/icon.ico` |

![OPENTRINITY dashboard](../brand/opentrinity-gui-dashboard.png)

![OPENTRINITY O logo](../brand/opentrinity-o-logo.png)

> [!success] The wordmark is now outlined to paths
> The SVG wordmark no longer uses `<text>`. `gui/tools/text2path` (Go, built on
> `golang.org/x/image/font/sfnt`) converts the wordmark and the NENIFIX caption
> into vector outlines, so the shipped SVG needs **no installed font** to render.
> Source face: Trebuchet MS Bold / Regular at size 62 / 26 with 15 / 9 tracking.
> Century Gothic is not present on this machine, so the outlines follow the face
> that actually renders here.

---

## 3. The desktop dashboard

### 3.1 Architecture

`internal/guiapi` is a new binding layer that wraps the **same** store,
validators and Windows Credential Manager handling the CLI uses — so the
dashboard and the command line cannot drift apart. Secrets are never returned to
the frontend; the API returns only Credential Manager *references*.

```
gui/
  main.go                 Wails entry, webview options, embedded assets
  app.go                  Wails-bound App struct, data-dir resolution
  wails.json              project config
  go.mod                  nested module (replace => ../)
  README.md               build + run notes
  build/appicon.png       app icon source
  frontend/dist/          dashboard HTML / CSS / JS (embedded at compile time)
```

The frontend is plain HTML/CSS/JS with **no npm toolchain**, so
`frontend:install` and `frontend:build` are no-ops and the files in
`frontend/dist/` are edited directly.

### 3.2 Features

| Panel | Capability |
| --- | --- |
| **Providers** | Add / remove, enable toggle, paste API key → Windows Credential Manager, register models |
| **Slot assignment** | Choose the model for slot A, B, C and toggle each slot |
| **Status** | State, active slot, public alias, generation, per-service port probe, data dir, CLI path |
| **Health** | The `doctor` checks — DB integrity, both Credential Manager keys, LiteLLM exe, generated config |
| **Logs** | Tails of supervisor / gateway / LiteLLM / control logs |
| **Toolbar** | Start · Stop · Restart · Apply config |

### 3.3 Data directory

Resolution order for the configuration tree the dashboard manages:

1. `OT_USER_DATA` — when set, the CLI and the dashboard share one tree.
2. Otherwise, the sibling tree that owns a **live supervisor lock** — the
   dashboard asks `supervisor.Running()` about each candidate tree and picks
   the one whose supervisor process is actually alive.
3. Otherwise, the first sibling tree that contains a database.
4. Otherwise, the per-user default under `%AppData%\Nenifix\OpenTrinity`.

Resolving by the *live* lock is what keeps the dashboard honest: the running
gateway may live in a different tree than the one the exe happens to sit next
to, and the State field must describe the tree the gateway is really using.

### 3.4 Live state observed

Captured from the running dashboard on 2026-12-04:

- **State:** `running` · **Active slot:** A → `fake-model1` · **Generation:** 2
- **Data dir:** `C:\Users\ai9\Documents\opentrinity\.acceptance-userdata`
- **CLI:** `C:\Users\ai9\Documents\opentrinity\opentrinity.exe`
- Providers: `fake-a` (#1, :11001), `fake-b` (#2, :11002), `fake-c` (#3, :11003)
  — all enabled, one key each
- Slots A → B → C all mapped to `fake-model`, all enabled
- Public alias: `nenifix-coder` · gateway 3888 · LiteLLM 3889 · control 8369 —
  all three **listening**

The tree in use is `.acceptance-userdata` — the fixture tree the acceptance
harness drives — because that is where the live supervisor lock lives. The
`.demo-userdata` tree with the real `openrouter-*` providers is the alternate.

---

## 4. Build & run

```powershell
cd gui
go get github.com/wailsapp/wails/v2@v2.17.1 github.com/wailsapp/go-webview2@v1.0.22
go mod tidy
wails build -tags native_webview2loader -o opentrinity-gui
```

```powershell
$env:OT_USER_DATA = "C:\Users\ai9\Documents\opentrinity\.acceptance-userdata"
.\opentrinity-gui.exe
```

The window appears about **8–10 seconds** after launch while WebView2 initialises
its profile. Diagnostics are appended to `<data dir>\gui.log`.

---

## 5. Verification

| Check | Result |
| --- | --- |
| `go build ./internal/guiapi/` | exit 0 |
| `go build -C gui ./...` | exit 0 |
| `wails build -tags native_webview2loader` | exe built, 15,638,528 bytes |
| Launch + window render | `OPENTRINITY` window opens and renders the dashboard |
| Live data | Providers, keys, slots and port status read from `.acceptance-userdata` |
| State / port agreement | Dashboard reports `running` and all three ports listening, from the same tree |
| Wordmark outlining | `gui/tools/text2path` converts text → SVG paths; re-rendered PNG matches the source |
| Desktop shortcut | `C:\Users\ai9\Desktop\OPENTRINITY.lnk` points at the exe with the O icon |

---

## 6. Known constraints

> [!warning] The `native_webview2loader` build tag is required on this machine
> With Wails' default loader, WebView2 aborts startup immediately:
> ```text
> [WebView2 Error] error creating controller with 8000ffff: Catastrophic failure
> ```
> Wails itself flags this in the build output and points at
> `https://github.com/wailsapp/wails/issues/2004`. Downgrading Wails to v2.9.2
> with go-webview2 v1.0.19 was also tried and did **not** open a window, so the
> legacy loader on the current Wails version is the working combination.

> [!success] "State" and the port rows now agree — **fixed**
> The mismatch was **not** a stale lock: the dashboard was reading a *different
> configuration tree* than the one the gateway was running from. `.demo-userdata`
> held a stale `state.json` and a dead PID from 2026-11-29, while the live stack
> ran out of `.acceptance-userdata`.
> `resolvePaths` in `gui/app.go` now picks the tree that owns a **live**
> supervisor lock, and the dashboard reports `running` with all three ports
> listening from that same tree.

> [!info] Model-rendered logo is still blocked
> The image-generation route returned `err_code: 402` — the account needs at
> least 100 credits of **purchased** allowance before a paid image will start, and
> free check-in credits normally cannot fund image generation. The raster logo was
> therefore produced from the hand-authored SVG. The model request is saved at
> `brand/o-logo-image-request.json` and can be run unchanged once credits
> are topped up.

---

## 7. Open items

- [x] Diagnose the State / port mismatch — it was a wrong data tree, not a stale lock
- [x] Convert the SVG wordmark to paths before shipping
- [x] Add a desktop shortcut for the GUI
- [ ] Generate an NSIS installer for the GUI — needs NSIS (`makensis`) on the machine
- [ ] Re-run the image-generation request once image credits are available
- [x] Push the GUI to the 3ROUTER GitHub repository

---

## 8. Related

- Repo ledger: `progress.md`
- Build notes: `gui/README.md`
- Earlier plan (now implemented): `PLAN_GUI_SETUP.md`
- Brand source files: `brand/`
- Tech stack & feature reference: `docs/OPENTRINITY_TECH_STACK_AND_FEATURES.md`
