package clustercmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"OpsVault/internal/driver/cluster"

	"github.com/spf13/cobra"
)

func (c *commandSet) newPushCommand() *cobra.Command {
	var (
		group       string
		limit       string
		binPath     string
		cfgPath     string
		scriptsPath string
		force       bool
	)

	cmd := &cobra.Command{
		Use:   "push",
		Short: "Push OpsVault Linux binary, default.yaml config, and scripts to remote hosts via SFTP",
		RunE: func(cmd *cobra.Command, args []string) error {
			resolvedBin, err := resolveLocalBinary(binPath)
			if err != nil {
				return err
			}
			resolvedCfg, err := filepath.Abs(cfgPath)
			if err != nil {
				return fmt.Errorf("failed to resolve config path %s: %w", cfgPath, err)
			}
			if _, err := os.Stat(resolvedCfg); err != nil {
				return fmt.Errorf("config file not found at %s: %w", resolvedCfg, err)
			}

			resolvedScripts := resolveScriptsDir(scriptsPath, resolvedBin)

			runner, err := c.getRunner()
			if err != nil {
				return err
			}
			targets, err := runner.ResolveHosts(group, limit)
			if err != nil {
				return err
			}

			dataRoot := c.config.GetString("docker.data_root")
			if dataRoot == "" {
				dataRoot = c.config.GetString("system.root_dir")
			}
			if dataRoot == "" {
				dataRoot = "/data/opsvault"
			}

			cmd.Printf("Pushing binary (%s) and config (%s) to %d host(s)...\n", resolvedBin, resolvedCfg, len(targets))
			results := runner.ForEachHost(cmd.Context(), targets, func(ctx context.Context, target *cluster.HostTarget) (string, error) {
				if !force {
					if _, err := cluster.ExecShell(ctx, target, "test -x /usr/local/bin/opsvault", 5); err == nil {
						// Still sync config, only skip binary overwrite when not forced
					} else {
						if err := cluster.UploadFile(target, resolvedBin, "/usr/local/bin/opsvault", 0755); err != nil {
							return "", fmt.Errorf("upload binary failed: %w", err)
						}
					}
				} else {
					if err := cluster.UploadFile(target, resolvedBin, "/usr/local/bin/opsvault", 0755); err != nil {
						return "", fmt.Errorf("upload binary failed: %w", err)
					}
				}

				remoteCfg := filepath.ToSlash(filepath.Join(dataRoot, "configs", "default.yaml"))
				if err := cluster.UploadFile(target, resolvedCfg, remoteCfg, 0644); err != nil {
					return "", fmt.Errorf("upload config failed: %w", err)
				}

				if resolvedScripts != "" {
					remoteScripts := filepath.ToSlash(filepath.Join(dataRoot, "scripts"))
					if err := cluster.UploadDir(target, resolvedScripts, remoteScripts); err != nil {
						return "", fmt.Errorf("upload scripts failed: %w", err)
					}
				}
				return "pushed", nil
			})

			hasFailed := false
			for _, r := range results {
				if r.Success {
					cmd.Printf("%s | %s (%s)\n", r.IP, successText.Render("PUSHED"), r.Duration)
				} else {
					hasFailed = true
					cmd.Printf("%s | %s: %v\n", r.IP, failText.Render("FAILED"), r.Err)
				}
			}
			if hasFailed {
				return fmt.Errorf("push failed on one or more hosts")
			}
			cmd.Println("Push completed successfully.")
			return nil
		},
	}

	cmd.Flags().StringVarP(&group, "group", "g", "all", "target host group")
	cmd.Flags().StringVar(&limit, "limit", "", "restrict to specific host IP(s), comma-separated")
	cmd.Flags().StringVar(&binPath, "bin", "./bin/opsvault-linux-amd64", "path to local Linux opsvault binary")
	cmd.Flags().StringVar(&cfgPath, "config-path", "./configs/default.yaml", "path to local default.yaml config")
	cmd.Flags().StringVar(&scriptsPath, "scripts-path", "", "path to local scripts directory (optional)")
	cmd.Flags().BoolVarP(&force, "force", "f", false, "overwrite existing remote binary")
	return cmd
}

func resolveLocalBinary(binPath string) (string, error) {
	absBin, err := filepath.Abs(binPath)
	if err != nil {
		return "", fmt.Errorf("failed to resolve binary path %s: %w", binPath, err)
	}
	if _, err := os.Stat(absBin); err == nil {
		return absBin, nil
	}
	fallback := filepath.Join(filepath.Dir(absBin), "opsvault")
	if _, err := os.Stat(fallback); err == nil {
		return fallback, nil
	}
	return "", fmt.Errorf("linux binary not found at %s (build it with 'GOOS=linux GOARCH=amd64 go build -o bin/opsvault-linux-amd64 .' or pass --bin)", binPath)
}

func resolveScriptsDir(scriptsPath, resolvedBin string) string {
	if scriptsPath != "" {
		if abs, err := filepath.Abs(scriptsPath); err == nil {
			if info, err := os.Stat(abs); err == nil && info.IsDir() {
				return abs
			}
		}
		return ""
	}
	for _, candidate := range []string{filepath.Join(filepath.Dir(resolvedBin), "scripts"), "./scripts"} {
		if abs, err := filepath.Abs(candidate); err == nil {
			if info, err := os.Stat(abs); err == nil && info.IsDir() {
				return abs
			}
		}
	}
	return ""
}
