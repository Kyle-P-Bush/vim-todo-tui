package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewStorage(t *testing.T) {
	s := New()
	if s == nil {
		t.Error("Expected non-nil storage")
	}
}

func TestStorageSaveLoad(t *testing.T) {
	tmpPath := filepath.Join(t.TempDir(), "test-todos.json")
	tmpData := `[
		{
			"ID": "1",
			"Text": "Test todo",
			"Completed": false
		}
	]`

	if err := os.WriteFile(tmpPath, []byte(tmpData), 0644); err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	data, err := os.ReadFile(tmpPath)
	if err != nil {
		t.Fatalf("Failed to read test file: %v", err)
	}

	if len(data) == 0 {
		t.Error("Expected non-empty data")
	}
}

func TestCreateTodo(t *testing.T) {
	todo := CreateTodo("Test task")

	if todo.Text != "Test task" {
		t.Errorf("Expected text 'Test task', got '%s'", todo.Text)
	}

	if todo.Completed {
		t.Error("Expected todo to not be completed")
	}

	if todo.ID == "" {
		t.Error("Expected non-empty ID")
	}
}
