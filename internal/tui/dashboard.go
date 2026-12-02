package tui

import (
	"fmt"
	"strings"

	"OpsVault/internal/driver"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/viper"
)

// DashboardModel renders the service overview using bubbles/table.
type DashboardModel struct {
	table    table.Model
	theme    Theme
	width    int
	height   int
	focused  bool
	lastErr  error
	registry []ServiceRef
}

// NewDashboardModel initializes the dashboard table model.
func NewDashboardModel(theme Theme, registry []ServiceRef) DashboardModel {
	cols := dashboardColumns(80)
	t := table.New(
		table.WithColumns(cols),
		table.WithFocused(true),
		table.WithHeight(12),
	)

	s := table.DefaultStyles()
	s.Header = theme.PanelTitle.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(theme.Muted).
		BorderBottom(true).
		Bold(true)
	s.Selected = theme.SelectedRow
	t.SetStyles(s)

	return DashboardModel{
		table:    t,
		theme:    theme,
		width:    80,
		height:   20,
		focused:  true,
		registry: registry,
	}
}

func dashboardColumns(width int) []table.Column {
	avail := width - 10
	if avail < 52 {
		avail = 52
	}
	serviceW := 14
	statusW := 18
	versionW := 18
	portsW := avail - serviceW - statusW - versionW
	if portsW < 14 {
		portsW = 14
	}
	return []table.Column{
		{Title: "Service", Width: serviceW},
		{Title: "Status", Width: statusW},
		{Title: "Version", Width: versionW},
		{Title: "Ports", Width: portsW},
	}
}

func formatTableStatusCell(status string) string {
	normalized := strings.ToLower(strings.TrimSpace(status))
	switch normalized {
	case "running", "healthy", "ok", "up":
		return "● " + status
	case "not installed", "uninstalled", "starting", "warn", "warning":
		return "▲ " + status
	case "stopped", "exited", "down":
		return "○ " + status
	default:
		return "✕ " + status
	}
}

// SetSize updates the table dimensions and recalculates column widths.
func (m *DashboardModel) SetSize(width, height int) {
	if width < 56 {
		width = 56
	}
	if height < 8 {
		height = 8
	}
	m.width = width
	m.height = height
	m.table.SetColumns(dashboardColumns(width))
	m.table.SetWidth(width - 2)

	tableH := height - 6
	if tableH < 6 {
		tableH = 6
	}
	if len(m.registry) > 0 && tableH > len(m.registry)+3 {
		tableH = len(m.registry) + 3
	}
	m.table.SetHeight(tableH)
}

// SetFocused toggles keyboard focus on the dashboard table.
func (m *DashboardModel) SetFocused(focused bool) {
	m.focused = focused
	m.table.Focus()
	if !focused {
		m.table.Blur()
	}
}

// SetData refreshes table rows from the latest service statuses.
func (m *DashboardModel) SetData(registry []ServiceRef, services []driver.ServiceStatus, cfg *viper.Viper, lastErr error) {
	m.registry = registry
	m.lastErr = lastErr

	statusMap := make(map[string]driver.ServiceStatus, len(services))
	for _, svc := range services {
		statusMap[svc.Name] = svc
	}

	rows := make([]table.Row, 0, len(registry))
	for _, ref := range registry {
		statusStr := "unknown"
		versionStr := "-"
		portsStr := "-"

		if st, ok := statusMap[ref.Name]; ok {
			statusStr = st.Status
			if st.Version != "" {
				versionStr = st.Version
			}
			if len(st.Ports) > 0 {
				portsStr = strings.Join(st.Ports, ",")
			}
		}

		if ref.Name == "nginx" && statusStr == "not installed" && cfg != nil {
			if v := cfg.GetString("nginx.version"); v != "" {
				versionStr = v
			}
		}

		rows = append(rows, table.Row{
			ref.Name,
			formatTableStatusCell(statusStr),
			versionStr,
			portsStr,
		})
	}

	cursor := m.table.Cursor()
	m.table.SetRows(rows)
	if len(rows) > 0 {
		if cursor >= len(rows) {
			cursor = len(rows) - 1
		}
		if cursor < 0 {
			cursor = 0
		}
		m.table.SetCursor(cursor)
	}
}

// Cursor returns the currently selected row index.
func (m DashboardModel) Cursor() int {
	return m.table.Cursor()
}

// SetCursor moves the selected row index.
func (m *DashboardModel) SetCursor(idx int) {
	m.table.SetCursor(idx)
}

// SelectedService returns the currently highlighted service reference.
func (m DashboardModel) SelectedService() (ServiceRef, bool) {
	idx := m.table.Cursor()
	if idx < 0 || idx >= len(m.registry) {
		return ServiceRef{}, false
	}
	return m.registry[idx], true
}

// Update forwards navigation messages to the underlying table.
func (m *DashboardModel) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return cmd
}

// View renders the dashboard overview table and action hints.
func (m DashboardModel) View() string {
	var lines []string
	lines = append(lines, m.theme.PanelTitle.Render("Services Dashboard Overview"))
	if m.lastErr != nil {
		lines = append(lines, m.theme.ErrorText.Render("Last Error: "+m.lastErr.Error()))
	}
	lines = append(lines, "", m.table.View(), "")

	if m.focused {
		lines = append(lines, m.theme.MutedText.Render("Press ↑/↓ or j/k to navigate, Enter to manage service, ←/→ or 1-5 to switch tabs."))
	} else {
		lines = append(lines, m.theme.MutedText.Render("Press Tab to change focus, ←/→ or 1-5 to switch tabs."))
	}

	lines = append(lines, "",
		fmt.Sprintf("Quick Actions: [%s] Start  [%s] Stop  [%s] Restart  [%s] Logs  [%s] Uninstall",
			m.theme.HintKey.Render("s"),
			m.theme.HintKey.Render("x"),
			m.theme.HintKey.Render("r"),
			m.theme.HintKey.Render("l"),
			m.theme.HintKey.Render("d"),
		),
	)

	return strings.Join(lines, "\n")
}
