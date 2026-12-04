//go:build windows

// Command opentrinity-gui is the OPENTRINITY desktop dashboard.
//
// It reuses the CLI's own packages for storage, secrets and supervisor
// control, so the dashboard and the command line never drift apart.
package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	defer func() {
		if r := recover(); r != nil {
			logf(fmt.Sprintf("panic: %v", r))
		}
	}()
	logf("=== startup " + time.Now().Format(time.RFC3339))

	sub, err := fs.Sub(assets, "frontend/dist")
	if err != nil {
		logf("fs.Sub failed: " + err.Error())
		return
	}
	logf("assets ready")

	app := NewApp()
	err = wails.Run(&options.App{
		Title:            "OPENTRINITY",
		Width:            1280,
		Height:           880,
		MinWidth:         1060,
		MinHeight:        720,
		AssetServer:      &assetserver.Options{Assets: sub},
		BackgroundColour: &options.RGBA{R: 10, G: 14, B: 18, A: 1},
		Windows: &windows.Options{
			WebviewGpuIsDisabled: true,
			WebviewUserDataPath:  userDataPath(),
		},
		OnStartup: app.startup,
		Bind:      []interface{}{app},
	})
	if err != nil {
		logf("wails.Run failed: " + err.Error())
	}
	logf("wails.Run returned")
}

// userDataPath gives WebView2 a writable profile folder next to the
// executable, so the webview never has to guess a location.
func userDataPath() string {
	self, err := os.Executable()
	if err != nil {
		return ""
	}
	dir := filepath.Join(filepath.Dir(self), ".webview2")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		logf("webview2 data dir failed: " + err.Error())
		return ""
	}
	return dir
}

// logf appends a diagnostic line to the data tree. The GUI subsystem has no
// console, so errors would otherwise be invisible.
func logf(msg string) {
	paths, err := resolvePaths()
	if err != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(paths.Root, "gui.log"),
		os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintln(f, msg)
}
