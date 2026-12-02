package tui

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"OpsVault/internal/driver"
	"OpsVault/internal/system"
	"OpsVault/pkg/fileutil"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/docker/docker/client"
	"github.com/spf13/viper"
)

const refreshInterval = 5 * time.Second

type focusRegion int

const (
	focusSidebar focusRegion = iota
	focusDetail
	focusDrawer
)

type drawerMode int

const (
	drawerHidden drawerMode = iota
	drawerTasks
	drawerLogs
)

type StatusProvider interface {
	Statuses() ([]driver.ServiceStatus, error)
}

type StaticStatusProvider map[string]driver.ServiceStatus

func (p StaticStatusProvider) Statuses() ([]driver.ServiceStatus, error) {
	names := make([]string, 0, len(p))
	for name := range p {
		names = append(names, name)
	}
	sort.Strings(names)
	services := make([]driver.ServiceStatus, 0, len(names))
	for _, name := range names {
		services = append(services, p[name])
	}
	return services, nil
}

type refreshTickMsg struct{}

type statusesLoadedMsg struct {
	services []driver.ServiceStatus
	err      error
}

type doctorFinishedMsg struct {
	items []system.DiagnosticItem
	err   error
}

type LogLineMsg struct {
	Line string
}

// RootModel coordinates tabs, sub-models, modal dialogs, drawer output, and global shortcuts.
type RootModel struct {
	active       int
	tabs         []string
	width        int
	height       int
	provider     StatusProvider
	services     []driver.ServiceStatus
	lastErr      error
	focus        focusRegion
	drawerMode   drawerMode
	registry     []ServiceRef
	dockerClient *client.Client
	config       *viper.Viper
	nginxVHosts  []map[string]string

	// Kept for backward compatibility with existing unit tests.
	selectedConfigCategory int
	selectedConfigItem     int
	textInputState         string
	textInputValue         string

	theme       Theme
	keys        KeyMap
	help        help.Model
	taskSpinner spinner.Model
	taskRunning bool

	dashboard   DashboardModel
	nginx       NginxModel
	docker      DockerModel
	doctor      DoctorModel
	configPanel ConfigModel
	drawer      DrawerModel
	modal       ModalModel
}

// NewRootModel constructs the root TUI model with default adaptive theme and sub-models.
func NewRootModel(provider ...StatusProvider) RootModel {
	var statusProvider StatusProvider = StaticStatusProvider{}
	if len(provider) > 0 && provider[0] != nil {
		statusProvider = provider[0]
	}

	theme := DefaultTheme()
	keys := DefaultKeyMap()
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(theme.Primary)

	m := RootModel{
		tabs:        []string{"Dashboard", "Nginx", "Docker", "Doctor", "Config"},
		width:       100,
		height:      32,
		focus:       focusSidebar,
		theme:       theme,
		keys:        keys,
		help:        NewHelpModel(theme),
		taskSpinner: sp,
		drawer:      NewDrawerModel(theme),
		modal:       NewModalModel(theme),
		doctor:      NewDoctorModel(theme),
		nginx:       NewNginxModel(theme),
		docker:      NewDockerModel(theme),
	}

	if rt, ok := statusProvider.(RuntimeStatusProvider); ok {
		m.provider = rt
		m.config = rt.config
		m.registry = rt.Services()
		m.dockerClient, _ = rt.dockerFactory()
	} else {
		m.provider = statusProvider
		m.registry = []ServiceRef{
			{Name: "nginx"},
			{Name: "mysql"},
			{Name: "redis"},
			{Name: "rocketmq"},
			{Name: "rabbitmq"},
			{Name: "postgres"},
			{Name: "elk"},
			{Name: "jenkins"},
			{Name: "gitlab"},
			{Name: "minio"},
			{Name: "nacos"},
		}
	}

	m.dashboard = NewDashboardModel(theme, m.registry)
	m.configPanel = NewConfigModel(theme, m.config)
	m.recalcLayout()
	m.syncSubModels()
	return m
}

func (m *RootModel) Init() tea.Cmd {
	return tea.Batch(m.loadStatuses(), tickRefresh())
}

func (m *RootModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.recalcLayout()
		return m, nil

	case spinner.TickMsg:
		var cmds []tea.Cmd
		if m.doctor.IsRunning() {
			if cmd := m.doctor.Update(msg); cmd != nil {
				cmds = append(cmds, cmd)
			}
		}
		if m.taskRunning {
			var cmd tea.Cmd
			m.taskSpinner, cmd = m.taskSpinner.Update(msg)
			if cmd != nil {
				cmds = append(cmds, cmd)
			}
		}
		return m, tea.Batch(cmds...)

	case tea.KeyMsg:
		// Modal intercepts all keystrokes while active so global shortcuts are suppressed.
		if m.modal.IsActive() {
			res, cmd := m.modal.Update(msg)
			switch res.Action {
			case modalActionSubmitted:
				m.textInputState = res.State
				m.textInputValue = res.Value
				return m.handleInputSubmit()
			case modalActionConfirmed:
				if res.ConfirmCmd != nil {
					spinCmd := m.startTaskDrawer(drawerTasks, "Executing dangerous action...")
					return m, tea.Batch(res.ConfirmCmd, spinCmd)
				}
			}
			return m, cmd
		}

		// When drawer has focus, forward scroll/page keys to its viewport.
		if m.focus == focusDrawer && m.drawerMode != drawerHidden {
			switch msg.Type {
			case tea.KeyUp, tea.KeyDown, tea.KeyPgUp, tea.KeyPgDown:
				return m, m.drawer.Update(msg)
			}
			if msg.String() == "k" || msg.String() == "j" {
				return m, m.drawer.Update(msg)
			}
		}

		// When Doctor tab is active, forward scroll keys to its viewport.
		if m.active == 3 && m.focus != focusDrawer {
			switch msg.Type {
			case tea.KeyUp, tea.KeyDown, tea.KeyPgUp, tea.KeyPgDown, tea.KeyHome, tea.KeyEnd:
				return m, m.doctor.Update(msg)
			}
		}

		if key.Matches(msg, m.keys.Quit) {
			return m, tea.Quit
		}
		if key.Matches(msg, m.keys.Help) {
			m.help.ShowAll = !m.help.ShowAll
			m.recalcLayout()
			return m, nil
		}
		if idx, ok := m.keys.MatchTabJump(msg); ok {
			return m.switchToTab(idx)
		}
		if key.Matches(msg, m.keys.Focus) {
			m.cycleFocus()
			m.syncSubModels()
			return m, nil
		}
		if key.Matches(msg, m.keys.PrevTab) {
			if m.active > 0 {
				return m.switchToTab(m.active - 1)
			}
			return m, nil
		}
		if key.Matches(msg, m.keys.NextTab) {
			if m.active < len(m.tabs)-1 {
				return m.switchToTab(m.active + 1)
			}
			return m, nil
		}
		if key.Matches(msg, m.keys.Up) {
			m.moveSelection(-1)
			return m, nil
		}
		if key.Matches(msg, m.keys.Down) {
			m.moveSelection(1)
			return m, nil
		}
		if key.Matches(msg, m.keys.Back) {
			if m.focus == focusDetail {
				m.focus = focusSidebar
				m.syncSubModels()
				return m, nil
			}
			if m.drawerMode != drawerHidden {
				m.drawerMode = drawerHidden
				m.drawer.SetMode(drawerHidden)
				if m.focus == focusDrawer {
					m.focus = focusSidebar
				}
				m.recalcLayout()
				m.syncSubModels()
				return m, nil
			}
		}

		return m.handleShortcuts(msg)

	case refreshTickMsg:
		return m, m.loadStatuses()

	case statusesLoadedMsg:
		m.lastErr = msg.err
		if msg.err == nil {
			m.services = msg.services
			if nginxSvc := m.findRegistry("nginx"); nginxSvc != nil {
				if vh, ok := nginxSvc.Driver.(driver.VHostManager); ok {
					if list, err := vh.ListVHosts(); err == nil {
						m.nginxVHosts = list
					}
				}
			}
		}
		m.syncSubModels()
		return m, tickRefresh()

	case doctorFinishedMsg:
		if msg.err != nil {
			m.doctor.Stop()
			m.lastErr = msg.err
		} else {
			m.doctor.SetResults(msg.items)
		}
		return m, nil

	case taskFinishedMsg:
		m.taskRunning = false
		m.drawer.SetContent(msg.Output)
		if msg.Err != nil {
			m.lastErr = msg.Err
		}
		return m, m.loadStatuses()

	case LogLineMsg:
		if m.drawerMode == drawerTasks {
			m.drawer.AppendLine(msg.Line)
		}
		return m, nil
	}
	return m, nil
}

func (m *RootModel) View() string {
	if m.modal.IsActive() {
		return m.modal.View()
	}

	tabs := make([]string, 0, len(m.tabs))
	for i, item := range m.tabs {
		label := fmt.Sprintf("%d:%s", i+1, item)
		if i == m.active {
			tabs = append(tabs, m.theme.TabActive.Render(label))
		} else {
			tabs = append(tabs, m.theme.TabInactive.Render(label))
		}
	}
	tabBar := lipgloss.JoinHorizontal(lipgloss.Top, tabs...)

	var body string
	switch m.active {
	case 0:
		body = m.dashboard.View()
	case 1:
		body = m.nginx.View()
	case 2:
		body = m.docker.View()
	case 3:
		body = m.doctor.View()
	default:
		body = m.configPanel.View()
	}

	sections := []string{
		m.theme.Header.Render("OpsVault Operations Console"),
		tabBar,
		body,
	}

	if m.drawerMode != drawerHidden {
		spinnerPrefix := ""
		if m.taskRunning {
			spinnerPrefix = m.taskSpinner.View()
		}
		sections = append(sections, m.drawer.View(spinnerPrefix))
	}

	sections = append(sections, m.help.View(m.keys))
	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

func (m *RootModel) recalcLayout() {
	w := m.width
	h := m.height
	if w <= 0 {
		w = 100
	}
	if h <= 0 {
		h = 32
	}

	helpH := 1
	if m.help.ShowAll {
		helpH = 5
	}

	drawerH := 0
	if m.drawerMode != drawerHidden {
		drawerH = clampInt(h*30/100, 8, 16)
		m.drawer.SetSize(w, drawerH)
	}

	bodyH := h - 4 - helpH - drawerH
	if bodyH < 6 {
		bodyH = 6
	}

	m.dashboard.SetSize(w, bodyH)
	m.nginx.SetSize(w, bodyH)
	m.docker.SetSize(w, bodyH)
	m.doctor.SetSize(w, bodyH)
	m.configPanel.SetSize(w, bodyH)
	m.modal.SetSize(w, h)
	m.help.Width = w
}

func (m *RootModel) syncSubModels() {
	m.dashboard.SetFocused(m.active == 0 && m.focus != focusDrawer)
	m.dashboard.SetData(m.registry, m.services, m.config, m.lastErr)

	m.nginx.SetFocus(m.focus)
	m.nginx.SetData(m.findService("nginx"), m.nginxVHosts, m.config)

	m.docker.SetFocus(m.focus)
	m.docker.SetData(m.registry, m.services, m.config)

	m.configPanel.SetFocus(m.focus)
	m.configPanel.SetConfig(m.config)
	m.selectedConfigCategory = m.configPanel.SelectedCategory()
	m.selectedConfigItem = m.configPanel.SelectedItem()

	m.drawer.SetFocused(m.focus == focusDrawer)
}

func (m *RootModel) switchToTab(idx int) (tea.Model, tea.Cmd) {
	if idx < 0 || idx >= len(m.tabs) {
		return m, nil
	}
	m.active = idx
	m.resetSubNavigation()
	m.syncSubModels()
	if m.active == 3 && !m.doctor.HasResults() {
		spinCmd := m.doctor.Start()
		return m, tea.Batch(m.runDiagnosticsCmd(), spinCmd)
	}
	return m, nil
}

func (m *RootModel) startTaskDrawer(mode drawerMode, initialText string) tea.Cmd {
	m.drawerMode = mode
	m.drawer.SetMode(mode)
	m.drawer.SetContent(initialText)
	m.taskRunning = true
	m.recalcLayout()
	m.syncSubModels()
	return m.taskSpinner.Tick
}

func (m *RootModel) loadStatuses() tea.Cmd {
	return func() tea.Msg {
		services, err := m.provider.Statuses()
		return statusesLoadedMsg{services: services, err: err}
	}
}

func (m *RootModel) findService(name string) *driver.ServiceStatus {
	for i := range m.services {
		if m.services[i].Name == name {
			service := m.services[i]
			return &service
		}
	}
	return nil
}

func (m *RootModel) findRegistry(name string) *ServiceRef {
	for i := range m.registry {
		if m.registry[i].Name == name {
			return &m.registry[i]
		}
	}
	return nil
}

func (m *RootModel) cycleFocus() {
	if m.drawerMode == drawerHidden {
		if m.focus == focusSidebar {
			m.focus = focusDetail
		} else {
			m.focus = focusSidebar
		}
		return
	}
	switch m.focus {
	case focusSidebar:
		m.focus = focusDetail
	case focusDetail:
		m.focus = focusDrawer
	case focusDrawer:
		m.focus = focusSidebar
	}
}

func (m *RootModel) resetSubNavigation() {
	m.focus = focusSidebar
	m.dashboard.SetCursor(0)
	m.nginx.SetSubMode(0)
	m.docker.SetSelectedIndex(0)
	m.configPanel.SetSelectedCategory(0)
	m.selectedConfigCategory = 0
	m.selectedConfigItem = 0
	m.modal.Close()
}

func (m *RootModel) handleInputSubmit() (tea.Model, tea.Cmd) {
	state := m.textInputState
	val := m.textInputValue
	m.textInputState = ""
	m.textInputValue = ""

	if strings.HasPrefix(state, "config|") {
		configKey := strings.TrimPrefix(state, "config|")
		if m.config != nil {
			if strings.Contains(configKey, "port") || strings.HasSuffix(configKey, "_workers") || configKey == "gitlab.puma_workers" {
				if intVal, err := strconv.Atoi(val); err == nil {
					m.config.Set(configKey, intVal)
				} else {
					m.config.Set(configKey, val)
				}
			} else {
				m.config.Set(configKey, val)
			}
		}
		m.syncSubModels()
		return m, nil
	}

	switch state {
	case "vhost_domain":
		if val == "" {
			return m, nil
		}
		wwwRoot := "/data/wwwroot"
		if m.config != nil && m.config.GetString("nginx.www_root") != "" {
			wwwRoot = m.config.GetString("nginx.www_root")
		}
		cmd := m.modal.OpenInput(
			"vhost_root|"+val,
			fmt.Sprintf("Enter Virtual Host Root Directory (Domain: %s):", val),
			filepath.Join(wwwRoot, val),
			"/data/wwwroot/example.com",
		)
		return m, cmd

	default:
		if strings.HasPrefix(state, "vhost_root|") {
			domain := strings.TrimPrefix(state, "vhost_root|")
			root := val
			if root == "" {
				wwwRoot := "/data/wwwroot"
				if m.config != nil && m.config.GetString("nginx.www_root") != "" {
					wwwRoot = m.config.GetString("nginx.www_root")
				}
				root = filepath.Join(wwwRoot, domain)
			}
			svc := m.findRegistry("nginx")
			if svc == nil {
				return m, nil
			}
			spinCmd := m.startTaskDrawer(drawerTasks, fmt.Sprintf("Adding Virtual Host for %s...", domain))
			actionCmd := runAction(m.config, m.dockerClient, *svc, Action{ID: "vhost_add"}, map[string]string{
				"domain": domain,
				"root":   root,
			})
			return m, tea.Batch(actionCmd, spinCmd)
		}

		if state == "ssl_apply_domain" {
			if val == "" {
				return m, nil
			}
			svc := m.findRegistry("nginx")
			if svc == nil {
				return m, nil
			}
			spinCmd := m.startTaskDrawer(drawerTasks, fmt.Sprintf("Applying SSL certificate for %s...", val))
			actionCmd := runAction(m.config, m.dockerClient, *svc, Action{ID: "ssl_apply"}, map[string]string{
				"domain": val,
			})
			return m, tea.Batch(actionCmd, spinCmd)
		}
	}
	return m, nil
}

func (m *RootModel) handleShortcuts(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.active == 3 {
		return m.handleDoctorShortcuts(msg)
	}
	if m.active == 4 {
		return m.handleConfigShortcuts(msg)
	}

	var selectedSvc ServiceRef
	var hasSvc bool

	switch m.active {
	case 0:
		selectedSvc, hasSvc = m.dashboard.SelectedService()
	case 1:
		if m.nginx.SubMode() == 0 {
			if reg := m.findRegistry("nginx"); reg != nil {
				selectedSvc = *reg
				hasSvc = true
			}
		}
	case 2:
		selectedSvc, hasSvc = m.docker.SelectedService()
	}

	if !hasSvc {
		if m.active == 1 {
			return m.handleNginxSubModeShortcuts(msg)
		}
		return m, nil
	}

	return m.handleServiceActionShortcuts(msg, selectedSvc)
}

func (m *RootModel) handleDoctorShortcuts(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if key.Matches(msg, m.keys.Restart) {
		spinCmd := m.doctor.Start()
		return m, tea.Batch(m.runDiagnosticsCmd(), spinCmd)
	}
	if msg.String() == "p" {
		m.doctor.ToggleOccupiedOnly()
		return m, nil
	}
	return m, nil
}

func (m *RootModel) handleConfigShortcuts(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if key.Matches(msg, m.keys.Enter) {
		if m.focus == focusSidebar {
			m.focus = focusDetail
			m.configPanel.SetSelectedItem(0)
			m.syncSubModels()
			return m, nil
		}
		if m.focus == focusDetail {
			if configKey, ok := m.configPanel.SelectedKey(); ok {
				curVal := ""
				if m.config != nil {
					curVal = m.config.GetString(configKey)
				}
				cmd := m.modal.OpenInput(
					"config|"+configKey,
					fmt.Sprintf("Enter new value for %s:", configKey),
					curVal,
					"value",
				)
				return m, cmd
			}
		}
	}

	if key.Matches(msg, m.keys.Start) {
		spinCmd := m.startTaskDrawer(drawerTasks, "Saving configurations to configs/default.yaml...")
		saveCmd := func() tea.Msg {
			var err error
			if m.config != nil {
				if m.config.ConfigFileUsed() != "" {
					err = m.config.WriteConfig()
				} else {
					targetPath := fileutil.GetDefaultWriteConfigPath()
					if errDir := fileutil.EnsureDir(filepath.Dir(targetPath), 0755); errDir == nil {
						err = m.config.WriteConfigAs(targetPath)
						if err == nil {
							m.config.SetConfigFile(targetPath)
						}
					} else {
						err = errDir
					}
				}
			}
			output := "Configuration successfully saved."
			if err != nil {
				output = fmt.Sprintf("Error saving configuration: %v", err)
			}
			return taskFinishedMsg{
				ServiceName: "config",
				ActionName:  "save",
				Output:      output,
				Err:         err,
			}
		}
		return m, tea.Batch(saveCmd, spinCmd)
	}
	return m, nil
}

func (m *RootModel) handleNginxSubModeShortcuts(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.nginx.SubMode() {
	case 1:
		switch {
		case key.Matches(msg, m.keys.Add):
			cmd := m.modal.OpenInput("vhost_domain", "Enter Virtual Host Domain Name:", "", "example.com")
			return m, cmd
		case key.Matches(msg, m.keys.Uninstall):
			if vh, ok := m.nginx.SelectedVHost(); ok {
				domain := vh["domain"]
				m.modal.OpenConfirm(
					fmt.Sprintf("DANGER: Delete VHost for %s (website files will not be deleted)?", domain),
					func() tea.Cmd {
						svc := m.findRegistry("nginx")
						if svc == nil {
							return nil
						}
						return runAction(m.config, m.dockerClient, *svc, Action{ID: "vhost_del"}, map[string]string{
							"domain":      domain,
							"delete-root": "false",
						})
					},
				)
				return m, nil
			}
		}
	case 2:
		switch {
		case key.Matches(msg, m.keys.Add):
			cmd := m.modal.OpenInput("ssl_apply_domain", "Enter Domain Name for Let's Encrypt SSL:", "", "example.com")
			return m, cmd
		case key.Matches(msg, m.keys.Restart):
			if vh, ok := m.nginx.SelectedCertVHost(); ok {
				domain := vh["domain"]
				svc := m.findRegistry("nginx")
				if svc == nil {
					return m, nil
				}
				spinCmd := m.startTaskDrawer(drawerTasks, fmt.Sprintf("Renewing SSL for %s...", domain))
				actionCmd := runAction(m.config, m.dockerClient, *svc, Action{ID: "ssl_renew"}, map[string]string{
					"domain": domain,
				})
				return m, tea.Batch(actionCmd, spinCmd)
			}
		case key.Matches(msg, m.keys.Uninstall):
			if vh, ok := m.nginx.SelectedCertVHost(); ok {
				domain := vh["domain"]
				m.modal.OpenConfirm(
					fmt.Sprintf("DANGER: Delete SSL Certificate for %s?", domain),
					func() tea.Cmd {
						svc := m.findRegistry("nginx")
						if svc == nil {
							return nil
						}
						return runAction(m.config, m.dockerClient, *svc, Action{ID: "ssl_delete"}, map[string]string{
							"domain": domain,
						})
					},
				)
				return m, nil
			}
		}
	}
	return m, nil
}

func (m *RootModel) handleServiceActionShortcuts(msg tea.KeyMsg, selectedSvc ServiceRef) (tea.Model, tea.Cmd) {
	var actionID ActionID
	switch msg.String() {
	case "s":
		actionID = ActionStart
	case "x":
		actionID = ActionStop
	case "r":
		actionID = ActionRestart
	case "c":
		actionID = ActionReload
	case "u":
		actionID = ActionUpgrade
	case "i":
		actionID = ActionInstall
	case "l":
		actionID = ActionLogs
	case "d":
		actionID = ActionUninstall
	case "v":
		if selectedSvc.Name == "rocketmq" {
			spinCmd := m.startTaskDrawer(drawerTasks, "Querying RocketMQ broker version...")
			actionCmd := runAction(m.config, m.dockerClient, selectedSvc, Action{ID: ActionVersion, Label: "Version Query"}, nil)
			return m, tea.Batch(actionCmd, spinCmd)
		}
	case "q":
		if selectedSvc.Name == "rocketmq" {
			spinCmd := m.startTaskDrawer(drawerTasks, "Querying RocketMQ DLQ stats...")
			actionCmd := runAction(m.config, m.dockerClient, selectedSvc, Action{ID: ActionDLQStat, Label: "DLQ Stats"}, nil)
			return m, tea.Batch(actionCmd, spinCmd)
		}
	case "t":
		m.drawerMode = drawerTasks
		m.drawer.SetMode(drawerTasks)
		m.recalcLayout()
		m.syncSubModels()
		return m, nil
	}

	if actionID == "" {
		if key.Matches(msg, m.keys.Enter) {
			if m.active == 0 {
				if selectedSvc.Name == "nginx" {
					m.active = 1
				} else {
					m.active = 2
					dockServices := filterDockerServices(m.services)
					for idx, ds := range dockServices {
						if ds.Name == selectedSvc.Name {
							m.docker.SetSelectedIndex(idx)
							break
						}
					}
				}
				m.focus = focusSidebar
				m.syncSubModels()
				return m, nil
			} else if m.active == 1 && m.focus == focusSidebar {
				m.focus = focusDetail
				m.syncSubModels()
				return m, nil
			}
		}
		return m, nil
	}

	statusPtr := m.findService(selectedSvc.Name)
	if statusPtr == nil {
		statusPtr = &driver.ServiceStatus{Name: selectedSvc.Name, Status: "not installed"}
	}
	actions := AvailableServiceActions(*statusPtr, selectedSvc)
	var targetAction *Action
	for i := range actions {
		if actions[i].ID == actionID {
			targetAction = &actions[i]
			break
		}
	}
	if targetAction == nil {
		return m, nil
	}

	if targetAction.ID == ActionLogs {
		spinCmd := m.startTaskDrawer(drawerLogs, "Fetching logs...")
		actionCmd := runAction(m.config, m.dockerClient, selectedSvc, *targetAction, nil)
		return m, tea.Batch(actionCmd, spinCmd)
	}

	if targetAction.Dangerous {
		m.modal.OpenConfirm(
			fmt.Sprintf("DANGER: Are you sure you want to %s %s?", targetAction.Label, selectedSvc.Name),
			func() tea.Cmd {
				params := map[string]string{"purge": "false"}
				return runAction(m.config, m.dockerClient, selectedSvc, *targetAction, params)
			},
		)
		return m, nil
	}

	spinCmd := m.startTaskDrawer(drawerTasks, fmt.Sprintf("Running %s on %s...", targetAction.Label, selectedSvc.Name))
	actionCmd := runAction(m.config, m.dockerClient, selectedSvc, *targetAction, nil)
	return m, tea.Batch(actionCmd, spinCmd)
}

func (m *RootModel) runDiagnosticsCmd() tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		items, err := system.RunDiagnostics(ctx, m.config, m.dockerClient)
		return doctorFinishedMsg{items: items, err: err}
	}
}

func tickRefresh() tea.Cmd {
	return tea.Tick(refreshInterval, func(time.Time) tea.Msg {
		return refreshTickMsg{}
	})
}

func filterDockerServices(services []driver.ServiceStatus) []driver.ServiceStatus {
	filtered := make([]driver.ServiceStatus, 0, len(services))
	for _, service := range services {
		if service.Mode == driver.ModeDocker {
			filtered = append(filtered, service)
		}
	}
	return filtered
}

func (m *RootModel) moveSelection(dir int) {
	switch m.active {
	case 0:
		if m.focus == focusSidebar {
			if dir < 0 {
				m.dashboard.Update(tea.KeyMsg{Type: tea.KeyUp})
			} else {
				m.dashboard.Update(tea.KeyMsg{Type: tea.KeyDown})
			}
		}
	case 1:
		m.nginx.MoveSelection(dir)
	case 2:
		if m.focus == focusSidebar {
			m.docker.MoveSelection(dir)
		}
	case 3:
		if dir < 0 {
			m.doctor.Update(tea.KeyMsg{Type: tea.KeyUp})
		} else {
			m.doctor.Update(tea.KeyMsg{Type: tea.KeyDown})
		}
	case 4:
		m.configPanel.MoveSelection(dir)
		m.selectedConfigCategory = m.configPanel.SelectedCategory()
		m.selectedConfigItem = m.configPanel.SelectedItem()
	}
}
