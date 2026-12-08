package clustercmd

import (
	"context"
	"fmt"
	"strings"
	"time"

	"OpsVault/internal/driver/cluster"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

func (c *commandSet) newPingCommand() *cobra.Command {
	var (
		group string
		limit string
	)
	cmd := &cobra.Command{
		Use:   "ping",
		Short: "Check SSH connectivity to target hosts natively via rig",
		RunE: func(cmd *cobra.Command, args []string) error {
			runner, err := c.getRunner()
			if err != nil {
				return err
			}
			targets, err := runner.ResolveHosts(group, limit)
			if err != nil {
				return err
			}

			cmd.Printf("Pinging %d host(s) in group %q via native SSH...\n", len(targets), group)
			results := runner.ForEachHost(cmd.Context(), targets, func(ctx context.Context, target *cluster.HostTarget) (string, error) {
				return cluster.ExecShell(ctx, target, "echo pong", 10)
			})

			ipHeader := headerStyle.Width(20).Render("HOST IP")
			statusHeader := headerStyle.Width(12).Render("STATUS")
			latencyHeader := headerStyle.Width(12).Render("LATENCY")
			msgHeader := headerStyle.Width(50).Render("MESSAGE")
			cmd.Println("\n" + lipgloss.JoinHorizontal(lipgloss.Top, ipHeader, statusHeader, latencyHeader, msgHeader))

			hasFailed := false
			for _, r := range results {
				statusVal := successText.Render("SUCCESS")
				msg := strings.TrimSpace(r.Output)
				if !r.Success {
					statusVal = failText.Render("FAILED")
					msg = r.Err.Error()
					hasFailed = true
				}
				cmd.Println(lipgloss.JoinHorizontal(lipgloss.Top,
					rowStyle.Width(20).Render(r.IP),
					rowStyle.Width(12).Render(statusVal),
					rowStyle.Width(12).Render(r.Duration.Round(time.Millisecond).String()),
					rowStyle.Width(50).Render(msg),
				))
			}
			cmd.Println()

			if hasFailed {
				return fmt.Errorf("some hosts failed to ping")
			}
			cmd.Println("Ping completed successfully.")
			return nil
		},
	}
	cmd.Flags().StringVarP(&group, "group", "g", "all", "target host group to ping")
	cmd.Flags().StringVar(&limit, "limit", "", "restrict to specific host IP(s), comma-separated")
	return cmd
}
