package editmenu

import (
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/google/uuid"
	"github.com/jacobdanielrose/terminaltask/internal/task"
)

const (
	defaultTitlePrompt      = "Title: "
	defaultTitlePlaceholder = "Title"

	defaultDescPrompt      = "Description: "
	defaultDescPlaceholder = "Type your description here"

	defaultWindowTitle = "Editing..."

	statusMsgDatePastError   = "Error: Date cannot be in the past"
	statusMsgTitleEmptyError = "Error: Title cannot be empty"
	statusMsgDescEmptyError  = "Error: Description cannot be empty"
)

// Model is the Bubble Tea model for the edit menu. It owns the
// embedded Form, layout state, styles, and key bindings used for
// editing or creating a task.
type Model struct {
	// Identity / basic metadata
	Title  string
	TaskID uuid.UUID
	IsNew  bool

	// User-editable fields
	form Form

	// Layout / dimensions
	width  int
	height int

	// UI state
	showTitle bool
	showHelp  bool
	statusMsg string

	// UI components and styles
	styles Styles
	help   help.Model

	// Input bindings
	keymap *EditTaskKeyMap
}

// New constructs a new edit menu model with default styles and
// zeroed size. The size can be set later via SetSize.
func New(task task.Task) Model {
	return NewWithSize(0, 0, task)
}

// NewWithStyles constructs a new edit menu model with explicit styles
// for the outer edit menu and the inner form.
func NewWithStyles(task task.Task, menuStyles Styles, formStyles Styles) Model {
	return NewWithSizeAndStyles(0, 0, task, menuStyles, formStyles)
}

// NewWithSize constructs a new edit menu model with an explicit
// initial width and height using the default styles.
func NewWithSize(
	width, height int,
	task task.Task,
) Model {
	styles := DefaultStyles()
	return NewWithSizeAndStyles(width, height, task, styles, styles)
}

// NewWithSizeAndStyles is the core constructor used by all others.
// It allows callers (like the top-level app model) to inject styling
// for both the edit menu container and the inner form.
func NewWithSizeAndStyles(
	width, height int,
	task task.Task,
	menuStyles Styles,
	formStyles Styles,
) Model {
	var (
		title       = task.Title()
		description = task.Description()
		duedate     = task.DueDate
		done        = task.Done
		keymap      = newEditTaskKeyMap()
		isNew       = false
	)

	windowTitle := defaultWindowTitle
	if title != "" {
		windowTitle = title
	}

	if duedate.IsZero() {
		duedate = time.Now()
	}

	if task.IsEmpty() {
		isNew = true
	}

	return Model{
		// Identity / basic metadata
		Title: windowTitle,
		IsNew: isNew,

		// User-editable fields
		form: NewForm(title, description, duedate, done, keymap, formStyles, width),

		// Layout / dimensions
		width:  width,
		height: height,

		// UI state
		showTitle: true,
		showHelp:  true,
		statusMsg: "",

		// UI components and styles
		styles: menuStyles,
		help:   help.New(),

		// Input bindings
		keymap: keymap,
	}
}

// SetSize updates the edit menu dimensions and internal help width.
func (m Model) SetSize(width int, height int) Model {
	m.width = width
	m.help.Width = width
	m.height = height
	m.form = m.form.SetWidth(width)
	return m
}

// SetShowTitle toggles rendering of the title bar.
func (m Model) SetShowTitle(v bool) Model {
	m.showTitle = v
	return m
}

// SetShowHelp toggles rendering of the contextual help view.
func (m Model) SetShowHelp(v bool) Model {
	m.showHelp = v
	return m
}

// ShowTitle reports whether the title bar is currently enabled.
func (m Model) ShowTitle() bool {
	return m.showTitle
}

// ShowHelp reports whether the help view is currently enabled.
func (m Model) ShowHelp() bool {
	return m.showHelp
}

// Width returns the current width of the edit menu.
func (m Model) Width() int {
	return m.width
}

// Height returns the current height of the edit menu.
func (m Model) Height() int {
	return m.height
}