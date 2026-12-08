package clustercmd

import (
	"context"
	"fmt"
	"strings"

	"OpsVault/internal/driver/ansible"
	"OpsVault/internal/driver/cluster"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

const doctorInspectionCmd = `echo "===UPTIME==="; uptime; echo "===FREE==="; free -m; echo "===DF==="; df -h /; echo "===SERVICES==="; systemctl is-active docker || echo "inactive"; systemctl is-active nginx || echo "inactive"; if docker inspect opsvault-minio >/dev/null 2>&1; then docker inspect opsvault-minio | grep '"Status":' | cut -d'"' -f4; else echo "inactive"; fi; if docker inspect opsvault-nacos >/dev/null 2>&1; then docker inspect opsvault-nacos | grep '"Status":' | cut -d'"' -f4; else echo "inactive"; fi`

func (c *commandSet) newDoctorCommand() *cobra.Command {
	var (
		group string
		limit string
	)
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Batch inspect remote host status and resource usage natively via rig",
		RunE: func(cmd *cobra.Command, args []string) error {
			runner, err := c.getRunner()
			if err != nil {
				return err
			}
			targets, err := runner.ResolveHosts(group, limit)
			if err != nil {
				return err
			}

			cmd.Printf("Inspecting %d host(s) in group %q via native SSH...\n", len(targets), group)
			results := runner.ForEachHost(cmd.Context(), targets, func(ctx context.Context, target *cluster.HostTarget) (string, error) {
				return cluster.ExecShell(ctx, target, doctorInspectionCmd, 20)
			})

			// Adapt outputs into ansible.ParseDoctorOutput format to reuse parser logic.
			var combined strings.Builder
			for _, r := range results {
				if r.Success {
					combined.WriteString(fmt.Sprintf("%s | SUCCESS | rc=0 >>\n%s\n", r.IP, r.Output))
				} else {
					combined.WriteString(fmt.Sprintf("%s | FAILED | %v\n", r.IP, r.Err))
				}
			}

			statuses := ansible.ParseDoctorOutput(combined.String())
			if len(statuses) == 0 {
				cmd.Println("No inspection results returned from remote hosts.")
				return nil
			}

			cmd.Println("\n" + lipgloss.JoinHorizontal(lipgloss.Top,
				headerStyle.Width(18).Render("HOST IP"),
				headerStyle.Width(12).Render("STATUS"),
				headerStyle.Width(15).Render("UPTIME"),
				headerStyle.Width(20).Render("MEMORY (USED/TOTAL)"),
				headerStyle.Width(15).Render("DISK (USED/TOTAL)"),
				headerStyle.Width(10).Render("DOCKER"),
				headerStyle.Width(10).Render("NGINX"),
				headerStyle.Width(10).Render("MINIO"),
				headerStyle.Width(10).Render("NACOS"),
			))

			for _, r := range statuses {
				cmd.Println(lipgloss.JoinHorizontal(lipgloss.Top,
					rowStyle.Width(18).Render(r.IP),
					rowStyle.Width(12).Render(renderDoctorStatus(r.Status)),
					rowStyle.Width(15).Render(r.Uptime),
					rowStyle.Width(20).Render(formatMem(r)),
					rowStyle.Width(15).Render(formatDisk(r)),
					rowStyle.Width(10).Render(renderServiceState(r.DockerState)),
					rowStyle.Width(10).Render(renderServiceState(r.NginxState)),
					rowStyle.Width(10).Render(renderServiceState(r.MinIOState)),
					rowStyle.Width(10).Render(renderServiceState(r.NacosState)),
				))
			}
			cmd.Println()
			return nil
		},
	}
	cmd.Flags().StringVarP(&group, "group", "g", "all", "target host group to inspect")
	cmd.Flags().StringVar(&limit, "limit", "", "restrict to specific host IP(s), comma-separated")
	return cmd
}

func renderDoctorStatus(status string) string {
	switch status {
	case "SUCCESS", "CHANGED":
		return successText.Render("ONLINE")
	case "UNREACHABLE":
		return failText.Render("UNREACHABLE")
	default:
		return failText.Render(status)
	}
}

func renderServiceState(state string) string {
	if state == "active" || state == "running" {
		return successText.Render("active")
	}
	if state == "" || state == "inactive" {
		return warnText.Render("inactive")
	}
	return failText.Render(state)
}

func formatMem(r ansible.HostStatus) string {
	if r.MemTotal == "" {
		return "-"
	}
	return fmt.Sprintf("%s/%s", r.MemUsed, r.MemTotal)
}

func formatDisk(r ansible.HostStatus) string {
	if r.DiskSize == "" {
		return "-"
	}
	return fmt.Sprintf("%s/%s (%s)", r.DiskUsed, r.DiskSize, r.DiskUsePct)
}
