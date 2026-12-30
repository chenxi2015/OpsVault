package tui

import (
	"fmt"
	"strings"

	"OpsVault/internal/driver"
	"OpsVault/pkg/dockercli"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/viper"
)

// DockerModel manages the Docker services split-pane panel.
type DockerModel struct {
	theme         Theme
	width         int
	height        int
	focus         focusRegion
	selectedIndex int
	registry      []ServiceRef
	services      []driver.ServiceStatus
	config        *viper.Viper
}

// NewDockerModel initializes a Docker panel sub-model.
func NewDockerModel(theme Theme) DockerModel {
	return DockerModel{
		theme:  theme,
		width:  100,
		height: 22,
		focus:  focusSidebar,
	}
}

// SetSize updates the panel dimensions.
func (m *DockerModel) SetSize(width, height int) {
	if width < 56 {
		width = 56
	}
	if height < 12 {
		height = 12
	}
	m.width = width
	m.height = height
}

// SetFocus updates the active focus region.
func (m *DockerModel) SetFocus(focus focusRegion) {
	m.focus = focus
}

// SetData updates the service registry, statuses, and config reference.
func (m *DockerModel) SetData(registry []ServiceRef, services []driver.ServiceStatus, cfg *viper.Viper) {
	m.registry = registry
	m.services = services
	m.config = cfg
	dock := m.dockerServices()
	if len(dock) > 0 && m.selectedIndex >= len(dock) {
		m.selectedIndex = len(dock) - 1
	}
	if m.selectedIndex < 0 {
		m.selectedIndex = 0
	}
}

// SetSelectedIndex sets the selected Docker service index.
func (m *DockerModel) SetSelectedIndex(idx int) {
	dock := m.dockerServices()
	if len(dock) == 0 {
		m.selectedIndex = 0
		return
	}
	if idx < 0 {
		idx = 0
	} else if idx >= len(dock) {
		idx = len(dock) - 1
	}
	m.selectedIndex = idx
}

// SelectedIndex returns the currently selected Docker service index.
func (m DockerModel) SelectedIndex() int {
	return m.selectedIndex
}

// MoveSelection moves the sidebar selection by dir (+1 or -1) with wraparound.
func (m *DockerModel) MoveSelection(dir int) {
	dock := m.dockerServices()
	if len(dock) == 0 {
		return
	}
	m.selectedIndex += dir
	if m.selectedIndex < 0 {
		m.selectedIndex = len(dock) - 1
	} else if m.selectedIndex >= len(dock) {
		m.selectedIndex = 0
	}
}

// SelectedService returns the currently selected Docker service reference.
func (m DockerModel) SelectedService() (ServiceRef, bool) {
	dock := m.dockerServices()
	if m.selectedIndex < 0 || m.selectedIndex >= len(dock) {
		return ServiceRef{}, false
	}
	return dock[m.selectedIndex], true
}

func (m DockerModel) dockerServices() []ServiceRef {
	var out []ServiceRef
	for _, ref := range m.registry {
		if ref.Name != "nginx" {
			out = append(out, ref)
		}
	}
	return out
}

func (m DockerModel) findService(name string) *driver.ServiceStatus {
	for i := range m.services {
		if m.services[i].Name == name {
			s := m.services[i]
			return &s
		}
	}
	return nil
}

// View renders the Docker services sidebar and detail pane.
func (m DockerModel) View() string {
	dockerServices := m.dockerServices()
	if len(dockerServices) == 0 {
		return m.theme.MutedText.Render("No Docker services configured.")
	}

	idx := clampInt(m.selectedIndex, 0, len(dockerServices)-1)
	selectedRef := dockerServices[idx]

	sidebarW, detailW := splitPaneWidths(m.width)
	paneH := clampInt(m.height-4, 14, 24)

	sidebarLines := []string{
		m.theme.PanelTitle.Render("Docker Services"),
		m.theme.Divider.Render(strings.Repeat("-", clampInt(sidebarW-6, 12, 26))),
	}

	maxVisible := clampInt(paneH-5, 6, 16)
	start := 0
	if idx >= maxVisible/2 {
		start = idx - maxVisible/2
	}
	if start+maxVisible > len(dockerServices) {
		start = len(dockerServices) - maxVisible
	}
	if start < 0 {
		start = 0
	}
	end := start + maxVisible
	if end > len(dockerServices) {
		end = len(dockerServices)
	}

	if start > 0 {
		sidebarLines = append(sidebarLines, m.theme.MutedText.Render("  ▲ ..."))
	} else {
		sidebarLines = append(sidebarLines, "")
	}

	for i := start; i < end; i++ {
		ref := dockerServices[i]
		status := m.findService(ref.Name)
		runningState := "down"
		stateStyle := m.theme.StatusMuted
		if status != nil && status.Running {
			runningState = "up"
			stateStyle = m.theme.StatusSuccess
		} else if status != nil && status.Status == "not installed" {
			runningState = "uninstalled"
			stateStyle = m.theme.StatusWarning
		}

		line := fmt.Sprintf("%-11s [%s]", ref.Name, stateStyle.Render(runningState))
		if m.focus == focusSidebar && i == idx {
			sidebarLines = append(sidebarLines, m.theme.SelectedRow.Render("> "+line))
		} else if i == idx {
			sidebarLines = append(sidebarLines, m.theme.ActiveRow.Render("* "+line))
		} else {
			sidebarLines = append(sidebarLines, "  "+line)
		}
	}

	if end < len(dockerServices) {
		sidebarLines = append(sidebarLines, m.theme.MutedText.Render("  ▼ ..."))
	} else {
		sidebarLines = append(sidebarLines, "")
	}

	status := m.findService(selectedRef.Name)
	statusVal := "not installed"
	imageVal := "-"
	netVal := "-"
	portsVal := "-"
	pathVal := "-"
	updateVal := "-"

	if m.config != nil {
		if img := m.config.GetString(selectedRef.Name + ".image"); img != "" {
			imageVal = img
		}
		netVal = dockercli.ResolveNetworkName(m.config)
		if root := m.config.GetString("docker.data_root"); root != "" {
			pathVal = fmt.Sprintf("%s/%s", root, selectedRef.Name)
		}
	}

	if status != nil {
		statusVal = status.Status
		if len(status.Ports) > 0 {
			portsVal = strings.Join(status.Ports, ", ")
		}
		if warning := status.Details["port_warning"]; warning != "" {
			portsVal += "\n" + m.theme.StatusWarning.Render(warning)
		}
		if status.Network != "" {
			netVal = status.Network
		}
		if status.DataPath != "" {
			pathVal = status.DataPath
		}
		if img, ok := status.Details["image"]; ok && img != "" {
			imageVal = img
		}
		updateVal = status.UpdatedAt.Format("15:04:05")
	}

	detailLines := []string{
		m.theme.PanelTitle.Render(strings.ToUpper(selectedRef.Name) + " SERVICE DETAILS"),
		m.theme.Divider.Render(strings.Repeat("-", clampInt(detailW-6, 20, 48))),
		fmt.Sprintf("Status:       %s", m.theme.RenderStatusBadge(statusVal)),
		fmt.Sprintf("Image Tag:    %s", imageVal),
		fmt.Sprintf("Network:      %s", netVal),
		fmt.Sprintf("Ports:        %s", portsVal),
		fmt.Sprintf("Data Path:    %s", pathVal),
		fmt.Sprintf("Last Update:  %s", updateVal),
		"",
	}

	dummyStatus := driver.ServiceStatus{Name: selectedRef.Name, Status: statusVal}
	if status != nil {
		dummyStatus = *status
	}
	actions := AvailableServiceActions(dummyStatus, selectedRef)

	actionHints := []string{"Available Commands:"}
	for _, act := range actions {
		keyStr := ""
		switch act.ID {
		case ActionStart:
			keyStr = "s"
		case ActionStop:
			keyStr = "x"
		case ActionRestart:
			keyStr = "r"
		case ActionUpgrade:
			keyStr = "u"
		case ActionInstall:
			keyStr = "i"
		case ActionUninstall:
			keyStr = "d"
		case ActionLogs:
			keyStr = "l"
		}
		if keyStr != "" {
			actionHints = append(actionHints, fmt.Sprintf("  [%s] %s", m.theme.HintKey.Render(keyStr), act.Label))
		}
	}
	if selectedRef.Name == "rocketmq" && statusVal != "not installed" {
		actionHints = append(actionHints, fmt.Sprintf("  [%s] Version Query", m.theme.HintKey.Render("v")))
		actionHints = append(actionHints, fmt.Sprintf("  [%s] DLQ Stats", m.theme.HintKey.Render("q")))
	}
	if len(actions) == 0 {
		actionHints = append(actionHints, m.theme.MutedText.Render("  (No actions available in current state)"))
	}

	detailLines = append(detailLines, actionHints...)

	sidebarBorder := m.theme.UnfocusedBorder
	detailBorder := m.theme.UnfocusedBorder
	if m.focus == focusSidebar {
		sidebarBorder = m.theme.FocusedBorder
	} else if m.focus == focusDetail {
		detailBorder = m.theme.FocusedBorder
	}

	sidebarBox := sidebarBorder.Width(sidebarW).Height(paneH).Render(strings.Join(sidebarLines, "\n"))
	detailBox := detailBorder.Width(detailW).Height(paneH).Render(strings.Join(detailLines, "\n"))

	return lipgloss.JoinHorizontal(lipgloss.Top, sidebarBox, "  ", detailBox)
}
