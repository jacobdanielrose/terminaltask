package editmenu

import (
	"github.com/charmbracelet/bubbles/key"
	datepicker "github.com/ethanefung/bubble-datepicker"
)

// EditTaskKeyMap holds key bindings used within the edit menu for
// saving fields, exiting, toggling help, and saving the task.
type EditTaskKeyMap struct {
	SaveField      key.Binding
	EscapeEditMode key.Binding
	SaveTask       key.Binding
	Help           key.Binding
	Quit           key.Binding

	DateUp        key.Binding
	DateDown      key.Binding
	DateNext      key.Binding
	DatePrevious  key.Binding
	DateFocusNext key.Binding
	DateFocusPrev key.Binding
}

// newEditTaskKeyMap constructs the default key bindings for the
// edit menu.
func newEditTaskKeyMap() *EditTaskKeyMap {
	dpk := datepicker.DefaultKeyMap()
	return &EditTaskKeyMap{
		SaveField: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "next field"),
		),
		EscapeEditMode: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "exit edit mode"),
		),
		SaveTask: key.NewBinding(
			key.WithKeys("ctrl+s"),
			key.WithHelp("ctrl+s", "save task"),
		),
		Help: key.NewBinding(
			key.WithKeys("ctrl+o"),
			key.WithHelp("ctrl+o", "help"),
		),
		DateUp:        dpk.Up,
		DateDown:      dpk.Down,
		DateNext:      dpk.Right,
		DatePrevious:  dpk.Left,
		DateFocusNext: dpk.FocusNext,
		DateFocusPrev: dpk.FocusPrev,
	}
}

// ShortHelp implements the help.KeyMap interface for condensed help.
func (e EditTaskKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{
		e.SaveField,
		e.EscapeEditMode,
		e.SaveTask,
		e.Help,
	}
}

// FullHelp implements the help.KeyMap interface for full help view.
func (e EditTaskKeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{
			e.SaveField,
			e.EscapeEditMode,
			e.SaveTask,
			e.Help,
			e.Quit,
		},
		{
			e.DateUp,
			e.DateDown,
			e.DateNext,
			e.DatePrevious,
		},
	}
}