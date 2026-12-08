package clustercmd

import (
	"context"
	"errors"
	"fmt"
	"path"
	"path/filepath"

	"OpsVault/internal/driver/cluster"

	"github.com/spf13/cobra"
)

func (c *commandSet) newPullCommand() *cobra.Command {
	var (
		group      string
		limit      string
		remotePath string
		outDir     string
	)

	cmd := &cobra.Command{
		Use:   "pull",
		Short: "Pull a remote file (logs, configs, etc.) from target hosts via SFTP",
		RunE: func(cmd *cobra.Command, args []string) error {
			if remotePath == "" {
				return errors.New("remote file path must be specified, use --remote")
			}

			runner, err := c.getRunner()
			if err != nil {
				return err
			}
			targets, err := runner.ResolveHosts(group, limit)
			if err != nil {
				return err
			}

			absOut, err := filepath.Abs(outDir)
			if err != nil {
				return fmt.Errorf("failed to resolve output directory %s: %w", outDir, err)
			}

			fileName := path.Base(remotePath)
			cmd.Printf("Pulling %s from %d host(s) into %s...\n", remotePath, len(targets), absOut)

			results := runner.ForEachHost(cmd.Context(), targets, func(_ context.Context, target *cluster.HostTarget) (string, error) {
				localPath := filepath.Join(absOut, target.Host.IP, fileName)
				if err := cluster.DownloadFile(target, remotePath, localPath); err != nil {
					return "", err
				}
				return localPath, nil
			})

			hasFailed := false
			for _, r := range results {
				if r.Success {
					cmd.Printf("%s | %s -> %s (%s)\n", r.IP, successText.Render("PULLED"), r.Output, r.Duration)
				} else {
					hasFailed = true
					cmd.Printf("%s | %s: %v\n", r.IP, failText.Render("FAILED"), r.Err)
				}
			}
			if hasFailed {
				return fmt.Errorf("pull failed on one or more hosts")
			}
			cmd.Println("Pull completed successfully.")
			return nil
		},
	}

	cmd.Flags().StringVarP(&group, "group", "g", "all", "target host group")
	cmd.Flags().StringVar(&limit, "limit", "", "restrict to specific host IP(s), comma-separated")
	cmd.Flags().StringVarP(&remotePath, "remote", "r", "", "remote file path to download")
	cmd.Flags().StringVarP(&outDir, "out", "o", "./cluster_pulls", "local output directory (files are saved under <out>/<ip>/)")
	_ = cmd.MarkFlagRequired("remote")
	return cmd
}
