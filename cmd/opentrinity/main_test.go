//go:build windows

package main

import (
	"testing"

	"github.com/nenifix/opentrinity/internal/config"
	"github.com/nenifix/opentrinity/internal/database"
)

func TestParseIDRejectsInvalidInputs(t *testing.T) {
	for _, bad := range []string{"", "0", "-3", "abc", "1.5"} {
		if _, err := parseID(bad); err == nil {
			t.Errorf("parseID(%q) succeeded, want error", bad)
		}
	}
	v, err := parseID(" 42 ")
	if err != nil || v != 42 {
		t.Fatalf("parseID(\" 42 \")=(%d, %v)", v, err)
	}
}

func TestCLIApplyRejectsNonNumericGenerationID(t *testing.T) {
	paths := config.PathsFromRoot(t.TempDir())
	if err := cmdApply(paths, []string{"run", "not-a-number"}); err == nil {
		t.Fatal("expected error for non-numeric generation id")
	}
}

func TestCLIProvidersModelsAndDeploymentsManagement(t *testing.T) {
	paths := config.PathsFromRoot(t.TempDir())
	if err := cmdProviders(paths, []string{"add", "badkind", "https://api.example.com/v1", "anthropic"}); err == nil {
		t.Fatal("expected error for unsupported provider kind")
	}
	if err := cmdProviders(paths, []string{"add", "ok", "https://api.example.com/v1"}); err != nil {
		t.Fatal(err)
	}
	if err := cmdModels(paths, []string{"add", "1", "gpt-4o-mini"}); err != nil {
		t.Fatal(err)
	}
	if err := cmdDeployments(paths, []string{"set", "A", "1"}); err != nil {
		t.Fatal(err)
	}
	if err := cmdDeployments(paths, []string{"disable", "A"}); err != nil {
		t.Fatalf("deployments disable failed: %v", err)
	}
	if err := cmdDeployments(paths, []string{"enable", "A"}); err != nil {
		t.Fatalf("deployments enable failed: %v", err)
	}
	store, err := database.Open(paths.DB)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	deps, err := store.ListDeployments()
	if err != nil {
		t.Fatal(err)
	}
	if deps[0].ModelID != 1 || !deps[0].Enabled {
		t.Fatalf("slot A unexpected state: %+v", deps[0])
	}
	if err := cmdModels(paths, []string{"disable", "1"}); err != nil {
		t.Fatal(err)
	}
	if err := cmdProviders(paths, []string{"disable", "1"}); err != nil {
		t.Fatal(err)
	}
	if err := cmdModels(paths, []string{"remove", "1"}); err != nil {
		t.Fatal(err)
	}
	if err := cmdProviders(paths, []string{"remove", "1"}); err != nil {
		t.Fatal(err)
	}
}
