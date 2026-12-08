package clustercmd

import (
	"fmt"

	"OpsVault/internal/driver/ansible"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

func (c *commandSet) newListCommand() *cobra.Command {
	var group string
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"hosts", "inventory"},
		Short:   "List configured host groups and servers from inventory",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := ansible.LoadConfig(c.config)
			if err != nil {
				return fmt.Errorf("failed to load cluster inventory config: %w", err)
			}
			if len(cfg.Groups) == 0 {
				cmd.Println("No host groups configured in inventory.")
				return nil
			}

			var targetGroups []ansible.GroupConfig
			if group != "" && group != "all" {
				for _, g := range cfg.Groups {
					if g.Name == group {
						targetGroups = append(targetGroups, g)
					}
				}
				if len(targetGroups) == 0 {
					return fmt.Errorf("group not found in inventory configuration: %s", group)
				}
				cmd.Printf("Listing servers in host group: %s\n", group)
			} else {
				targetGroups = cfg.Groups
				cmd.Println("Listing all configured host groups and servers:")
			}

			groupHeader := headerStyle.Width(16).Render("GROUP")
			ipHeader := headerStyle.Width(18).Render("HOST IP")
			portHeader := headerStyle.Width(8).Render("PORT")
			userHeader := headerStyle.Width(12).Render("USER")
			authHeader := headerStyle.Width(38).Render("AUTH METHOD")
			cmd.Println("\n" + lipgloss.JoinHorizontal(lipgloss.Top, groupHeader, ipHeader, portHeader, userHeader, authHeader))

			totalHosts := 0
			for _, g := range targetGroups {
				groupName := g.Name
				if groupName == "" {
					groupName = "default"
				}
				for _, h := range g.Hosts {
					if h.IP == "" {
						continue
					}
					totalHosts++
					port := h.Port
					if port == 0 {
						port = 22
					}
					user := h.User
					if user == "" {
						user = "root"
					}
					cmd.Println(lipgloss.JoinHorizontal(lipgloss.Top,
						rowStyle.Width(16).Render(groupName),
						rowStyle.Width(18).Render(h.IP),
						rowStyle.Width(8).Render(fmt.Sprintf("%d", port)),
						rowStyle.Width(12).Render(user),
						rowStyle.Width(38).Render(formatAuthMethod(h)),
					))
				}
			}

			cmd.Printf("\nTotal: %d group(s), %d host(s)\n", len(targetGroups), totalHosts)
			return nil
		},
	}
	cmd.Flags().StringVarP(&group, "group", "g", "all", "filter by target host group")
	return cmd
}
