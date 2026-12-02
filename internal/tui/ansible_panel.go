package tui

import (
	"fmt"
	"strconv"
	"strings"

	"OpsVault/internal/driver/ansible"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/viper"
)

var ansibleGlobalKeys = []string{
	"bin_path",
	"playbook_bin_path",
	"temp_dir",
}

// AnsibleModel manages the Ansible global settings and remote host inventory panel.
type AnsibleModel struct {
	theme           Theme
	width           int
	height          int
	focus           focusRegion
	configPath      string
	ansibleCfg      *ansible.Config
	selectedSidebar int // 0: Global Settings, 1..N: inventory groups
	selectedDetail  int
	dirty           bool
	loadErr         error
}

// NewAnsibleModel initializes an Ansible configuration panel sub-model.
func NewAnsibleModel(theme Theme, baseViper *viper.Viper) AnsibleModel {
	m := AnsibleModel{
		theme:      theme,
		width:      100,
		height:     24,
		focus:      focusSidebar,
		configPath: ansible.ResolveConfigFilePath(),
	}
	m.Reload(baseViper)
	return m
}

// Reload loads Ansible configuration from the resolved ansible.yaml path.
func (m *AnsibleModel) Reload(baseViper *viper.Viper) {
	if m.configPath == "" {
		m.configPath = ansible.ResolveConfigFilePath()
	}
	cfg, err := ansible.LoadConfigFromFile(m.configPath, baseViper)
	if err != nil {
		m.loadErr = err
		m.ansibleCfg = &ansible.Config{
			BinPath:         "ansible",
			PlaybookBinPath: "ansible-playbook",
			TempDir:         "./ansible_tmp",
		}
	} else {
		m.loadErr = nil
		m.ansibleCfg = cfg
	}
	m.dirty = false
	m.clampSelections()
}

// SetSize updates the panel dimensions.
func (m *AnsibleModel) SetSize(width, height int) {
	if width <= 0 {
		width = 100
	} else if width < 56 {
		width = 56
	}
	if height <= 0 {
		height = 24
	} else if height < 14 {
		height = 14
	}
	m.width = width
	m.height = height
}

// SetFocus updates the active focus region.
func (m *AnsibleModel) SetFocus(focus focusRegion) {
	m.focus = focus
}

// SetConfigPath overrides the target ansible.yaml path (useful for testing).
func (m *AnsibleModel) SetConfigPath(path string) {
	m.configPath = path
}

// ConfigPath returns the active ansible.yaml file path.
func (m AnsibleModel) ConfigPath() string {
	return m.configPath
}

// Config returns the current in-memory Ansible configuration.
func (m AnsibleModel) Config() *ansible.Config {
	return m.ansibleCfg
}

// IsDirty reports whether there are unsaved changes.
func (m AnsibleModel) IsDirty() bool {
	return m.dirty
}

// IsGlobalSelected returns true when the sidebar cursor is on Global Settings.
func (m AnsibleModel) IsGlobalSelected() bool {
	return m.selectedSidebar == 0
}

// SelectedSidebar returns the current sidebar index.
func (m AnsibleModel) SelectedSidebar() int {
	return m.selectedSidebar
}

// SetSelectedSidebar selects a sidebar entry and resets detail cursor.
func (m *AnsibleModel) SetSelectedSidebar(idx int) {
	total := m.sidebarLen()
	m.selectedSidebar = clampInt(idx, 0, total-1)
	m.selectedDetail = 0
}

// SelectedDetail returns the current detail item index.
func (m AnsibleModel) SelectedDetail() int {
	return m.selectedDetail
}

// SetSelectedDetail selects a detail item within the active sidebar group.
func (m *AnsibleModel) SetSelectedDetail(idx int) {
	total := m.detailLen()
	if total == 0 {
		m.selectedDetail = 0
		return
	}
	m.selectedDetail = clampInt(idx, 0, total-1)
}

func (m AnsibleModel) sidebarLen() int {
	if m.ansibleCfg == nil {
		return 1
	}
	return 1 + len(m.ansibleCfg.Groups)
}

func (m AnsibleModel) detailLen() int {
	if m.selectedSidebar == 0 {
		return len(ansibleGlobalKeys)
	}
	grp, _, ok := m.SelectedGroup()
	if !ok {
		return 0
	}
	return len(grp.Hosts)
}

func (m *AnsibleModel) clampSelections() {
	m.selectedSidebar = clampInt(m.selectedSidebar, 0, m.sidebarLen()-1)
	dLen := m.detailLen()
	if dLen == 0 {
		m.selectedDetail = 0
	} else {
		m.selectedDetail = clampInt(m.selectedDetail, 0, dLen-1)
	}
}

// MoveSelection moves sidebar or detail selection by dir (+1 or -1).
func (m *AnsibleModel) MoveSelection(dir int) {
	if m.focus == focusSidebar {
		listLen := m.sidebarLen()
		m.selectedSidebar += dir
		if m.selectedSidebar < 0 {
			m.selectedSidebar = listLen - 1
		} else if m.selectedSidebar >= listLen {
			m.selectedSidebar = 0
		}
		m.selectedDetail = 0
		return
	}
	if m.focus == focusDetail {
		listLen := m.detailLen()
		if listLen == 0 {
			return
		}
		m.selectedDetail += dir
		if m.selectedDetail < 0 {
			m.selectedDetail = listLen - 1
		} else if m.selectedDetail >= listLen {
			m.selectedDetail = 0
		}
	}
}

// SelectedGroup returns the active host group and its index in Groups slice.
func (m AnsibleModel) SelectedGroup() (*ansible.GroupConfig, int, bool) {
	if m.ansibleCfg == nil || m.selectedSidebar <= 0 {
		return nil, -1, false
	}
	idx := m.selectedSidebar - 1
	if idx < 0 || idx >= len(m.ansibleCfg.Groups) {
		return nil, -1, false
	}
	return &m.ansibleCfg.Groups[idx], idx, true
}

// SelectedHost returns the active host entry and its index within the selected group.
func (m AnsibleModel) SelectedHost() (*ansible.HostConfig, int, bool) {
	grp, _, ok := m.SelectedGroup()
	if !ok || m.selectedDetail < 0 || m.selectedDetail >= len(grp.Hosts) {
		return nil, -1, false
	}
	return &grp.Hosts[m.selectedDetail], m.selectedDetail, true
}

// SelectedGlobalKey returns the selected global key name and its current value.
func (m AnsibleModel) SelectedGlobalKey() (string, string, bool) {
	if !m.IsGlobalSelected() || m.ansibleCfg == nil {
		return "", "", false
	}
	if m.selectedDetail < 0 || m.selectedDetail >= len(ansibleGlobalKeys) {
		return "", "", false
	}
	key := ansibleGlobalKeys[m.selectedDetail]
	return key, m.globalFieldValue(key), true
}

func (m AnsibleModel) globalFieldValue(key string) string {
	if m.ansibleCfg == nil {
		return ""
	}
	switch key {
	case "bin_path":
		return m.ansibleCfg.BinPath
	case "playbook_bin_path":
		return m.ansibleCfg.PlaybookBinPath
	case "temp_dir":
		return m.ansibleCfg.TempDir
	default:
		return ""
	}
}

// SetGlobalField updates a global Ansible setting and marks the config dirty.
func (m *AnsibleModel) SetGlobalField(key, val string) {
	if m.ansibleCfg == nil {
		return
	}
	trimmed := strings.TrimSpace(val)
	switch key {
	case "bin_path":
		m.ansibleCfg.BinPath = trimmed
	case "playbook_bin_path":
		m.ansibleCfg.PlaybookBinPath = trimmed
	case "temp_dir":
		m.ansibleCfg.TempDir = trimmed
	default:
		return
	}
	m.dirty = true
}

// AddGroup appends a new host group if non-empty and not duplicate, and selects it.
func (m *AnsibleModel) AddGroup(name string) bool {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" || m.ansibleCfg == nil {
		return false
	}
	for _, g := range m.ansibleCfg.Groups {
		if g.Name == trimmed {
			return false
		}
	}
	m.ansibleCfg.Groups = append(m.ansibleCfg.Groups, ansible.GroupConfig{
		Name:  trimmed,
		Hosts: []ansible.HostConfig{},
	})
	m.selectedSidebar = len(m.ansibleCfg.Groups)
	m.selectedDetail = 0
	m.dirty = true
	return true
}

// DeleteSelectedGroup removes the currently selected host group.
func (m *AnsibleModel) DeleteSelectedGroup() bool {
	_, idx, ok := m.SelectedGroup()
	if !ok {
		return false
	}
	m.ansibleCfg.Groups = append(m.ansibleCfg.Groups[:idx], m.ansibleCfg.Groups[idx+1:]...)
	m.clampSelections()
	m.dirty = true
	return true
}

// UpsertHost inserts or updates a host in the given group index.
// When hostIdx < 0, the host is appended.
func (m *AnsibleModel) UpsertHost(groupIdx, hostIdx int, host ansible.HostConfig) bool {
	if m.ansibleCfg == nil || groupIdx < 0 || groupIdx >= len(m.ansibleCfg.Groups) {
		return false
	}
	if strings.TrimSpace(host.IP) == "" {
		return false
	}
	if host.Port <= 0 {
		host.Port = 22
	}
	if strings.TrimSpace(host.User) == "" {
		host.User = "root"
	}
	hosts := m.ansibleCfg.Groups[groupIdx].Hosts
	if hostIdx >= 0 && hostIdx < len(hosts) {
		hosts[hostIdx] = host
		m.selectedDetail = hostIdx
	} else {
		hosts = append(hosts, host)
		m.selectedDetail = len(hosts) - 1
	}
	m.ansibleCfg.Groups[groupIdx].Hosts = hosts
	m.selectedSidebar = groupIdx + 1
	m.dirty = true
	return true
}

// DeleteSelectedHost removes the currently selected host from its group.
func (m *AnsibleModel) DeleteSelectedHost() bool {
	grp, grpIdx, ok := m.SelectedGroup()
	if !ok || m.selectedDetail < 0 || m.selectedDetail >= len(grp.Hosts) {
		return false
	}
	m.ansibleCfg.Groups[grpIdx].Hosts = append(grp.Hosts[:m.selectedDetail], grp.Hosts[m.selectedDetail+1:]...)
	m.clampSelections()
	m.dirty = true
	return true
}

// Save writes the current Ansible configuration to ansible.yaml.
func (m *AnsibleModel) Save() error {
	if m.configPath == "" {
		m.configPath = ansible.ResolveConfigFilePath()
	}
	if err := ansible.SaveConfigToFile(m.configPath, m.ansibleCfg); err != nil {
		return err
	}
	m.dirty = false
	return nil
}

// View renders the Ansible groups sidebar and remote host / settings details.
func (m AnsibleModel) View() string {
	sidebarW, detailW := splitPaneWidths(m.width)
	paneH := clampInt(m.height-4, 16, 26)

	sidebarTitle := "Ansible Inventory"
	if m.dirty {
		sidebarTitle += " *"
	}
	sidebarLines := []string{
		m.theme.PanelTitle.Render(sidebarTitle),
		m.theme.Divider.Render(strings.Repeat("-", clampInt(sidebarW-6, 12, 26))),
		"",
	}

	sidebarEntries := m.sidebarLabels()
	selIdx := clampInt(m.selectedSidebar, 0, len(sidebarEntries)-1)
	maxSideVisible := clampInt(paneH-6, 8, len(sidebarEntries))
	sideStart, sideEnd := visibleWindow(selIdx, len(sidebarEntries), maxSideVisible)
	for idx := sideStart; idx < sideEnd; idx++ {
		label := sidebarEntries[idx]
		if idx == selIdx {
			if m.focus == focusSidebar {
				sidebarLines = append(sidebarLines, m.theme.SelectedRow.Render("> "+label))
			} else {
				sidebarLines = append(sidebarLines, m.theme.ActiveRow.Render("* "+label))
			}
		} else {
			sidebarLines = append(sidebarLines, "  "+label)
		}
	}

	detailLines := m.renderDetailLines(detailW, paneH)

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

func (m AnsibleModel) sidebarLabels() []string {
	labels := []string{"Global Settings"}
	if m.ansibleCfg != nil {
		for _, g := range m.ansibleCfg.Groups {
			labels = append(labels, fmt.Sprintf("[%s] (%d)", g.Name, len(g.Hosts)))
		}
	}
	return labels
}

func (m AnsibleModel) renderDetailLines(detailW, paneH int) []string {
	var title string
	if m.IsGlobalSelected() {
		title = "ANSIBLE GLOBAL SETTINGS"
	} else if grp, _, ok := m.SelectedGroup(); ok {
		title = fmt.Sprintf("GROUP: %s (%d hosts)", strings.ToUpper(grp.Name), len(grp.Hosts))
	} else {
		title = "ANSIBLE INVENTORY"
	}

	detailLines := []string{
		m.theme.PanelTitle.Render(title),
		m.theme.MutedText.Render("File: " + m.configPath),
		m.theme.Divider.Render(strings.Repeat("-", clampInt(detailW-6, 20, 56))),
	}

	if m.loadErr != nil {
		detailLines = append(detailLines, m.theme.ErrorText.Render("Load warning: "+m.loadErr.Error()))
	}

	maxItemVisible := clampInt(paneH-9, 1, 16)
	if m.IsGlobalSelected() {
		selIdx := clampInt(m.selectedDetail, 0, len(ansibleGlobalKeys)-1)
		for idx, k := range ansibleGlobalKeys {
			line := fmt.Sprintf("%-20s : %s", k, m.globalFieldValue(k))
			detailLines = append(detailLines, m.renderDetailRow(idx == selIdx, line))
		}
	} else if grp, _, ok := m.SelectedGroup(); ok {
		if len(grp.Hosts) == 0 {
			detailLines = append(detailLines, m.theme.MutedText.Render("No hosts configured in this group. Press [a] to add a remote host."))
		} else {
			selIdx := clampInt(m.selectedDetail, 0, len(grp.Hosts)-1)
			start, end := visibleWindow(selIdx, len(grp.Hosts), minInt(maxItemVisible, len(grp.Hosts)))
			for idx := start; idx < end; idx++ {
				h := grp.Hosts[idx]
				line := formatHostSummary(h)
				detailLines = append(detailLines, m.renderDetailRow(idx == selIdx, line))
			}
		}
	}

	for len(detailLines) < paneH-6 {
		detailLines = append(detailLines, "")
	}

	hints := m.renderHints()
	detailLines = append(detailLines, hints...)
	return detailLines
}

func (m AnsibleModel) renderDetailRow(selected bool, line string) string {
	if !selected {
		return "  " + line
	}
	if m.focus == focusDetail {
		return m.theme.SelectedRow.Render("> " + line)
	}
	return m.theme.HintKey.Render("  " + line)
}

func (m AnsibleModel) renderHints() []string {
	if m.focus == focusSidebar {
		return []string{
			"",
			m.theme.MutedText.Render("[Enter/Tab] Manage items  [a] Add group  [d] Delete group"),
			m.theme.MutedText.Render("[p] Ping selected group   [s] Save ansible.yaml"),
		}
	}
	if m.IsGlobalSelected() {
		return []string{
			"",
			m.theme.MutedText.Render("[Enter] Edit setting  [Esc] Back to sidebar  [s] Save ansible.yaml"),
		}
	}
	return []string{
		"",
		m.theme.MutedText.Render("[a] Add host  [Enter] Edit host  [d] Delete host"),
		m.theme.MutedText.Render("[p] Ping group  [Esc] Back  [s] Save ansible.yaml"),
	}
}

func formatHostSummary(h ansible.HostConfig) string {
	port := h.Port
	if port == 0 {
		port = 22
	}
	user := h.User
	if user == "" {
		user = "root"
	}
	auth := "none"
	switch {
	case h.SSHPrivateKey != "" && h.SSHPassword != "":
		auth = "key+pwd"
	case h.SSHPrivateKey != "":
		auth = "key:" + h.SSHPrivateKey
	case h.SSHPassword != "":
		auth = "pwd:***"
	}
	summary := fmt.Sprintf("%s@%s:%d  [%s]", user, h.IP, port, auth)
	if h.PythonInterpreter != "" {
		summary += " py:" + h.PythonInterpreter
	}
	return summary
}

func parseHostPort(raw string, fallback int) int {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n <= 0 || n > 65535 {
		return fallback
	}
	return n
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
