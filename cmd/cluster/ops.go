package clustercmd

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"OpsVault/internal/driver/cluster"
	"OpsVault/pkg/credutil"

	"github.com/spf13/cobra"
)

func (c *commandSet) newDeployCommand() *cobra.Command {
	var (
		service string
		group   string
		limit   string
		noStart bool
	)

	cmd := &cobra.Command{
		Use:   "deploy",
		Short: "Deploy middleware service onto remote hosts via pushed opsvault binary",
		RunE: func(cmd *cobra.Command, args []string) error {
			if service == "" {
				return errors.New("service name must be specified, use --service")
			}
			remoteArgs, creds, err := c.buildDeployArgs(service, group, noStart)
			if err != nil {
				return err
			}

			if err := c.runRemoteOpsVault(cmd, group, limit, remoteArgs, "deploy"); err != nil {
				return err
			}
			if len(creds) > 0 {
				credutil.PrintCredentials(strings.ToUpper(service), creds)
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&service, "service", "s", "", "middleware service to deploy (mysql, redis, rabbitmq, nginx, minio, nacos, postgres, kafka, etc.)")
	cmd.Flags().StringVarP(&group, "group", "g", "all", "target host group for deployment")
	cmd.Flags().StringVar(&limit, "limit", "", "restrict to specific host IP(s), comma-separated")
	cmd.Flags().BoolVar(&noStart, "no-start", false, "pass --no-start when supported by the service")
	_ = cmd.MarkFlagRequired("service")
	return cmd
}

func (c *commandSet) newUninstallCommand() *cobra.Command {
	var (
		service string
		group   string
		limit   string
		purge   bool
	)

	cmd := &cobra.Command{
		Use:   "uninstall",
		Short: "Uninstall middleware service on remote hosts via pushed opsvault binary",
		RunE: func(cmd *cobra.Command, args []string) error {
			if service == "" {
				return errors.New("service name must be specified, use --service")
			}
			remoteArgs := fmt.Sprintf("%s uninstall", service)
			if purge {
				remoteArgs += " --purge"
			}
			return c.runRemoteOpsVault(cmd, group, limit, remoteArgs, "uninstall")
		},
	}

	cmd.Flags().StringVarP(&service, "service", "s", "", "middleware service to uninstall")
	cmd.Flags().StringVarP(&group, "group", "g", "all", "target host group")
	cmd.Flags().StringVar(&limit, "limit", "", "restrict to specific host IP(s), comma-separated")
	cmd.Flags().BoolVar(&purge, "purge", false, "also delete remote service data directory")
	_ = cmd.MarkFlagRequired("service")
	return cmd
}

func (c *commandSet) newReloadCommand() *cobra.Command {
	var (
		service string
		group   string
		limit   string
	)

	cmd := &cobra.Command{
		Use:   "reload",
		Short: "Reload middleware service configuration on remote hosts via pushed opsvault binary",
		RunE: func(cmd *cobra.Command, args []string) error {
			if service == "" {
				return errors.New("service name must be specified, use --service")
			}
			if service != "nginx" {
				return fmt.Errorf("unsupported service for reload: %s. Supported: nginx", service)
			}
			return c.runRemoteOpsVault(cmd, group, limit, fmt.Sprintf("%s reload", service), "reload")
		},
	}

	cmd.Flags().StringVarP(&service, "service", "s", "", "middleware service to reload (nginx)")
	cmd.Flags().StringVarP(&group, "group", "g", "all", "target host group")
	cmd.Flags().StringVar(&limit, "limit", "", "restrict to specific host IP(s), comma-separated")
	_ = cmd.MarkFlagRequired("service")
	return cmd
}

func (c *commandSet) newStatusCommand() *cobra.Command {
	var (
		service string
		group   string
		limit   string
	)

	cmd := &cobra.Command{
		Use:   "status",
		Short: "Query middleware service status across remote hosts via pushed opsvault binary",
		RunE: func(cmd *cobra.Command, args []string) error {
			if service == "" {
				return errors.New("service name must be specified, use --service")
			}
			return c.runRemoteOpsVault(cmd, group, limit, fmt.Sprintf("%s status", service), "status")
		},
	}

	cmd.Flags().StringVarP(&service, "service", "s", "", "middleware service to query (mysql, redis, nginx, etc.)")
	cmd.Flags().StringVarP(&group, "group", "g", "all", "target host group")
	cmd.Flags().StringVar(&limit, "limit", "", "restrict to specific host IP(s), comma-separated")
	_ = cmd.MarkFlagRequired("service")
	return cmd
}

func (c *commandSet) runRemoteOpsVault(cmd *cobra.Command, group, limit, subArgs, actionName string) error {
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
	remoteCfg := filepath.ToSlash(filepath.Join(dataRoot, "configs", "default.yaml"))

	remoteCmd := fmt.Sprintf(
		`BIN=$(command -v opsvault || echo /usr/local/bin/opsvault); `+
			`if [ ! -x "$BIN" ]; then echo "opsvault binary not found on remote host; run 'opsvault cluster push --group %s' first" >&2; exit 127; fi; `+
			`if [ -f %q ]; then "$BIN" --config %q %s; else "$BIN" %s; fi`,
		group, remoteCfg, remoteCfg, subArgs, subArgs,
	)

	cmd.Printf("Running cluster %s (%s) on %d host(s)...\n", actionName, subArgs, len(targets))
	results := runner.ForEachHost(cmd.Context(), targets, func(ctx context.Context, target *cluster.HostTarget) (string, error) {
		return cluster.ExecShell(ctx, target, remoteCmd, 0)
	})

	hasFailed := false
	for _, r := range results {
		if r.Success {
			cmd.Printf("%s | %s (%s)\n", r.IP, successText.Render("SUCCESS"), r.Duration)
		} else {
			hasFailed = true
			cmd.Printf("%s | %s (%s): %v\n", r.IP, failText.Render("FAILED"), r.Duration, r.Err)
		}
		if out := strings.TrimSpace(r.Output); out != "" {
			cmd.Println(out)
		}
		cmd.Println()
	}

	if hasFailed {
		return fmt.Errorf("cluster %s failed on one or more hosts", actionName)
	}
	return nil
}

func (c *commandSet) buildDeployArgs(service, group string, noStart bool) (string, []credutil.Credential, error) {
	v := c.config
	var creds []credutil.Credential
	args := fmt.Sprintf("%s install", service)

	switch service {
	case "mysql":
		pwd := v.GetString("mysql.root_password")
		if pwd == "" {
			pwd = credutil.GenPassword(20)
		}
		args += fmt.Sprintf(" --root-pwd %q", pwd)
		creds = []credutil.Credential{
			{Label: "目标分组", Value: group},
			{Label: "用户名", Value: "root"},
			{Label: "密  码", Value: pwd},
		}
	case "redis":
		pwd := v.GetString("redis.password")
		if pwd != "" {
			args += fmt.Sprintf(" --pwd %q", pwd)
		} else {
			pwd = "(无认证)"
		}
		creds = []credutil.Credential{
			{Label: "目标分组", Value: group},
			{Label: "密  码", Value: pwd},
		}
	case "rabbitmq":
		user := v.GetString("rabbitmq.admin_user")
		if user == "" {
			user = "admin"
		}
		pwd := v.GetString("rabbitmq.admin_password")
		if pwd == "" {
			pwd = credutil.GenPassword(20)
		}
		args += fmt.Sprintf(" --admin-user %q --admin-pwd %q", user, pwd)
		creds = []credutil.Credential{
			{Label: "目标分组", Value: group},
			{Label: "用户名", Value: user},
			{Label: "密  码", Value: pwd},
		}
	case "minio":
		pwd := v.GetString("minio.root_password")
		if pwd == "" {
			pwd = credutil.GenPassword(20)
		}
		args += fmt.Sprintf(" --pwd %q", pwd)
		creds = []credutil.Credential{
			{Label: "目标分组", Value: group},
			{Label: "密  码", Value: pwd},
		}
	case "nginx":
		if noStart {
			args += " --no-start"
		}
	}

	return args, creds, nil
}
