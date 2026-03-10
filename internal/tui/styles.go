package tui

import "github.com/charmbracelet/lipgloss"

var (
	// titleStyle is used for the wizard title header.
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("39")).
			MarginBottom(1)

	// stepStyle highlights the current step label.
	stepStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("213"))

	// selectedStyle highlights the currently focused option.
	selectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("39")).
			Bold(true)

	// unselectedStyle is for non-focused options.
	unselectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("247"))

	// checkedStyle is for multi-select items that are checked.
	checkedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("40"))

	// confirmKeyStyle highlights keys in the confirmation summary.
	confirmKeyStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("247"))

	// confirmValStyle highlights values in the confirmation summary.
	confirmValStyle = lipgloss.NewStyle().
			Bold(true)

	// errorStyle is for error messages.
	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)

	// hintStyle is for hint/help text.
	hintStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Italic(true)

	// cursor symbols.
	cursorOn  = selectedStyle.Render("> ")
	cursorOff = "  "

	// check symbols for multi-select.
	checkOn  = checkedStyle.Render("[x] ")
	checkOff = "[ ] "
)
