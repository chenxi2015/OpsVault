package ansible

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"OpsVault/pkg/fileutil"

	"github.com/spf13/viper"
	"go.yaml.in/yaml/v3"
)

// HostConfig defines the SSH connection details for a remote host.
type HostConfig struct {
	IP                string `mapstructure:"ip" yaml:"ip"`
	Port              int    `mapstructure:"port" yaml:"port"`
	User              string `mapstructure:"user" yaml:"user"`
	SSHPassword       string `mapstructure:"ssh_password" yaml:"ssh_password"`
	SSHPrivateKey     string `mapstructure:"ssh_private_key" yaml:"ssh_private_key"`
	PythonInterpreter string `mapstructure:"python_interpreter" yaml:"python_interpreter"`
}

// GroupConfig represents a group of hosts.
type GroupConfig struct {
	Name  string       `mapstructure:"name" yaml:"name"`
	Hosts []HostConfig `mapstructure:"hosts" yaml:"hosts"`
}

// Config wraps all ansible-related configurations.
type Config struct {
	BinPath         string        `mapstructure:"bin_path" yaml:"bin_path"`
	PlaybookBinPath string        `mapstructure:"playbook_bin_path" yaml:"playbook_bin_path"`
	TempDir         string        `mapstructure:"temp_dir" yaml:"temp_dir"`
	Groups          []GroupConfig `mapstructure:"groups" yaml:"-"`
}

// LoadConfig loads the Ansible configuration from viper.
func LoadConfig(v *viper.Viper) (*Config, error) {
	cfg := &Config{
		BinPath:         v.GetString("ansible.bin_path"),
		PlaybookBinPath: v.GetString("ansible.playbook_bin_path"),
		TempDir:         v.GetString("ansible.temp_dir"),
	}
	if cfg.BinPath == "" {
		cfg.BinPath = "ansible"
	}
	if cfg.PlaybookBinPath == "" {
		cfg.PlaybookBinPath = "ansible-playbook"
	}
	if cfg.TempDir == "" {
		cfg.TempDir = "./ansible_tmp"
	}

	var groups []GroupConfig
	if err := v.UnmarshalKey("ansible.inventory.groups", &groups); err != nil {
		return nil, fmt.Errorf("failed to unmarshal ansible inventory groups: %w", err)
	}
	cfg.Groups = groups
	return cfg, nil
}

// GenerateInventoryFile generates an INI format inventory file in the temp directory.
// Returns the file path of the temporary inventory.
func GenerateInventoryFile(cfg *Config) (string, error) {
	// Ensure temp directory exists
	if err := os.MkdirAll(cfg.TempDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create temp dir %s: %w", cfg.TempDir, err)
	}

	var builder strings.Builder

	for gIdx, group := range cfg.Groups {
		if group.Name == "" {
			continue
		}
		builder.WriteString(fmt.Sprintf("[%s]\n", group.Name))
		for hIdx, host := range group.Hosts {
			if host.IP == "" {
				continue
			}
			port := host.Port
			if port == 0 {
				port = 22
			}
			user := host.User
			if user == "" {
				user = "root"
			}

			// Generate a unique alias per host entry to prevent Ansible from merging hostvars of duplicate IPs
			hostAlias := fmt.Sprintf("%s_%d_%d_%d", host.IP, port, gIdx, hIdx)

			line := fmt.Sprintf("%s ansible_host=%s ansible_port=%d ansible_user=%s", hostAlias, host.IP, port, user)
			if host.SSHPrivateKey != "" {
				line += fmt.Sprintf(` ansible_ssh_private_key_file="%s"`, host.SSHPrivateKey)
			}
			if host.SSHPassword != "" {
				escapedPwd := strings.ReplaceAll(host.SSHPassword, `"`, `\"`)
				line += fmt.Sprintf(` ansible_password="%s" ansible_ssh_pass="%s"`, escapedPwd, escapedPwd)
			}
			if host.PythonInterpreter != "" {
				line += fmt.Sprintf(` ansible_python_interpreter="%s"`, host.PythonInterpreter)
			}
			// Strict host key checking disable and bypass known_hosts to handle port-forwarded / changed host keys
			line += " ansible_ssh_common_args='-o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null'"
			builder.WriteString(line)
			builder.WriteString("\n")
		}
		builder.WriteString("\n")
	}

	tempFile := filepath.Join(cfg.TempDir, "hosts")
	if err := os.WriteFile(tempFile, []byte(builder.String()), 0600); err != nil {
		return "", fmt.Errorf("failed to write inventory file: %w", err)
	}

	return tempFile, nil
}

type ansibleFileRoot struct {
	Ansible ansibleFileSection `yaml:"ansible"`
}

type ansibleFileSection struct {
	BinPath         string               `yaml:"bin_path"`
	PlaybookBinPath string               `yaml:"playbook_bin_path"`
	TempDir         string               `yaml:"temp_dir"`
	Inventory       ansibleFileInventory `yaml:"inventory"`
}

type ansibleFileInventory struct {
	Groups []GroupConfig `yaml:"groups"`
}

// ResolveConfigFilePath locates an existing ansible.yaml across standard search paths,
// or returns the default target path if none exists yet.
func ResolveConfigFilePath() string {
	for _, dir := range fileutil.GetConfigSearchPaths() {
		candidate := filepath.Join(dir, "ansible.yaml")
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
	}
	return filepath.Join(fileutil.GetDefaultConfigDir(), "ansible.yaml")
}

// LoadConfigFromFile loads Ansible configuration from a YAML file path (or defaults if absent).
// If baseViper is non-nil and the file is absent, it falls back to LoadConfig(baseViper).
func LoadConfigFromFile(filePath string, baseViper *viper.Viper) (*Config, error) {
	v := viper.New()
	v.SetConfigType("yaml")
	v.SetConfigFile(filePath)
	if err := v.ReadInConfig(); err != nil {
		if os.IsNotExist(err) {
			if baseViper != nil {
				return LoadConfig(baseViper)
			}
			return &Config{
				BinPath:         "ansible",
				PlaybookBinPath: "ansible-playbook",
				TempDir:         "./ansible_tmp",
			}, nil
		}
		return nil, fmt.Errorf("failed to read %s: %w", filePath, err)
	}
	return LoadConfig(v)
}

// SaveConfigToFile writes the Ansible configuration in standard ansible.yaml format.
func SaveConfigToFile(filePath string, cfg *Config) error {
	if cfg == nil {
		return fmt.Errorf("ansible config cannot be nil")
	}
	if err := fileutil.EnsureDir(filepath.Dir(filePath), 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	binPath := cfg.BinPath
	if binPath == "" {
		binPath = "ansible"
	}
	playbookPath := cfg.PlaybookBinPath
	if playbookPath == "" {
		playbookPath = "ansible-playbook"
	}
	tempDir := cfg.TempDir
	if tempDir == "" {
		tempDir = "./ansible_tmp"
	}

	doc := ansibleFileRoot{
		Ansible: ansibleFileSection{
			BinPath:         binPath,
			PlaybookBinPath: playbookPath,
			TempDir:         tempDir,
			Inventory: ansibleFileInventory{
				Groups: cfg.Groups,
			},
		},
	}

	data, err := yaml.Marshal(doc)
	if err != nil {
		return fmt.Errorf("failed to marshal ansible config: %w", err)
	}
	if err := os.WriteFile(filePath, data, 0600); err != nil {
		return fmt.Errorf("failed to write %s: %w", filePath, err)
	}
	return nil
}
