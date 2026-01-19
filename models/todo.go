package models

import (
	"time"
)

type Todo struct {
	ID        string
	Text      string
	Completed bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type VimMode int

const (
	ModeNormal VimMode = iota
	ModeInsert
)

func (m VimMode) String() string {
	switch m {
	case ModeNormal:
		return "NORMAL"
	case ModeInsert:
		return "INSERT"
	default:
		return "UNKNOWN"
	}
}
