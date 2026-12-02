package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const maxDrawerLines = 500

// DrawerModel manages the bottom scrollable task and log output drawer.
type DrawerModel struct {
	mode     drawerMode
	viewport viewport.Model
	lines    []string
	theme    Theme
	width    int
	height   int
	focused  bool
}

// NewDrawerModel initializes a bounded scrollable drawer.
func NewDrawerModel(theme Theme) DrawerModel {
	vp := viewport.New(76, 8)
	return DrawerModel{
		mode:     drawerHidden,
		viewport: vp,
		theme:    theme,
		width:    80,
		height:   12,
	}
}

// SetSize updates the drawer outer dimensions and inner viewport dimensions.
func (m *DrawerModel) SetSize(width, height int) {
	if width < 24 {
		width = 24
	}
	if height < 6 {
		height = 6
	}
	m.width = width
	m.height = height

	innerW := width - 6
	if innerW < 16 {
		innerW = 16
	}
	innerH := height - 5
	if innerH < 2 {
		innerH = 2
	}
	m.viewport.Width = innerW
	m.viewport.Height = innerH
}

// SetFocused sets whether the drawer currently holds keyboard focus.
func (m *DrawerModel) SetFocused(focused bool) {
	m.focused = focused
}

// SetMode changes the active drawer mode.
func (m *DrawerModel) SetMode(mode drawerMode) {
	m.mode = mode
}

// Mode returns the current drawer mode.
func (m DrawerModel) Mode() drawerMode {
	return m.mode
}

// SetContent replaces the drawer buffer with text and scrolls to the bottom.
func (m *DrawerModel) SetContent(text string) {
	if text == "" {
		m.lines = nil
	} else {
		m.lines = strings.Split(text, "\n")
	}
	m.trimAndSync()
}

// AppendLine appends a log line while enforcing the 500-line buffer cap and auto-scrolls.
func (m *DrawerModel) AppendLine(line string) {
	if line == "" {
		return
	}
	m.lines = append(m.lines, strings.Split(line, "\n")...)
	m.trimAndSync()
}

// Content returns the current buffered drawer text.
func (m DrawerModel) Content() string {
	return strings.Join(m.lines, "\n")
}

// LineCount returns the number of lines currently stored in the drawer buffer.
func (m DrawerModel) LineCount() int {
	return len(m.lines)
}

// YOffset returns the viewport's current vertical scroll offset.
func (m DrawerModel) YOffset() int {
	return m.viewport.YOffset
}

func (m *DrawerModel) trimAndSync() {
	if len(m.lines) > maxDrawerLines {
		m.lines = m.lines[len(m.lines)-maxDrawerLines:]
	}
	m.viewport.SetContent(strings.Join(m.lines, "\n"))
	m.viewport.GotoBottom()
}

// Update forwards navigation keys to the underlying viewport when focused.
func (m *DrawerModel) Update(msg tea.Msg) tea.Cmd {
	if m.mode == drawerHidden || !m.focused {
		return nil
	}
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return cmd
}

// View renders the drawer panel with header, scroll indicator, and viewport body.
func (m DrawerModel) View(spinnerPrefix string) string {
	if m.mode == drawerHidden {
		return ""
	}

	title := "Drawer (Tasks & Logs)"
	if m.mode == drawerTasks {
		title = "Execution Task Output"
	} else if m.mode == drawerLogs {
		title = "Recent Service Logs"
	}

	if spinnerPrefix != "" {
		title = spinnerPrefix + " " + title
	}

	scrollPct := fmt.Sprintf("%3.f%%", m.viewport.ScrollPercent()*100)
	header := fmt.Sprintf("%s  %s",
		m.theme.PanelTitle.Render(title),
		m.theme.MutedText.Render("["+scrollPct+"]"),
	)

	border := m.theme.UnfocusedBorder
	if m.focused {
		border = m.theme.FocusedBorder
	}

	boxWidth := m.width - 2
	if boxWidth < 20 {
		boxWidth = 20
	}

	body := lipgloss.JoinVertical(lipgloss.Left, header, m.viewport.View())
	return border.Width(boxWidth).Render(body)
}
