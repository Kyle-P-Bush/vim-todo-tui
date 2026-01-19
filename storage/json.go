package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"todo-tui/models"
)

const configFileName = ".todo-tui.json"

type Storage struct{}

func New() *Storage {
	return &Storage{}
}

func (s *Storage) getConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(home, configFileName), nil
}

func (s *Storage) Load() ([]models.Todo, error) {
	path, err := s.getConfigPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []models.Todo{}, nil
		}
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var todos []models.Todo
	if err := json.Unmarshal(data, &todos); err != nil {
		return nil, fmt.Errorf("failed to unmarshal todos: %w", err)
	}

	return todos, nil
}

func (s *Storage) Save(todos []models.Todo) error {
	path, err := s.getConfigPath()
	if err != nil {
		return err
	}

	tmpPath := path + ".tmp"

	data, err := json.MarshalIndent(todos, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal todos: %w", err)
	}

	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write temp file: %w", err)
	}

	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("failed to rename temp file: %w", err)
	}

	return nil
}

func CreateTodo(text string) models.Todo {
	now := time.Now()
	return models.Todo{
		ID:        fmt.Sprintf("%d", now.UnixNano()),
		Text:      text,
		Completed: false,
		CreatedAt: now,
		UpdatedAt: now,
	}
}
