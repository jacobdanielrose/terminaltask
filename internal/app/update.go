package app

import (
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/log"
	"github.com/jacobdanielrose/terminaltask/internal/task"
	"github.com/jacobdanielrose/terminaltask/internal/task/editmenu"
)

// Update implements the Bubble Tea Update method for the root
// application model. It delegates high-level messages first, then
// routes to the appropriate state-specific update function.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Global key handling (applies in all states).
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		if key.Matches(keyMsg, m.keymap.Quit) {
			return m, tea.Quit
		}
	}

	// High-level message routing.
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		return m.resizeWindow(msg)

	case editmenu.EscapeEditMsg:
		m.state = stateList
		return m, nil

	case task.EnterEditMsg:
		return m.enterEditMenu()

	case editmenu.SaveTaskMsg:
		return m.saveTask(msg)

	case task.ToggleDoneMsg:
		return m.toggleDone()

	case TasksSavedMsg:
		return m.taskSaved(msg)

	case TasksSaveErrorMsg:
		return m.taskSaveError(msg)

	case TasksLoadedMsg:
		m.allTasks = msg.Tasks
		return m.applyFilter()

	case TasksLoadErrorMsg:
		log.Error("Error loading tasks", "err", msg.Err, "store", m.service.Name())
		return m, nil

	case task.DeleteMsg:
		return m.deleteTask()

	case TaskDeletedMsg:
		return m.taskDeleted(msg)

	case TaskDeleteErrorMsg:
		return m.taskDeleteError(msg)
	}

	// Fallback to state-specific handling.
	switch m.state {
	case stateList:
		return m.stateListUpdate(msg)
	case stateEdit:
		return m.stateEditUpdate(msg)
	default:
		return m, nil
	}
}

func (m Model) resizeWindow(msg tea.WindowSizeMsg) (tea.Model, tea.Cmd) {
	h, v := m.styles.Frame.GetFrameSize()
	contentW, contentH := msg.Width-h, msg.Height-v
	m.list.SetSize(contentW, contentH)
	m.editmenu = m.editmenu.SetSize(contentW, contentH)
	return m, nil
}

func (m Model) enterEditMenu() (tea.Model, tea.Cmd) {
	item := m.list.SelectedItem()
	if item == nil {
		return m, nil
	}
	t := item.(task.Task)
	w, h := m.editmenu.Width(), m.editmenu.Height()
	m.editmenu = editmenu.NewWithSize(w, h, t)
	m.state = stateEdit
	return m, nil
}

// stateListUpdate handles messages that should be processed while the
// application is in the list state.
func (m Model) stateListUpdate(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.list.FilterState() == list.Filtering {
			break
		}
		if key.Matches(msg, m.keymap.NewItem) {
			newTask := task.New()
			w, h := m.editmenu.Width(), m.editmenu.Height()
			m.editmenu = editmenu.NewWithSize(w, h, newTask)
			m.state = stateEdit
		}
		if key.Matches(msg, m.keymap.HideCompleted) {
			m.hideCompleted = !m.hideCompleted
			return m.applyFilter()
		}
		if key.Matches(msg, m.keymap.FilterByTitle) {
			task.ActiveFilterField = task.FilterByTitle
			m.list.FilterInput.Prompt = "Filter (title): "
			if text := m.list.FilterInput.Value(); text != "" {
				m.list.SetFilterText(text)
			}
			cmd := m.list.NewStatusMessage("Filter set to title")
			return m, cmd
		}
		if key.Matches(msg, m.keymap.FilterByDesc) {
			task.ActiveFilterField = task.FilterByDescription
			m.list.FilterInput.Prompt = "Filter (desc): "
			if text := m.list.FilterInput.Value(); text != "" {
				m.list.SetFilterText(text)
			}
			cmd := m.list.NewStatusMessage("Filter set to description")
			return m, cmd
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

// stateEditUpdate handles messages that should be processed while the
// application is in the edit state.
func (m Model) stateEditUpdate(msg tea.Msg) (Model, tea.Cmd) {
	var cmd tea.Cmd
	m.editmenu, cmd = m.editmenu.Update(msg)
	return m, cmd
}
