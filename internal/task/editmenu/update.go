package editmenu

import (
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) showStatus() tea.Cmd {
	return tea.Tick(2*time.Second, func(t time.Time) tea.Msg {
		return clearStatusMsg{}
	})
}

// Update handles all messages for the edit menu
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	var cmd tea.Cmd
	m.form, cmd = m.form.Update(msg)

	switch msg := msg.(type) {
	case clearStatusMsg:
		m.statusMsg = ""
		return m, nil

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keymap.SaveTask):
			if m.form.Date.Time.Before(time.Now().Truncate(24 * time.Hour)) {
				m.statusMsg = statusMsgDatePastError
				return m, m.showStatus()
			}
			if m.form.Title.Value() == "" {
				m.statusMsg = statusMsgTitleEmptyError
				return m, m.showStatus()
			}
			if m.form.Desc.Value() == "" {
				m.statusMsg = statusMsgDescEmptyError
				return m, m.showStatus()
			}

			m.form = m.form.setFocus()
			return m, func() tea.Msg {
				return SaveTaskMsg{
					TaskID: m.TaskID,
					Title:  m.form.Title.Value(),
					Desc:   m.form.Desc.Value(),
					Date:   m.form.Date.Time,
					Done:   m.form.Done,
					IsNew:  m.IsNew,
				}
			}

		case key.Matches(msg, m.keymap.EscapeEditMode):
			return m, func() tea.Msg {
				return EscapeEditMsg{}
			}

		case key.Matches(msg, m.keymap.Help):
			m.help.ShowAll = !m.help.ShowAll

		case key.Matches(msg, m.keymap.Quit):
			return m, tea.Quit
		}
	}

	return m, cmd
}