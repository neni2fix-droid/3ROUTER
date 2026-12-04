package guiapi

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/nenifix/opentrinity/internal/apply"
	"github.com/nenifix/opentrinity/internal/config"
	"github.com/nenifix/opentrinity/internal/supervisor"
)

// cliExe locates the OPENTRINITY CLI that owns the supervisor lifecycle.
func (a *API) cliExe() (string, error) {
	candidates := []string{}
	if v := os.Getenv("OT_CLI_EXE"); v != "" {
		candidates = append(candidates, v)
	}
	if self, err := os.Executable(); err == nil {
		dir := filepath.Dir(self)
		candidates = append(candidates,
			filepath.Join(dir, "opentrinity.exe"),
			filepath.Join(dir, "..", "opentrinity.exe"))
	}
	if root := filepath.Dir(a.paths.Root); root != "" {
		candidates = append(candidates, filepath.Join(root, "opentrinity.exe"))
	}
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, filepath.Join(home, "bin", "opentrinity.bat"))
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}
	return "", errors.New("OPENTRINITY CLI (opentrinity.exe) not found; set OT_CLI_EXE")
}

// litellmExe locates the LiteLLM router executable.
func (a *API) litellmExe() (string, error) {
	candidates := []string{}
	if v := os.Getenv("OT_LITELLM_EXE"); v != "" {
		candidates = append(candidates, v)
	}
	if root := filepath.Dir(a.paths.Root); root != "" {
		candidates = append(candidates, filepath.Join(root, ".phase0", "venv2", "Scripts", "litellm.exe"))
	}
	if self, err := os.Executable(); err == nil {
		candidates = append(candidates,
			filepath.Join(filepath.Dir(self), "..", ".phase0", "venv2", "Scripts", "litellm.exe"))
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}
	return "", errors.New("LiteLLM executable not found; set OT_LITELLM_EXE")
}

func (a *API) runCLI(cli string, args ...string) (string, error) {
	exe := cli
	if strings.HasSuffix(strings.ToLower(cli), ".bat") {
		exe = "cmd.exe"
		args = append([]string{"/c", cli}, args...)
	}
	cmd := exec.Command(exe, args...)
	overrides := map[string]string{"OT_USER_DATA": a.paths.Root}
	if lite, err := a.litellmExe(); err == nil {
		overrides["OT_LITELLM_EXE"] = lite
	}
	cmd.Env = config.MergeEnv(os.Environ(), overrides)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// Start launches the gateway, LiteLLM and control services.
func (a *API) Start() error {
	cli, err := a.cliExe()
	if err != nil {
		return err
	}
	out, err := a.runCLI(cli, "start")
	if err != nil {
		return fmtErr("start failed: "+strings.TrimSpace(out), err)
	}
	return nil
}

// Stop stops the running stack.
func (a *API) Stop() error {
	cli, err := a.cliExe()
	if err != nil {
		return err
	}
	out, err := a.runCLI(cli, "stop")
	if err != nil {
		return fmtErr("stop failed: "+strings.TrimSpace(out), err)
	}
	return nil
}

// Restart stops and starts the stack again.
func (a *API) Restart() error {
	cli, err := a.cliExe()
	if err != nil {
		return err
	}
	out, err := a.runCLI(cli, "restart")
	if err != nil {
		return fmtErr("restart failed: "+strings.TrimSpace(out), err)
	}
	return nil
}

// Apply regenerates the LiteLLM routing configuration and activates it.
func (a *API) Apply() error {
	store, err := a.openStore()
	if err != nil {
		return err
	}
	defer store.Close()
	mgr := &apply.Manager{Paths: a.paths, Store: store, Activate: func(configPath string) error {
		if !supervisor.Running(a.paths) {
			return nil
		}
		return supervisor.RequestActivation(a.paths, configPath, 40*time.Second)
	}}
	if _, err := mgr.Run(0); err != nil {
		return fmtErr("apply failed", err)
	}
	return nil
}

// Rollback restores the last known-good routing configuration.
func (a *API) Rollback() error {
	store, err := a.openStore()
	if err != nil {
		return err
	}
	defer store.Close()
	mgr := &apply.Manager{Paths: a.paths, Store: store, Activate: func(configPath string) error {
		if !supervisor.Running(a.paths) {
			return nil
		}
		return supervisor.RequestActivation(a.paths, configPath, 40*time.Second)
	}}
	if _, err := mgr.Rollback(); err != nil {
		return fmtErr("rollback failed", err)
	}
	return nil
}
