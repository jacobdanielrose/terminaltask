package app

import (
	"github.com/charmbracelet/bubbles/key"
)

// listKeyMap defines key bindings for interacting with the task list.
type listKeyMap struct {
	NewItem       key.Binding
	HideCompleted key.Binding
	Quit          key.Binding
	FilterByTitle key.Binding
	FilterByDesc  key.Binding
}

// NewListKeyMap constructs the default key bindings for the list view.
func NewListKeyMap() *listKeyMap {
	return &listKeyMap{
		NewItem: key.NewBinding(
			key.WithKeys("n"),
			key.WithHelp("n", "new item"),
		),
		HideCompleted: key.NewBinding(
			key.WithKeys("t"),
			key.WithHelp("t", "hide (show) completed tasks"),
		),
		FilterByTitle: key.NewBinding(
			key.WithKeys("o"),
			key.WithHelp("o", "filter by title"),
		),
		FilterByDesc: key.NewBinding(
			key.WithKeys("p"),
			key.WithHelp("p", "filter by description"),
		),
		Quit: key.NewBinding(
			key.WithKeys("ctrl+c"),
			key.WithHelp("ctrl+c", "quit"),
		),
	}
}
