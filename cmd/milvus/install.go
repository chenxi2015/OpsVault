package milvus

import (
	"OpsVault/cmd/common"
	"OpsVault/internal/driver"
	"OpsVault/pkg/credutil"

	"github.com/spf13/cobra"
)

func (c *commandSet) newInstallCommand() *cobra.Command {
	var authEnabled bool
	cmd := &cobra.Command{
		Use:   "install",
		Short: "Install Milvus vector database",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := common.RequireMode(driver.Mode(c.config.GetString("mode")), driver.ModeDocker); err != nil {
				return err
			}
			drv, err := c.driver()
			if err != nil {
				return err
			}
			if cmd.Flags().Changed("auth") {
				drv.SetAuthEnabled(authEnabled)
			}
			if err := drv.Install(); err != nil {
				return err
			}
			credutil.PrintCredentials("Milvus Vector DB", drv.GetCredentials())
			return nil
		},
	}
	cmd.Flags().BoolVar(&authEnabled, "auth", false, "Enable Milvus RBAC authentication (default user: root, password: Milvus)")
	return cmd
}

