package cluster

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"OpsVault/internal/driver/ansible"
	"OpsVault/pkg/logger"

	"github.com/k0sproject/rig"
	rigexec "github.com/k0sproject/rig/exec"
	riglog "github.com/k0sproject/rig/log"
	"golang.org/x/crypto/ssh"
)

func init() {
	// Route rig's internal SSH/SFTP logs through opsvault's logger so
	// TRACE/DEBUG lines never pollute stdout unless --debug is set.
	riglog.Log = rigLoggerAdapter{}
}

// rigLoggerAdapter adapts OpsVault's logger to k0sproject/rig's Logger interface.
type rigLoggerAdapter struct{}

func (rigLoggerAdapter) Tracef(msg string, args ...any) {
	if logger.IsDebug() {
		logger.Debugf("[rig] "+msg, args...)
	}
}

func (rigLoggerAdapter) Debugf(msg string, args ...any) {
	if logger.IsDebug() {
		logger.Debugf("[rig] "+msg, args...)
	}
}

func (rigLoggerAdapter) Infof(msg string, args ...any) {
	if logger.IsDebug() {
		logger.Debugf("[rig] "+msg, args...)
	}
}

func (rigLoggerAdapter) Warnf(msg string, args ...any) {
	logger.Warnf("[rig] "+msg, args...)
}

func (rigLoggerAdapter) Errorf(msg string, args ...any) {
	logger.Errorf("[rig] "+msg, args...)
}

const defaultConcurrency = 10

// HostTarget adapts an ansible.HostConfig to a rig.Connection for native SSH/SFTP ops.
type HostTarget struct {
	Group string
	Host  ansible.HostConfig
	Conn  rig.Connection
}

// HostResult captures the outcome of an operation on a single host.
type HostResult struct {
	Group    string
	IP       string
	Port     int
	Success  bool
	Output   string
	Err      error
	Duration time.Duration
}

// Runner executes concurrent cluster operations over k0sproject/rig.
type Runner struct {
	Cfg         *ansible.Config
	Concurrency int
}

// NewRunner creates a Runner backed by the shared inventory configuration.
func NewRunner(cfg *ansible.Config) *Runner {
	return &Runner{
		Cfg:         cfg,
		Concurrency: defaultConcurrency,
	}
}

// BuildRigSSH converts HostConfig into a rig.SSH connection config.
func BuildRigSSH(h ansible.HostConfig) *rig.SSH {
	port := h.Port
	if port == 0 {
		port = 22
	}
	user := h.User
	if user == "" {
		user = "root"
	}

	sshCfg := &rig.SSH{
		Address: h.IP,
		Port:    port,
		User:    user,
	}

	if h.SSHPrivateKey != "" {
		keyPath := expandHome(h.SSHPrivateKey)
		sshCfg.KeyPath = &keyPath
	}

	if h.SSHPassword != "" {
		pwd := h.SSHPassword
		sshCfg.PasswordCallback = func() (string, error) {
			return pwd, nil
		}
		sshCfg.AuthMethods = []ssh.AuthMethod{
			ssh.Password(pwd),
			ssh.KeyboardInteractive(func(_, _ string, questions []string, _ []bool) ([]string, error) {
				answers := make([]string, len(questions))
				for i := range questions {
					answers[i] = pwd
				}
				return answers, nil
			}),
		}
	}

	return sshCfg
}

func expandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[1:])
		}
	}
	return p
}

// ResolveHosts resolves target hosts filtered by group and optional comma-separated limit IPs.
func (r *Runner) ResolveHosts(group, limit string) ([]*HostTarget, error) {
	if r.Cfg == nil || len(r.Cfg.Groups) == 0 {
		return nil, fmt.Errorf("no host groups configured in inventory")
	}

	limitSet := parseLimitSet(limit)
	var targets []*HostTarget
	groupMatched := false

	for _, g := range r.Cfg.Groups {
		if group != "" && group != "all" && g.Name != group {
			continue
		}
		groupMatched = true
		for _, h := range g.Hosts {
			if h.IP == "" {
				continue
			}
			if len(limitSet) > 0 && !limitSet[h.IP] {
				continue
			}
			targets = append(targets, &HostTarget{
				Group: g.Name,
				Host:  h,
				Conn:  rig.Connection{SSH: BuildRigSSH(h)},
			})
		}
	}

	if !groupMatched {
		return nil, fmt.Errorf("group not found in inventory: %s", group)
	}
	if len(targets) == 0 {
		return nil, fmt.Errorf("no hosts matched (group=%q, limit=%q)", group, limit)
	}
	return targets, nil
}

func parseLimitSet(limit string) map[string]bool {
	if strings.TrimSpace(limit) == "" {
		return nil
	}
	set := make(map[string]bool)
	for _, part := range strings.Split(limit, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			set[trimmed] = true
		}
	}
	return set
}

// HostTask defines a unit of work executed on a connected host.
type HostTask func(ctx context.Context, target *HostTarget) (string, error)

// ForEachHost runs task concurrently across targets and preserves input order in results.
func (r *Runner) ForEachHost(ctx context.Context, targets []*HostTarget, task HostTask) []HostResult {
	results := make([]HostResult, len(targets))
	conc := r.Concurrency
	if conc <= 0 {
		conc = defaultConcurrency
	}

	sem := make(chan struct{}, conc)
	var wg sync.WaitGroup

	for i, t := range targets {
		wg.Add(1)
		go func(idx int, target *HostTarget) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			results[idx] = r.runSingleHost(ctx, target, task)
		}(i, t)
	}

	wg.Wait()
	return results
}

func (r *Runner) runSingleHost(ctx context.Context, target *HostTarget, task HostTask) HostResult {
	start := time.Now()
	port := target.Host.Port
	if port == 0 {
		port = 22
	}
	res := HostResult{
		Group: target.Group,
		IP:    target.Host.IP,
		Port:  port,
	}

	if ctx.Err() != nil {
		res.Err = ctx.Err()
		res.Duration = time.Since(start)
		return res
	}

	if err := target.Conn.Connect(); err != nil {
		res.Err = fmt.Errorf("ssh connect failed: %w", err)
		res.Duration = time.Since(start)
		return res
	}
	defer target.Conn.Disconnect()

	out, err := task(ctx, target)
	res.Output = out
	res.Err = err
	res.Success = err == nil
	res.Duration = time.Since(start)
	return res
}

// ExecShell executes a shell command on a connected host with an optional timeout in seconds.
func ExecShell(ctx context.Context, target *HostTarget, command string, timeoutSec int) (string, error) {
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	wrapped := command
	if timeoutSec > 0 {
		wrapped = fmt.Sprintf("timeout %d bash -c %s", timeoutSec, shellQuote(command))
	} else {
		wrapped = fmt.Sprintf("bash -c %s", shellQuote(command))
	}
	var out string
	err := target.Conn.Exec(wrapped, rigexec.Output(&out))
	return out, err
}

// ExecScript uploads a local script to /tmp, executes it, and removes the temporary file.
func ExecScript(ctx context.Context, target *HostTarget, localScriptPath string, timeoutSec int) (string, error) {
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	remoteTmp := fmt.Sprintf("/tmp/opsvault-script-%d.sh", time.Now().UnixNano())
	if err := target.Conn.Upload(localScriptPath, remoteTmp, 0700); err != nil {
		return "", fmt.Errorf("failed to upload script: %w", err)
	}
	defer func() {
		_ = target.Conn.Exec(fmt.Sprintf("rm -f %s", shellQuote(remoteTmp)))
	}()

	runCmd := remoteTmp
	if timeoutSec > 0 {
		runCmd = fmt.Sprintf("timeout %d %s", timeoutSec, remoteTmp)
	}
	var out string
	err := target.Conn.Exec(runCmd, rigexec.Output(&out))
	return out, err
}

// UploadFile ensures the remote parent directory exists and uploads a local file via rig.
func UploadFile(target *HostTarget, localPath, remotePath string, perm fs.FileMode) error {
	remoteDir := filepath.ToSlash(filepath.Dir(remotePath))
	if remoteDir != "" && remoteDir != "." && remoteDir != "/" {
		if err := target.Conn.Exec(fmt.Sprintf("mkdir -p %s", shellQuote(remoteDir))); err != nil {
			return fmt.Errorf("failed to create remote directory %s: %w", remoteDir, err)
		}
	}
	return target.Conn.Upload(localPath, remotePath, perm)
}

// DownloadFile streams a remote file to a local path via rig's SFTP/Fsys interface.
func DownloadFile(target *HostTarget, remotePath, localPath string) error {
	src, err := target.Conn.Fsys().Open(remotePath)
	if err != nil {
		return fmt.Errorf("failed to open remote file %s: %w", remotePath, err)
	}
	defer src.Close()

	if err := os.MkdirAll(filepath.Dir(localPath), 0755); err != nil {
		return fmt.Errorf("failed to create local directory: %w", err)
	}
	dst, err := os.Create(localPath)
	if err != nil {
		return fmt.Errorf("failed to create local file %s: %w", localPath, err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return fmt.Errorf("failed to copy remote file %s: %w", remotePath, err)
	}
	return nil
}

// UploadDir recursively uploads a local directory to remoteDir.
func UploadDir(target *HostTarget, localDir, remoteDir string) error {
	return filepath.WalkDir(localDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(localDir, path)
		if err != nil {
			return err
		}
		remoteFile := filepath.ToSlash(filepath.Join(remoteDir, rel))
		info, err := d.Info()
		if err != nil {
			return err
		}
		perm := info.Mode().Perm()
		if perm == 0 {
			perm = 0644
		}
		return UploadFile(target, path, remoteFile, perm)
	})
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
