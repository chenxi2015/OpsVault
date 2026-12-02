package tui

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/viper"
)

// ConfigCategory represents a grouped set of config keys.
type ConfigCategory struct {
	Name string
	Keys []string
}

// ConfigCategories defines all configuration groupings.
var ConfigCategories = []ConfigCategory{
	{
		Name: "System Settings",
		Keys: []string{
			"system.root_dir",
			"mode",
			"log.level",
			"log.storage_path",
			"backup.storage_path",
		},
	},
	{
		Name: "Docker Global",
		Keys: []string{
			"docker.name_prefix",
			"docker.network_name",
			"docker.cidr",
			"docker.data_root",
			"docker.bind_ip",
		},
	},
	{
		Name: "Nginx",
		Keys: []string{
			"nginx.install_path",
			"nginx.www_root",
			"nginx.ssl_root",
			"nginx.wwwlogs_root",
			"nginx.source_root",
			"nginx.version",
			"nginx.pcre_version",
			"nginx.openssl_version",
			"nginx.run_user",
			"nginx.run_group",
		},
	},
	{
		Name: "MySQL",
		Keys: []string{
			"mysql.image",
			"mysql.port",
			"mysql.root_password",
		},
	},
	{
		Name: "Redis",
		Keys: []string{
			"redis.image",
			"redis.port",
			"redis.password",
		},
	},
	{
		Name: "RocketMQ",
		Keys: []string{
			"rocketmq.image",
			"rocketmq.namesrv_port",
			"rocketmq.broker_port",
		},
	},
	{
		Name: "RabbitMQ",
		Keys: []string{
			"rabbitmq.image",
			"rabbitmq.port",
			"rabbitmq.ui_port",
			"rabbitmq.admin_user",
			"rabbitmq.admin_pwd",
		},
	},
	{
		Name: "Kafka",
		Keys: []string{
			"kafka.image",
			"kafka.port",
			"kafka.controller_port",
		},
	},
	{
		Name: "PostgreSQL",
		Keys: []string{
			"postgres.image",
			"postgres.port",
			"postgres.password",
		},
	},
	{
		Name: "MinIO",
		Keys: []string{
			"minio.image",
			"minio.port",
			"minio.console_port",
			"minio.root_user",
			"minio.root_password",
		},
	},
	{
		Name: "Nacos",
		Keys: []string{
			"nacos.image",
			"nacos.port",
			"nacos.grpc_port_1",
			"nacos.grpc_port_2",
			"nacos.auth_enable",
			"nacos.auth_token",
		},
	},
	{
		Name: "ELK Stack",
		Keys: []string{
			"elk.elasticsearch_image",
			"elk.elasticsearch_port",
			"elk.kibana_image",
			"elk.kibana_port",
			"elk.logstash_image",
			"elk.logstash_port",
			"elk.es_java_opts",
		},
	},
	{
		Name: "Jenkins",
		Keys: []string{
			"jenkins.image",
			"jenkins.port",
			"jenkins.agent_port",
		},
	},
	{
		Name: "GitLab",
		Keys: []string{
			"gitlab.image",
			"gitlab.port",
			"gitlab.ssh_port",
			"gitlab.https_port",
			"gitlab.puma_workers",
			"gitlab.external_url",
		},
	},
	{
		Name: "Prometheus",
		Keys: []string{
			"prometheus.image",
			"prometheus.port",
		},
	},
	{
		Name: "Grafana",
		Keys: []string{
			"grafana.image",
			"grafana.port",
			"grafana.admin_user",
			"grafana.admin_password",
		},
	},
	{
		Name: "Node Exporter",
		Keys: []string{
			"node_exporter.image",
			"node_exporter.port",
		},
	},
	{
		Name: "Kubernetes (K8s)",
		Keys: []string{
			"k8s.kubeconfig",
			"k8s.namespace",
			"k8s.engine",
			"k8s.version",
			"k8s.data_dir",
			"k8s.dashboard.type",
			"k8s.dashboard.port",
		},
	},
}

// ConfigKeys is kept for backward compatibility if needed, but categories are preferred.
var ConfigKeys = []string{
	"system.root_dir",
	"docker.name_prefix",
	"docker.network_name",
	"docker.cidr",
	"docker.data_root",
	"mysql.image",
	"mysql.port",
	"mysql.root_password",
	"redis.image",
	"redis.port",
	"redis.password",
	"rocketmq.image",
	"rocketmq.namesrv_port",
	"rocketmq.broker_port",
	"rabbitmq.image",
	"rabbitmq.port",
	"rabbitmq.ui_port",
	"rabbitmq.admin_user",
	"rabbitmq.admin_pwd",
	"postgres.image",
	"postgres.port",
	"postgres.password",
	"minio.image",
	"minio.port",
	"minio.console_port",
	"minio.root_user",
	"minio.root_password",
	"nacos.image",
	"nacos.port",
	"nacos.grpc_port_1",
	"nacos.grpc_port_2",
	"nacos.auth_enable",
	"nacos.auth_token",
	"elk.elasticsearch_image",
	"elk.elasticsearch_port",
	"elk.kibana_image",
	"elk.kibana_port",
	"elk.logstash_image",
	"elk.logstash_port",
	"elk.es_java_opts",
	"gitlab.image",
	"gitlab.port",
	"gitlab.ssh_port",
	"gitlab.https_port",
	"gitlab.puma_workers",
	"gitlab.external_url",
}

// ConfigModel manages the interactive configuration viewer and editor panel.
type ConfigModel struct {
	theme            Theme
	width            int
	height           int
	focus            focusRegion
	selectedCategory int
	selectedItem     int
	config           *viper.Viper
}

// NewConfigModel initializes a configuration panel sub-model.
func NewConfigModel(theme Theme, cfg *viper.Viper) ConfigModel {
	return ConfigModel{
		theme:  theme,
		width:  100,
		height: 24,
		focus:  focusSidebar,
		config: cfg,
	}
}

// SetSize updates the panel dimensions.
func (m *ConfigModel) SetSize(width, height int) {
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
func (m *ConfigModel) SetFocus(focus focusRegion) {
	m.focus = focus
}

// SetConfig updates the viper config instance.
func (m *ConfigModel) SetConfig(cfg *viper.Viper) {
	m.config = cfg
}

func (m ConfigModel) categories() []ConfigCategory {
	return BuildConfigCategories(m.config)
}

var categoryDisplayNames = map[string]string{
	"docker":        "Docker Global",
	"nginx":         "Nginx",
	"mysql":         "MySQL",
	"redis":         "Redis",
	"rocketmq":      "RocketMQ",
	"rabbitmq":      "RabbitMQ",
	"kafka":         "Kafka",
	"postgres":      "PostgreSQL",
	"minio":         "MinIO",
	"nacos":         "Nacos",
	"elk":           "ELK Stack",
	"jenkins":       "Jenkins",
	"gitlab":        "GitLab",
	"prometheus":    "Prometheus",
	"grafana":       "Grafana",
	"node_exporter": "Node Exporter",
	"k8s":           "Kubernetes (K8s)",
	"qdrant":        "Qdrant",
	"milvus":        "Milvus",
	"ollama":        "Ollama",
}

var categoryPriority = map[string]int{
	"__system__":    0,
	"docker":        1,
	"nginx":         2,
	"mysql":         3,
	"redis":         4,
	"rocketmq":      5,
	"rabbitmq":      6,
	"kafka":         7,
	"postgres":      8,
	"minio":         9,
	"nacos":         10,
	"elk":           11,
	"jenkins":       12,
	"gitlab":        13,
	"prometheus":    14,
	"grafana":       15,
	"node_exporter": 16,
	"k8s":           17,
}

func categoryDisplayName(topKey string) string {
	if topKey == "__system__" {
		return "System Settings"
	}
	if name, ok := categoryDisplayNames[topKey]; ok {
		return name
	}
	parts := strings.Split(topKey, "_")
	for i, p := range parts {
		if p != "" {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}

func isSystemTopKey(topKey string) bool {
	return topKey == "system" || topKey == "log" || topKey == "backup"
}

// BuildConfigCategories dynamically constructs configuration categories from viper keys.
// Falls back to static ConfigCategories when cfg is nil or has no keys.
func BuildConfigCategories(cfg *viper.Viper) []ConfigCategory {
	if cfg == nil {
		return ConfigCategories
	}
	allKeys := cfg.AllKeys()
	if len(allKeys) == 0 {
		return ConfigCategories
	}

	grouped := make(map[string][]string)
	for _, k := range allKeys {
		// Skip internal/private keys not meant for default.yaml config UI
		if strings.HasPrefix(k, "ansible.") {
			continue
		}
		topKey := "__system__"
		if idx := strings.IndexByte(k, '.'); idx > 0 {
			prefix := k[:idx]
			if !isSystemTopKey(prefix) {
				topKey = prefix
			}
		}
		grouped[topKey] = append(grouped[topKey], k)
	}

	if len(grouped) == 0 {
		return ConfigCategories
	}

	topKeys := make([]string, 0, len(grouped))
	for tk := range grouped {
		sort.Strings(grouped[tk])
		topKeys = append(topKeys, tk)
	}

	sort.Slice(topKeys, func(i, j int) bool {
		pi, oki := categoryPriority[topKeys[i]]
		pj, okj := categoryPriority[topKeys[j]]
		if oki && okj {
			return pi < pj
		}
		if oki != okj {
			return oki
		}
		return topKeys[i] < topKeys[j]
	})

	cats := make([]ConfigCategory, 0, len(topKeys))
	for _, tk := range topKeys {
		cats = append(cats, ConfigCategory{
			Name: categoryDisplayName(tk),
			Keys: grouped[tk],
		})
	}
	return cats
}

// formatConfigValue formats scalar and slice viper values for display and editing.
func formatConfigValue(cfg *viper.Viper, key string) string {
	if cfg == nil {
		return ""
	}
	raw := cfg.Get(key)
	if raw == nil {
		return ""
	}
	switch raw.(type) {
	case []string, []interface{}:
		return strings.Join(cfg.GetStringSlice(key), ", ")
	default:
		return cfg.GetString(key)
	}
}

// SetSelectedCategory sets the active configuration category index.
func (m *ConfigModel) SetSelectedCategory(idx int) {
	cats := m.categories()
	if len(cats) == 0 {
		m.selectedCategory = 0
		return
	}
	m.selectedCategory = clampInt(idx, 0, len(cats)-1)
	m.selectedItem = 0
}

// SelectedCategory returns the active configuration category index.
func (m ConfigModel) SelectedCategory() int {
	return m.selectedCategory
}

// SetSelectedItem sets the active configuration key index within the category.
func (m *ConfigModel) SetSelectedItem(idx int) {
	cats := m.categories()
	if len(cats) == 0 {
		m.selectedItem = 0
		return
	}
	cat := cats[clampInt(m.selectedCategory, 0, len(cats)-1)]
	if len(cat.Keys) == 0 {
		m.selectedItem = 0
		return
	}
	m.selectedItem = clampInt(idx, 0, len(cat.Keys)-1)
}

// SelectedItem returns the active configuration key index.
func (m ConfigModel) SelectedItem() int {
	return m.selectedItem
}

// MoveSelection moves category or item selection by dir (+1 or -1).
func (m *ConfigModel) MoveSelection(dir int) {
	cats := m.categories()
	if len(cats) == 0 {
		return
	}
	if m.focus == focusSidebar {
		listLen := len(cats)
		m.selectedCategory += dir
		if m.selectedCategory < 0 {
			m.selectedCategory = listLen - 1
		} else if m.selectedCategory >= listLen {
			m.selectedCategory = 0
		}
		m.selectedItem = 0
		return
	}
	if m.focus == focusDetail {
		cat := cats[clampInt(m.selectedCategory, 0, len(cats)-1)]
		listLen := len(cat.Keys)
		if listLen == 0 {
			return
		}
		m.selectedItem += dir
		if m.selectedItem < 0 {
			m.selectedItem = listLen - 1
		} else if m.selectedItem >= listLen {
			m.selectedItem = 0
		}
	}
}

// SelectedKey returns the currently selected configuration key path.
func (m ConfigModel) SelectedKey() (string, bool) {
	cats := m.categories()
	if len(cats) == 0 {
		return "", false
	}
	cat := cats[clampInt(m.selectedCategory, 0, len(cats)-1)]
	if m.selectedItem < 0 || m.selectedItem >= len(cat.Keys) {
		return "", false
	}
	return cat.Keys[m.selectedItem], true
}

// View renders the configuration categories sidebar and parameter details.
func (m ConfigModel) View() string {
	cats := m.categories()
	sidebarW, detailW := splitPaneWidths(m.width)
	paneH := clampInt(m.height-4, 16, 26)

	sidebarLines := []string{
		m.theme.PanelTitle.Render("Categories"),
		m.theme.Divider.Render(strings.Repeat("-", clampInt(sidebarW-6, 12, 26))),
		"",
	}

	selCatIdx := clampInt(m.selectedCategory, 0, len(cats)-1)
	maxCatVisible := clampInt(paneH-6, 8, len(cats))
	catStart, catEnd := visibleWindow(selCatIdx, len(cats), maxCatVisible)
	for idx := catStart; idx < catEnd; idx++ {
		cat := cats[idx]
		if idx == selCatIdx {
			if m.focus == focusSidebar {
				sidebarLines = append(sidebarLines, m.theme.SelectedRow.Render("> "+cat.Name))
			} else {
				sidebarLines = append(sidebarLines, m.theme.ActiveRow.Render("* "+cat.Name))
			}
		} else {
			sidebarLines = append(sidebarLines, "  "+cat.Name)
		}
	}

	selectedCat := cats[selCatIdx]
	detailLines := []string{
		m.theme.PanelTitle.Render(strings.ToUpper(selectedCat.Name) + " CONFIGURATIONS"),
		m.theme.Divider.Render(strings.Repeat("-", clampInt(detailW-6, 20, 52))),
		"",
	}

	if len(selectedCat.Keys) > 0 {
		maxItemVisible := paneH - 8
		if maxItemVisible < 1 {
			maxItemVisible = 1
		}
		if maxItemVisible > len(selectedCat.Keys) {
			maxItemVisible = len(selectedCat.Keys)
		}
		selItemIdx := clampInt(m.selectedItem, 0, len(selectedCat.Keys)-1)
		itemStart, itemEnd := visibleWindow(selItemIdx, len(selectedCat.Keys), maxItemVisible)
		for idx := itemStart; idx < itemEnd; idx++ {
			key := selectedCat.Keys[idx]
			val := formatConfigValue(m.config, key)

			line := fmt.Sprintf("%-28s : %s", key, val)
			if idx == selItemIdx {
				if m.focus == focusDetail {
					detailLines = append(detailLines, m.theme.SelectedRow.Render("> "+line))
				} else {
					detailLines = append(detailLines, m.theme.HintKey.Render("  "+line))
				}
			} else {
				detailLines = append(detailLines, "  "+line)
			}
		}
	}

	for len(detailLines) < paneH-6 {
		detailLines = append(detailLines, "")
	}

	hints := []string{
		"",
		m.theme.MutedText.Render("Press [Tab] to switch sidebar/details pane."),
		m.theme.MutedText.Render("Press [Enter] to select category / edit parameter."),
		m.theme.MutedText.Render("Press [Esc] to exit details, [s] to save configurations."),
	}
	detailLines = append(detailLines, hints...)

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

// setTypedConfigValue writes a string input back to viper while preserving existing scalar/slice types.
func setTypedConfigValue(cfg *viper.Viper, key, val string) {
	if cfg == nil {
		return
	}
	existing := cfg.Get(key)
	switch existing.(type) {
	case bool:
		if b, err := strconv.ParseBool(strings.TrimSpace(val)); err == nil {
			cfg.Set(key, b)
			return
		}
	case int, int64, uint, uint64:
		if n, err := strconv.Atoi(strings.TrimSpace(val)); err == nil {
			cfg.Set(key, n)
			return
		}
	case []string, []interface{}:
		rawParts := strings.Split(val, ",")
		items := make([]string, 0, len(rawParts))
		for _, p := range rawParts {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				items = append(items, trimmed)
			}
		}
		cfg.Set(key, items)
		return
	}

	if strings.Contains(key, "port") || strings.HasSuffix(key, "_workers") || key == "gitlab.puma_workers" {
		if intVal, err := strconv.Atoi(strings.TrimSpace(val)); err == nil {
			cfg.Set(key, intVal)
			return
		}
	}
	cfg.Set(key, val)
}

// ConfigWizardView renders the config options list with categories on left and params on right.
func ConfigWizardView(m RootModel) string {
	c := NewConfigModel(DefaultTheme(), m.config)
	c.SetSize(m.width, m.height)
	c.SetFocus(m.focus)
	c.SetSelectedCategory(m.selectedConfigCategory)
	c.SetSelectedItem(m.selectedConfigItem)
	return c.View()
}
