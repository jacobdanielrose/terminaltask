package app

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/log"
	"github.com/jacobdanielrose/terminaltask/internal/task"
	"github.com/jacobdanielrose/terminaltask/internal/task/editmenu"
)

// Status message constants.
const (
	statusMsgSaveError     = "Error saving!"
	statusMsgDeleteError   = "Error deleting task!"
	statusMsgEditedTask    = "Edited: \"%s\""
	statusMsgDeletedTask   = "Deleted: \"%s\""
	statusMsgCompletedTask = "Completed: \"%s\""
	statusMsgCreatedTask   = "Created new task: \"%s\""
)

// Init implements tea.Model and triggers loading tasks from the service.
func (m Model) Init() tea.Cmd {
	return m.loadTasksCmd()
}

// renderSuccessStatus formats a success message using the success style.
func (m Model) renderSuccessStatus(msg string) string {
	return m.styles.Status.SuccessStyle.Render(msg)
}

// renderErrorStatus formats an error message using the error style.
func (m Model) renderErrorStatus(msg string) string {
	return m.styles.Status.ErrorStyle.Render(msg)
}

func (m Model) toggleDone() (tea.Model, tea.Cmd) {
	item := m.list.SelectedItem()
	if item == nil {
		return m, nil
	}

	taskItem := item.(task.Task)
	taskItem.Done = !taskItem.Done

	// Use the list's API to update the visible items.
	cmd := m.list.SetItem(m.list.GlobalIndex(), taskItem)

	// Sync allTasks by ID (source of truth for filter toggle).
	for i := range m.allTasks {
		if m.allTasks[i].GetID() == taskItem.GetID() {
			m.allTasks[i] = taskItem
			break
		}
	}

	var statusText string
	if taskItem.Done {
		statusText = fmt.Sprintf(statusMsgCompletedTask, taskItem.Title())
	} else {
		statusText = fmt.Sprintf(statusMsgEditedTask, taskItem.Title())
	}

	return m, tea.Batch(cmd, m.saveTasksCmd(m.allTasks, statusText))
}

func (m Model) taskSaveError(msg TasksSaveErrorMsg) (tea.Model, tea.Cmd) {
	cmd := m.list.NewStatusMessage(
		m.renderErrorStatus(statusMsgSaveError),
	)
	log.Error("Error saving tasks", "err", msg.Err, "store", m.service.Name())
	return m, cmd
}

func (m Model) taskSaved(msg TasksSavedMsg) (tea.Model, tea.Cmd) {
	cmd := m.list.NewStatusMessage(
		m.renderSuccessStatus(msg.msg),
	)
	return m, cmd
}

func (m Model) taskDeleted(msg TaskDeletedMsg) (tea.Model, tea.Cmd) {
	cmd := m.list.NewStatusMessage(
		m.renderSuccessStatus(fmt.Sprintf(statusMsgDeletedTask, msg.Title)),
	)
	return m, cmd
}

func (m Model) taskDeleteError(msg TaskDeleteErrorMsg) (tea.Model, tea.Cmd) {
	cmd := m.list.NewStatusMessage(
		m.renderErrorStatus(statusMsgDeleteError),
	)
	log.Error("Error deleting task", "err", msg.Err, "store", m.service.Name())
	return m, cmd
}

func (m Model) deleteTask() (tea.Model, tea.Cmd) {
	taskItem, ok := m.list.SelectedItem().(task.Task)
	if !ok {
		return m, nil
	}

	// Use the list's API to remove from the master list.
	m.list.RemoveItem(m.list.GlobalIndex())

	// Sync allTasks by ID.
	for i := range m.allTasks {
		if m.allTasks[i].GetID() == taskItem.GetID() {
			m.allTasks = append(m.allTasks[:i], m.allTasks[i+1:]...)
			break
		}
	}

	return m, m.deleteTaskCmd(taskItem.GetID(), taskItem.Title())
}

// saveTask handles an editmenu.SaveTaskMsg by either updating an
// existing task in the list or inserting a new one. It then switches
// back to the list state and returns a command that persists the
// updated tasks and shows an appropriate status message.
func (m Model) saveTask(msg editmenu.SaveTaskMsg) (Model, tea.Cmd) {
	t := task.NewWithOptions(
		msg.Title,
		msg.Desc,
		msg.Date,
		msg.Done,
	)

	var statusText string
	var cmd tea.Cmd

	if !msg.IsNew {
		// Existing task, preserve ID.
		t.SetID(msg.TaskID)

		// Use the list's API to update the master list.
		cmd = m.list.SetItem(m.list.GlobalIndex(), t)

		// Sync allTasks by ID.
		for i := range m.allTasks {
			if m.allTasks[i].GetID() == msg.TaskID {
				m.allTasks[i] = t
				break
			}
		}
		statusText = fmt.Sprintf(statusMsgEditedTask, t.Title())
	} else {
		// New task: use the list's API to append.
		cmd = m.list.InsertItem(-1, t)
		m.allTasks = append(m.allTasks, t)
		statusText = fmt.Sprintf(statusMsgCreatedTask, t.Title())
	}

	m.state = stateList

	return m, tea.Batch(cmd, m.saveTasksCmd(m.allTasks, statusText))
}
