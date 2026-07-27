package editmenu

import (
	"github.com/charmbracelet/lipgloss"
)

// View renders the edit menu
func (m Model) View() string {
	var (
		sections    []string
		availHeight = m.height
	)

	if m.showTitle {
		v := m.titleView()
		sections = append(sections, v)
		availHeight -= lipgloss.Height(v)
	}

	var helpView string
	if m.showHelp {
		helpView = m.helpView()
		availHeight -= lipgloss.Height(helpView)
	}

	if m.statusMsg != "" {
		availHeight -= lipgloss.Height(m.statusMsg)
	}

	formView := lipgloss.NewStyle().Height(availHeight).MaxHeight(m.height).Render(m.form.View())
	sections = append(sections, formView)

	if m.statusMsg != "" {
		statusView := m.styles.StatusMessage.Align(lipgloss.Center).Render(m.statusMsg)
		sections = append(sections, statusView)
	}

	if m.showHelp {
		sections = append(sections, helpView)
	}

	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

// titleView renders the window title bar when a title is available.
func (m Model) titleView() string {
	var (
		view          string
		titleBarStyle = m.styles.TitleBar
	)

	view += m.styles.Title.Render(m.Title)

	if len(view) > 0 {
		return titleBarStyle.Render(view)
	}

	return view
}

// helpView renders the contextual help using the configured styles
// and key bindings.
func (m Model) helpView() string {
	return m.styles.HelpStyle.Render(m.help.View(m.keymap))
}