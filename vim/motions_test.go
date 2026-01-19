package vim

import (
	"testing"
	"todo-tui/models"
)

func TestParseKey(t *testing.T) {
	tests := []struct {
		name      string
		key       string
		mode      models.VimMode
		wantCmd   VimCommand
		wantCount int
	}{
		{"Normal mode j", "j", models.ModeNormal, CmdMoveDown, 1},
		{"Normal mode k", "k", models.ModeNormal, CmdMoveUp, 1},
		{"Normal mode h", "h", models.ModeNormal, CmdMoveLeft, 1},
		{"Normal mode l", "l", models.ModeNormal, CmdMoveRight, 1},
		{"Normal mode i", "i", models.ModeNormal, CmdEnterInsert, 1},
		{"Normal mode x", "x", models.ModeNormal, CmdDeleteChar, 1},
		{"Normal mode 0", "0", models.ModeNormal, CmdMoveToLineStart, 1},
		{"Normal mode $", "$", models.ModeNormal, CmdMoveToLineEnd, 1},
		{"Insert mode esc", "esc", models.ModeInsert, CmdExitInsert, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pendingCount = 0
			cmd, count := ParseKey(tt.key, tt.mode)
			if cmd != tt.wantCmd {
				t.Errorf("ParseKey() command = %v, want %v", cmd, tt.wantCmd)
			}
			if count != tt.wantCount {
				t.Errorf("ParseKey() count = %v, want %v", count, tt.wantCount)
			}
		})
	}
}

func TestCountParsing(t *testing.T) {
	pendingCount = 0

	ParseKey("3", models.ModeNormal)
	if pendingCount != 3 {
		t.Errorf("Expected pending count 3, got %d", pendingCount)
	}
}

func TestHandleCommand(t *testing.T) {
	tests := []struct {
		name     string
		initial  models.AppState
		cmd      VimCommand
		count    int
		modifier func(models.AppState) models.AppState
	}{
		{
			name: "Move down",
			initial: models.AppState{
				Todos: []models.Todo{
					{ID: "1", Text: "Task 1"},
					{ID: "2", Text: "Task 2"},
				},
				Cursor: 0,
			},
			cmd:   CmdMoveDown,
			count: 1,
			modifier: func(m models.AppState) models.AppState {
				if m.Cursor != 1 {
					m.Cursor = 1
				}
				return m
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := HandleCommand(tt.initial, tt.cmd, tt.count)
			expected := tt.modifier(tt.initial)
			if result.Cursor != expected.Cursor {
				t.Errorf("HandleCommand() cursor = %v, want %v", result.Cursor, expected.Cursor)
			}
		})
	}
}

func TestHandleInsertMode(t *testing.T) {
	tests := []struct {
		name     string
		initial  models.AppState
		key      string
		expected string
	}{
		{
			name: "Add character",
			initial: models.AppState{
				Todos: []models.Todo{
					{ID: "1", Text: "Hello"},
				},
				Cursor:     0,
				TextCursor: 5,
			},
			key:      "!",
			expected: "Hello!",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := HandleInsertMode(tt.initial, tt.key)
			if len(result.Todos) > 0 && result.Todos[0].Text != tt.expected {
				t.Errorf("HandleInsertMode() text = %v, want %v", result.Todos[0].Text, tt.expected)
			}
		})
	}
}
