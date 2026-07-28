// Package app contains the primary Bubble Tea application model for
// terminaltask. It wires together the list view, edit menu, storage
// service, and configuration to provide the main interactive program.
package app

import (
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/jacobdanielrose/terminaltask/internal/config"
	taskservice "github.com/jacobdanielrose/terminaltask/internal/service"
	task "github.com/jacobdanielrose/terminaltask/internal/task"
	"github.com/jacobdanielrose/terminaltask/internal/task/editmenu"
)

type state int

const (
	stateList state = iota
	stateEdit
)

const (
	listModelTitle = "Terminal Task"
)

// Model is the root Bubble Tea Model for terminaltask. It coordinates
// the task list, edit menu, current application state, styles, and
// backing task service.
type Model struct {
	// list is the main task list view.
	list list.Model

	// editmenu is the sub-model responsible for editing/creating tasks.
	editmenu editmenu.Model

	// state tracks whether the user is interacting with the list or
	// the edit menu.
	state state

	// keymap holds global key bindings for list-level interactions.
	keymap *listKeyMap

	// styles contains all top-level styling information for the app.
	styles AppStyles

	// service abstracts persistence and higher-level task operations.
	service taskservice.Service

	// allTasks is the full task list (source of truth for saves).
	// The list.Items() may show a filtered subset.
	allTasks []task.Task

	// hideCompleted controls whether completed tasks are hidden.
	hideCompleted bool
}

// NewModel constructs a new application model wired with the provided
// configuration and task service. It initializes the list and edit
// menu sub-models and returns a Bubble Tea model ready for use in a
// tea.Program.
func NewModel(cfg config.Config, service taskservice.Service) tea.Model {
	appStyles := DefaultAppStyles()

	delegate := task.NewTaskDelegate()
	listModel := list.New(nil, delegate, 0, 0)
	editmenuModel := editmenu.NewWithStyles(task.Task{}, appStyles.EditMenu, appStyles.EditMenu)

	listModel = configureListModel(listModel, appStyles.List)

	m := Model{
		list:     listModel,
		editmenu: editmenuModel,
		state:    stateList,
		keymap:   NewListKeyMap(),
		styles:   appStyles,
		service:  service,
	}

	// Wire custom key bindings into the list's full help view.
	m.list.AdditionalFullHelpKeys = func() []key.Binding {
		return []key.Binding{
			m.keymap.NewItem,
			m.keymap.HideCompleted,
			m.keymap.FilterByTitle,
			m.keymap.FilterByDesc,
		}
	}

	return m
}

// configureListModel applies application-specific configuration and
// styling to the given list model
func configureListModel(listModel list.Model, styles ListStyles) list.Model {
	listModel.Title = listModelTitle
	listModel.Styles.Title = styles.Title
	listModel.SetShowStatusBar(true)
	listModel.SetStatusBarItemName("task", "tasks")
	listModel.StatusMessageLifetime = 1 * time.Second
	listModel.FilterInput.Prompt = "Filter (title): "
	return listModel
}

// taskToItem converts a Task into a list.Item.
func taskToItem(t task.Task) list.Item {
	return t
}

// tasksToItems converts a slice of Task values into a slice of
// list.Item so they can be displayed by the list component. It always
// returns a non-nil slice.
func tasksToItems(tasks []task.Task) []list.Item {
	if tasks == nil {
		return []list.Item{}
	}
	items := make([]list.Item, len(tasks))
	for i, t := range tasks {
		items[i] = taskToItem(t)
	}
	return items
}

// itemToTask converts a list.Item back into a Task.
func itemToTask(i list.Item) task.Task {
	return i.(task.Task)
}

// itemsToTasks converts a slice of list.Item values back into a slice
// of Task. It always returns a non-nil slice.
func itemsToTasks(items []list.Item) []task.Task {
	if items == nil {
		return []task.Task{}
	}
	tasks := make([]task.Task, len(items))
	for i, item := range items {
		tasks[i] = itemToTask(item)
	}
	return tasks
}

// applyFilter rebuilds the list's master items from allTasks, filtering out
// completed tasks when hideCompleted is true.
func (m Model) applyFilter() (Model, tea.Cmd) {
	if m.hideCompleted {
		filtered := make([]task.Task, 0, len(m.allTasks))
		for _, t := range m.allTasks {
			if !t.Done {
				filtered = append(filtered, t)
			}
		}
		m.list.SetStatusBarItemName("task (uncompleted)", "tasks (uncompleted)")
		cmd := m.list.SetItems(tasksToItems(filtered))
		return m, cmd
	}
	m.list.SetStatusBarItemName("task", "tasks")
	cmd := m.list.SetItems(tasksToItems(m.allTasks))
	return m, cmd
}
