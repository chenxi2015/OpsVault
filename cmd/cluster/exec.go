package clustercmd

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"OpsVault/internal/driver/cluster"
	"OpsVault/pkg/logger"
	"OpsVault/pkg/safety"

	"github.com/spf13/cobra"
)

type execTarget struct {
	displayName string
	content     string
	scriptPath  string
	auditDetail string
	isScript    bool
}

func resolveExecTarget(commandStr, scriptFile string) (*execTarget, error) {
	if commandStr == "" && scriptFile == "" {
		return nil, errors.New("either --cmd/-c or --file/-f must be specified")
	}
	if commandStr != "" && scriptFile != "" {
		return nil, errors.New("--cmd and --file are mutually exclusive")
	}
	if commandStr != "" {
		return &execTarget{
			displayName: commandStr,
			content:     commandStr,
			auditDetail: fmt.Sprintf("cmd=%q", commandStr),
		}, nil
	}

	absPath, err := filepath.Abs(scriptFile)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve script file path: %w", err)
	}
	fi, err := os.Stat(absPath)
	if err != nil {
		return nil, fmt.Errorf("script file not found: %w", err)
	}
	if fi.IsDir() {
		return nil, fmt.Errorf("script path is a directory: %s", scriptFile)
	}
	contentBytes, err := os.ReadFile(absPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read script file: %w", err)
	}
	if strings.TrimSpace(string(contentBytes)) == "" {
		return nil, errors.New("script file is empty")
	}
	return &execTarget{
		displayName: scriptFile,
		content:     string(contentBytes),
		scriptPath:  absPath,
		auditDetail: fmt.Sprintf("file=%q", scriptFile),
		isScript:    true,
	}, nil
}

func (c *commandSet) newExecCommand() *cobra.Command {
	var (
		group            string
		commandStr       string
		scriptFile       string
		limit            string
		timeoutSec       int
		dryRun           bool
		yes              bool
		allowDestructive bool
	)
	cmd := &cobra.Command{
		Use:   "exec",
		Short: "Execute a shell command or local script across hosts natively via rig",
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolveExecTarget(commandStr, scriptFile)
			if err != nil {
				return err
			}

			assessment := safety.AssessShell(target.content)
			detail := fmt.Sprintf("group=%s limit=%q timeout=%ds dry_run=%v level=%s reasons=%q %s",
				group, limit, timeoutSec, dryRun, assessment.Level, assessment.FormatReasons(), target.auditDetail)

			printExecHeader(cmd, group, limit, target, assessment)

			if dryRun {
				logger.AuditLog("cluster", "exec-dry-run", detail, true)
				cmd.Println("[dry-run] no command was sent to remote hosts")
				return nil
			}

			if err := enforceSafetyGate(cmd, assessment, allowDestructive, yes, detail); err != nil {
				return err
			}

			runner, err := c.getRunner()
			if err != nil {
				logger.AuditLog("cluster", "exec-error", detail, false)
				return err
			}
			targets, err := runner.ResolveHosts(group, limit)
			if err != nil {
				logger.AuditLog("cluster", "exec-error", detail, false)
				return err
			}

			ctx := cmd.Context()
			if timeoutSec > 0 {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, time.Duration(timeoutSec+10)*time.Second)
				defer cancel()
			}

			results := runner.ForEachHost(ctx, targets, func(ctx context.Context, ht *cluster.HostTarget) (string, error) {
				if target.isScript {
					return cluster.ExecScript(ctx, ht, target.scriptPath, timeoutSec)
				}
				return cluster.ExecShell(ctx, ht, target.content, timeoutSec)
			})

			hasFailed := false
			for _, r := range results {
				if r.Success {
					cmd.Printf("%s | %s (%s)\n", r.IP, successText.Render("SUCCESS"), r.Duration.Round(time.Millisecond))
				} else {
					hasFailed = true
					cmd.Printf("%s | %s (%s): %v\n", r.IP, failText.Render("FAILED"), r.Duration.Round(time.Millisecond), r.Err)
				}
				if out := strings.TrimSpace(r.Output); out != "" {
					cmd.Println(out)
				}
				cmd.Println()
			}

			if hasFailed {
				logger.AuditLog("cluster", "exec", detail, false)
				return fmt.Errorf("execution failed on one or more hosts")
			}
			logger.AuditLog("cluster", "exec", detail, true)
			return nil
		},
	}

	cmd.Flags().StringVarP(&group, "group", "g", "all", "target host group")
	cmd.Flags().StringVarP(&commandStr, "cmd", "c", "", "shell command to execute")
	cmd.Flags().StringVarP(&scriptFile, "file", "f", "", "path to local shell script to execute")
	cmd.Flags().StringVar(&limit, "limit", "", "restrict to specific host IP(s), comma-separated")
	cmd.Flags().IntVar(&timeoutSec, "timeout", 0, "remote command timeout in seconds (0 = no timeout)")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print the parsed command + risk level without sending to remote hosts")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "skip interactive confirmation (still blocked for dangerous without --allow-destructive)")
	cmd.Flags().BoolVar(&allowDestructive, "allow-destructive", false, "permit dangerous commands (requires interactive confirmation or --yes)")
	return cmd
}

func enforceSafetyGate(cmd *cobra.Command, a safety.Assessment, allowDestructive, yes bool, detail string) error {
	switch a.Level {
	case safety.RiskDangerous:
		if !allowDestructive {
			logger.AuditLog("cluster", "exec-blocked", detail, false)
			return fmt.Errorf(
				"refused: command matches destructive pattern %s\n"+
					"If you really intend this, re-run with --allow-destructive and a narrowed --limit.",
				a.FormatReasons())
		}
		if !yes {
			if err := requireConfirmation(cmd, "DANGEROUS", detail); err != nil {
				return err
			}
		}
	case safety.RiskMutating:
		if !yes {
			if err := requireConfirmation(cmd, "MUTATING", detail); err != nil {
				return err
			}
		}
	case safety.RiskSafe:
		// read-only commands proceed immediately
	}
	return nil
}

func printExecHeader(cmd *cobra.Command, group, limit string, target *execTarget, a safety.Assessment) {
	cmd.Printf("\n=== opsvault cluster exec ===\n")
	cmd.Printf("  group:   %s\n", group)
	if limit != "" {
		cmd.Printf("  limit:   %s\n", limit)
	}
	if target.isScript {
		cmd.Printf("  script:  %s\n", target.displayName)
	} else {
		cmd.Printf("  command: %s\n", target.displayName)
	}
	cmd.Printf("  risk:    %s %s\n\n", a.Level, a.FormatReasons())
}

func isNonInteractiveStdin(cmd *cobra.Command) bool {
	f, ok := cmd.InOrStdin().(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return true
	}
	return (fi.Mode() & os.ModeCharDevice) == 0
}

func requireConfirmation(cmd *cobra.Command, level, detail string) error {
	if isNonInteractiveStdin(cmd) {
		logger.AuditLog("cluster", "exec-blocked-non-tty", detail, false)
		return fmt.Errorf(
			"blocked: %s command requires interactive confirmation in a TTY (re-run with --yes after explicit user approval)",
			level)
	}
	if !confirmInteractively(cmd, level) {
		logger.AuditLog("cluster", "exec-declined", detail, false)
		return errors.New("aborted by user")
	}
	return nil
}

func confirmInteractively(cmd *cobra.Command, level string) bool {
	cmd.Printf("Type %s to confirm execution on the target group: ", level)
	reader := bufio.NewReader(cmd.InOrStdin())
	line, err := reader.ReadString('\n')
	if err != nil {
		return false
	}
	return strings.TrimSpace(line) == level
}
