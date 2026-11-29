package config

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMergeEnvStripsAndOverrides(t *testing.T) {
	base := []string{"PATH=C:\\bin", "OT_GATEWAY_KEY=old", "KEEP=1"}
	out := MergeEnv(base, map[string]string{"KEEP": "2", "NEW": "3"}, "OT_GATEWAY_KEY")
	joined := strings.Join(out, "\n")
	if strings.Contains(joined, "OT_GATEWAY_KEY") {
		t.Fatalf("expected OT_GATEWAY_KEY stripped: %s", joined)
	}
	if strings.Contains(joined, "KEEP=1") || !strings.Contains(joined, "KEEP=2") {
		t.Fatalf("expected KEEP overridden to 2: %s", joined)
	}
	if !strings.Contains(joined, "NEW=3") {
		t.Fatalf("expected NEW=3: %s", joined)
	}
}

func TestSaveAndLoadStateRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	want := ProcessState{
		Version:       "mvp-0.1.0",
		SupervisorPID: 1234,
		GenerationID:  2,
		StartedAt:     time.Now().UTC().Truncate(time.Second),
	}
	if err := SaveState(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := LoadState(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.SupervisorPID != want.SupervisorPID || got.GenerationID != want.GenerationID {
		t.Fatalf("got=%+v want=%+v", got, want)
	}
}
