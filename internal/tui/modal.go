package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type modalMode int

const (
	modalNone modalMode = iota
	modalInput
	modalConfirm
)

type modalAction int

const (
	modalActionNone modalAction = iota
	modalActionSubmitted
	modalActionConfirmed
	modalActionCancelled
)

// ModalResult describes the outcome of a modal update step.
type ModalResult struct {
	Action     modalAction
	State      string
	Value      string
	ConfirmCmd tea.Cmd
}

// ModalModel manages centered input and confirmation dialogs.
type ModalModel struct {
	mode            modalMode
	theme           Theme
	width           int
	height          int
	prompt          string
	inputState      string
	input           textinput.Model
	confirmCallback func() tea.Cmd
}

// NewModalModel initializes a modal component with default settings.
func NewModalModel(theme Theme) ModalModel {
	ti := textinput.New()
	ti.CharLimit = 256
	ti.Width = 44
	ti.Prompt = "> "
	ti.PromptStyle = theme.HintKey
	ti.TextStyle = lipgloss.NewStyle().Foreground(theme.Text)
	ti.PlaceholderStyle = theme.MutedText

	return ModalModel{
		mode:  modalNone,
		theme: theme,
		input: ti,
	}
}

// SetSize updates the container dimensions used to center the modal.
func (m *ModalModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	inputWidth := width - 16
	if inputWidth > 56 {
		inputWidth = 56
	}
	if inputWidth < 20 {
		inputWidth = 20
	}
	m.input.Width = inputWidth
}

// IsActive returns true when either an input or confirmation modal is open.
func (m ModalModel) IsActive() bool {
	return m.mode != modalNone
}

// IsInput returns true when the text input modal is open.
func (m ModalModel) IsInput() bool {
	return m.mode == modalInput
}

// IsConfirm returns true when the confirmation modal is open.
func (m ModalModel) IsConfirm() bool {
	return m.mode == modalConfirm
}

// State returns the caller-defined input state identifier.
func (m ModalModel) State() string {
	return m.inputState
}

// Value returns the current textinput value.
func (m ModalModel) Value() string {
	return m.input.Value()
}

// OpenInput activates the text input modal.
func (m *ModalModel) OpenInput(state, prompt, initialValue, placeholder string) tea.Cmd {
	m.mode = modalInput
	m.inputState = state
	m.prompt = prompt
	m.confirmCallback = nil
	m.input.SetValue(initialValue)
	m.input.Placeholder = placeholder
	m.input.CursorEnd()
	return m.input.Focus()
}

// OpenConfirm activates the confirmation modal.
func (m *ModalModel) OpenConfirm(prompt string, callback func() tea.Cmd) {
	m.mode = modalConfirm
	m.prompt = prompt
	m.confirmCallback = callback
	m.input.Blur()
}

// Close resets and hides the modal.
func (m *ModalModel) Close() {
	m.mode = modalNone
	m.prompt = ""
	m.inputState = ""
	m.confirmCallback = nil
	m.input.SetValue("")
	m.input.Blur()
}

// Update handles key events while the modal is active.
func (m *ModalModel) Update(msg tea.Msg) (ModalResult, tea.Cmd) {
	if m.mode == modalNone {
		return ModalResult{Action: modalActionNone}, nil
	}

	switch m.mode {
	case modalInput:
		if keyMsg, ok := msg.(tea.KeyMsg); ok {
			switch keyMsg.Type {
			case tea.KeyEnter:
				res := ModalResult{
					Action: modalActionSubmitted,
					State:  m.inputState,
					Value:  m.input.Value(),
				}
				m.Close()
				return res, nil
			case tea.KeyEsc:
				m.Close()
				return ModalResult{Action: modalActionCancelled}, nil
			}
		}
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return ModalResult{Action: modalActionNone}, cmd

	case modalConfirm:
		if keyMsg, ok := msg.(tea.KeyMsg); ok {
			switch keyMsg.String() {
			case "y", "Y", "enter":
				var confirmCmd tea.Cmd
				if m.confirmCallback != nil {
					confirmCmd = m.confirmCallback()
				}
				m.Close()
				return ModalResult{
					Action:     modalActionConfirmed,
					ConfirmCmd: confirmCmd,
				}, nil
			case "n", "N", "esc":
				m.Close()
				return ModalResult{Action: modalActionCancelled}, nil
			}
		}
	}

	return ModalResult{Action: modalActionNone}, nil
}

// View renders the active modal centered within the terminal bounds.
func (m ModalModel) View() string {
	if m.mode == modalNone {
		return ""
	}

	var dialog string
	switch m.mode {
	case modalInput:
		hint := m.theme.MutedText.Render("[Enter] Submit   [Esc] Cancel")
		content := fmt.Sprintf("%s\n\n%s\n\n%s", m.prompt, m.input.View(), hint)
		dialog = m.theme.ModalInputBorder.Render(content)
	case modalConfirm:
		hint := m.theme.MutedText.Render("[y/Enter] Confirm   [n/Esc] Cancel")
		content := fmt.Sprintf("%s\n\n%s", m.prompt, hint)
		dialog = m.theme.ModalConfirmBorder.Render(content)
	}

	if m.width > 0 && m.height > 0 {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, dialog)
	}
	return dialog
}
