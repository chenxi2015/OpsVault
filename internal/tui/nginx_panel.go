package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"OpsVault/internal/driver"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/viper"
)

// NginxModel manages the Nginx binary service, VHost, and SSL panels.
type NginxModel struct {
	theme              Theme
	width              int
	height             int
	focus              focusRegion
	subMode            int // 0: Service, 1: VHosts, 2: Certificates
	selectedVHostIndex int
	selectedCertIndex  int
	vhosts             []map[string]string
	status             *driver.ServiceStatus
	config             *viper.Viper
}

// NewNginxModel initializes an Nginx panel sub-model.
func NewNginxModel(theme Theme) NginxModel {
	return NginxModel{
		theme:  theme,
		width:  100,
		height: 22,
		focus:  focusSidebar,
	}
}

// SetSize updates the panel dimensions.
func (m *NginxModel) SetSize(width, height int) {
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
func (m *NginxModel) SetFocus(focus focusRegion) {
	m.focus = focus
}

// SetData updates the Nginx status, VHost list, and config reference.
func (m *NginxModel) SetData(status *driver.ServiceStatus, vhosts []map[string]string, cfg *viper.Viper) {
	m.status = status
	m.vhosts = vhosts
	m.config = cfg

	if len(m.vhosts) == 0 {
		m.selectedVHostIndex = 0
		m.selectedCertIndex = 0
	} else {
		m.selectedVHostIndex = clampInt(m.selectedVHostIndex, 0, len(m.vhosts)-1)
		m.selectedCertIndex = clampInt(m.selectedCertIndex, 0, len(m.vhosts)-1)
	}
}

// SetSubMode selects the Nginx sub-mode (0: Service, 1: VHosts, 2: Certificates).
func (m *NginxModel) SetSubMode(idx int) {
	m.subMode = clampInt(idx, 0, 2)
}

// SubMode returns the active Nginx sub-mode index.
func (m NginxModel) SubMode() int {
	return m.subMode
}

// MoveSelection moves selection in the sidebar or detail pane.
func (m *NginxModel) MoveSelection(dir int) {
	if m.focus == focusSidebar {
		m.subMode += dir
		if m.subMode < 0 {
			m.subMode = 2
		} else if m.subMode > 2 {
			m.subMode = 0
		}
		return
	}

	if m.focus == focusDetail && len(m.vhosts) > 0 {
		switch m.subMode {
		case 1:
			m.selectedVHostIndex += dir
			if m.selectedVHostIndex < 0 {
				m.selectedVHostIndex = len(m.vhosts) - 1
			} else if m.selectedVHostIndex >= len(m.vhosts) {
				m.selectedVHostIndex = 0
			}
		case 2:
			m.selectedCertIndex += dir
			if m.selectedCertIndex < 0 {
				m.selectedCertIndex = len(m.vhosts) - 1
			} else if m.selectedCertIndex >= len(m.vhosts) {
				m.selectedCertIndex = 0
			}
		}
	}
}

// SelectedVHost returns the currently selected VHost entry if available.
func (m NginxModel) SelectedVHost() (map[string]string, bool) {
	if len(m.vhosts) == 0 || m.selectedVHostIndex < 0 || m.selectedVHostIndex >= len(m.vhosts) {
		return nil, false
	}
	return m.vhosts[m.selectedVHostIndex], true
}

// SelectedCertVHost returns the currently selected certificate VHost entry if available.
func (m NginxModel) SelectedCertVHost() (map[string]string, bool) {
	if len(m.vhosts) == 0 || m.selectedCertIndex < 0 || m.selectedCertIndex >= len(m.vhosts) {
		return nil, false
	}
	return m.vhosts[m.selectedCertIndex], true
}

// View renders the Nginx sidebar and active sub-mode detail panel.
func (m NginxModel) View() string {
	sidebarW, detailW := splitPaneWidths(m.width)
	paneH := clampInt(m.height-4, 14, 24)

	sidebarLines := []string{
		m.theme.PanelTitle.Render("Nginx Resources"),
		m.theme.Divider.Render(strings.Repeat("-", clampInt(sidebarW-6, 12, 26))),
	}

	subModes := []string{"Service", "VHosts", "Certificates"}
	subMode := clampInt(m.subMode, 0, len(subModes)-1)
	for idx, mode := range subModes {
		if idx == subMode {
			if m.focus == focusSidebar {
				sidebarLines = append(sidebarLines, m.theme.SelectedRow.Render("> "+mode))
			} else {
				sidebarLines = append(sidebarLines, m.theme.ActiveRow.Render("* "+mode))
			}
		} else {
			sidebarLines = append(sidebarLines, "  "+mode)
		}
	}

	detailLines := []string{}
	divider := m.theme.Divider.Render(strings.Repeat("-", clampInt(detailW-6, 20, 48)))

	var focusHint string
	if m.focus == focusSidebar {
		focusHint = fmt.Sprintf("  [%s] Enter Right Panel", m.theme.HintKey.Render("Tab/Enter"))
	} else {
		focusHint = fmt.Sprintf("  [%s] Back to Sidebar", m.theme.HintKey.Render("Tab/Esc"))
	}

	switch subModes[subMode] {
	case "Service":
		statusVal := "not installed"
		versionVal := "-"
		pathVal := "-"
		wwwRootVal := "-"
		sslRootVal := "-"
		pidVal := 0

		if m.config != nil {
			versionVal = m.config.GetString("nginx.version")
			pathVal = m.config.GetString("nginx.install_path")
			wwwRootVal = m.config.GetString("nginx.www_root")
			sslRootVal = m.config.GetString("nginx.ssl_root")
		}
		if m.status != nil {
			statusVal = m.status.Status
			pidVal = m.status.PID
			if m.status.Version != "" {
				versionVal = m.status.Version
			}
			if m.status.DataPath != "" {
				pathVal = m.status.DataPath
			}
			if r, ok := m.status.Details["www_root"]; ok {
				wwwRootVal = r
			}
			if s, ok := m.status.Details["ssl_root"]; ok {
				sslRootVal = s
			}
		}

		detailLines = append(detailLines,
			m.theme.PanelTitle.Render("NGINX BINARY SERVICE"),
			divider,
			fmt.Sprintf("Status:       %s", m.theme.RenderStatusBadge(statusVal)),
			fmt.Sprintf("PID:          %d", pidVal),
			fmt.Sprintf("Version:      %s", versionVal),
			fmt.Sprintf("Install Path: %s", pathVal),
			fmt.Sprintf("Www Root:     %s", wwwRootVal),
			fmt.Sprintf("SSL Root:     %s", sslRootVal),
			"",
			"Available Commands:",
			fmt.Sprintf("  [%s] Start   [%s] Stop   [%s] Restart   [%s] Reload",
				m.theme.HintKey.Render("s"),
				m.theme.HintKey.Render("x"),
				m.theme.HintKey.Render("r"),
				m.theme.HintKey.Render("c"),
			),
			fmt.Sprintf("  [%s] Logs    [%s] Uninstall  [%s] Upgrade",
				m.theme.HintKey.Render("l"),
				m.theme.HintKey.Render("d"),
				m.theme.HintKey.Render("u"),
			),
			focusHint,
		)

	case "VHosts":
		detailLines = append(detailLines,
			m.theme.PanelTitle.Render("VIRTUAL HOSTS (VHOSTS)"),
			divider,
		)

		var selectedPath string
		if len(m.vhosts) == 0 {
			detailLines = append(detailLines, m.theme.MutedText.Render("No Virtual Hosts configured."), "")
		} else {
			maxVisible := clampInt(paneH-10, 4, 10)
			start, end := visibleWindow(m.selectedVHostIndex, len(m.vhosts), maxVisible)
			if start > 0 {
				detailLines = append(detailLines, m.theme.MutedText.Render("  ▲ ..."))
			} else {
				detailLines = append(detailLines, "")
			}

			for idx := start; idx < end; idx++ {
				vh := m.vhosts[idx]
				domain := strings.TrimSuffix(vh["domain"], ".conf")
				prefix := "  "
				rowStyle := lipgloss.NewStyle()
				if idx == m.selectedVHostIndex {
					if m.focus == focusDetail {
						prefix = "> "
						rowStyle = m.theme.HintKey
					} else {
						prefix = "- "
						rowStyle = m.theme.MutedText
					}
					selectedPath = vh["path"]
				}
				detailLines = append(detailLines, prefix+rowStyle.Render(domain))
			}

			if end < len(m.vhosts) {
				detailLines = append(detailLines, m.theme.MutedText.Render("  ▼ ..."))
			} else {
				detailLines = append(detailLines, "")
			}
			detailLines = append(detailLines, "")
		}

		if selectedPath != "" {
			detailLines = append(detailLines, m.theme.MutedText.Render(fmt.Sprintf("Config: %s", selectedPath)), "")
		}

		detailLines = append(detailLines,
			"Commands:",
			fmt.Sprintf("  [%s] Add Virtual Host   [%s] Delete Selected",
				m.theme.HintKey.Render("a"),
				m.theme.HintKey.Render("d"),
			),
			focusHint,
		)

	case "Certificates":
		detailLines = append(detailLines,
			m.theme.PanelTitle.Render("SSL CERTIFICATES (LET'S ENCRYPT)"),
			divider,
		)

		if len(m.vhosts) == 0 {
			detailLines = append(detailLines, m.theme.MutedText.Render("No domains configured to manage SSL certificates."), "")
		} else {
			sslRoot := "/data/ssl"
			if m.config != nil {
				if v := m.config.GetString("nginx.ssl_root"); v != "" {
					sslRoot = v
				}
			}

			var selectedCertPath string
			maxVisible := clampInt(paneH-10, 4, 10)
			start, end := visibleWindow(m.selectedCertIndex, len(m.vhosts), maxVisible)
			if start > 0 {
				detailLines = append(detailLines, m.theme.MutedText.Render("  ▲ ..."))
			} else {
				detailLines = append(detailLines, "")
			}

			for idx := start; idx < end; idx++ {
				vh := m.vhosts[idx]
				domain := strings.TrimSuffix(vh["domain"], ".conf")
				certPath := filepath.Join(sslRoot, domain, "fullchain.pem")

				sslStatus := "HTTP Only"
				if _, err := os.Stat(certPath); err == nil {
					sslStatus = "HTTPS Enabled"
				}

				prefix := "  "
				rowStyle := lipgloss.NewStyle()
				if idx == m.selectedCertIndex {
					if m.focus == focusDetail {
						prefix = "> "
						rowStyle = m.theme.HintKey
					} else {
						prefix = "- "
						rowStyle = m.theme.MutedText
					}
					selectedCertPath = certPath
				}
				detailLines = append(detailLines, fmt.Sprintf("%s%s (%s)", prefix, rowStyle.Render(domain), m.theme.RenderStatusBadge(sslStatus)))
			}

			if end < len(m.vhosts) {
				detailLines = append(detailLines, m.theme.MutedText.Render("  ▼ ..."))
			} else {
				detailLines = append(detailLines, "")
			}
			detailLines = append(detailLines, "")

			if selectedCertPath != "" {
				if _, err := os.Stat(selectedCertPath); err == nil {
					detailLines = append(detailLines, m.theme.MutedText.Render(fmt.Sprintf("Cert: %s", selectedCertPath)), "")
				} else {
					detailLines = append(detailLines, m.theme.MutedText.Render("Cert: (None)"), "")
				}
			}
		}

		detailLines = append(detailLines,
			"Commands:",
			fmt.Sprintf("  [%s] Apply SSL (Let's Encrypt)  [%s] Renew Selected  [%s] Delete SSL",
				m.theme.HintKey.Render("a"),
				m.theme.HintKey.Render("r"),
				m.theme.HintKey.Render("d"),
			),
			focusHint,
		)
	}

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

func visibleWindow(selected, total, maxVisible int) (start, end int) {
	if total <= maxVisible {
		return 0, total
	}
	start = selected - maxVisible/2
	if start+maxVisible > total {
		start = total - maxVisible
	}
	if start < 0 {
		start = 0
	}
	end = start + maxVisible
	if end > total {
		end = total
	}
	return start, end
}
