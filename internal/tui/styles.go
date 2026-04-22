package tui

import "charm.land/lipgloss/v2"

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Padding(0, 1)
	labelStyle = lipgloss.NewStyle().Bold(true)
	hintStyle  = lipgloss.NewStyle().Faint(true)
	okStyle    = lipgloss.NewStyle().Bold(true)
	errStyle   = lipgloss.NewStyle().Bold(true)
	boxStyle   = lipgloss.NewStyle().Padding(1, 2)
)
