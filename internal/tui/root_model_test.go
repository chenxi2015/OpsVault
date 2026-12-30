package tui

import (
	"strings"
	"testing"
	"time"

	"OpsVault/internal/driver"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/viper"
)

func TestRootModelTickRefreshesStatuses(t *testing.T) {
	model := NewRootModel(StaticStatusProvider{
		"nginx":    {Name: "nginx", Mode: driver.ModeBinary, Status: "running", Running: true},
		"mysql":    {Name: "mysql", Mode: driver.ModeDocker, Status: "healthy", Running: true},
		"rocketmq": {Name: "rocketmq", Mode: driver.ModeDocker, Status: "starting", Running: false},
	})

	msg := statusesLoadedMsg{
		services: []driver.ServiceStatus{
			{Name: "nginx", Mode: driver.ModeBinary, Status: "running", Running: true},
			{Name: "mysql", Mode: driver.ModeDocker, Status: "healthy", Running: true},
			{Name: "rocketmq", Mode: driver.ModeDocker, Status: "starting", Running: false},
		},
	}

	updated, cmd := (&model).Update(msg)
	root := updated.(*RootModel)
	if cmd == nil {
		t.Fatal("expected next refresh command")
	}
	if len(root.services) != 3 {
		t.Fatalf("services len = %d, want 3", len(root.services))
	}
	view := root.View()
	for _, want := range []string{"nginx", "mysql", "rocketmq", "healthy"} {
		if !strings.Contains(view, want) {
			t.Fatalf("view missing %q:\n%s", want, view)
		}
	}
}

func TestRootModelTickCommandEmitsRefreshMessage(t *testing.T) {
	model := NewRootModel(StaticStatusProvider{
		"nginx": {Name: "nginx", Status: "running", Running: true},
	})

	cmd := (&model).Init()
	if cmd == nil {
		t.Fatal("Init returned nil command")
	}
	msg := cmd()
	switch actual := msg.(type) {
	case tea.BatchMsg:
		if len(actual) == 0 {
			t.Fatal("batch message is empty")
		}
	case refreshTickMsg:
	default:
		t.Fatalf("unexpected init message type %T", msg)
	}
}

func TestLoadStatusesReturnsRefreshMessage(t *testing.T) {
	model := NewRootModel(StaticStatusProvider{
		"nginx": {Name: "nginx", Status: "running", Running: true, UpdatedAt: time.Now()},
		"mysql": {Name: "mysql", Status: "healthy", Running: true, UpdatedAt: time.Now()},
	})

	msg := (&model).loadStatuses()()
	loaded, ok := msg.(statusesLoadedMsg)
	if !ok {
		t.Fatalf("message type = %T, want statusesLoadedMsg", msg)
	}
	if len(loaded.services) != 2 {
		t.Fatalf("services len = %d, want 2", len(loaded.services))
	}
}

type mockNginxDriver struct {
	driver.ServiceDriver
}

func (mockNginxDriver) TailLogs(lines int) (string, error) {
	return "mock logs", nil
}

func (mockNginxDriver) Reload() error {
	return nil
}

func TestServiceRegistryAndActions(t *testing.T) {
	// Assert presence of registry types and actions
	ref := ServiceRef{
		Name:   "nginx",
		Driver: mockNginxDriver{},
	}
	if ref.Name != "nginx" {
		t.Errorf("expected name nginx, got %s", ref.Name)
	}

	// Mock service status
	status := driver.ServiceStatus{
		Name:    "nginx",
		Mode:    driver.ModeBinary,
		Running: true,
		Status:  "running",
	}

	actions := AvailableServiceActions(status, ref)
	hasLogs := false
	for _, a := range actions {
		if a.ID == ActionLogs {
			hasLogs = true
		}
	}
	if !hasLogs {
		t.Errorf("running Nginx service should have 'logs' action available")
	}
}

func TestRootModelFocusAndDrawer(t *testing.T) {
	model := NewRootModel(StaticStatusProvider{})
	// Confirm focus starts at sidebar or detail
	if model.focus != focusSidebar {
		t.Errorf("expected initial focus to be focusSidebar, got %v", model.focus)
	}

	// Simulate tab key to cycle focus
	updated, _ := (&model).Update(tea.KeyMsg{Type: tea.KeyTab, Runes: []rune{}})
	root := updated.(*RootModel)
	if root.focus != focusDetail {
		t.Errorf("expected Tab key to cycle focus to focusDetail, got %v", root.focus)
	}

	// Confirm drawer mode defaults to hidden
	if root.drawerMode != drawerHidden {
		t.Errorf("expected initial drawer to be drawerHidden, got %v", root.drawerMode)
	}
}

func TestRootModelConfigTab(t *testing.T) {
	model := NewRootModel(StaticStatusProvider{})
	model.active = 4 // Config Tab
	model.focus = focusSidebar

	// Verify Category selection moves down
	updated, _ := (&model).Update(tea.KeyMsg{Type: tea.KeyDown, Runes: []rune{}})
	root := updated.(*RootModel)
	if root.selectedConfigCategory != 1 {
		t.Errorf("expected selectedConfigCategory to be 1, got %d", root.selectedConfigCategory)
	}

	// Verify Enter moves focus to details
	updated, _ = root.Update(tea.KeyMsg{Type: tea.KeyEnter, Runes: []rune{}})
	root = updated.(*RootModel)
	if root.focus != focusDetail {
		t.Errorf("expected enter on sidebar to change focus to focusDetail, got %v", root.focus)
	}
	if root.selectedConfigItem != 0 {
		t.Errorf("expected selectedConfigItem to be reset to 0, got %d", root.selectedConfigItem)
	}

	// Verify Item selection moves down
	updated, _ = root.Update(tea.KeyMsg{Type: tea.KeyDown, Runes: []rune{}})
	root = updated.(*RootModel)
	if root.selectedConfigItem != 1 {
		t.Errorf("expected selectedConfigItem to be 1, got %d", root.selectedConfigItem)
	}

	// Verify Esc moves focus back to sidebar
	updated, _ = root.Update(tea.KeyMsg{Type: tea.KeyEsc, Runes: []rune{}})
	root = updated.(*RootModel)
	if root.focus != focusSidebar {
		t.Errorf("expected Esc on details to change focus back to focusSidebar, got %v", root.focus)
	}
}

func TestGitLabConfigKeysAndInput(t *testing.T) {
	var gitlabCat *ConfigCategory
	for i := range ConfigCategories {
		if ConfigCategories[i].Name == "GitLab" {
			gitlabCat = &ConfigCategories[i]
			break
		}
	}
	if gitlabCat == nil {
		t.Fatalf("GitLab category not found in ConfigCategories")
	}

	hasPumaWorkers := false
	hasExternalURL := false
	for _, k := range gitlabCat.Keys {
		if k == "gitlab.puma_workers" {
			hasPumaWorkers = true
		}
		if k == "gitlab.external_url" {
			hasExternalURL = true
		}
	}
	if !hasPumaWorkers {
		t.Errorf("expected gitlab.puma_workers in GitLab category keys")
	}
	if !hasExternalURL {
		t.Errorf("expected gitlab.external_url in GitLab category keys")
	}

	model := NewRootModel(StaticStatusProvider{})
	model.config = viper.New()
	model.textInputState = "config|gitlab.puma_workers"
	model.textInputValue = "4"
	model.handleInputSubmit()

	if model.config.GetInt("gitlab.puma_workers") != 4 {
		t.Errorf("expected gitlab.puma_workers to be 4, got %v", model.config.Get("gitlab.puma_workers"))
	}
}

func TestConfigCategoriesSystemSettingsFirst(t *testing.T) {
	if len(ConfigCategories) == 0 {
		t.Fatal("expected ConfigCategories to have entries")
	}
	firstCat := ConfigCategories[0]
	if firstCat.Name != "System Settings" {
		t.Errorf("expected first category to be 'System Settings', got %q", firstCat.Name)
	}

	hasRootDir := false
	for _, key := range firstCat.Keys {
		if key == "system.root_dir" {
			hasRootDir = true
			break
		}
	}
	if !hasRootDir {
		t.Errorf("expected 'system.root_dir' in System Settings keys, got %v", firstCat.Keys)
	}
}

func TestConfigWizardViewWithDefaultYaml(t *testing.T) {
	v := viper.New()
	v.Set("system.root_dir", "/www/opsvault")
	v.Set("nginx.www_root", "/www/opsvault/wwwroot")
	v.Set("nginx.ssl_root", "/www/opsvault/ssl")
	v.Set("nginx.wwwlogs_root", "/www/opsvault/wwwlogs")
	v.Set("docker.data_root", "/www/opsvault")

	model := NewRootModel(StaticStatusProvider{})
	model.config = v
	model.selectedConfigCategory = 0 // System Settings

	viewSys := ConfigWizardView(model)
	if !strings.Contains(viewSys, "SYSTEM SETTINGS CONFIGURATIONS") {
		t.Errorf("expected view to contain 'SYSTEM SETTINGS CONFIGURATIONS'")
	}
	if !strings.Contains(viewSys, "system.root_dir") || !strings.Contains(viewSys, "/www/opsvault") {
		t.Errorf("expected view to display system.root_dir and /www/opsvault")
	}

	// Switch to Nginx category
	for idx, cat := range ConfigCategories {
		if cat.Name == "Nginx" {
			model.selectedConfigCategory = idx
			break
		}
	}
	viewNginx := ConfigWizardView(model)
	if !strings.Contains(viewNginx, "/www/opsvault/wwwroot") {
		t.Errorf("expected nginx.www_root to display /www/opsvault/wwwroot")
	}
	if !strings.Contains(viewNginx, "/www/opsvault/wwwlogs") {
		t.Errorf("expected nginx.wwwlogs_root to display /www/opsvault/wwwlogs")
	}
	if !strings.Contains(viewNginx, "/www/opsvault/ssl") {
		t.Errorf("expected nginx.ssl_root to display /www/opsvault/ssl")
	}
}

func TestRootModelNumberKeyTabJump(t *testing.T) {
	model := NewRootModel(StaticStatusProvider{
		"nginx": {Name: "nginx", Status: "running", Running: true},
	})
	root := &model

	for idx, r := range []rune{'1', '2', '3', '4', '5'} {
		updated, _ := root.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		root = updated.(*RootModel)
		if root.active != idx {
			t.Fatalf("after pressing %q, active = %d, want %d", r, root.active, idx)
		}
	}
}

func TestRootModelHelpToggle(t *testing.T) {
	model := NewRootModel(StaticStatusProvider{})
	root := &model

	if root.help.ShowAll {
		t.Fatal("expected help.ShowAll to be false initially")
	}

	updated, _ := root.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	root = updated.(*RootModel)
	if !root.help.ShowAll {
		t.Fatal("expected '?' to expand full help")
	}
	if view := root.View(); !strings.Contains(view, "restart/run") {
		t.Fatalf("expanded help view missing full bindings:\n%s", view)
	}

	updated, _ = root.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	root = updated.(*RootModel)
	if root.help.ShowAll {
		t.Fatal("expected second '?' to collapse full help")
	}
}

func TestRootModelModalSuppressesGlobalShortcuts(t *testing.T) {
	model := NewRootModel(StaticStatusProvider{})
	model.config = viper.New()
	root := &model
	root.active = 4 // Config tab
	root.modal.OpenInput("config|system.root_dir", "Enter new value:", "", "")

	for _, r := range []rune{'1', '?', 'q'} {
		updated, cmd := root.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		root = updated.(*RootModel)
		if root.active != 4 {
			t.Fatalf("modal should suppress tab jump on %q, active = %d", r, root.active)
		}
		if root.help.ShowAll {
			t.Fatal("modal should suppress '?' help toggle")
		}
		if cmd != nil {
			if _, isQuit := cmd().(tea.QuitMsg); isQuit {
				t.Fatalf("modal should suppress quit on %q", r)
			}
		}
	}

	if got := root.modal.Value(); got != "1?q" {
		t.Fatalf("modal input value = %q, want %q", got, "1?q")
	}
}

func TestRootModelWindowResizeDoesNotPanic(t *testing.T) {
	model := NewRootModel(StaticStatusProvider{
		"nginx": {Name: "nginx", Mode: driver.ModeBinary, Status: "running", Running: true},
		"mysql": {Name: "mysql", Mode: driver.ModeDocker, Status: "healthy", Running: true},
	})
	root := &model
	root.drawerMode = drawerTasks
	root.drawer.SetMode(drawerTasks)
	root.drawer.SetContent("sample task output")

	sizes := []tea.WindowSizeMsg{
		{Width: 40, Height: 12},
		{Width: 80, Height: 24},
		{Width: 160, Height: 48},
	}

	for _, sz := range sizes {
		updated, _ := root.Update(sz)
		root = updated.(*RootModel)
		for tab := 0; tab < 5; tab++ {
			root.active = tab
			root.syncSubModels()
			if view := root.View(); view == "" {
				t.Fatalf("empty view for tab %d at size %dx%d", tab, sz.Width, sz.Height)
			}
		}
	}
}

func TestDynamicConfigCategoriesAndTypedValues(t *testing.T) {
	v := viper.New()
	v.Set("system.root_dir", "/data/opsvault")
	v.Set("mode", "docker")
	v.Set("qdrant.image", "qdrant/qdrant:v1.13.0")
	v.Set("qdrant.port", 6333)
	v.Set("clickhouse.image", "clickhouse/clickhouse-server:latest")
	v.Set("nacos.auth_enable", true)
	v.Set("docker.registry_mirrors", []string{"https://a.example", "https://b.example"})

	cats := BuildConfigCategories(v)
	if len(cats) == 0 || cats[0].Name != "System Settings" {
		t.Fatalf("expected System Settings first, got %+v", cats)
	}

	foundQdrant, foundClickhouse := false, false
	for _, cat := range cats {
		if cat.Name == "Qdrant" {
			foundQdrant = true
		}
		if cat.Name == "Clickhouse" {
			foundClickhouse = true
		}
	}
	if !foundQdrant || !foundClickhouse {
		t.Fatalf("expected dynamic categories Qdrant and Clickhouse, got %+v", cats)
	}

	if got := formatConfigValue(v, "docker.registry_mirrors"); got != "https://a.example, https://b.example" {
		t.Errorf("unexpected slice format: %q", got)
	}

	setTypedConfigValue(v, "nacos.auth_enable", "false")
	if v.GetBool("nacos.auth_enable") {
		t.Errorf("expected nacos.auth_enable to be updated to false")
	}

	setTypedConfigValue(v, "docker.registry_mirrors", "https://c.example, https://d.example")
	mirrors := v.GetStringSlice("docker.registry_mirrors")
	if len(mirrors) != 2 || mirrors[0] != "https://c.example" || mirrors[1] != "https://d.example" {
		t.Errorf("expected updated string slice, got %v", mirrors)
	}
}

func TestDockerPanelShowsUnpublishedPortWarning(t *testing.T) {
	model := NewDockerModel(DefaultTheme())
	status := driver.ServiceStatus{
		Name: "milvus", Running: true, Status: "healthy",
		Ports:   []string{"29530:19530"},
		Details: map[string]string{"port_warning": "Not published: 9091:9091"},
	}
	model.SetData([]ServiceRef{{Name: status.Name}}, []driver.ServiceStatus{status}, nil)
	view := model.View()
	if !strings.Contains(view, "29530:19530") || !strings.Contains(view, "Not published: 9091:9091") {
		t.Fatalf("missing live mapping or warning in Docker panel:\n%s", view)
	}
}
