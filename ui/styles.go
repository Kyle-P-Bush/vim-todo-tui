package ui

import "github.com/charmbracelet/lipgloss"

var (
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 2).
			MarginBottom(1).
			Width(80)

	NormalStyle = lipgloss.NewStyle().
			Padding(0, 2).
			MaxWidth(78)

	SelectedStyle = lipgloss.NewStyle().
			Padding(0, 2).
			MaxWidth(78).
			Background(lipgloss.Color("#44475A")).
			Foreground(lipgloss.Color("#F8F8F2"))

	CompletedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6272A4")).
			Strikethrough(true)

	CursorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF79C6"))

	ModeStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#50FA7B")).
			MarginRight(2)

	StatusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#8BE9FD")).
			MarginRight(2)

	HelpStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("#282A36")).
			Foreground(lipgloss.Color("#F8F8F2")).
			Padding(1, 2).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#6272A4"))

	BorderStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6272A4"))

	HeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#BD93F9")).
			Underline(true)

	KeyStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFB86C")).
			Bold(true)
)
