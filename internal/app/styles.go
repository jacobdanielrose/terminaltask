package app

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/jacobdanielrose/terminaltask/internal/task/editmenu"
)

// Color palette — single source of truth for all app-level colors.
var (
	colorListTitleBG = lipgloss.Color("#25A065")
	colorListTitleFG = lipgloss.Color("#FFFDF5")
	colorSuccess     = lipgloss.AdaptiveColor{Light: "#04B575", Dark: "#04B575"}
	colorError       = lipgloss.AdaptiveColor{Light: "#FF0000", Dark: "#FF0000"}
)

// statusMessageStyles groups the styles for success and error status messages.
type statusMessageStyles struct {
	SuccessStyle lipgloss.Style
	ErrorStyle   lipgloss.Style
}

// ListStyles contains styles for the task list view.
type ListStyles struct {
	Title lipgloss.Style
}

// AppStyles is the top-level style graph for the application.
type AppStyles struct {
	// Frame is the global padding/margin applied around all views.
	Frame lipgloss.Style

	// Status contains success/error status styles.
	Status statusMessageStyles

	// List contains styles specific to the list component.
	List ListStyles

	// EditMenu contains styles for the edit menu and its form.
	EditMenu editmenu.Styles
}

// DefaultAppStyles constructs the default application styles.
func DefaultAppStyles() AppStyles {
	listTitle := lipgloss.NewStyle().
		Foreground(colorListTitleFG).
		Background(colorListTitleBG).
		Padding(0, 1)

	status := statusMessageStyles{
		SuccessStyle: lipgloss.NewStyle().Foreground(colorSuccess),
		ErrorStyle:   lipgloss.NewStyle().Foreground(colorError),
	}

	editMenuStyles := editmenu.DefaultStyles()
	editMenuStyles.StatusMessage = status.SuccessStyle

	return AppStyles{
		Frame: lipgloss.NewStyle().Padding(1, 2),
		Status: status,
		List: ListStyles{
			Title: listTitle,
		},
		EditMenu: editMenuStyles,
	}
}