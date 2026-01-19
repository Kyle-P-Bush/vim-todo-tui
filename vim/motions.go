package vim

import (
	"unicode"

	"todo-tui/models"
	"todo-tui/storage"
)

var pendingCount int

func ParseKey(msg string, mode models.VimMode) (VimCommand, int) {
	if pendingCount > 0 {
		c := pendingCount
		pendingCount = 0
		return CmdNone, c
	}

	if msg == ":" {
		return CmdNone, 1
	}

	switch mode {
	case models.ModeNormal:
		if msg == "0" {
			return CmdMoveToLineStart, 1
		}

		if msg >= "1" && msg <= "9" {
			pendingCount = pendingCount*10 + int(msg[0]-'0')
			return CmdNone, 1
		}
		if msg == "0" {
			return CmdMoveToLineStart, 1
		}

		if msg >= "1" && msg <= "9" {
			pendingCount = pendingCount*10 + int(msg[0]-'0')
			return CmdNone, 1
		}
		switch msg {
		case "j", "down":
			return CmdMoveDown, 1
		case "k", "up":
			return CmdMoveUp, 1
		case "h", "left":
			return CmdMoveLeft, 1
		case "l", "right":
			return CmdMoveRight, 1
		case "i":
			return CmdEnterInsert, 1
		case "a":
			return CmdAppend, 1
		case "A":
			return CmdAppendEnd, 1
		case "x":
			return CmdDeleteChar, 1
		case "d":
			return CmdDeleteLine, 1
		case "dd":
			return CmdDeleteLine, 1
		case "y":
			return CmdYank, 1
		case "yy":
			return CmdYank, 1
		case "p":
			return CmdPaste, 1
		case "enter", " ":
			return CmdToggleComplete, 1
		case "o":
			return CmdAddBelow, 1
		case "O":
			return CmdAddAbove, 1
		case "0":
			return CmdMoveToLineStart, 1
		case "$":
			return CmdMoveToLineEnd, 1
		case "b":
			return CmdMoveWordStart, 1
		case "e":
			return CmdMoveWordEnd, 1
		case "G":
			return CmdGoToLast, 1
		}
	case models.ModeInsert:
		switch msg {
		case "esc":
			return CmdExitInsert, 1
		}
	}

	return CmdNone, 1
}

func HandleCommand(m models.AppState, cmd VimCommand, count int) models.AppState {
	for i := 0; i < count; i++ {
		switch cmd {
		case CmdMoveUp:
			m = moveUp(m)
		case CmdMoveDown:
			m = moveDown(m)
		case CmdMoveLeft:
			m = moveLeft(m)
		case CmdMoveRight:
			m = moveRight(m)
		case CmdMoveToLineStart:
			m = moveToLineStart(m)
		case CmdMoveToLineEnd:
			m = moveToLineEnd(m)
		case CmdMoveWordStart:
			m = moveToWordStart(m)
		case CmdMoveWordEnd:
			m = moveToWordEnd(m)
		case CmdGoToFirst:
			m.Cursor = 0
		case CmdGoToLast:
			if len(m.Todos) > 0 {
				m.Cursor = len(m.Todos) - 1
			}
		}
	}

	switch cmd {
	case CmdDeleteChar:
		m = deleteChar(m)
	case CmdDeleteLine:
		m = deleteLine(m)
	case CmdDeleteWord:
		m = deleteWord(m)
	case CmdYank:
		if len(m.Todos) > m.Cursor {
			m.YankBuffer = m.Todos[m.Cursor].Text
			m.StatusMsg = "Yanked: " + m.Todos[m.Cursor].Text
		}
	case CmdPaste:
		m = paste(m)
	case CmdToggleComplete:
		m = toggleComplete(m)
	case CmdAddAbove:
		m = addTodo(m, true)
		m.VimMode = models.ModeInsert
	case CmdAddBelow:
		m = addTodo(m, false)
		m.VimMode = models.ModeInsert
	case CmdEnterInsert:
		m.VimMode = models.ModeInsert
	case CmdAppend:
		m.VimMode = models.ModeInsert
		m.TextCursor = min(m.TextCursor+1, len(getCurrentText(m)))
	case CmdAppendEnd:
		m.VimMode = models.ModeInsert
		if len(m.Todos) > m.Cursor {
			m.TextCursor = len(m.Todos[m.Cursor].Text)
		}
	}

	return m
}

func moveUp(m models.AppState) models.AppState {
	if m.Cursor > 0 {
		m.Cursor--
		m.TextCursor = 0
	}
	return m
}

func moveDown(m models.AppState) models.AppState {
	if m.Cursor < len(m.Todos)-1 {
		m.Cursor++
		m.TextCursor = 0
	}
	return m
}

func moveLeft(m models.AppState) models.AppState {
	if m.TextCursor > 0 {
		m.TextCursor--
	}
	return m
}

func moveRight(m models.AppState) models.AppState {
	text := getCurrentText(m)
	if m.TextCursor < len(text) {
		m.TextCursor++
	}
	return m
}

func moveToLineStart(m models.AppState) models.AppState {
	m.TextCursor = 0
	return m
}

func moveToLineEnd(m models.AppState) models.AppState {
	text := getCurrentText(m)
	m.TextCursor = len(text)
	return m
}

func moveToWordStart(m models.AppState) models.AppState {
	text := getCurrentText(m)
	m.TextCursor = findWordStart(text, m.TextCursor)
	return m
}

func moveToWordEnd(m models.AppState) models.AppState {
	text := getCurrentText(m)
	m.TextCursor = findWordEnd(text, m.TextCursor)
	return m
}

func deleteChar(m models.AppState) models.AppState {
	if len(m.Todos) > m.Cursor {
		text := m.Todos[m.Cursor].Text
		if m.TextCursor < len(text) {
			m.Todos[m.Cursor].Text = text[:m.TextCursor] + text[m.TextCursor+1:]
		} else if m.TextCursor > 0 {
			m.Todos[m.Cursor].Text = text[:m.TextCursor-1]
			m.TextCursor--
		}
	}
	return m
}

func deleteLine(m models.AppState) models.AppState {
	if len(m.Todos) > 0 {
		m.Todos = append(m.Todos[:m.Cursor], m.Todos[m.Cursor+1:]...)
		if m.Cursor >= len(m.Todos) && len(m.Todos) > 0 {
			m.Cursor = len(m.Todos) - 1
		}
		m.TextCursor = 0
		m.StatusMsg = "Task deleted"
	}
	return m
}

func deleteWord(m models.AppState) models.AppState {
	if len(m.Todos) > m.Cursor {
		text := m.Todos[m.Cursor].Text
		endPos := findWordEnd(text, m.TextCursor)
		m.Todos[m.Cursor].Text = text[:m.TextCursor] + text[endPos:]
	}
	return m
}

func paste(m models.AppState) models.AppState {
	if m.YankBuffer != "" {
		newTodo := storage.CreateTodo(m.YankBuffer)
		if len(m.Todos) > m.Cursor {
			m.Todos = append(m.Todos[:m.Cursor+1], append([]models.Todo{newTodo}, m.Todos[m.Cursor+1:]...)...)
			m.Cursor++
			m.TextCursor = 0
			m.StatusMsg = "Pasted: " + m.YankBuffer
		} else if len(m.Todos) == 0 {
			m.Todos = append(m.Todos, newTodo)
			m.StatusMsg = "Pasted: " + m.YankBuffer
		}
	}
	return m
}

func toggleComplete(m models.AppState) models.AppState {
	if len(m.Todos) > m.Cursor {
		m.Todos[m.Cursor].Completed = !m.Todos[m.Cursor].Completed
		if m.Todos[m.Cursor].Completed {
			m.StatusMsg = "Task completed!"
		} else {
			m.StatusMsg = "Task uncompleted"
		}
	}
	return m
}

func addTodo(m models.AppState, above bool) models.AppState {
	newTodo := storage.CreateTodo("")
	if len(m.Todos) == 0 {
		m.Todos = append(m.Todos, newTodo)
	} else {
		if above {
			m.Todos = append([]models.Todo{newTodo}, m.Todos...)
		} else {
			m.Todos = append(m.Todos, newTodo)
			m.Cursor++
		}
	}
	m.TextCursor = 0
	m.StatusMsg = "New task added"
	return m
}

func getCurrentText(m models.AppState) string {
	if len(m.Todos) > m.Cursor {
		return m.Todos[m.Cursor].Text
	}
	return ""
}

func findWordStart(text string, pos int) int {
	if pos == 0 {
		return 0
	}

	pos = min(pos, len(text)-1)

	for pos >= 0 {
		if unicode.IsSpace(rune(text[pos])) {
			pos++
			break
		}
		pos--
	}

	for pos > 0 && unicode.IsSpace(rune(text[pos])) {
		pos--
	}

	for pos > 0 && !unicode.IsSpace(rune(text[pos-1])) {
		pos--
	}

	return max(0, pos)
}

func findWordEnd(text string, pos int) int {
	if pos >= len(text) {
		return len(text)
	}

	pos = min(pos, len(text)-1)

	for pos < len(text) && unicode.IsSpace(rune(text[pos])) {
		pos++
	}

	for pos < len(text) && !unicode.IsSpace(rune(text[pos])) {
		pos++
	}

	return min(pos, len(text))
}

func HandleInsertMode(m models.AppState, msg string) models.AppState {
	if len(m.Todos) > m.Cursor {
		text := m.Todos[m.Cursor].Text

		switch msg {
		case "backspace":
			if m.TextCursor > 0 {
				m.Todos[m.Cursor].Text = text[:m.TextCursor-1] + text[m.TextCursor:]
				m.TextCursor--
			}
		case "ctrl+h":
			if m.TextCursor > 0 {
				m.Todos[m.Cursor].Text = text[:m.TextCursor-1] + text[m.TextCursor:]
				m.TextCursor--
			}
		case "ctrl+d":
			if m.TextCursor < len(text) {
				m.Todos[m.Cursor].Text = text[:m.TextCursor] + text[m.TextCursor+1:]
			}
		default:
			if len(msg) == 1 {
				m.Todos[m.Cursor].Text = text[:m.TextCursor] + msg + text[m.TextCursor:]
				m.TextCursor++
			}
		}
	}

	return m
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
