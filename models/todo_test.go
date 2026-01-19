package models

import (
	"testing"
	"time"
)

func TestVimModeString(t *testing.T) {
	tests := []struct {
		name     string
		mode     VimMode
		expected string
	}{
		{"Normal Mode", ModeNormal, "NORMAL"},
		{"Insert Mode", ModeInsert, "INSERT"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.mode.String(); got != tt.expected {
				t.Errorf("VimMode.String() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestAppState(t *testing.T) {
	state := AppState{
		Todos: []Todo{
			{
				ID:        "1",
				Text:      "Test todo",
				Completed: false,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
		},
		Cursor:      0,
		VimMode:     ModeNormal,
		TextCursor:  0,
		HelpVisible: false,
	}

	if state.Cursor != 0 {
		t.Errorf("Expected cursor to be 0, got %d", state.Cursor)
	}

	if len(state.Todos) != 1 {
		t.Errorf("Expected 1 todo, got %d", len(state.Todos))
	}
}
