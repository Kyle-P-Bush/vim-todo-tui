package main

import (
	"fmt"
	"log"
	"os"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"todo-tui/models"
	"todo-tui/storage"
	"todo-tui/ui"
	"todo-tui/vim"
)

type model struct {
	todos       []models.Todo
	cursor      int
	editing     bool
	vimMode     models.VimMode
	textCursor  int
	helpVisible bool
	yankBuffer  string
	search      string
	spinner     spinner.Model
	statusMsg   string
	width       int
	height      int
	store       *storage.Storage
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKeyMsg(msg)
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	}

	return m, nil
}

func (m model) handleKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	keyStr := msg.String()

	if keyStr == "q" {
		return m, tea.Quit
	}

	if keyStr == "?" {
		m.helpVisible = !m.helpVisible
		m.statusMsg = ""
		return m, nil
	}

	if m.helpVisible {
		return m, nil
	}

	if m.vimMode == models.ModeNormal {
		cmd, count := vim.ParseKey(keyStr, m.vimMode)

		if cmd == vim.CmdDeleteLine {
			count = 1
		}

		if cmd != vim.CmdNone {
			appState := models.AppState{
				Todos:      m.todos,
				Cursor:     m.cursor,
				VimMode:    m.vimMode,
				TextCursor: m.textCursor,
				YankBuffer: m.yankBuffer,
				StatusMsg:  m.statusMsg,
			}

			appState = vim.HandleCommand(appState, cmd, count)

			if cmd == vim.CmdEnterInsert || cmd == vim.CmdAppend || cmd == vim.CmdAppendEnd {
				if cmd == vim.CmdAddAbove || cmd == vim.CmdAddBelow {
					appState = vim.HandleCommand(appState, cmd, 1)
				}
				appState.VimMode = models.ModeInsert
				if cmd == vim.CmdAppend {
					appState.TextCursor = min(appState.TextCursor+1, len(getCurrentText(appState)))
				} else if cmd == vim.CmdAppendEnd {
					if len(appState.Todos) > appState.Cursor {
						appState.TextCursor = len(appState.Todos[appState.Cursor].Text)
					}
				}
			}

			m.todos = appState.Todos
			m.cursor = appState.Cursor
			m.vimMode = appState.VimMode
			m.textCursor = appState.TextCursor
			m.yankBuffer = appState.YankBuffer
			m.statusMsg = appState.StatusMsg

			m.store.Save(m.todos)
		}
	} else if m.vimMode == models.ModeInsert {
		if keyStr == "esc" {
			m.vimMode = models.ModeNormal
			m.textCursor = 0
		} else {
			appState := models.AppState{
				Todos:      m.todos,
				Cursor:     m.cursor,
				VimMode:    m.vimMode,
				TextCursor: m.textCursor,
			}

			appState = vim.HandleInsertMode(appState, keyStr)

			m.todos = appState.Todos
			m.textCursor = appState.TextCursor

			m.store.Save(m.todos)
		}
	}

	return m, nil
}

func (m model) View() string {
	var s string

	s += ui.RenderTitle() + "\n\n"

	if m.helpVisible {
		s += ui.RenderHelp()
		return s
	}

	s += ui.RenderTodoList(m.todos, m.cursor, m.vimMode, m.textCursor)
	s += "\n\n"
	s += ui.RenderStatusLine(m.todos, m.cursor, m.vimMode, m.statusMsg)

	return s
}

func main() {
	store := storage.New()
	todos, err := store.Load()
	if err != nil {
		log.Printf("Error loading todos: %v", err)
		todos = []models.Todo{}
	}

	initialModel := model{
		todos:       todos,
		cursor:      0,
		editing:     false,
		vimMode:     models.ModeNormal,
		textCursor:  0,
		helpVisible: false,
		yankBuffer:  "",
		spinner:     spinner.New(),
		statusMsg:   "Press ? for help",
		store:       store,
	}

	p := tea.NewProgram(initialModel, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}

func getCurrentText(m models.AppState) string {
	if len(m.Todos) > m.Cursor {
		return m.Todos[m.Cursor].Text
	}
	return ""
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
