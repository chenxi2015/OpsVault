package tui

import (
	"fmt"
	"strconv"
	"strings"

	"OpsVault/internal/system"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const doctorSplitMinWidth = 96

// DoctorModel manages environment diagnostics display, responsive split layout, and loading spinner state.
type DoctorModel struct {
	theme        Theme
	width        int
	height       int
	spinner      spinner.Model
	viewport     viewport.Model
	leftViewport viewport.Model
	portViewport viewport.Model
	running      bool
	occupiedOnly bool
	items        []system.DiagnosticItem
}

// NewDoctorModel initializes the Doctor diagnostics sub-model.
func NewDoctorModel(theme Theme) DoctorModel {
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(theme.Primary)

	return DoctorModel{
		theme:        theme,
		width:        100,
		height:       22,
		spinner:      sp,
		viewport:     viewport.New(96, 18),
		leftViewport: viewport.New(48, 14),
		portViewport: viewport.New(44, 14),
	}
}

// SetSize updates the panel and viewport dimensions.
func (m *DoctorModel) SetSize(width, height int) {
	if width <= 0 {
		width = 100
	} else if width < 56 {
		width = 56
	}
	if height <= 0 {
		height = 22
	} else if height < 8 {
		height = 8
	}
	m.width = width
	m.height = height

	// Reserve 3 lines for header, divider, and footer.
	bodyH := height - 3
	if bodyH < 4 {
		bodyH = 4
	}

	vpW := width - 2
	if vpW < 40 {
		vpW = 40
	}
	m.viewport.Width = vpW
	m.viewport.Height = bodyH

	leftOuterW, rightOuterW := m.splitWidths()
	// Each bordered box uses 2 rows for top/bottom borders, 2 rows for inner title/divider, and 4 cols for border+padding.
	innerH := bodyH - 4
	if innerH < 2 {
		innerH = 2
	}
	m.leftViewport.Width = maxInt(24, leftOuterW-4)
	m.leftViewport.Height = innerH
	m.portViewport.Width = maxInt(24, rightOuterW-4)
	m.portViewport.Height = innerH

	if len(m.items) > 0 {
		m.syncContent()
	}
}

func (m DoctorModel) splitWidths() (int, int) {
	avail := m.width - 2
	leftW := (avail * 52) / 100
	if leftW < 42 {
		leftW = 42
	}
	rightW := avail - leftW
	if rightW < 38 {
		rightW = 38
		leftW = avail - rightW
	}
	return leftW, rightW
}

func (m DoctorModel) isSplitLayout() bool {
	return m.width >= doctorSplitMinWidth && m.hasPortDetails()
}

func (m DoctorModel) hasPortDetails() bool {
	for _, item := range m.items {
		if len(item.Ports) > 0 {
			return true
		}
	}
	return false
}

// Start marks diagnostics as running and returns the initial spinner tick command.
func (m *DoctorModel) Start() tea.Cmd {
	m.running = true
	return m.spinner.Tick
}

// SetResults stores diagnostic items, stops the spinner, and resets scroll to top.
func (m *DoctorModel) SetResults(items []system.DiagnosticItem) {
	m.running = false
	m.items = items
	m.syncContent()
	m.viewport.GotoTop()
	m.leftViewport.GotoTop()
	m.portViewport.GotoTop()
}

// Stop halts the running indicator without replacing existing items.
func (m *DoctorModel) Stop() {
	m.running = false
}

// ToggleOccupiedOnly toggles filtering the port panel to occupied ports only.
func (m *DoctorModel) ToggleOccupiedOnly() {
	m.occupiedOnly = !m.occupiedOnly
	if len(m.items) > 0 {
		m.syncContent()
		m.portViewport.GotoTop()
	}
}

// IsRunning reports whether diagnostics are currently executing.
func (m DoctorModel) IsRunning() bool {
	return m.running
}

// HasResults reports whether diagnostic items have been populated.
func (m DoctorModel) HasResults() bool {
	return len(m.items) > 0
}

// YOffset returns the active viewport's vertical scroll offset.
func (m DoctorModel) YOffset() int {
	if m.isSplitLayout() {
		if m.portViewport.YOffset > m.leftViewport.YOffset {
			return m.portViewport.YOffset
		}
		return m.leftViewport.YOffset
	}
	return m.viewport.YOffset
}

// Update advances the spinner animation and handles viewport scrolling.
func (m *DoctorModel) Update(msg tea.Msg) tea.Cmd {
	var cmds []tea.Cmd
	if m.running {
		var spCmd tea.Cmd
		m.spinner, spCmd = m.spinner.Update(msg)
		if spCmd != nil {
			cmds = append(cmds, spCmd)
		}
	}
	if len(m.items) > 0 {
		switch msg.(type) {
		case tea.KeyMsg, tea.MouseMsg:
			if m.isSplitLayout() {
				var lCmd, pCmd tea.Cmd
				m.leftViewport, lCmd = m.leftViewport.Update(msg)
				m.portViewport, pCmd = m.portViewport.Update(msg)
				cmds = append(cmds, lCmd, pCmd)
			} else {
				var vpCmd tea.Cmd
				m.viewport, vpCmd = m.viewport.Update(msg)
				if vpCmd != nil {
					cmds = append(cmds, vpCmd)
				}
			}
		}
	}
	return tea.Batch(cmds...)
}

func (m *DoctorModel) syncContent() {
	if m.isSplitLayout() {
		m.leftViewport.SetContent(strings.Join(m.renderCheckLines(m.leftViewport.Width), "\n"))
		m.portViewport.SetContent(strings.Join(m.renderPortLines(m.portViewport.Width), "\n"))
		return
	}

	var lines []string
	lines = append(lines, m.renderCheckLines(m.viewport.Width)...)
	if m.hasPortDetails() {
		lines = append(lines, "")
		lines = append(lines, m.theme.PanelTitle.Render("  关键运维端口状态"))
		lines = append(lines, "  "+m.theme.Divider.Render(strings.Repeat("─", clampInt(m.viewport.Width-4, 30, 80))))
		lines = append(lines, m.renderPortLines(m.viewport.Width)...)
	}
	m.viewport.SetContent(strings.Join(lines, "\n"))
}

func (m DoctorModel) renderCheckLines(maxWidth int) []string {
	var lines []string
	nameWidth := 18
	badgeWidth := 8
	msgWidth := maxWidth - nameWidth - badgeWidth - 6
	if msgWidth < 20 {
		msgWidth = 20
	}

	for i, item := range m.items {
		if i > 0 && item.Status != system.StatusOk {
			lines = append(lines, "")
		}

		badge := m.renderStatusBadge(item.Status)
		name := lipgloss.NewStyle().Width(nameWidth).Bold(item.Status != system.StatusOk).Render(item.Name)

		msgParagraph := strings.ReplaceAll(item.Message, "\r\n", "\n")
		wrappedMsg := lipgloss.NewStyle().Width(msgWidth).Render(msgParagraph)
		msgParts := strings.Split(wrappedMsg, "\n")

		lines = append(lines, fmt.Sprintf(" %s  %s  %s", badge, name, msgParts[0]))
		indent := strings.Repeat(" ", badgeWidth+nameWidth+5)
		for j := 1; j < len(msgParts); j++ {
			lines = append(lines, indent+msgParts[j])
		}

		if item.Suggestion != "" && item.Status != system.StatusOk {
			sugText := lipgloss.NewStyle().
				Width(maxInt(20, maxWidth-6)).
				Foreground(m.theme.Muted).
				Render("└─ Suggestion: " + item.Suggestion)
			for _, sLine := range strings.Split(sugText, "\n") {
				lines = append(lines, "   "+sLine)
			}
		}
	}
	return lines
}

func (m DoctorModel) renderPortLines(maxWidth int) []string {
	ports := m.collectPorts()
	if len(ports) == 0 {
		return []string{m.theme.MutedText.Render("  暂无端口检查数据")}
	}

	var filtered []system.PortCheckDetail
	occupiedCount := 0
	for _, p := range ports {
		if p.InUse {
			occupiedCount++
		}
		if !m.occupiedOnly || p.InUse {
			filtered = append(filtered, p)
		}
	}

	if len(filtered) == 0 && m.occupiedOnly {
		return []string{
			m.theme.StatusSuccess.Render(fmt.Sprintf("  ✔ 全部 %d 个关键端口均未被占用", len(ports))),
			m.theme.MutedText.Render("  按 [p] 可查看完整端口清单"),
		}
	}

	portW := 6
	statusW := 8
	procW := 13
	svcW := maxWidth - portW - statusW - procW - 8
	if svcW < 12 {
		svcW = 12
	}

	var lines []string
	header := fmt.Sprintf(" %s  %s  %s  %s",
		lipgloss.NewStyle().Width(portW).Bold(true).Render("端口"),
		lipgloss.NewStyle().Width(svcW).Bold(true).Render("服务"),
		lipgloss.NewStyle().Width(statusW).Bold(true).Render("状态"),
		lipgloss.NewStyle().Width(procW).Bold(true).Render("进程"),
	)
	lines = append(lines, m.theme.MutedText.Render(header))
	lines = append(lines, " "+m.theme.Divider.Render(strings.Repeat("─", maxInt(24, maxWidth-2))))

	for _, p := range filtered {
		portCell := lipgloss.NewStyle().Width(portW).Render(strconv.Itoa(p.Port))
		svcCell := lipgloss.NewStyle().Width(svcW).Render(truncateText(p.Service, svcW))

		var statusCell, procCell string
		if p.InUse {
			statusCell = lipgloss.NewStyle().Width(statusW).Render(m.theme.StatusDanger.Render("✕ 占用"))
			proc := "未知"
			if p.PID > 0 && p.Process != "" {
				proc = fmt.Sprintf("%d/%s", p.PID, p.Process)
			}
			procCell = lipgloss.NewStyle().Width(procW).Foreground(m.theme.Warning).Render(truncateText(proc, procW))
		} else {
			statusCell = lipgloss.NewStyle().Width(statusW).Render(m.theme.StatusSuccess.Render("● 空闲"))
			procCell = lipgloss.NewStyle().Width(procW).Foreground(m.theme.Muted).Render("-")
		}

		lines = append(lines, fmt.Sprintf(" %s  %s  %s  %s", portCell, svcCell, statusCell, procCell))
	}

	if m.occupiedOnly && occupiedCount > 0 {
		lines = append(lines, "")
		lines = append(lines, m.theme.MutedText.Render(fmt.Sprintf("  已过滤显示 %d 个占用端口 (共 %d 个)，按 [p] 查看全部", occupiedCount, len(ports))))
	}
	return lines
}

func (m DoctorModel) collectPorts() []system.PortCheckDetail {
	for _, item := range m.items {
		if len(item.Ports) > 0 {
			return item.Ports
		}
	}
	return nil
}

func (m DoctorModel) renderStatusBadge(status system.DiagnosticStatus) string {
	switch status {
	case system.StatusOk:
		return m.theme.StatusSuccess.Render("✔ PASS  ")
	case system.StatusWarn:
		return m.theme.StatusWarning.Bold(true).Render("▲ WARN  ")
	case system.StatusFail:
		return m.theme.StatusDanger.Render("✕ FAIL  ")
	default:
		return m.theme.MutedText.Render("• INFO  ")
	}
}

func (m DoctorModel) summarizeCounts() (ok, warn, fail int) {
	for _, item := range m.items {
		switch item.Status {
		case system.StatusOk:
			ok++
		case system.StatusWarn:
			warn++
		case system.StatusFail:
			fail++
		}
	}
	return ok, warn, fail
}

func (m DoctorModel) renderHeader() string {
	title := m.theme.PanelTitle.Render("Environment Diagnostics (环境体检)")
	if len(m.items) == 0 {
		return title
	}

	ok, warn, fail := m.summarizeCounts()
	summary := strings.Join([]string{
		m.theme.StatusSuccess.Render(fmt.Sprintf("✔ %d 通过", ok)),
		m.theme.StatusWarning.Bold(true).Render(fmt.Sprintf("▲ %d 警告", warn)),
		m.theme.StatusDanger.Render(fmt.Sprintf("✕ %d 失败", fail)),
	}, "   ")

	if !m.isSplitLayout() {
		pct := m.theme.MutedText.Render(fmt.Sprintf("[%3.f%%]", m.viewport.ScrollPercent()*100))
		return fmt.Sprintf("%s   %s   %s", title, summary, pct)
	}
	return fmt.Sprintf("%s   %s", title, summary)
}

// View renders the diagnostics loading state or bounded responsive layout.
func (m DoctorModel) View() string {
	header := m.renderHeader()

	if m.running && len(m.items) == 0 {
		return strings.Join([]string{
			header,
			"",
			fmt.Sprintf("  %s 正在收集运行环境信息，请稍候...", m.spinner.View()),
			"",
		}, "\n")
	}

	if len(m.items) == 0 {
		return strings.Join([]string{
			header,
			"",
			m.theme.MutedText.Render("  无诊断结果，请按下 [r] 键运行环境体检。"),
			"",
		}, "\n")
	}

	var body string
	if m.isSplitLayout() {
		leftW, rightW := m.splitWidths()
		boxH := maxInt(4, m.height-3)

		leftTitle := m.theme.PanelTitle.Render("环境检查项")
		leftBox := m.theme.UnfocusedBorder.
			Width(leftW - 2).
			Height(boxH - 2).
			Padding(0, 1).
			Render(lipgloss.JoinVertical(
				lipgloss.Left,
				leftTitle,
				m.theme.Divider.Render(strings.Repeat("─", maxInt(10, leftW-4))),
				m.leftViewport.View(),
			))

		modeLabel := "全部"
		if m.occupiedOnly {
			modeLabel = "仅冲突"
		}
		portPct := fmt.Sprintf("%.f%%", m.portViewport.ScrollPercent()*100)
		rightTitle := fmt.Sprintf("%s  %s",
			m.theme.PanelTitle.Render("关键运维端口"),
			m.theme.MutedText.Render(fmt.Sprintf("[%s · %s]", modeLabel, portPct)),
		)
		rightBox := m.theme.FocusedBorder.
			Width(rightW - 2).
			Height(boxH - 2).
			Padding(0, 1).
			Render(lipgloss.JoinVertical(
				lipgloss.Left,
				rightTitle,
				m.theme.Divider.Render(strings.Repeat("─", maxInt(10, rightW-4))),
				m.portViewport.View(),
			))

		body = lipgloss.JoinHorizontal(lipgloss.Top, leftBox, "  ", rightBox)
	} else {
		body = m.viewport.View()
	}

	var footer string
	if m.running {
		footer = m.theme.StatusWarning.Render(fmt.Sprintf("  %s 正在刷新环境信息...", m.spinner.View()))
	} else {
		footer = m.theme.MutedText.Render("  [r] 重新体检  ·  [p] 仅看冲突端口/全部  ·  ↑/↓/PgUp/PgDn 滚动  ·  1-5 切换标签")
	}

	divider := m.theme.Divider.Render(strings.Repeat("─", clampInt(m.width-2, 40, 120)))
	return lipgloss.JoinVertical(lipgloss.Left, header, divider, body, footer)
}

func truncateText(s string, maxWidth int) string {
	if lipgloss.Width(s) <= maxWidth {
		return s
	}
	if maxWidth <= 1 {
		return "…"
	}
	var out strings.Builder
	for _, r := range s {
		if lipgloss.Width(out.String()+string(r)+"…") > maxWidth {
			break
		}
		out.WriteRune(r)
	}
	return out.String() + "…"
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
