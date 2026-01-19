package main

import "github.com/charmbracelet/lipgloss"

var HelpContent = `
NORMAL MODE:
  j/k           - Move down/up
  h/l           - Move cursor left/right
  i             - Enter insert mode
  a             - Append after cursor
  A             - Append to end of line
  x             - Delete character
  dd            - Delete task
  yy            - Yank (copy) task
  p             - Paste task
  Enter         - Toggle completion
  o             - Add task below
  O             - Add task above
  0/$           - Move to start/end of line
  b/e           - Move by word
  dw            - Delete word
  gg/G          - Jump to first/last task
  
INSERT MODE:
  Esc           - Return to normal mode
  Backspace     - Delete character
  
GLOBAL:
  q             - Quit
  ?             - Show/hide help
`

func RenderHelp() string {
	helpStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("#282A36")).
		Foreground(lipgloss.Color("#F8F8F2")).
		Padding(1, 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#6272A4"))

	return helpStyle.Render(HelpContent)
}
