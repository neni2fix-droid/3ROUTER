// Package guiapi exposes the OPENTRINITY configuration and process-control
// operations that the desktop dashboard binds to.
//
// The package deliberately mirrors the CLI semantics: the same store, the same
// validators and the same Windows Credential Manager handling. Secret values
// are never returned to the frontend.
package guiapi

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/nenifix/opentrinity/internal/config"
	"github.com/nenifix/opentrinity/internal/database"
	"github.com/nenifix/opentrinity/internal/secrets"
	"github.com/nenifix/opentrinity/internal/supervisor"
)

// API is the object bound to the dashboard frontend.
type API struct {
	paths config.Paths
}

// New returns an API bound to the given per-user data directory.
func New(paths config.Paths) *API {
	return &API{paths: paths}
}

// StatusView is the dashboard header state.
type StatusView struct {
	Initialized bool              `json:"initialized"`
	Running     bool              `json:"running"`
	Generation  int64             `json:"generation"`
	StartedAt   string            `json:"startedAt"`
	DataDir     string            `json:"dataDir"`
	Alias       string            `json:"alias"`
	Ports       map[string]int    `json:"ports"`
	Services    map[string]string `json:"services"`
	ActiveSlot  string            `json:"activeSlot"`
	ActiveModel string            `json:"activeModel"`
	CLIPath     string            `json:"cliPath"`
}

// CheckView is one health-check row.
type CheckView struct {
	Name string `json:"name"`
	OK   bool   `json:"ok"`
	Note string `json:"note"`
}

// LogView is a tail of one service log.
type LogView struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

func (a *API) openStore() (*database.Store, error) {
	if err := a.paths.Ensure(); err != nil {
		return nil, err
	}
	return database.Open(a.paths.DB)
}

// Init creates the local data tree, the config database and the two private
// keys the stack needs. It is safe to call more than once.
func (a *API) Init() (StatusView, error) {
	store, err := a.openStore()
	if err != nil {
		return StatusView{}, err
	}
	defer store.Close()
	if err := store.Integrity(); err != nil {
		return StatusView{}, err
	}
	for _, target := range []string{secrets.GatewayTarget(), secrets.LiteLLMKeyTarget()} {
		if _, err := secrets.Get(target); errors.Is(err, secrets.ErrNotFound) {
			key, err := secrets.NewGatewayKey()
			if err != nil {
				return StatusView{}, err
			}
			if err := secrets.Set(target, key); err != nil {
				return StatusView{}, err
			}
		}
	}
	return a.Status()
}

// Status reports the live state of the local stack.
func (a *API) Status() (StatusView, error) {
	v := StatusView{
		DataDir: a.paths.Root,
		Alias:   config.Alias,
		Ports: map[string]int{
			"gateway": config.GatewayPort,
			"litellm": config.LiteLLMPort,
			"control": config.ControlPort,
		},
		Services: map[string]string{},
	}
	if state, err := config.LoadState(a.paths.State); err == nil {
		v.Initialized = true
		v.Generation = state.GenerationID
		v.StartedAt = state.StartedAt.Format(time.RFC3339)
		v.Running = supervisor.Running(a.paths)
	}
	for name, port := range v.Ports {
		v.Services[name] = listenerState("127.0.0.1:" + strconv.Itoa(port))
	}
	if cli, err := a.cliExe(); err == nil {
		v.CLIPath = cli
	}
	if deps, err := a.ListDeployments(); err == nil {
		for _, d := range deps {
			if d.Enabled {
				v.ActiveSlot = d.Slot
				v.ActiveModel = d.ModelName
				break
			}
		}
	}
	return v, nil
}

// Doctor runs the local health checks.
func (a *API) Doctor() ([]CheckView, error) {
	checks := []CheckView{}
	if _, err := os.Stat(a.paths.DB); err == nil {
		checks = append(checks, CheckView{Name: "database exists", OK: true})
		if store, err := a.openStore(); err == nil {
			checks = append(checks, CheckView{Name: "database integrity", OK: store.Integrity() == nil})
			store.Close()
		}
	} else {
		checks = append(checks, CheckView{Name: "database exists", OK: false})
	}
	_, gwErr := secrets.Get(secrets.GatewayTarget())
	_, llmErr := secrets.Get(secrets.LiteLLMKeyTarget())
	checks = append(checks,
		CheckView{Name: "gateway key in Credential Manager", OK: gwErr == nil},
		CheckView{Name: "LiteLLM key in Credential Manager", OK: llmErr == nil},
	)
	exe, err := a.litellmExe()
	checks = append(checks, CheckView{Name: "LiteLLM executable", OK: err == nil, Note: exe})
	if _, err := os.Stat(a.paths.Generated); err == nil {
		checks = append(checks, CheckView{Name: "active generated config", OK: true})
	} else {
		checks = append(checks, CheckView{Name: "active generated config", OK: false})
	}
	return checks, nil
}

// Logs returns the tail of each service log.
func (a *API) Logs() ([]LogView, error) {
	files := []struct{ name, path string }{
		{"supervisor", a.paths.Supervisor},
		{"gateway", a.paths.Gateway},
		{"litellm", a.paths.LiteLLM},
		{"control", a.paths.Control},
	}
	out := make([]LogView, 0, len(files))
	for _, f := range files {
		out = append(out, LogView{Name: f.name, Content: tailFile(f.path, 300)})
	}
	return out, nil
}

func tailFile(path string, lines int) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	parts := strings.Split(string(b), "\n")
	if len(parts) > lines {
		parts = parts[len(parts)-lines:]
	}
	return strings.Join(parts, "\n")
}

func listenerState(addr string) string {
	c, err := net.DialTimeout("tcp", addr, 500*time.Millisecond)
	if err != nil {
		return "closed"
	}
	_ = c.Close()
	return "listening"
}

func fmtErr(op string, err error) error {
	return fmt.Errorf("%s: %w", op, err)
}
