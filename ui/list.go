package ui

import (
	"fmt"
	"strings"

	"todo-tui/models"
)

func RenderTodoList(todos []models.Todo, cursor int, mode models.VimMode, textCursor int) string {
	var sb strings.Builder

	if len(todos) == 0 {
		sb.WriteString(NormalStyle.Render("No todos yet. Press 'o' to add one."))
		return sb.String()
	}

	for i, todo := range todos {
		item := RenderTodoItem(todo, i == cursor, mode, textCursor)
		sb.WriteString(item)
		sb.WriteString("\n")
	}

	return sb.String()
}

func RenderTodoItem(todo models.Todo, isSelected bool, mode models.VimMode, textCursor int) string {
	var prefix string
	var text string

	if todo.Completed {
		prefix = "[✓] "
		text = CompletedStyle.Render(todo.Text)
	} else {
		prefix = "[ ] "
		text = todo.Text
	}

	if isSelected && mode == models.ModeInsert {
		beforeCursor := todo.Text[:textCursor]
		afterCursor := todo.Text[textCursor:]
		text = beforeCursor + CursorStyle.Render("|") + afterCursor
	}

	displayText := fmt.Sprintf("%s%s", prefix, text)

	if isSelected {
		return SelectedStyle.Render(displayText)
	}

	return NormalStyle.Render(displayText)
}

func RenderStatusLine(todos []models.Todo, cursor int, mode models.VimMode, statusMsg string) string {
	total := len(todos)
	completed := 0
	for _, todo := range todos {
		if todo.Completed {
			completed++
		}
	}

	modeText := ModeStyle.Render(fmt.Sprintf("[%s]", mode.String()))
	statusText := StatusStyle.Render(statusMsg)
	countText := fmt.Sprintf("Tasks: %d/%d completed", completed, total)
	cursorText := fmt.Sprintf("Cursor: %d", cursor)

	return fmt.Sprintf("%s  %s  %s  %s", modeText, cursorText, countText, statusText)
}

func RenderTitle() string {
	return TitleStyle.Render("📝 VIM Todo List")
}

func RenderHelp() string {
	content := `NORMAL MODE:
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
  ?             - Show/hide help`

	return HelpStyle.Render(content)
}

func RenderEditor(text string, cursor int) string {
	beforeCursor := text[:cursor]
	afterCursor := text[cursor:]
	return beforeCursor + CursorStyle.Render("|") + afterCursor
}
