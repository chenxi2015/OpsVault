package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"OpsVault/configs"
	"OpsVault/pkg/fileutil"
	"OpsVault/pkg/logger"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newReconfigCommand(cfg *viper.Viper) *cobra.Command {
	var (
		configPath string
		backupDir  string
		dryRun     bool
		forceReset bool
	)

	cmd := &cobra.Command{
		Use:   "reconfig",
		Short: "Reconcile default.yaml with the latest embedded template without overwriting existing values",
		Long: `Safely synchronize your local default.yaml with the latest built-in configuration schema.

Existing settings (passwords, ports, custom paths, image tags) and YAML comments are
preserved intact. Only missing sections or fields introduced in newer OpsVault versions
are appended. Before any modification is written, a timestamped backup of the current
configuration file is created automatically.`,
		Example: `  # Merge missing config fields into the active default.yaml (auto-backups first)
  opsvault reconfig

  # Preview which new fields would be added without modifying files
  opsvault reconfig --dry-run

  # Reconcile a specific config file
  opsvault reconfig --config-path /data/opsvault/configs/default.yaml

  # Reset to the latest default template (still creates a backup first)
  opsvault reconfig --force`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			target := resolveReconfigTargetPath(cfg, configPath)
			bakDir := resolveReconfigBackupDir(cfg, target, backupDir)

			res, err := configs.ReconfigDefaultConfig(configs.ReconfigOptions{
				TargetPath: target,
				BackupDir:  bakDir,
				DryRun:     dryRun,
				ForceReset: forceReset,
			})
			if err != nil {
				logger.AuditLog("reconfig", "merge", err.Error(), false)
				return fmt.Errorf("reconfig failed: %w", err)
			}

			logger.AuditLog("reconfig", "merge", fmt.Sprintf("target=%s added=%d changed=%v dryRun=%v", res.TargetPath, len(res.AddedKeys), res.Changed, dryRun), true)
			printReconfigSummary(cmd, res, dryRun, forceReset)
			return nil
		},
	}

	cmd.Flags().StringVar(&configPath, "config-path", "", "Path to target default.yaml (defaults to active config or standard config dir)")
	cmd.Flags().StringVar(&backupDir, "backup-dir", "", "Directory to store config backups before modifying")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Preview missing fields without writing or backing up")
	cmd.Flags().BoolVarP(&forceReset, "force", "f", false, "Reset config to the latest embedded template (creates a backup first)")

	return cmd
}

func resolveReconfigTargetPath(cfg *viper.Viper, explicit string) string {
	if strings.TrimSpace(explicit) != "" {
		return explicit
	}
	if cfg != nil && strings.TrimSpace(cfg.ConfigFileUsed()) != "" {
		return cfg.ConfigFileUsed()
	}
	return fileutil.GetDefaultWriteConfigPath()
}

func resolveReconfigBackupDir(cfg *viper.Viper, targetPath, explicit string) string {
	if strings.TrimSpace(explicit) != "" {
		return explicit
	}
	if cfg != nil {
		if bakRoot := strings.TrimSpace(cfg.GetString("backup.storage_path")); bakRoot != "" {
			return filepath.Join(bakRoot, "configs")
		}
		if rootDir := strings.TrimSpace(cfg.GetString("system.root_dir")); rootDir != "" {
			return filepath.Join(rootDir, "bak", "configs")
		}
	}
	return filepath.Dir(targetPath)
}

var (
	diffRedStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	diffBoldRedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)
)

func printReconfigSummary(cmd *cobra.Command, res *configs.ReconfigResult, dryRun, forceReset bool) {
	if !res.Changed {
		cmd.Printf("%s %s (all %d existing keys preserved, no missing fields)\n",
			successStyle.Render("✓ Configuration is already up-to-date:"),
			res.TargetPath,
			res.PreservedCount,
		)
		return
	}

	var lines []string
	borderColor := lipgloss.Color("10")
	if dryRun {
		borderColor = lipgloss.Color("9")
		lines = append(lines, diffBoldRedStyle.Render("★ Dry-Run Preview: Configuration differences detected (no files modified)"))
	} else if res.Created {
		lines = append(lines, successStyle.Render("✓ Created new configuration from latest template"))
	} else if forceReset {
		lines = append(lines, warnStyle.Render("✓ Configuration reset to latest template"))
	} else {
		lines = append(lines, successStyle.Render("✓ Configuration reconciled safely (existing passwords & settings preserved)"))
	}

	lines = append(lines, fmt.Sprintf("%s %s", infoStyle.Render("Target:   "), res.TargetPath))
	if res.BackupPath != "" {
		lines = append(lines, fmt.Sprintf("%s %s", infoStyle.Render("Backup:   "), res.BackupPath))
	}
	if !res.Created && !forceReset {
		lines = append(lines, fmt.Sprintf("%s %d existing keys preserved", infoStyle.Render("Preserved:"), res.PreservedCount))
	}
	lines = append(lines, fmt.Sprintf("%s %d new fields", infoStyle.Render("Added:    "), len(res.AddedKeys)))

	maxShow := 15
	if dryRun {
		lines = append(lines, renderDiffLines(res, maxShow)...)
		lines = append(lines, "")
		lines = append(lines, diffBoldRedStyle.Render("! Action required: run 'opsvault reconfig' to apply these new fields safely."))
	} else {
		for i, k := range res.AddedKeys {
			if i >= maxShow {
				lines = append(lines, fmt.Sprintf("  ... and %d more", len(res.AddedKeys)-maxShow))
				break
			}
			lines = append(lines, "  + "+k)
		}
	}

	card := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Padding(0, 2).
		Render(strings.Join(lines, "\n"))
	cmd.Println(card)
}

func renderDiffLines(res *configs.ReconfigResult, maxShow int) []string {
	total := len(res.AddedDiffs)
	if total == 0 {
		total = len(res.AddedKeys)
	}
	var out []string
	for i := 0; i < total; i++ {
		if i >= maxShow {
			out = append(out, diffRedStyle.Render(fmt.Sprintf("  ... and %d more", total-maxShow)))
			break
		}
		if i < len(res.AddedDiffs) {
			d := res.AddedDiffs[i]
			out = append(out, diffRedStyle.Render(fmt.Sprintf("  - [missing] %s  ->  + %s: %s", d.Key, d.Key, d.DefaultValue)))
		} else {
			k := res.AddedKeys[i]
			out = append(out, diffRedStyle.Render(fmt.Sprintf("  - [missing] %s  ->  + %s", k, k)))
		}
	}
	return out
}
