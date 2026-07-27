package app

import (
	"github.com/charmbracelet/bubbletea"
	"github.com/google/uuid"
	"github.com/jacobdanielrose/terminaltask/internal/task"
)

// saveTasksCmd returns a command that persists the given tasks
func (m Model) saveTasksCmd(tasks []task.Task, msg string) tea.Cmd {
	return func() tea.Msg {
		err := m.service.SaveTasks(tasks)
		if err != nil {
			return TasksSaveErrorMsg{Err: err}
		}
		return TasksSavedMsg{msg: msg}
	}
}

// loadTasksCmd returns a command that loads tasks from the service.
func (m Model) loadTasksCmd() tea.Cmd {
	return func() tea.Msg {
		tasks, err := m.service.LoadTasks()
		if err != nil {
			return TasksLoadErrorMsg{Err: err}
		}
		return TasksLoadedMsg{Tasks: tasks}
	}
}

// deleteTaskCmd returns a command that deletes the task with the given ID
// and returns either a TaskDeletedMsg or TaskDeleteErrorMsg.
func (m Model) deleteTaskCmd(id uuid.UUID, title string) tea.Cmd {
	return func() tea.Msg {
		if err := m.service.DeleteByID(id); err != nil {
			return TaskDeleteErrorMsg{Err: err}
		}
		return TaskDeletedMsg{Title: title}
	}
}
