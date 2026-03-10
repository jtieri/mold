// Package tui provides an interactive TUI wizard for project creation.
package tui

import (
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// Step identifies each stage of the wizard.
type Step int

const (
	StepName    Step = iota // text input for project name
	StepKit                 // single-select kit
	StepStack               // single-select stack
	StepTools               // multi-select AI tools
	StepGit                 // yes/no toggle
	StepConfirm             // summary confirmation
)

// Result holds the collected wizard selections.
type Result struct {
	ProjectName string
	Kit         string
	Stack       string
	Tools       []string
	GitInit     bool
}

// AllStacks lists the available tech stacks.
var AllStacks = []string{"go", "rust", "next", "bare"}

// AllTools lists the available AI tools (claude is always included).
var AllTools = []string{"claude", "codex", "cursor", "cline", "windsurf", "copilot", "aider", "gemini"}

// Model is the Bubbletea model for the wizard.
type Model struct {
	step     Step
	steps    []Step // ordered steps to visit (may skip StepName)
	stepIdx  int    // index into steps
	quitting bool
	aborted  bool

	// StepName
	nameInput string
	nameCur   int // cursor position in text input

	// StepKit
	kits      []string
	kitCursor int

	// StepStack
	stackCursor int

	// StepTools — multi-select; index 0 is "All"
	toolCursor  int
	toolChecked []bool // len = len(AllTools), index 0=claude always true

	// StepGit
	gitInit bool

	// result
	result Result
}

// NewModel creates a wizard model. If projectName is non-empty, the name step is skipped.
// kits should come from kit.List().
func NewModel(projectName string, kits []string) Model {
	sort.Strings(kits)

	// Build step order.
	var steps []Step
	if projectName == "" {
		steps = append(steps, StepName)
	}
	steps = append(steps, StepKit, StepStack, StepTools, StepGit, StepConfirm)

	// Default tool selections: claude is always checked.
	toolChecked := make([]bool, len(AllTools))
	toolChecked[0] = true // claude

	m := Model{
		steps:       steps,
		kits:        kits,
		toolChecked: toolChecked,
		gitInit:     true,
		nameInput:   projectName,
	}
	m.step = m.steps[0]
	return m
}

// Init satisfies tea.Model.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update satisfies tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Global keys.
		switch msg.String() {
		case "ctrl+c", "q":
			if m.step != StepName { // allow 'q' in text input
				m.aborted = true
				m.quitting = true
				return m, tea.Quit
			}
			if msg.String() == "ctrl+c" {
				m.aborted = true
				m.quitting = true
				return m, tea.Quit
			}
		}

		switch m.step {
		case StepName:
			return m.updateName(msg)
		case StepKit:
			return m.updateKit(msg)
		case StepStack:
			return m.updateStack(msg)
		case StepTools:
			return m.updateTools(msg)
		case StepGit:
			return m.updateGit(msg)
		case StepConfirm:
			return m.updateConfirm(msg)
		}
	}
	return m, nil
}

// advance moves to the next step.
func (m *Model) advance() {
	m.stepIdx++
	if m.stepIdx < len(m.steps) {
		m.step = m.steps[m.stepIdx]
	}
}

// back moves to the previous step.
func (m *Model) back() {
	if m.stepIdx > 0 {
		m.stepIdx--
		m.step = m.steps[m.stepIdx]
	}
}

// --- Step: Name ---

func (m Model) updateName(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		name := strings.TrimSpace(m.nameInput)
		if name == "" {
			return m, nil // don't advance on empty name
		}
		m.nameInput = name
		m.advance()
		return m, nil
	case "backspace":
		if len(m.nameInput) > 0 {
			m.nameInput = m.nameInput[:len(m.nameInput)-1]
		}
	case "ctrl+c":
		m.aborted = true
		m.quitting = true
		return m, tea.Quit
	default:
		// Only accept printable characters (single rune keys).
		if len(msg.String()) == 1 {
			m.nameInput += msg.String()
		}
	}
	return m, nil
}

// --- Step: Kit ---

func (m Model) updateKit(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.kitCursor > 0 {
			m.kitCursor--
		}
	case "down", "j":
		if m.kitCursor < len(m.kits)-1 {
			m.kitCursor++
		}
	case "enter":
		m.advance()
	case "esc":
		m.back()
	}
	return m, nil
}

// --- Step: Stack ---

func (m Model) updateStack(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.stackCursor > 0 {
			m.stackCursor--
		}
	case "down", "j":
		if m.stackCursor < len(AllStacks)-1 {
			m.stackCursor++
		}
	case "enter":
		m.advance()
	case "esc":
		m.back()
	}
	return m, nil
}

// --- Step: Tools (multi-select) ---

func (m Model) updateTools(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.toolCursor > 0 {
			m.toolCursor--
		}
	case "down", "j":
		if m.toolCursor < len(AllTools)-1 {
			m.toolCursor++
		}
	case " ":
		if m.toolCursor == 0 {
			// claude cannot be unchecked
			return m, nil
		}
		m.toolChecked[m.toolCursor] = !m.toolChecked[m.toolCursor]
	case "a":
		// Toggle all non-claude tools.
		allOn := true
		for i := 1; i < len(m.toolChecked); i++ {
			if !m.toolChecked[i] {
				allOn = false
				break
			}
		}
		for i := 1; i < len(m.toolChecked); i++ {
			m.toolChecked[i] = !allOn
		}
	case "enter":
		m.advance()
	case "esc":
		m.back()
	}
	return m, nil
}

// --- Step: Git ---

func (m Model) updateGit(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "down", "j", "k", "left", "right", "h", "l", " ":
		m.gitInit = !m.gitInit
	case "y":
		m.gitInit = true
	case "n":
		m.gitInit = false
	case "enter":
		m.advance()
	case "esc":
		m.back()
	}
	return m, nil
}

// --- Step: Confirm ---

func (m Model) updateConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter", "y":
		m.buildResult()
		m.quitting = true
		return m, tea.Quit
	case "n", "esc":
		m.back()
	}
	return m, nil
}

// buildResult populates m.result from current selections.
func (m *Model) buildResult() {
	var tools []string
	for i, checked := range m.toolChecked {
		if checked {
			tools = append(tools, AllTools[i])
		}
	}
	m.result = Result{
		ProjectName: m.nameInput,
		Kit:         m.selectedKit(),
		Stack:       AllStacks[m.stackCursor],
		Tools:       tools,
		GitInit:     m.gitInit,
	}
}

func (m Model) selectedKit() string {
	if len(m.kits) == 0 {
		return "original"
	}
	return m.kits[m.kitCursor]
}

// Aborted returns true if the user cancelled.
func (m Model) Aborted() bool { return m.aborted }

// Result returns the collected wizard selections.
// Only valid after the program exits without being aborted.
func (m Model) GetResult() Result { return m.result }

// CurrentStep returns the current step (for testing).
func (m Model) CurrentStep() Step { return m.step }

// View satisfies tea.Model.
func (m Model) View() string {
	if m.quitting {
		if m.aborted {
			return errorStyle.Render("Cancelled.") + "\n"
		}
		return ""
	}

	var b strings.Builder
	b.WriteString(titleStyle.Render("mold - new project wizard"))
	b.WriteString("\n")

	switch m.step {
	case StepName:
		b.WriteString(m.viewName())
	case StepKit:
		b.WriteString(m.viewKit())
	case StepStack:
		b.WriteString(m.viewStack())
	case StepTools:
		b.WriteString(m.viewTools())
	case StepGit:
		b.WriteString(m.viewGit())
	case StepConfirm:
		b.WriteString(m.viewConfirm())
	}

	return b.String()
}

func (m Model) viewName() string {
	var b strings.Builder
	b.WriteString(stepStyle.Render("? Project name: "))
	b.WriteString(m.nameInput)
	b.WriteString("_\n")
	b.WriteString(hintStyle.Render("  Type a name and press Enter"))
	b.WriteString("\n")
	return b.String()
}

func (m Model) viewKit() string {
	var b strings.Builder
	b.WriteString(stepStyle.Render("? Kit:"))
	b.WriteString("\n")
	for i, k := range m.kits {
		if i == m.kitCursor {
			b.WriteString(cursorOn)
			b.WriteString(selectedStyle.Render(k))
		} else {
			b.WriteString(cursorOff)
			b.WriteString(unselectedStyle.Render(k))
		}
		b.WriteString("\n")
	}
	b.WriteString(hintStyle.Render("  arrow keys to move, enter to select, esc to go back"))
	b.WriteString("\n")
	return b.String()
}

func (m Model) viewStack() string {
	var b strings.Builder
	b.WriteString(stepStyle.Render("? Tech stack:"))
	b.WriteString("\n")
	labels := map[string]string{"go": "Go", "rust": "Rust", "next": "Next.js", "bare": "Bare"}
	for i, s := range AllStacks {
		label := labels[s]
		if i == m.stackCursor {
			b.WriteString(cursorOn)
			b.WriteString(selectedStyle.Render(label))
		} else {
			b.WriteString(cursorOff)
			b.WriteString(unselectedStyle.Render(label))
		}
		b.WriteString("\n")
	}
	b.WriteString(hintStyle.Render("  arrow keys to move, enter to select, esc to go back"))
	b.WriteString("\n")
	return b.String()
}

func (m Model) viewTools() string {
	var b strings.Builder
	b.WriteString(stepStyle.Render("? AI tools:"))
	b.WriteString("  ")
	b.WriteString(hintStyle.Render("(space to toggle, 'a' for all)"))
	b.WriteString("\n")
	for i, t := range AllTools {
		cursor := cursorOff
		if i == m.toolCursor {
			cursor = cursorOn
		}
		check := checkOff
		if m.toolChecked[i] {
			check = checkOn
		}
		label := t
		if i == 0 {
			label += " (always included)"
		}
		if i == m.toolCursor {
			b.WriteString(cursor + check + selectedStyle.Render(label))
		} else if m.toolChecked[i] {
			b.WriteString(cursor + check + checkedStyle.Render(label))
		} else {
			b.WriteString(cursor + check + unselectedStyle.Render(label))
		}
		b.WriteString("\n")
	}
	b.WriteString(hintStyle.Render("  enter to continue, esc to go back"))
	b.WriteString("\n")
	return b.String()
}

func (m Model) viewGit() string {
	var b strings.Builder
	b.WriteString(stepStyle.Render("? Initialize git?"))
	b.WriteString("\n")
	yes, no := "Yes", "No"
	if m.gitInit {
		b.WriteString(cursorOn + selectedStyle.Render(yes) + "\n")
		b.WriteString(cursorOff + unselectedStyle.Render(no) + "\n")
	} else {
		b.WriteString(cursorOff + unselectedStyle.Render(yes) + "\n")
		b.WriteString(cursorOn + selectedStyle.Render(no) + "\n")
	}
	b.WriteString(hintStyle.Render("  arrow keys to toggle, enter to confirm, esc to go back"))
	b.WriteString("\n")
	return b.String()
}

func (m Model) viewConfirm() string {
	var b strings.Builder
	b.WriteString(stepStyle.Render("  Confirm and create?"))
	b.WriteString("\n\n")

	b.WriteString(fmt.Sprintf("  %s %s\n", confirmKeyStyle.Render("Project:"), confirmValStyle.Render(m.nameInput)))
	b.WriteString(fmt.Sprintf("  %s %s\n", confirmKeyStyle.Render("Kit:    "), confirmValStyle.Render(m.selectedKit())))

	labels := map[string]string{"go": "Go", "rust": "Rust", "next": "Next.js", "bare": "Bare"}
	b.WriteString(fmt.Sprintf("  %s %s\n", confirmKeyStyle.Render("Stack:  "), confirmValStyle.Render(labels[AllStacks[m.stackCursor]])))

	var tools []string
	for i, checked := range m.toolChecked {
		if checked {
			tools = append(tools, AllTools[i])
		}
	}
	b.WriteString(fmt.Sprintf("  %s %s\n", confirmKeyStyle.Render("Tools:  "), confirmValStyle.Render(strings.Join(tools, ", "))))

	gitStr := "yes"
	if !m.gitInit {
		gitStr = "no"
	}
	b.WriteString(fmt.Sprintf("  %s %s\n", confirmKeyStyle.Render("Git:    "), confirmValStyle.Render(gitStr)))

	b.WriteString("\n")
	b.WriteString(hintStyle.Render("  enter/y to create, esc/n to go back"))
	b.WriteString("\n")
	return b.String()
}

// RunWizard launches the interactive TUI wizard and returns the result.
// projectName can be empty (wizard will prompt for it). kits should be the
// output of kit.List().
func RunWizard(projectName string, kits []string) (Result, error) {
	m := NewModel(projectName, kits)
	p := tea.NewProgram(m)
	finalModel, err := p.Run()
	if err != nil {
		return Result{}, fmt.Errorf("TUI error: %w", err)
	}
	final := finalModel.(Model)
	if final.Aborted() {
		return Result{}, fmt.Errorf("cancelled")
	}
	return final.GetResult(), nil
}
