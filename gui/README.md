# OPENTRINITY desktop dashboard (Wails)

Native Windows desktop app for OPENTRINITY, built with
[Wails v2](https://wails.io) on top of the same Go packages the CLI uses.

## Layout

| Path | Purpose |
| --- | --- |
| `main.go` | Wails entry point, webview options, embedded assets |
| `app.go` | Wails-bound `App` struct; resolves the data directory |
| `wails.json` | Wails project config |
| `frontend/dist/` | Dashboard HTML/CSS/JS (embedded at compile time) |
| `build/appicon.png` | App icon — converted to `build/windows/icon.ico` |
| `../internal/guiapi/` | Go bindings: providers, credentials, models, deployments, start/stop |

The dashboard calls `internal/guiapi`, which wraps the same store,
validators and Windows Credential Manager handling as the CLI, so the two
can never drift apart. Secrets are never returned to the frontend.

## Build

```powershell
cd gui
go get github.com/wailsapp/wails/v2@v2.17.1 github.com/wailsapp/go-webview2@v1.0.22
go mod tidy
wails build -tags native_webview2loader -o opentrinity-gui
```

The `native_webview2loader` build tag is **required on this machine**. With
Wails' default loader, WebView2 fails to create its controller and the app
exits immediately with:

```
[WebView2 Error] error creating controller with 8000ffff: Catastrophic failure
```

The frontend is plain HTML/CSS/JS with no npm toolchain, so `frontend:install`
and `frontend:build` in `wails.json` are no-ops. Edit the files in
`frontend/dist/` directly.

## Data directory

Resolution order for the configuration tree the dashboard manages:

1. `OT_USER_DATA` — when set, the CLI and the dashboard share one tree.
2. `<exe dir>/.demo-userdata` — used when the dashboard is double-clicked.
3. The per-user default under `%AppData%\Nenifix\OpenTrinity`.

## Running

```powershell
$env:OT_USER_DATA = "C:\Users\ai9\Documents\opentrinity\.demo-userdata"
.\opentrinity-gui.exe
```

The window appears about 8-10 seconds after launch while WebView2 initialises
its profile. Diagnostics are appended to `<data dir>\gui.log`.
