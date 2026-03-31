package tui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	accentColor  = lipgloss.Color("33")  // Blue
	successColor = lipgloss.Color("34")  // Green
	errorColor   = lipgloss.Color("196") // Red
	warnColor    = lipgloss.Color("214") // Orange
	dimColor     = lipgloss.Color("243") // Gray
	addColor     = lipgloss.Color("34")  // Green for diff adds
	removeColor  = lipgloss.Color("196") // Red for diff removes

	// Styles
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(accentColor)

	userStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("213")) // Pink

	assistantStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(successColor)

	toolStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(warnColor)

	errorStyle = lipgloss.NewStyle().
			Foreground(errorColor)

	dimStyle = lipgloss.NewStyle().
			Foreground(dimColor)

	promptStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(accentColor)

	statusBarStyle = lipgloss.NewStyle().
			Foreground(dimColor).
			Background(lipgloss.Color("236")).
			Padding(0, 1)

	diffAddStyle = lipgloss.NewStyle().
			Foreground(addColor)

	diffRemoveStyle = lipgloss.NewStyle().
			Foreground(removeColor)

	approvalBoxStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(warnColor).
				Padding(1, 2)
)
