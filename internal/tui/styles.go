package tui

import (
	"github.com/charmbracelet/lipgloss"
)

// Styles holds all the styles for the TUI
type Styles struct {
	Header    lipgloss.Style
	Session   lipgloss.Style
	Window    lipgloss.Style
	Pane      lipgloss.Style
	Selected  lipgloss.Style
	Active    lipgloss.Style
	Help      lipgloss.Style
	HelpKey   lipgloss.Style
	HelpDesc  lipgloss.Style
	TreeLine  lipgloss.Style
	Dim       lipgloss.Style
	Preview   lipgloss.Style // Pane preview content
	Status    lipgloss.Style // Status line (pane title)
	Separator lipgloss.Style // Separator line
}

// DefaultStyles returns the default styles
func DefaultStyles() Styles {
	return Styles{
		Header: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("39")).
			Padding(0, 1),

		Session: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("212")),

		Window: lipgloss.NewStyle().
			Foreground(lipgloss.Color("86")),

		Pane: lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")),

		Selected: lipgloss.NewStyle().
			Background(lipgloss.Color("62")).
			Foreground(lipgloss.Color("230")).
			Bold(true),

		Active: lipgloss.NewStyle().
			Foreground(lipgloss.Color("46")),

		Help: lipgloss.NewStyle().
			Faint(true),

		HelpKey: lipgloss.NewStyle().
			Foreground(lipgloss.Color("39")).
			Bold(true),

		HelpDesc: lipgloss.NewStyle().
			Foreground(lipgloss.Color("245")),

		TreeLine: lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")),

		Dim: lipgloss.NewStyle().
			Foreground(lipgloss.Color("245")),

		Preview: lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")), // Bright white for readability

		Status: lipgloss.NewStyle().
			Foreground(lipgloss.Color("214")). // Orange for status/title
			Bold(true),

		Separator: lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")),
	}
}
