package models

import (
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
)

type AppState struct {
	Todos        []Todo
	Cursor       int
	Editing      bool
	VimMode      VimMode
	TextCursor   int
	HelpVisible  bool
	YankBuffer   string
	Search       string
	Spinner      spinner.Model
	StatusMsg    string
	Width        int
	Height       int
	PendingCount int
}

func (m AppState) Init() tea.Cmd {
	return nil
}

func (m AppState) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, nil
}

func (m AppState) View() string {
	return ""
}
