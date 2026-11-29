package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestMaskedInputNeverDisplaysSecret(t *testing.T) {
	m := &model{
		services: Services{},
		view:     viewInput,
		prompt:   "Secret (masked)",
		masked:   true,
		input:    []rune("canary-secret-value"),
	}
	view := m.View()
	if strings.Contains(view, "canary-secret-value") {
		t.Fatal("TUI displayed the secret value")
	}
	if !strings.Contains(view, strings.Repeat("*", len("canary-secret-value"))) {
		t.Fatal("TUI did not render masked input")
	}
}

func TestMenuKeyboardNavigationAndQuit(t *testing.T) {
	m := &model{services: Services{}, view: viewMenu}
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	nm := updated.(*model)
	if nm.menuIdx != 1 {
		t.Fatalf("menuIdx=%d want=1", nm.menuIdx)
	}
	updated, cmd := nm.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatal("ctrl+c did not return a quit command")
	}
	updated.(*model).View()
}

func TestSetErrorRendersOnce(t *testing.T) {
	m := &model{services: Services{}, view: viewMenu}
	m.setError("add a provider first")
	view := m.View()
	if got := strings.Count(view, "add a provider first"); got != 1 {
		t.Fatalf("expected error rendered once, got %d in:\n%s", got, view)
	}
}

func TestAddModelFlowCallsService(t *testing.T) {
	var gotPID int64
	var gotModel string
	m := &model{
		services: Services{
			Providers: func() ([]Provider, error) {
				return []Provider{{ID: 7, Name: "openrouter", APIBase: "https://openrouter.ai/api/v1"}}, nil
			},
			AddModel: func(providerID int64, modelID, label string) error {
				gotPID, gotModel = providerID, modelID
				return nil
			},
		},
		view: viewMenu,
	}
	// Select menu item 4 ("Add model").
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'4'}})
	next, _ = next.Update(tea.KeyMsg{Type: tea.KeyEnter})
	for _, r := range "gpt-4o-mini" {
		next, _ = next.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	next, _ = next.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if gotPID != 7 || gotModel != "gpt-4o-mini" {
		t.Fatalf("got (%d, %q), want (7, %q)", gotPID, gotModel, "gpt-4o-mini")
	}
	if !strings.Contains(next.(*model).View(), "Model added.") {
		t.Fatalf("expected confirmation message, got:\n%s", next.(*model).View())
	}
}

func TestEmptyInputErrorClearsAfterValidSubmit(t *testing.T) {
	m := &model{
		services: Services{
			AddProvider: func(name, apiBase string) error { return nil },
		},
		view:    viewInput,
		pending: "provider-base",
		prompt:  "API base",
	}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !strings.Contains(next.(*model).View(), "input cannot be empty") {
		t.Fatalf("expected empty input error")
	}
	for _, r := range "https://api.example.com/v1" {
		next, _ = next.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	next, _ = next.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if strings.Contains(next.(*model).View(), "input cannot be empty") {
		t.Fatalf("stale empty-input error persisted:\n%s", next.(*model).View())
	}
}
