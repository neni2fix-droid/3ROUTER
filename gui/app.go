package main

import (
	"context"
	"os"
	"path/filepath"

	"github.com/nenifix/opentrinity/internal/config"
	"github.com/nenifix/opentrinity/internal/guiapi"
	"github.com/nenifix/opentrinity/internal/supervisor"
)

// App is the Wails-bound dashboard object. The embedded API exposes the same
// operations the CLI offers, so the dashboard needs no separate backend.
type App struct {
	*guiapi.API
	ctx context.Context
}

// NewApp resolves the per-user data directory and prepares the bound API.
func NewApp() *App {
	paths, err := resolvePaths()
	if err != nil {
		paths = config.PathsFromRoot(".")
	}
	return &App{API: guiapi.New(paths)}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// resolvePaths picks the configuration tree the dashboard manages.
//
// OT_USER_DATA wins outright, so the CLI and the dashboard can be pointed at
// one tree explicitly. Otherwise the dashboard follows the tree that holds a
// live supervisor lock, so it always shows the same configuration as the
// running gateway instead of a stale sibling tree. Failing that, the first
// tree that already holds a database is used, and finally the per-user default.
func resolvePaths() (config.Paths, error) {
	if os.Getenv("OT_USER_DATA") != "" {
		return config.DefaultPaths()
	}

	var candidates []string
	if self, err := os.Executable(); err == nil {
		dir := filepath.Dir(self)
		candidates = append(candidates,
			filepath.Join(dir, ".acceptance-userdata"),
			filepath.Join(dir, ".demo-userdata"))
	}

	var fallback config.Paths
	for _, dir := range candidates {
		paths := config.PathsFromRoot(dir)
		if supervisor.Running(paths) {
			return paths, nil
		}
		if fallback.Root == "" {
			if _, err := os.Stat(paths.DB); err == nil {
				fallback = paths
			}
		}
	}
	if fallback.Root != "" {
		return fallback, nil
	}
	return config.DefaultPaths()
}
