package editmenu

import (
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	datepicker "github.com/ethanefung/bubble-datepicker"
)

const (
	focusIdxTitle = iota
	focusIdxDesc
	focusIdxDate
	focusIdxMax

	// defaultTextInputWidth is the width assigned to the title text input.
	defaultTextInputWidth = 40

	// defaultTextareaHeight is the number of visible rows for the description textarea.
	defaultTextareaHeight = 3

	// minWidthForSideBySide is the minimum form width before the calendar
	// drops below the text fields instead of beside them.
	minWidthForSideBySide = 80
)

// Form is a Bubble Tea sub-model that encapsulates the editable task
type Form struct {
	Title    textinput.Model
	Desc     textarea.Model
	Date     datepicker.Model
	Done     bool
	focusIdx int
	keymap   *EditTaskKeyMap
	width    int

	styles Styles
}

// NewForm constructs a Form with initial values for the task fields,
// defaulting the due date to now if it is zero.
func NewForm(
	title, desc string,
	dueDate time.Time,
	done bool,
	keymap *EditTaskKeyMap,
	styles Styles,
	width int,
) Form {
	// Default due date to "now" if zero so the datepicker has a sensible value.
	if dueDate.IsZero() {
		dueDate = time.Now()
	}

	dp := datepicker.NewWithRange(dueDate, dueDate, time.Time{})

	return Form{
		Title:    newTitleInput(title),
		Desc:     newDescTextarea(desc),
		Date:     dp,
		Done:     done,
		focusIdx: focusIdxTitle,
		keymap:   keymap,
		width:    width,
		styles:   styles,
	}
}

// SetWidth updates the form width for responsive layout.
func (f Form) SetWidth(w int) Form {
	f.width = w
	f.Desc.SetWidth(w)
	return f
}

// newTitleInput configures a text input for the title field.
func newTitleInput(initial string) textinput.Model {
	ti := textinput.New()
	ti.Prompt = defaultTitlePrompt
	ti.PromptStyle.Underline(true)
	ti.Placeholder = defaultTitlePlaceholder
	ti.SetValue(initial)
	ti.SetCursor(len(initial))
	ti.Focus()
	ti.Width = defaultTextInputWidth
	return ti
}

// newDescTextarea configures a multi-line textarea for the description field.
func newDescTextarea(initial string) textarea.Model {
	ta := textarea.New()
	ta.FocusedStyle.Base = lipgloss.NewStyle()
	ta.BlurredStyle.Base = lipgloss.NewStyle()
	ta.Prompt = ""
	ta.Placeholder = defaultDescPlaceholder
	ta.ShowLineNumbers = false
	ta.MaxHeight = defaultTextareaHeight
	ta.CharLimit = 0
	ta.KeyMap.InsertNewline.SetEnabled(false)
	ta.SetValue(initial)
	// Match the textinput's total rendered width: "Title: " (7) + 40 + 1 cursor = 48 cols.
	ta.SetWidth(defaultTextInputWidth + len(defaultTitlePrompt) + 1)
	return ta
}

// Update processes incoming messages for the form, cycling focus on
// SaveField and delegating updates to each sub-input.
func (f Form) Update(msg tea.Msg) (Form, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, f.keymap.SaveField):
			f.focusIdx = (f.focusIdx + 1) % focusIdxMax
			f = f.setFocus()
		}
	}

	var cmd tea.Cmd

	switch f.focusIdx {
	case focusIdxTitle:
		f.Title, cmd = f.Title.Update(msg)
		cmds = append(cmds, cmd)

	case focusIdxDesc:
		f.Desc, cmd = f.Desc.Update(msg)
		cmds = append(cmds, cmd)

	case focusIdxDate:
		f.Date, cmd = f.Date.Update(msg)
		cmds = append(cmds, cmd)
	}

	return f, tea.Batch(cmds...)
}

// setFocus applies focus to the active field based on the current
// focus index and blurs all others.
func (f Form) setFocus() Form {
	f.Title.Blur()
	f.Desc.Blur()
	f.Date.Blur()

	switch f.focusIdx {
	case focusIdxTitle:
		f.Title.Focus()
	case focusIdxDesc:
		f.Desc.Focus()
	case focusIdxDate:
		f.Date.SelectDate()
		f.Date.SetFocus(datepicker.FocusCalendar)
	}

	return f
}

// View renders the form
func (f Form) View() string {
	// Build inline styles for textinput/textarea internals (foreground only).
	// Container styles (border, padding) are applied via the wrapper
	// below so we don't get double borders.
	inlineNormal := lipgloss.NewStyle().Foreground(f.styles.FieldNormal.GetForeground())
	inlineFocused := lipgloss.NewStyle().Foreground(f.styles.FieldFocused.GetForeground())

	titleContainer := f.styles.FieldNormal
	descContainer := f.styles.FieldNormal
	titleInline := inlineNormal
	descInline := inlineNormal

	// Base calendar style: inherit border + padding from FieldNormal, but keep
	// its own foreground so calendar text isn't recolored.
	calendarStyle := f.styles.FieldNormal.
		Foreground(lipgloss.Color("default")).
		AlignHorizontal(lipgloss.Center)

	switch f.focusIdx {
	case focusIdxTitle:
		titleContainer = f.styles.FieldFocused
		titleInline = inlineFocused
	case focusIdxDesc:
		descContainer = f.styles.FieldFocused
		descInline = inlineFocused
	case focusIdxDate:
		calendarStyle = calendarStyle.
			BorderForeground(f.styles.FieldFocused.GetForeground())
	}

	f.Title.TextStyle = titleInline
	f.Title.PromptStyle = titleInline

	// Apply textarea styles via its FocusedStyle/BlurredStyle.
	f.Desc.BlurredStyle.Text = descInline
	f.Desc.BlurredStyle.Prompt = descInline
	f.Desc.BlurredStyle.Placeholder = descInline
	f.Desc.FocusedStyle.Text = descInline
	f.Desc.FocusedStyle.Prompt = descInline
	f.Desc.FocusedStyle.Placeholder = descInline

	calendar := calendarStyle.Render(f.Date.View())

	descLabel := descInline.Render(defaultDescPrompt)
	fields := lipgloss.JoinVertical(
		lipgloss.Left,
		titleContainer.Render(f.Title.View()),
		descContainer.Render(lipgloss.JoinVertical(
			lipgloss.Left,
			descLabel,
			f.Desc.View(),
		)),
	)

	if f.width >= minWidthForSideBySide {
		return lipgloss.JoinHorizontal(
			lipgloss.Top,
			fields,
			calendar,
		)
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		fields,
		calendar,
	)
}
