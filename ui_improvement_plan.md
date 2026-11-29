# Opentrinity TUI — UI Improvement Plan
> Last updated: 2026-11-28

---

## Goal Description
Upgrade the Opentrinity terminal UI (Bubble Tea / lipgloss) from a flat 9-item menu into a structured,
discoverable, production-grade TUI. The redesign introduces tabbed navigation, colour theming,
searchable pickers, an inline help pane, a wizard for first-time setup, live status refresh,
delete actions, and a breadcrumb status bar — while keeping every existing service call intact.

---

## User Review Required
> [!IMPORTANT] The tabbed UI **replaces** the flat menu as the default view.
> There is no "keep old menu" mode; existing key bindings are preserved inside each tab.

> [!WARNING] Mouse support is scoped to **scroll only** (free from `tea.WithMouseAll()`).
> Click-to-select is out of scope in this plan — it requires coordinate mapping not yet designed.

> [!CAUTION] Wizard mode launches **automatically on first run** (when no providers exist),
> then becomes opt-in via a "Setup Wizard" tab on subsequent launches.

---

## Priority Order
| # | Feature | Reason |
|---|---------|--------|
| 1 | Fix `viewMessage` / error state separation | Bug — errors and success share the same view state today |
| 2 | Colour theming (lipgloss) | Trivial, immediate visual win |
| 3 | Tabbed navigation | Core UX structural improvement |
| 4 | Model label input step | Silent data-quality bug — label is always "" today |
| 5 | Delete provider / model actions | Practical completeness for production use |
| 6 | Live status refresh (tea.Tick) | Makes Status tab actually useful |
| 7 | Breadcrumb / status bar | Navigation clarity with tabs |
| 8 | Wizard mode (first-time setup) | Smooth onboarding |
| 9 | Picker search mode (via `/`) | Only matters when lists grow beyond ~10 items |
| 10 | Mouse scroll support | Low ROI but free side-effect of `WithMouseAll` |

---

## Proposed Changes

---
### BUG FIX — `viewMessage` / `viewError` separation (`internal/tui/tui.go`)
**Problem:** `setError()` sets both `m.view = viewMessage` and `m.errors`. `View()` renders both
`m.message` and `m.errors` in the same `viewMessage` case — they can appear together, causing
confusing double-output. Success and failure share identical rendering.

**Fix:**
- Add a new `viewError viewState` constant.
- `setError()` → sets `m.view = viewError`, clears `m.message`.
- `View()` renders `viewError` with a red-styled error string; `viewMessage` renders green success.
- Key handler: `enter`/`esc` on `viewError` returns to the tab root (not `viewMenu`).

```go
// Before
func (m *model) setError(msg string) {
    m.errors = msg
    m.message = ""
    m.view = viewMessage   // ← same state as success!
}

// After
func (m *model) setError(msg string) {
    m.errors = msg
    m.message = ""
    m.view = viewError     // ← distinct state
}
```

---
### FEATURE — Colour Theming (`internal/tui/style.go` — new file)
Single file that owns all `lipgloss` styles. No styles defined inline in `tui.go`.

```go
package tui

import "github.com/charmbracelet/lipgloss"

var (
    styleTitle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FAFAFA"))
    styleTabActive   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#ffffff")).Background(lipgloss.Color("#005f87")).Padding(0, 1)
    styleTabInactive = lipgloss.NewStyle().Foreground(lipgloss.Color("#888888")).Padding(0, 1)
    styleSelected = lipgloss.NewStyle().Bold(true).Background(lipgloss.Color("#005f87")).Foreground(lipgloss.Color("#ffffff"))
    styleError    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#ff5555"))
    styleSuccess  = lipgloss.NewStyle().Foreground(lipgloss.Color("#50fa7b"))
    stylePrompt   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#8be9fd"))
    styleDim      = lipgloss.NewStyle().Foreground(lipgloss.Color("#666666"))
    styleDisabled = lipgloss.NewStyle().Foreground(lipgloss.Color("#555555")).Strikethrough(true)
    styleBreadcrumb = lipgloss.NewStyle().Foreground(lipgloss.Color("#aaaaaa")).Italic(true)
)
```

---
### FEATURE — Tabbed Navigation (`internal/tui/tui.go`)
Replace flat `viewMenu` with a horizontal tab bar. Five tabs:

```
[ Status ]  [ Providers ]  [ Credentials ]  [ Models ]  [ Deploy ]  [ Wizard ]  [ Help ]
```

**Key bindings:**
- `←` / `→` or `Tab` / `Shift+Tab` — switch tabs.
- `Ctrl+C` — quit (unchanged).
- Each tab has its own sub-state machine (input, picker, confirm, message, error).

**Model struct additions:**
```go
type model struct {
    // existing fields ...
    activeTab   int           // index into tabs slice
    tabState    []tabModel    // per-tab sub-state
    showHelp    bool          // ? toggles help overlay
    breadcrumb  string        // e.g. "Providers › Select provider"
    width       int           // terminal width from tea.WindowSizeMsg
    height      int           // terminal height from tea.WindowSizeMsg
}
```

**`View()` structure:**
```
┌─────────────────────────────────────────────┐
│ OPENTRINITY — local AI gateway              │
│ [ Status ] [>Providers<] [ Models ] ...     │
├─────────────────────────────────────────────┤
│ (tab content here)                          │
│                                             │
├─────────────────────────────────────────────┤
│ Providers › Add provider   ←/→ tabs · ? help│  ← breadcrumb + status bar
└─────────────────────────────────────────────┘
```

Handle `tea.WindowSizeMsg` to store width/height for responsive layout.

---
### BUG FIX — Model Label Input (`internal/tui/tui.go`)
**Problem:** `AddModel(m.pendingProvider, value, "")` always passes `""` as the label.
The TUI never asks for a label, so all models have empty display names.

**Fix:** After collecting `model-id`, add a second input step for label (optional, skip-able with Enter):

```
pending: "model-id"   → prompt "Model ID (e.g. gpt-4o-mini)"
pending: "model-label" → prompt "Display label (optional, press Enter to skip)"
```

On Enter in `model-label`:
- If blank → use model ID as label.
- Else → use provided label.
Then call `AddModel(providerID, modelID, label)`.

---
### FEATURE — Delete Provider / Model (`internal/tui/tui.go` + `Services`)
Add `RemoveProvider` and `RemoveModel` to the `Services` struct:

```go
type Services struct {
    // existing ...
    RemoveProvider func(id int64) error
    RemoveModel    func(id int64) error
}
```

In Providers and Models tabs:
- Press `d` on a selected item → `viewConfirm` with "Delete [name]? [y/N]".
- On `y` → call `RemoveProvider`/`RemoveModel` → refresh list → show success.
- Credential Manager secrets are deleted as part of `RemoveProvider` (already handled by FIX-18).

---
### FEATURE — Live Status Refresh (`internal/tui/tui.go`)
Status tab currently shows a one-shot string. Upgrade to auto-refresh every 3 seconds.

```go
type statusTickMsg time.Time

func tickCmd() tea.Cmd {
    return tea.Every(3*time.Second, func(t time.Time) tea.Msg {
        return statusTickMsg(t)
    })
}
```

- `Init()` returns `tickCmd()` when Status tab is active.
- `Update()` handles `statusTickMsg` → calls `m.services.Status()` → stores result → re-render.
- Switching away from Status tab stops the tick (or just let it run; the overhead is negligible).

---
### FEATURE — Breadcrumb / Status Bar
Bottom bar shows current context and available keys:

| Context | Breadcrumb |
|---------|-----------|
| Providers tab, idle | `Providers  ·  a add  d delete  ←→ tabs  ? help` |
| Providers › picker | `Providers › Select provider  ·  ↑↓ navigate  enter select  esc back` |
| Credentials › input | `Credentials › Secret  ·  enter confirm  esc cancel` |

Computed dynamically in `View()` based on `activeTab` + current sub-state.

---
### FEATURE — Wizard Mode (`internal/tui/tui.go`)
Sequential guided flow: **Provider → Credential → Model → Deploy → Apply**.

- Auto-starts if `m.services.Providers()` returns an empty list on first launch.
- Available as "Wizard" tab on subsequent launches.
- Shows a progress bar: `Step 2 of 5 ████░░░░░░`.
- Each step uses the same input/picker sub-states already in place; wizard just chains them automatically instead of returning to the main menu.

---
### FEATURE — Picker Search (via `/`)
- In any `viewPicker`, press `/` to enter search mode.
- Typed characters filter `options`/`optionID` by substring (case-insensitive).
- Status bar shows: `/ filter: "gpt"  (3 of 12)  esc clear`.
- `Esc` clears filter and exits search mode; arrow keys work normally while searching.
- `j`/`k` are captured by search while filter is active, so they go to the filter string (not navigation) — this resolves the ambiguity.

---
### FEATURE — Mouse Scroll Support
- Add `tea.WithMouseAll()` to `tea.NewProgram(...)`.
- Handle `tea.MouseMsg` for scroll up/down only → adjusts `pickIdx` or `menuIdx`.
- No click-to-select (out of scope for now).

---
### FILES SUMMARY

| File | Action | Purpose |
|------|--------|---------|
| `internal/tui/tui.go` | MODIFY | Core logic, all fixes and new view states |
| `internal/tui/style.go` | NEW | All lipgloss style definitions |
| `internal/tui/tui_test.go` | MODIFY | Tests for new states, tab switch, search, delete |

No new external dependencies required — `lipgloss` is already in `go.mod`.

---

## Verification Plan

### Automated Tests
```
# Full suite must remain green
go test ./...

# TUI-specific new tests
go test ./internal/tui -v -run TestTabSwitch
go test ./internal/tui -v -run TestPickerSearch
go test ./internal/tui -v -run TestDeleteProvider
go test ./internal/tui -v -run TestModelLabelInput
go test ./internal/tui -v -run TestStatusRefresh
go test ./internal/tui -v -run TestWizardFlow
go test ./internal/tui -v -run TestViewErrorSeparation
```

### Manual Verification Checklist
- [ ] Tab bar renders at top; `←/→` switches tabs; active tab is highlighted.
- [ ] Status tab updates automatically every ~3 s without keypress.
- [ ] Adding a provider shows success in **green**; error in **red** (not mixed).
- [ ] Adding a model prompts for ID then label; label appears in picker later.
- [ ] Press `d` on a provider → confirm dialog → provider removed from list.
- [ ] Press `/` in a picker → type to filter → `Esc` resets.
- [ ] Breadcrumb bar reflects current context at all times.
- [ ] `?` toggles help overlay over current tab.
- [ ] First launch with no providers auto-starts wizard.
- [ ] Subsequent launch shows Wizard tab; existing config untouched.
- [ ] `Ctrl+C` quits cleanly from any state.
- [ ] All existing credential/apply/rollback flows still work.

---

## Walkthrough
(Will be updated after implementation.)
