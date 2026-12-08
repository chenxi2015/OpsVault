package clustercmd

import (
	"fmt"

	"OpsVault/internal/driver/ansible"
	"OpsVault/internal/driver/cluster"
	"OpsVault/pkg/fileutil"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("39")).
			Border(lipgloss.NormalBorder(), false, false, true, false).
			BorderForeground(lipgloss.Color("39")).
			PaddingRight(2)

	rowStyle = lipgloss.NewStyle().
			PaddingRight(2)

	successText = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	warnText    = lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	failText    = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
)

type commandSet struct {
	config *viper.Viper
}

// NewCommand creates the native Go SSH/SFTP cluster command group powered by k0sproject/rig.
func NewCommand(cfg *viper.Viper) *cobra.Command {
	c := &commandSet{config: cfg}
	cmd := &cobra.Command{
		Use:   "cluster",
		Short: "Zero-dependency native SSH/SFTP cluster orchestration (powered by rig)",
		Long: `Manage multi-host clusters natively over SSH/SFTP using k0sproject/rig without requiring Python or Ansible on the control host.
Reuses the existing ansible.yaml / ansible.<env>.yaml inventory configuration.`,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if parent := cmd.Parent(); parent != nil && parent.PersistentPreRunE != nil {
				if err := parent.PersistentPreRunE(parent, args); err != nil {
					return err
				}
			}

			env, err := cmd.Flags().GetString("env")
			if err != nil {
				return err
			}

			configName := "ansible"
			if env != "" {
				configName = "ansible." + env
			}

			invCfg := viper.New()
			invCfg.SetConfigType("yaml")
			invCfg.SetConfigName(configName)
			for _, path := range fileutil.GetConfigSearchPaths() {
				invCfg.AddConfigPath(path)
			}

			if err := invCfg.ReadInConfig(); err != nil {
				if env != "" {
					return fmt.Errorf("failed to read %s.yaml config: %w", configName, err)
				}
			} else if err := cfg.MergeConfigMap(invCfg.AllSettings()); err != nil {
				return fmt.Errorf("failed to merge %s.yaml config: %w", configName, err)
			}
			return nil
		},
	}

	cmd.PersistentFlags().StringP("env", "e", "", "inventory environment configuration (e.g. dev, test, prod)")

	cmd.AddCommand(
		c.newListCommand(),
		c.newPingCommand(),
		c.newExecCommand(),
		c.newDoctorCommand(),
		c.newPushCommand(),
		c.newPullCommand(),
		c.newDeployCommand(),
		c.newUninstallCommand(),
		c.newReloadCommand(),
		c.newStatusCommand(),
	)
	return cmd
}

func (c *commandSet) getRunner() (*cluster.Runner, error) {
	cfg, err := ansible.LoadConfig(c.config)
	if err != nil {
		return nil, fmt.Errorf("failed to load cluster inventory config: %w", err)
	}
	return cluster.NewRunner(cfg), nil
}

func formatAuthMethod(h ansible.HostConfig) string {
	switch {
	case h.SSHPrivateKey != "" && h.SSHPassword != "":
		return fmt.Sprintf("Key (%s) + Password", h.SSHPrivateKey)
	case h.SSHPrivateKey != "":
		return fmt.Sprintf("Key (%s)", h.SSHPrivateKey)
	case h.SSHPassword != "":
		return "Password"
	default:
		return "SSH Agent / Default Key"
	}
}
