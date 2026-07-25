package editmenu

import "github.com/charmbracelet/lipgloss"

// Color palette for the edit menu.
var (
	colorText        = lipgloss.AdaptiveColor{Light: "#1a1a1a", Dark: "#dddddd"}
	colorAccent      = lipgloss.AdaptiveColor{Light: "#F793FF", Dark: "#AD58B4"}
	colorTitleBG     = lipgloss.Color("62")
	colorTitleFG     = lipgloss.Color("230")
	colorStatusError = lipgloss.AdaptiveColor{Light: "#FF0000", Dark: "#FF5555"}
	colorNormalAccent = lipgloss.AdaptiveColor{Light: "#cccccc", Dark: "#555555"}
)

// Styles defines the visual configuration for the edit menu,
// including title bar, help text, field styles, and status messages.
type Styles struct {
	TitleBar      lipgloss.Style
	Title         lipgloss.Style
	HelpStyle     lipgloss.Style
	FieldFocused  lipgloss.Style
	FieldNormal   lipgloss.Style
	StatusMessage lipgloss.Style
}

// DefaultStyles returns the default Styles used by the edit menu.
func DefaultStyles() Styles {
	return Styles{
		TitleBar: lipgloss.NewStyle().Padding(0, 0, 1, 2),
		Title: lipgloss.NewStyle().
			Background(colorTitleBG).
			Foreground(colorTitleFG).
			Padding(0, 1),
		HelpStyle: lipgloss.NewStyle().Padding(1, 0, 0, 2),
		FieldFocused: lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(colorAccent).
			Foreground(colorAccent).
			Padding(0, 1, 0, 1),
		FieldNormal: lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(colorNormalAccent).
			Foreground(colorText).
			Padding(0, 1, 0, 1),
		StatusMessage: lipgloss.NewStyle().
			Foreground(colorStatusError),
	}
}