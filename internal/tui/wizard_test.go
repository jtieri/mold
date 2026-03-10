package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// key creates a tea.KeyMsg for testing.
func key(k string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
}

func enterKey() tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyEnter}
}

func escKey() tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyEscape}
}

func upKey() tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyUp}
}

func downKey() tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyDown}
}

func backspaceKey() tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyBackspace}
}

func spaceKey() tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeySpace, Runes: []rune(" ")}
}

func ctrlC() tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyCtrlC}
}

// update is a helper that calls Update and returns the Model.
func update(m Model, msg tea.Msg) Model {
	result, _ := m.Update(msg)
	return result.(Model)
}

func TestNewModelSkipsNameWhenProvided(t *testing.T) {
	m := NewModel("my-app", []string{"original", "beads"})
	if m.CurrentStep() != StepKit {
		t.Errorf("expected StepKit when name provided, got %d", m.CurrentStep())
	}
	if m.nameInput != "my-app" {
		t.Errorf("nameInput = %q, want %q", m.nameInput, "my-app")
	}
}

func TestNewModelPromptsNameWhenEmpty(t *testing.T) {
	m := NewModel("", []string{"original", "beads"})
	if m.CurrentStep() != StepName {
		t.Errorf("expected StepName when name empty, got %d", m.CurrentStep())
	}
}

func TestStepNameInput(t *testing.T) {
	m := NewModel("", []string{"original"})

	// Type "hello"
	m = update(m, key("h"))
	m = update(m, key("e"))
	m = update(m, key("l"))
	m = update(m, key("l"))
	m = update(m, key("o"))
	if m.nameInput != "hello" {
		t.Errorf("nameInput = %q, want %q", m.nameInput, "hello")
	}

	// Backspace
	m = update(m, backspaceKey())
	if m.nameInput != "hell" {
		t.Errorf("after backspace: nameInput = %q, want %q", m.nameInput, "hell")
	}
}

func TestStepNameEmptyDoesNotAdvance(t *testing.T) {
	m := NewModel("", []string{"original"})
	m = update(m, enterKey())
	if m.CurrentStep() != StepName {
		t.Error("enter on empty name should not advance")
	}
}

func TestStepNameAdvancesOnEnter(t *testing.T) {
	m := NewModel("", []string{"original"})
	m = update(m, key("a"))
	m = update(m, key("p"))
	m = update(m, key("p"))
	m = update(m, enterKey())
	if m.CurrentStep() != StepKit {
		t.Errorf("expected StepKit after name entry, got %d", m.CurrentStep())
	}
	if m.nameInput != "app" {
		t.Errorf("nameInput = %q, want %q", m.nameInput, "app")
	}
}

func TestStepKitNavigation(t *testing.T) {
	m := NewModel("app", []string{"beads", "original"})
	// starts at StepKit, cursor 0
	if m.kitCursor != 0 {
		t.Errorf("initial kitCursor = %d, want 0", m.kitCursor)
	}

	m = update(m, downKey())
	if m.kitCursor != 1 {
		t.Errorf("after down: kitCursor = %d, want 1", m.kitCursor)
	}

	// Down past end does nothing.
	m = update(m, downKey())
	if m.kitCursor != 1 {
		t.Errorf("after down past end: kitCursor = %d, want 1", m.kitCursor)
	}

	m = update(m, upKey())
	if m.kitCursor != 0 {
		t.Errorf("after up: kitCursor = %d, want 0", m.kitCursor)
	}

	// Up past beginning does nothing.
	m = update(m, upKey())
	if m.kitCursor != 0 {
		t.Errorf("after up past start: kitCursor = %d, want 0", m.kitCursor)
	}
}

func TestStepKitSelectsAndAdvances(t *testing.T) {
	m := NewModel("app", []string{"beads", "original"})
	m = update(m, downKey()) // select "original" (sorted: beads, original)
	m = update(m, enterKey())
	if m.CurrentStep() != StepStack {
		t.Errorf("expected StepStack, got %d", m.CurrentStep())
	}
}

func TestStepStackNavigation(t *testing.T) {
	m := NewModel("app", []string{"original"})
	m = update(m, enterKey()) // kit -> stack

	if m.stackCursor != 0 {
		t.Errorf("initial stackCursor = %d, want 0", m.stackCursor)
	}

	m = update(m, downKey())
	if m.stackCursor != 1 {
		t.Errorf("after down: stackCursor = %d, want 1", m.stackCursor)
	}

	m = update(m, enterKey())
	if m.CurrentStep() != StepTools {
		t.Errorf("expected StepTools, got %d", m.CurrentStep())
	}
}

func TestStepToolsMultiSelect(t *testing.T) {
	m := NewModel("app", []string{"original"})
	m = update(m, enterKey()) // kit
	m = update(m, enterKey()) // stack
	// now at StepTools

	// Claude (index 0) should be checked by default.
	if !m.toolChecked[0] {
		t.Error("claude should be checked by default")
	}

	// Trying to uncheck claude should not work.
	m = update(m, spaceKey())
	if !m.toolChecked[0] {
		t.Error("claude should remain checked")
	}

	// Move to cursor (index 2) and toggle.
	m = update(m, downKey()) // codex (1)
	m = update(m, downKey()) // cursor (2)
	m = update(m, spaceKey())
	if !m.toolChecked[2] {
		t.Error("cursor should be checked after toggle")
	}

	// Toggle off.
	m = update(m, spaceKey())
	if m.toolChecked[2] {
		t.Error("cursor should be unchecked after second toggle")
	}
}

func TestStepToolsToggleAll(t *testing.T) {
	m := NewModel("app", []string{"original"})
	m = update(m, enterKey()) // kit
	m = update(m, enterKey()) // stack

	// Press 'a' to select all.
	m = update(m, key("a"))
	for i := 1; i < len(m.toolChecked); i++ {
		if !m.toolChecked[i] {
			t.Errorf("tool %d should be checked after 'a'", i)
		}
	}

	// Press 'a' again to deselect all (except claude).
	m = update(m, key("a"))
	for i := 1; i < len(m.toolChecked); i++ {
		if m.toolChecked[i] {
			t.Errorf("tool %d should be unchecked after second 'a'", i)
		}
	}
	if !m.toolChecked[0] {
		t.Error("claude should still be checked")
	}
}

func TestStepGitToggle(t *testing.T) {
	m := NewModel("app", []string{"original"})
	m = update(m, enterKey()) // kit
	m = update(m, enterKey()) // stack
	m = update(m, enterKey()) // tools
	// now at StepGit, default true

	if !m.gitInit {
		t.Error("gitInit should default to true")
	}

	m = update(m, downKey()) // toggle to false
	if m.gitInit {
		t.Error("gitInit should be false after toggle")
	}

	m = update(m, key("y"))
	if !m.gitInit {
		t.Error("'y' should set gitInit true")
	}

	m = update(m, key("n"))
	if m.gitInit {
		t.Error("'n' should set gitInit false")
	}
}

func TestStepConfirmEnter(t *testing.T) {
	m := NewModel("app", []string{"original"})
	m = update(m, enterKey()) // kit
	m = update(m, enterKey()) // stack
	m = update(m, enterKey()) // tools
	m = update(m, enterKey()) // git
	// at StepConfirm
	m = update(m, enterKey()) // confirm

	if !m.quitting {
		t.Error("should be quitting after confirm")
	}
	if m.Aborted() {
		t.Error("should not be aborted")
	}

	result := m.GetResult()
	if result.ProjectName != "app" {
		t.Errorf("result.ProjectName = %q, want %q", result.ProjectName, "app")
	}
	if result.Kit != "original" {
		t.Errorf("result.Kit = %q, want %q", result.Kit, "original")
	}
	if result.Stack != "go" { // first in AllStacks
		t.Errorf("result.Stack = %q, want %q", result.Stack, "go")
	}
	if !result.GitInit {
		t.Error("result.GitInit should be true")
	}
	if len(result.Tools) != 1 || result.Tools[0] != "claude" {
		t.Errorf("result.Tools = %v, want [claude]", result.Tools)
	}
}

func TestNavigateBackFromKit(t *testing.T) {
	m := NewModel("", []string{"original"})
	m = update(m, key("a"))
	m = update(m, key("p"))
	m = update(m, key("p"))
	m = update(m, enterKey()) // name -> kit
	if m.CurrentStep() != StepKit {
		t.Fatalf("expected StepKit, got %d", m.CurrentStep())
	}
	m = update(m, escKey()) // back to name
	if m.CurrentStep() != StepName {
		t.Errorf("expected StepName after esc, got %d", m.CurrentStep())
	}
}

func TestNavigateBackFromStack(t *testing.T) {
	m := NewModel("app", []string{"original"})
	m = update(m, enterKey()) // kit -> stack
	m = update(m, escKey())   // back to kit
	if m.CurrentStep() != StepKit {
		t.Errorf("expected StepKit after esc from stack, got %d", m.CurrentStep())
	}
}

func TestNavigateBackFromTools(t *testing.T) {
	m := NewModel("app", []string{"original"})
	m = update(m, enterKey()) // kit
	m = update(m, enterKey()) // stack -> tools
	m = update(m, escKey())   // back to stack
	if m.CurrentStep() != StepStack {
		t.Errorf("expected StepStack after esc from tools, got %d", m.CurrentStep())
	}
}

func TestNavigateBackFromGit(t *testing.T) {
	m := NewModel("app", []string{"original"})
	m = update(m, enterKey()) // kit
	m = update(m, enterKey()) // stack
	m = update(m, enterKey()) // tools -> git
	m = update(m, escKey())   // back to tools
	if m.CurrentStep() != StepTools {
		t.Errorf("expected StepTools after esc from git, got %d", m.CurrentStep())
	}
}

func TestNavigateBackFromConfirm(t *testing.T) {
	m := NewModel("app", []string{"original"})
	m = update(m, enterKey()) // kit
	m = update(m, enterKey()) // stack
	m = update(m, enterKey()) // tools
	m = update(m, enterKey()) // git -> confirm
	m = update(m, escKey())   // back to git
	if m.CurrentStep() != StepGit {
		t.Errorf("expected StepGit after esc from confirm, got %d", m.CurrentStep())
	}
}

func TestCtrlCAborts(t *testing.T) {
	m := NewModel("app", []string{"original"})
	m = update(m, ctrlC())
	if !m.Aborted() {
		t.Error("ctrl+c should abort")
	}
	if !m.quitting {
		t.Error("ctrl+c should set quitting")
	}
}

func TestQAbortsOnNonNameStep(t *testing.T) {
	m := NewModel("app", []string{"original"})
	// At StepKit, q should abort.
	m = update(m, key("q"))
	if !m.Aborted() {
		t.Error("q should abort on non-name step")
	}
}

func TestQDoesNotAbortOnNameStep(t *testing.T) {
	m := NewModel("", []string{"original"})
	// At StepName, q should type the letter.
	m = update(m, key("q"))
	if m.Aborted() {
		t.Error("q should not abort on name step")
	}
	if m.nameInput != "q" {
		t.Errorf("nameInput = %q, want %q", m.nameInput, "q")
	}
}

func TestFullWizardFlow(t *testing.T) {
	m := NewModel("", []string{"beads", "original"})

	// Step 1: name
	m = update(m, key("m"))
	m = update(m, key("y"))
	m = update(m, key("-"))
	m = update(m, key("a"))
	m = update(m, key("p"))
	m = update(m, key("p"))
	m = update(m, enterKey())

	// Step 2: kit - select "original" (index 1, sorted: beads, original)
	m = update(m, downKey())
	m = update(m, enterKey())

	// Step 3: stack - select "rust" (index 1)
	m = update(m, downKey())
	m = update(m, enterKey())

	// Step 4: tools - add cursor (index 2)
	m = update(m, downKey()) // codex
	m = update(m, downKey()) // cursor
	m = update(m, spaceKey())
	m = update(m, enterKey())

	// Step 5: git - no
	m = update(m, key("n"))
	m = update(m, enterKey())

	// Step 6: confirm
	m = update(m, enterKey())

	if m.Aborted() {
		t.Fatal("should not be aborted")
	}

	r := m.GetResult()
	if r.ProjectName != "my-app" {
		t.Errorf("ProjectName = %q, want %q", r.ProjectName, "my-app")
	}
	if r.Kit != "original" {
		t.Errorf("Kit = %q, want %q", r.Kit, "original")
	}
	if r.Stack != "rust" {
		t.Errorf("Stack = %q, want %q", r.Stack, "rust")
	}
	if r.GitInit {
		t.Error("GitInit should be false")
	}
	if len(r.Tools) != 2 {
		t.Fatalf("Tools len = %d, want 2", len(r.Tools))
	}
	if r.Tools[0] != "claude" || r.Tools[1] != "cursor" {
		t.Errorf("Tools = %v, want [claude cursor]", r.Tools)
	}
}

func TestKitsSorted(t *testing.T) {
	m := NewModel("app", []string{"zkit", "akit", "mkit"})
	if m.kits[0] != "akit" || m.kits[1] != "mkit" || m.kits[2] != "zkit" {
		t.Errorf("kits not sorted: %v", m.kits)
	}
}

func TestViewRendersWithoutPanic(t *testing.T) {
	m := NewModel("", []string{"original", "beads"})

	// Render each step without panicking.
	steps := []struct {
		name string
		fn   func()
	}{
		{"name", func() {}},
		{"kit", func() { m = update(m, key("a")); m = update(m, enterKey()) }},
		{"stack", func() { m = update(m, enterKey()) }},
		{"tools", func() { m = update(m, enterKey()) }},
		{"git", func() { m = update(m, enterKey()) }},
		{"confirm", func() {}},
	}

	for _, s := range steps {
		t.Run(s.name, func(t *testing.T) {
			v := m.View()
			if v == "" {
				t.Error("View() returned empty string")
			}
		})
		s.fn()
	}
}

func TestViewAborted(t *testing.T) {
	m := NewModel("app", []string{"original"})
	m = update(m, ctrlC())
	v := m.View()
	if !strings.Contains(v, "Cancelled") {
		t.Errorf("aborted view should contain 'Cancelled', got %q", v)
	}
}

func TestViewConfirmSummary(t *testing.T) {
	m := NewModel("test-app", []string{"original"})
	m = update(m, enterKey()) // kit
	m = update(m, enterKey()) // stack
	m = update(m, enterKey()) // tools
	m = update(m, enterKey()) // git -> confirm

	v := m.View()
	if !strings.Contains(v, "test-app") {
		t.Error("confirm view should contain project name")
	}
	if !strings.Contains(v, "original") {
		t.Error("confirm view should contain kit name")
	}
	if !strings.Contains(v, "Go") {
		t.Error("confirm view should contain stack label")
	}
	if !strings.Contains(v, "claude") {
		t.Error("confirm view should contain claude tool")
	}
}

func TestForgeKitShowsBeadsStep(t *testing.T) {
	m := NewModel("app", []string{"forge", "original"})
	// At StepKit, cursor 0 = "forge" (sorted: forge, original)
	m = update(m, enterKey()) // select forge -> should go to StepBeads
	if m.CurrentStep() != StepBeads {
		t.Errorf("expected StepBeads after selecting forge, got %d", m.CurrentStep())
	}

	// Default should be true (useBeads enabled)
	if !m.useBeads {
		t.Error("useBeads should default to true for forge kit")
	}

	// Toggle to false
	m = update(m, key("n"))
	if m.useBeads {
		t.Error("'n' should set useBeads false")
	}

	// Toggle back
	m = update(m, key("y"))
	if !m.useBeads {
		t.Error("'y' should set useBeads true")
	}

	// Advance to stack
	m = update(m, enterKey())
	if m.CurrentStep() != StepStack {
		t.Errorf("expected StepStack after beads step, got %d", m.CurrentStep())
	}

	// Go back to beads
	m = update(m, escKey())
	if m.CurrentStep() != StepBeads {
		t.Errorf("expected StepBeads after esc from stack, got %d", m.CurrentStep())
	}
}

func TestForgeKitBeadsInResult(t *testing.T) {
	m := NewModel("app", []string{"forge", "original"})
	m = update(m, enterKey())   // kit (forge) -> beads step
	m = update(m, key("n"))     // disable beads
	m = update(m, enterKey())   // beads -> stack
	m = update(m, enterKey())   // stack -> tools
	m = update(m, enterKey())   // tools -> git
	m = update(m, enterKey())   // git -> confirm
	m = update(m, enterKey())   // confirm

	r := m.GetResult()
	if r.Kit != "forge" {
		t.Errorf("Kit = %q, want %q", r.Kit, "forge")
	}
	if r.UseBeads {
		t.Error("UseBeads should be false when disabled in wizard")
	}
}

func TestForgeKitBeadsEnabledInResult(t *testing.T) {
	m := NewModel("app", []string{"forge", "original"})
	m = update(m, enterKey())   // kit (forge) -> beads step
	m = update(m, enterKey())   // beads (default yes) -> stack
	m = update(m, enterKey())   // stack -> tools
	m = update(m, enterKey())   // tools -> git
	m = update(m, enterKey())   // git -> confirm
	m = update(m, enterKey())   // confirm

	r := m.GetResult()
	if !r.UseBeads {
		t.Error("UseBeads should be true when left at default in wizard")
	}
}

func TestOriginalKitSkipsBeadsStep(t *testing.T) {
	m := NewModel("app", []string{"forge", "original"})
	m = update(m, downKey())  // select "original" (index 1)
	m = update(m, enterKey()) // should go to StepStack, not StepBeads
	if m.CurrentStep() != StepStack {
		t.Errorf("expected StepStack for original kit (no beads step), got %d", m.CurrentStep())
	}
}

func TestBeadsKitResultAlwaysUseBeads(t *testing.T) {
	m := NewModel("app", []string{"beads", "original"})
	// Select beads (index 0, sorted)
	m = update(m, enterKey())   // kit -> stack (no beads step for beads kit)
	m = update(m, enterKey())   // stack -> tools
	m = update(m, enterKey())   // tools -> git
	m = update(m, enterKey())   // git -> confirm
	m = update(m, enterKey())   // confirm

	r := m.GetResult()
	if r.Kit != "beads" {
		t.Errorf("Kit = %q, want %q", r.Kit, "beads")
	}
	if !r.UseBeads {
		t.Error("UseBeads should always be true for beads kit")
	}
}

func TestViewBeadsStep(t *testing.T) {
	m := NewModel("app", []string{"forge"})
	m = update(m, enterKey()) // kit -> beads step
	v := m.View()
	if !strings.Contains(v, "beads") {
		t.Error("beads step view should mention beads")
	}
	if !strings.Contains(v, "Yes") {
		t.Error("beads step view should show Yes option")
	}
}

func TestJKNavigation(t *testing.T) {
	m := NewModel("app", []string{"beads", "original"})
	// At StepKit, j/k should work like down/up.
	m = update(m, key("j"))
	if m.kitCursor != 1 {
		t.Errorf("j should move kit cursor down, got %d", m.kitCursor)
	}
	m = update(m, key("k"))
	if m.kitCursor != 0 {
		t.Errorf("k should move kit cursor up, got %d", m.kitCursor)
	}
}
