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
		Short: "Self-upgrade OpsVault and check for configuration schema differences",
		Long: `Self-upgrade the OpsVault binary to the latest or a specific release version.

After replacing the binary, OpsVault automatically runs the new binary's
'reconfig --dry-run' command if an existing default.yaml is detected:
  1. Compares your current default.yaml with the new version's embedded template.
  2. If differences exist, highlights them in red and prompts you to run 'opsvault reconfig'.
  3. If your configuration is already up-to-date, skips silently.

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

// runPostUpgradeReconfig invokes the newly installed binary's 'reconfig --dry-run'
// to check for configuration differences without modifying existing files.
// If differences are found, they are highlighted in red with a strong prompt to run reconfig.
// If there are no differences, it returns silently.
func runPostUpgradeReconfig(cmd *cobra.Command, cfg *viper.Viper, executablePath string) {
	targetCfg := resolveReconfigTargetPath(cfg, "")
	if _, err := os.Stat(targetCfg); err != nil {
		return
	}

	bakDir := resolveReconfigBackupDir(cfg, targetCfg, "")
	reconfigCmd := exec.Command(executablePath, "reconfig", "--config-path", targetCfg, "--backup-dir", bakDir, "--dry-run")
	out, err := reconfigCmd.CombinedOutput()
	if err != nil {
		cmd.Printf("\n%s Config diff check failed: %v\n", warnStyle.Render("⚠"), err)
		if msg := strings.TrimSpace(string(out)); msg != "" {
			cmd.Println(msg)
		}
		cmd.Printf("Please run %s to inspect or merge new config fields.\n",
			diffBoldRedStyle.Render("opsvault reconfig --dry-run"),
		)
		return
	}

	renderPostUpgradeDiff(cmd, string(out))
}

type parsedDryRunDiff struct {
	TargetLine    string
	PreservedLine string
	AddedLine     string
	DiffLines     []string
}

func parseReconfigDryRunOutput(raw string) (parsedDryRunDiff, bool) {
	var parsed parsedDryRunDiff
	if strings.TrimSpace(raw) == "" ||
		strings.Contains(raw, "already up-to-date") ||
		strings.Contains(raw, "no missing fields") {
		return parsed, false
	}

	for _, line := range strings.Split(raw, "\n") {
		cleaned := cleanCardLine(line)
		if cleaned == "" {
			continue
		}
		switch {
		case strings.HasPrefix(cleaned, "Target:"):
			parsed.TargetLine = cleaned
		case strings.HasPrefix(cleaned, "Preserved:"):
			parsed.PreservedLine = cleaned
		case strings.HasPrefix(cleaned, "Added:"):
			parsed.AddedLine = cleaned
		case strings.HasPrefix(cleaned, "- [missing]"):
			parsed.DiffLines = append(parsed.DiffLines, "  "+cleaned)
		case strings.HasPrefix(cleaned, "+ "):
			key := strings.TrimSpace(strings.TrimPrefix(cleaned, "+ "))
			parsed.DiffLines = append(parsed.DiffLines, fmt.Sprintf("  - [missing] %s  ->  + %s", key, key))
		case strings.HasPrefix(cleaned, "... and ") && strings.HasSuffix(cleaned, "more"):
			parsed.DiffLines = append(parsed.DiffLines, "  "+cleaned)
		}
	}

	hasDiff := parsed.AddedLine != "" || len(parsed.DiffLines) > 0
	return parsed, hasDiff
}

func cleanCardLine(line string) string {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(trimmed, "╭") || strings.HasPrefix(trimmed, "╰") {
		return ""
	}
	trimmed = strings.TrimPrefix(trimmed, "│")
	trimmed = strings.TrimSuffix(trimmed, "│")
	return strings.TrimSpace(trimmed)
}

func renderPostUpgradeDiff(cmd *cobra.Command, rawOutput string) {
	parsed, hasDiff := parseReconfigDryRunOutput(rawOutput)
	if !hasDiff {
		return
	}

	var lines []string
	lines = append(lines, diffBoldRedStyle.Render("⚠ Configuration Differences Detected (reconfig --dry-run)"))
	lines = append(lines, "")
	if parsed.TargetLine != "" {
		lines = append(lines, parsed.TargetLine)
	}
	if parsed.PreservedLine != "" {
		lines = append(lines, parsed.PreservedLine)
	}
	if parsed.AddedLine != "" {
		lines = append(lines, diffBoldRedStyle.Render(parsed.AddedLine))
	}
	if len(parsed.DiffLines) > 0 {
		lines = append(lines, "")
		for _, dl := range parsed.DiffLines {
			lines = append(lines, diffRedStyle.Render(dl))
		}
	}
	lines = append(lines, "")
	lines = append(lines, diffBoldRedStyle.Render("! ACTION REQUIRED: Please run 'opsvault reconfig' to apply these new config fields."))
	lines = append(lines, infoStyle.Render("  (Your existing passwords, ports, and custom settings will be backed up and preserved.)"))

	card := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("9")).
		Padding(0, 2).
		Render(strings.Join(lines, "\n"))
	cmd.Println("\n" + card)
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

