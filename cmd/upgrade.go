package cmd

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"OpsVault/pkg/logger"
	"OpsVault/pkg/selfupdate"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the current OpsVault version and platform info",
		Run: func(cmd *cobra.Command, _ []string) {
			card := lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("14")).
				Padding(0, 2).
				Render(fmt.Sprintf(
					"%s  %s\n%s  %s/%s\n%s  %s",
					infoStyle.Render("Version:   "),
					successStyle.Render(Version),
					infoStyle.Render("Platform:  "),
					runtime.GOOS, runtime.GOARCH,
					infoStyle.Render("Go Runtime:"),
					runtime.Version(),
				))
			cmd.Println(card)
		},
	}
}

func newUpgradeCommand(cfg *viper.Viper) *cobra.Command {
	var (
		tag       string
		checkOnly bool
		force     bool
	)

	cmd := &cobra.Command{
		Use:   "upgrade",
		Short: "Self-upgrade OpsVault and safely reconcile existing configuration files",
		Long: `Self-upgrade the OpsVault binary to the latest or a specific release version.

After replacing the binary, OpsVault automatically invokes the new binary's 'reconfig'
command if an existing default.yaml is detected:
  1. Creates a timestamped backup of your current default.yaml first.
  2. Preserves all existing settings (passwords, ports, custom paths, image tags).
  3. Appends only newly introduced middleware sections and fields.

Note: --force (-f) only forces re-downloading and replacing the binary itself; it never
overwrites your configuration passwords or custom parameters.`,
		Example: `  # Upgrade to the latest stable version and auto-sync new config fields
  opsvault upgrade

  # Upgrade or rollback to a specific version
  opsvault upgrade --tag v1.0.0

  # Force reinstall binary even if already on the target version
  opsvault upgrade --force

  # Only check if a newer version is available
  opsvault upgrade --check`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			var proxies []string
			if cfg != nil {
				proxies = cfg.GetStringSlice("system.github_proxies")
			}

			updater := selfupdate.New(selfupdate.Options{
				CurrentVersion: Version,
				TargetTag:      tag,
				CheckOnly:      checkOnly,
				Force:          force,
				Proxies:        proxies,
				OnProgress:     newUpgradeProgressCallback(cmd.OutOrStdout()),
			})

			cmd.Printf("%s Current version: %s (%s/%s)\n",
				infoStyle.Render("->"),
				headerStyle.Render(Version),
				runtime.GOOS, runtime.GOARCH,
			)

			res, err := updater.Run()
			if err != nil {
				logger.AuditLog("selfupdate", "upgrade", err.Error(), false)
				return fmt.Errorf("opsvault self-upgrade failed: %w", err)
			}

			if res.AlreadyLatest {
				cmd.Println(successStyle.Render(fmt.Sprintf("✓ OpsVault is already at the target version (%s).", res.TargetVersion)))
				return nil
			}

			if checkOnly {
				cmd.Println(warnStyle.Render(fmt.Sprintf("★ New version available: %s -> %s", res.CurrentVersion, res.TargetVersion)))
				if notes := strings.TrimSpace(res.ReleaseNotes); notes != "" {
					cmd.Printf("\n%s\n%s\n", titleStyle.Render("Release Notes:"), notes)
				}
				cmd.Printf("\nRun %s to upgrade now.\n", successStyle.Render("opsvault upgrade"))
				return nil
			}

			logger.AuditLog("selfupdate", "upgrade", fmt.Sprintf("%s -> %s (%s)", res.CurrentVersion, res.TargetVersion, res.ExecutablePath), true)

			summary := lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("10")).
				Padding(0, 2).
				Render(fmt.Sprintf(
					"%s\n%s %s -> %s\n%s %s",
					successStyle.Render("✓ OpsVault upgraded successfully!"),
					infoStyle.Render("Version:"),
					res.CurrentVersion,
					successStyle.Render(res.TargetVersion),
					infoStyle.Render("Binary: "),
					res.ExecutablePath,
				))
			cmd.Println("\n" + summary)

			runPostUpgradeReconfig(cmd, cfg, res.ExecutablePath)
			return nil
		},
	}

	cmd.Flags().StringVar(&tag, "tag", "", "Target version tag to install (e.g. v1.0.0, defaults to latest)")
	cmd.Flags().BoolVar(&checkOnly, "check", false, "Only check for updates without downloading or replacing binary")
	cmd.Flags().BoolVarP(&force, "force", "f", false, "Force reinstall binary even if already on the target version (never overwrites configs)")

	return cmd
}

// runPostUpgradeReconfig invokes the newly installed binary's reconfig command so that
// new default.example.yaml fields are merged while existing passwords/settings are backed up and preserved.
func runPostUpgradeReconfig(cmd *cobra.Command, cfg *viper.Viper, executablePath string) {
	targetCfg := resolveReconfigTargetPath(cfg, "")
	if _, err := os.Stat(targetCfg); err != nil {
		cmd.Printf("\n%s No existing config at %s; run %s or %s when ready.\n",
			infoStyle.Render("ℹ"),
			targetCfg,
			successStyle.Render("opsvault init --config-only"),
			successStyle.Render("opsvault reconfig"),
		)
		return
	}

	bakDir := resolveReconfigBackupDir(cfg, targetCfg, "")
	cmd.Printf("\n%s Syncing configuration schema with the new version (existing passwords will be backed up and preserved)...\n",
		infoStyle.Render("->"),
	)

	reconfigCmd := exec.Command(executablePath, "reconfig", "--config-path", targetCfg, "--backup-dir", bakDir)
	out, err := reconfigCmd.CombinedOutput()
	if err != nil {
		cmd.Printf("%s Auto config reconciliation failed: %v\n", warnStyle.Render("⚠"), err)
		if msg := strings.TrimSpace(string(out)); msg != "" {
			cmd.Println(msg)
		}
		cmd.Printf("Please run %s manually to merge new config fields safely.\n",
			successStyle.Render("opsvault reconfig"),
		)
		return
	}

	if msg := strings.TrimSpace(string(out)); msg != "" {
		cmd.Println(msg)
	}
	cmd.Printf("%s You can preview or re-sync config anytime via %s or %s.\n",
		infoStyle.Render("ℹ"),
		successStyle.Render("opsvault reconfig --dry-run"),
		successStyle.Render("opsvault reconfig"),
	)
}

// newUpgradeProgressCallback returns a terminal progress renderer styled with lipgloss.
func newUpgradeProgressCallback(out io.Writer) func(selfupdate.ProgressEvent) {
	const barWidth = 36
	filledStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	emptyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))

	return func(ev selfupdate.ProgressEvent) {
		speedStr := formatByteSize(ev.Speed) + "/s"
		downloadedStr := formatByteSize(float64(ev.Downloaded))

		if ev.Total > 0 {
			percent := float64(ev.Downloaded) / float64(ev.Total)
			if percent < 0 {
				percent = 0
			} else if percent > 1 {
				percent = 1
			}
			filled := int(percent * barWidth)
			bar := filledStyle.Render(strings.Repeat("█", filled)) +
				emptyStyle.Render(strings.Repeat("░", barWidth-filled))
			totalStr := formatByteSize(float64(ev.Total))
			fmt.Fprintf(out, "\r\033[K  [%s] %3.0f%%  %s / %s  (%s)", bar, percent*100, downloadedStr, totalStr, speedStr)
		} else {
			fmt.Fprintf(out, "\r\033[K  Downloading... %s  (%s)", downloadedStr, speedStr)
		}

		if ev.Done {
			fmt.Fprintln(out)
		}
	}
}

func formatByteSize(bytes float64) string {
	units := []string{"B", "KB", "MB", "GB"}
	idx := 0
	for bytes >= 1024 && idx < len(units)-1 {
		bytes /= 1024
		idx++
	}
	if idx == 0 {
		return fmt.Sprintf("%.0f %s", bytes, units[idx])
	}
	return fmt.Sprintf("%.1f %s", bytes, units[idx])
}

