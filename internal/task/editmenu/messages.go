// Package editmenu provides a Bubble Tea sub-model for creating and
// editing tasks, including a form, validation, and contextual help.
package editmenu

import (
	"time"

	"github.com/google/uuid"
)

// EscapeEditMsg signals that the user wants to exit the edit menu
// without saving the current changes.
type EscapeEditMsg struct{}

// SaveTaskMsg carries the data needed to save a task from the edit
// menu back to the main application.
type SaveTaskMsg struct {
	TaskID uuid.UUID
	Title  string
	Desc   string
	Date   time.Time
	Done   bool
	IsNew  bool
}

// ErrorMsg is a generic error message produced by the edit menu.
type ErrorMsg struct {
	ErrorStr string
}

type clearStatusMsg struct{}