//go:build windows

package supervisor

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nenifix/opentrinity/internal/config"
)

func TestBuildChildEnvStripsInheritedSecrets(t *testing.T) {
	base := []string{
		"PATH=C:\\Windows",
		"OT_GATEWAY_KEY=secret-gw",
		"OT_LITELLM_KEY=secret-llm",
	}
	controlEnv := buildChildEnv(base, map[string]string{"OT_USER_DATA": "C:\\tmp"})
	joined := strings.Join(controlEnv, "\n")
	if strings.Contains(joined, "OT_GATEWAY_KEY") || strings.Contains(joined, "OT_LITELLM_KEY") {
		t.Fatalf("control child inherited secret keys: %s", joined)
	}
	litellmEnv := buildChildEnv(base, map[string]string{"OT_LITELLM_KEY": "secret-llm"})
	joinedLLM := strings.Join(litellmEnv, "\n")
	if strings.Contains(joinedLLM, "OT_GATEWAY_KEY") {
		t.Fatalf("litellm child inherited OT_GATEWAY_KEY: %s", joinedLLM)
	}
	if !strings.Contains(joinedLLM, "OT_LITELLM_KEY=secret-llm") {
		t.Fatalf("litellm child missing OT_LITELLM_KEY: %s", joinedLLM)
	}
}

func TestSpawnLockedNotifiesExitedChannel(t *testing.T) {
	root := t.TempDir()
	paths := config.PathsFromRoot(root)
	if err := paths.Ensure(); err != nil {
		t.Fatal(err)
	}
	s := New(paths, nil, log.New(io.Discard, "", 0))
	comspec := os.Getenv("COMSPEC")
	if comspec == "" {
		comspec = filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
	}

	s.mu.Lock()
	err := s.spawnLocked("litellm", comspec, []string{"/c", "exit", "0"}, s.commonEnv(), paths.LiteLLM, 0, "restarted")
	s.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}

	select {
	case exited := <-s.exited:
		if exited.name != "litellm" {
			t.Fatalf("exited.name=%q want litellm", exited.name)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("spawnLocked did not notify s.exited on child exit")
	}
}

func TestShutdownUnblocksDuringRestartBackoff(t *testing.T) {
	root := t.TempDir()
	paths := config.PathsFromRoot(root)
	if err := paths.Ensure(); err != nil {
		t.Fatal(err)
	}
	s := New(paths, nil, log.New(io.Discard, "", 0))
	comspec := os.Getenv("COMSPEC")
	if comspec == "" {
		comspec = filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
	}

	s.mu.Lock()
	err := s.spawnLocked("control", comspec, []string{"/c", "exit", "0"}, s.commonEnv(), paths.Control, 5, "started")
	s.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	exited := <-s.exited

	done := make(chan struct{})
	go func() {
		s.handleExit(exited)
		close(done)
	}()

	// Give handleExit a moment to enter the 30s backoff wait, then shut down.
	time.Sleep(100 * time.Millisecond)
	start := time.Now()
	s.shutdown()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("handleExit blocked shutdown during backoff")
	}
	if time.Since(start) > 2*time.Second {
		t.Fatalf("shutdown took too long: %s", time.Since(start))
	}
}
