package docker

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"OpsVault/internal/driver"
	"OpsVault/pkg/dockercli"
	"OpsVault/pkg/fileutil"
	"OpsVault/pkg/logger"
	"OpsVault/pkg/sysutil"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
	"github.com/docker/go-connections/nat"
	"github.com/spf13/viper"
)

type BaseDriver struct {
	Name           string
	Client         *client.Client
	Config         *viper.Viper
	Image          string
	ContainerName  string
	DataDir        string
	Ports          []string
	NetworkName    string
	BindIP         string
	PollInterval   time.Duration
	StartupTimeout time.Duration

	execInContainer func(containerName string, cmd []string) (string, error)
	PrepareConfig   func(confDir string) error
}

func NewBaseDriver(name string, cli *client.Client, cfg *viper.Viper, image string, ports []string) *BaseDriver {
	dataRoot := cfg.GetString("docker.data_root")
	bindIP := cfg.GetString("docker.bind_ip")
	if bindIP == "" {
		bindIP = "0.0.0.0"
	}
	driver := &BaseDriver{
		Name:           name,
		Client:         cli,
		Config:         cfg,
		Image:          image,
		ContainerName:  dockercli.ResolveContainerName(cfg, name),
		DataDir:        filepath.Join(dataRoot, name),
		Ports:          ports,
		NetworkName:    dockercli.ResolveNetworkName(cfg),
		BindIP:         bindIP,
		PollInterval:   2 * time.Second,
		StartupTimeout: 2 * time.Minute,
	}
	driver.execInContainer = driver.defaultExecInContainer
	return driver
}

func (d *BaseDriver) checkAndInstallDocker() error {
	if flag.Lookup("test.v") != nil {
		return nil
	}
	if d.Client != nil {
		_, err := d.Client.Ping(context.Background())
		if err == nil {
			return nil
		}
	}

	_, err := exec.LookPath("docker")
	if err != nil {
		if !sysutil.IsLinux() {
			return fmt.Errorf("docker is not running. Please manually install and start Docker Desktop on your platform")
		}
		if !sysutil.IsRoot() {
			return fmt.Errorf("docker client connection failed. Root privileges are required to auto-install Docker")
		}

		logger.Infof("Docker is not installed. Triggering auto-installation...")
		exePath, exeErr := os.Executable()
		var scriptPath string
		if exeErr == nil {
			scriptPath = filepath.Join(filepath.Dir(exePath), "scripts", "install_docker.sh")
		} else {
			scriptPath = filepath.Join("scripts", "install_docker.sh")
		}
		cmd := exec.Command("bash", scriptPath)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("auto-install docker failed: %w: %s", err, string(out))
		}
		logger.Infof("Docker installation completed: %s", string(out))
	} else {
		if !sysutil.IsLinux() {
			return fmt.Errorf("docker is not running. Please start Docker Desktop on your platform")
		}
		if !sysutil.IsRoot() {
			return fmt.Errorf("docker service is not running. Root privileges are required to start docker daemon")
		}
		logger.Infof("Docker is installed but not running. Trying to start docker daemon...")
		_ = exec.Command("systemctl", "start", "docker").Run()
	}

	newCli, err := dockercli.New()
	if err != nil {
		return fmt.Errorf("failed to reconnect to docker daemon after installation: %w", err)
	}
	d.Client = newCli
	return nil
}

func (d *BaseDriver) ensureRegistryMirrors() error {
	if flag.Lookup("test.v") != nil || !sysutil.IsLinux() || !sysutil.IsRoot() || d.Config == nil {
		return nil
	}
	mirrors := d.Config.GetStringSlice("docker.registry_mirrors")
	if len(mirrors) == 0 {
		mirrors = []string{
			"https://docker.1panel.dev",
			"https://docker.foreverlink.love",
			"https://docker.xn--6oq72ry9d5zx.cn",
			"https://docker.zhai.cm",
			"https://docker.5z5f.com",
			"https://a.ussh.net",
			"https://docker.cloudlayer.icu",
			"https://hub.littlediary.cn",
			"https://hub.crdz.gq",
			"https://docker.unsee.tech",
			"https://docker.kejilion.pro",
			"https://registry.dockermirror.com",
			"https://hub.rat.dev",
			"https://dhub.kubesre.xyz",
			"https://docker.nastool.de",
			"https://docker.udayun.com",
			"https://docker.rainbond.cc",
			"https://docker.1panelproxy.com",
			"https://atomhub.openatom.cn",
			"https://docker.m.daocloud.io",
			"https://docker.1ms.run",
			"https://docker.linkedbus.com",
			"https://dytt.online",
			"https://func.ink",
			"https://lispy.org",
			"https://docker.xiaogenban1993.com",
		}
	}

	daemonConfPath := "/etc/docker/daemon.json"
	var existingMap map[string]interface{}
	if data, err := os.ReadFile(daemonConfPath); err == nil {
		if err := json.Unmarshal(data, &existingMap); err == nil {
			if existingMirrors, ok := existingMap["registry-mirrors"].([]interface{}); ok {
				var existingList []string
				for _, em := range existingMirrors {
					if str, ok := em.(string); ok {
						existingList = append(existingList, str)
					}
				}
				if strings.Join(existingList, ",") == strings.Join(mirrors, ",") {
					return nil
				}
			}
		}
	} else {
		existingMap = make(map[string]interface{})
	}

	if err := fileutil.EnsureDir("/etc/docker", 0o755); err != nil {
		return err
	}
	existingMap["registry-mirrors"] = mirrors
	outData, err := json.MarshalIndent(existingMap, "", "  ")
	if err != nil {
		return err
	}
	// Backup existing daemon.json before modifying
	if _, err := os.Stat(daemonConfPath); err == nil {
		backupPath := fmt.Sprintf("%s.%s.bak", daemonConfPath, time.Now().Format("20060102150405"))
		if oldData, err := os.ReadFile(daemonConfPath); err == nil {
			if err := os.WriteFile(backupPath, oldData, 0o600); err == nil {
				logger.Infof("Backed up existing %s to %s", daemonConfPath, backupPath)
			} else {
				logger.Errorf("Failed to backup existing %s to %s: %v", daemonConfPath, backupPath, err)
			}
		}
	}

	if err := os.WriteFile(daemonConfPath, outData, 0o644); err != nil {
		return err
	}
	logger.Infof("Updated %s with registry-mirrors, restarting docker...", daemonConfPath)
	return exec.Command("systemctl", "restart", "docker").Run()
}

func (d *BaseDriver) EnsureReady(ctx context.Context) error {
	if err := d.checkAndInstallDocker(); err != nil {
		return err
	}
	_ = d.ensureRegistryMirrors()
	if err := fileutil.EnsureDir(d.DataDir, 0o755); err != nil {
		return err
	}
	confDir := filepath.Join(d.DataDir, "conf")
	dataDir := filepath.Join(d.DataDir, "data")
	if err := fileutil.EnsureDir(confDir, 0o755); err != nil {
		return err
	}
	if err := fileutil.EnsureDir(dataDir, 0o755); err != nil {
		return err
	}
	if d.PrepareConfig != nil {
		if err := d.PrepareConfig(confDir); err != nil {
			return err
		}
	}
	return dockercli.EnsureNetwork(ctx, d.Client, d.NetworkName, d.Config.GetString("docker.cidr"))
}

func (d *BaseDriver) Start() error {
	logger.Infof("[%s] Starting Docker container %s...", d.Name, d.ContainerName)
	if err := d.checkAndInstallDocker(); err != nil {
		logger.Errorf("[%s] Failed docker installation check: %v", d.Name, err)
		return err
	}
	if d.Client == nil {
		return fmt.Errorf("docker client is not available")
	}
	err := d.Client.ContainerStart(context.Background(), d.ContainerName, container.StartOptions{})
	if err != nil {
		logger.Errorf("[%s] Failed to start container %s: %v", d.Name, d.ContainerName, err)
		return err
	}
	logger.Infof("[%s] Container %s started successfully", d.Name, d.ContainerName)
	return nil
}

func (d *BaseDriver) Stop() error {
	logger.Infof("[%s] Stopping Docker container %s...", d.Name, d.ContainerName)
	if err := d.checkAndInstallDocker(); err != nil {
		return err
	}
	if d.Client == nil {
		return fmt.Errorf("docker client is not available")
	}
	timeout := 10
	err := d.Client.ContainerStop(context.Background(), d.ContainerName, container.StopOptions{Timeout: &timeout})
	if err != nil {
		logger.Errorf("[%s] Failed to stop container %s: %v", d.Name, d.ContainerName, err)
		return err
	}
	logger.Infof("[%s] Container %s stopped", d.Name, d.ContainerName)
	return nil
}

func (d *BaseDriver) Restart() error {
	logger.Infof("[%s] Restarting Docker container %s...", d.Name, d.ContainerName)
	if err := d.Stop(); err != nil {
		return err
	}
	return d.Start()
}

func (d *BaseDriver) Uninstall(purgeData bool) error {
	logger.Infof("[%s] Uninstalling container %s (purgeData=%v)...", d.Name, d.ContainerName, purgeData)
	_ = d.checkAndInstallDocker() // Best effort checking before deletion
	if d.Client != nil {
		_ = d.Client.ContainerRemove(context.Background(), d.ContainerName, container.RemoveOptions{Force: true})
	}
	if purgeData {
		logger.Infof("[%s] Purging data directory %s", d.Name, d.DataDir)
		if err := os.RemoveAll(d.DataDir); err != nil {
			logger.Errorf("[%s] Failed to remove data directory %s: %v", d.Name, d.DataDir, err)
			return err
		}
	}
	logger.Infof("[%s] Uninstalled container %s successfully", d.Name, d.ContainerName)
	return nil
}

func (d *BaseDriver) Upgrade(targetVersion string) error {
	if targetVersion == "" {
		return fmt.Errorf("target version is required")
	}
	return fmt.Errorf("upgrade is not implemented for %s", d.Name)
}

func (d *BaseDriver) Status() (*driver.ServiceStatus, error) {
	status := &driver.ServiceStatus{
		Name:      d.Name,
		Mode:      driver.ModeDocker,
		Status:    "unknown",
		DataPath:  d.DataDir,
		Network:   d.NetworkName,
		UpdatedAt: time.Now(),
		Details: map[string]string{
			"image": d.Image,
		},
	}
	if d.Client == nil {
		status.Status = "docker client unavailable"
		return status, nil
	}
	inspect, err := d.Client.ContainerInspect(context.Background(), d.ContainerName)
	if err != nil {
		status.Status = "not installed"
		return status, nil
	}
	if inspect.ContainerJSONBase != nil && inspect.State != nil {
		status.Running = inspect.State.Running
		d.setPublishedPorts(status, inspect)
		status.Status = inspect.State.Status
		if inspect.State.Health != nil {
			status.Details["health"] = inspect.State.Health.Status
			if inspect.State.Health.Status != "" {
				status.Status = inspect.State.Health.Status
			}
		}
		if inspect.State.Error != "" {
			status.Details["error"] = inspect.State.Error
		}
	}
	return status, nil
}

// setPublishedPorts reports Docker's live mappings. Configured ports only determine
// display order and which missing mappings to flag on a running service.
func (d *BaseDriver) setPublishedPorts(status *driver.ServiceStatus, containers ...container.InspectResponse) {
	if !status.Running {
		return
	}
	published := make(map[string]bool)
	for _, inspect := range containers {
		if inspect.ContainerJSONBase == nil || inspect.State == nil || !inspect.State.Running {
			continue
		}
		if len(containers) == 1 && inspect.HostConfig != nil && inspect.HostConfig.NetworkMode.IsHost() {
			status.Network = "host"
			return
		}
		if inspect.NetworkSettings == nil {
			continue
		}
		for port, bindings := range inspect.NetworkSettings.Ports {
			target := port.Port()
			if port.Proto() != "tcp" {
				target = string(port)
			}
			for _, binding := range bindings {
				if binding.HostPort != "" {
					published[binding.HostPort+":"+target] = true
				}
			}
		}
	}

	var missing []string
	for _, mapping := range d.Ports {
		if published[mapping] {
			status.Ports = append(status.Ports, mapping)
			delete(published, mapping)
		} else {
			missing = append(missing, mapping)
		}
	}
	status.Ports = append(status.Ports, slices.Sorted(maps.Keys(published))...)
	if len(missing) > 0 {
		status.Details["port_warning"] = "Not published: " + strings.Join(missing, ", ")
	}
}

func (d *BaseDriver) createContainer(ctx context.Context, name string, cfg *container.Config, hostCfg *container.HostConfig) (container.CreateResponse, error) {
	d.applyResources(hostCfg)
	// Images may omit EXPOSE. Docker only publishes bindings for declared ports.
	if len(hostCfg.PortBindings) > 0 {
		if cfg.ExposedPorts == nil {
			cfg.ExposedPorts = make(nat.PortSet, len(hostCfg.PortBindings))
		}
		for port := range hostCfg.PortBindings {
			cfg.ExposedPorts[port] = struct{}{}
		}
	}

	var networking *network.NetworkingConfig
	if !hostCfg.NetworkMode.IsHost() {
		networking = &network.NetworkingConfig{
			EndpointsConfig: map[string]*network.EndpointSettings{d.NetworkName: {}},
		}
	}
	return d.Client.ContainerCreate(ctx, cfg, hostCfg, networking, nil, name)
}

func (d *BaseDriver) installWithSpec(specFn func() (*container.Config, *container.HostConfig, error)) error {
	logger.Infof("[%s] Preparing installation for container %s...", d.Name, d.ContainerName)
	if d.Client == nil {
		return fmt.Errorf("docker client is not available")
	}
	ctx := context.Background()
	if err := d.EnsureReady(ctx); err != nil {
		logger.Errorf("[%s] Failed during EnsureReady: %v", d.Name, err)
		return err
	}
	logger.Infof("[%s] Pulling image %s...", d.Name, d.Image)
	if err := d.pullImage(ctx, d.Image); err != nil {
		logger.Errorf("[%s] Failed to pull image %s: %v", d.Name, d.Image, err)
		return err
	}
	cfg, hostCfg, err := specFn()
	if err != nil {
		logger.Errorf("[%s] Failed to generate container spec: %v", d.Name, err)
		return err
	}
	logger.Infof("[%s] Creating Docker container %s...", d.Name, d.ContainerName)
	resp, err := d.createContainer(ctx, d.ContainerName, cfg, hostCfg)
	if err != nil {
		logger.Errorf("[%s] Failed to create container %s: %v", d.Name, d.ContainerName, err)
		return err
	}
	createdID := resp.ID
	logger.Infof("[%s] Starting container %s (ID: %s)...", d.Name, d.ContainerName, createdID[:12])
	if err := d.Client.ContainerStart(ctx, createdID, container.StartOptions{}); err != nil {
		_ = d.Client.ContainerRemove(ctx, d.ContainerName, container.RemoveOptions{Force: true})
		logger.Errorf("[%s] Failed to start container %s: %v", d.Name, d.ContainerName, err)
		return err
	}
	logger.Infof("[%s] Waiting for container %s to pass health check...", d.Name, d.ContainerName)
	if err := d.waitForHealthy(ctx, d.ContainerName); err != nil {
		_ = d.Client.ContainerRemove(ctx, d.ContainerName, container.RemoveOptions{Force: true})
		logger.Errorf("[%s] Container %s failed health check: %v", d.Name, d.ContainerName, err)
		return err
	}
	logger.Infof("[%s] Container %s installed and healthy", d.Name, d.ContainerName)
	return nil
}

func (d *BaseDriver) recreateWithImage(targetVersion string, specFn func() (*container.Config, *container.HostConfig, error)) error {
	if d.Client == nil {
		return fmt.Errorf("docker client is not available")
	}
	if targetVersion == "" {
		return fmt.Errorf("target version is required")
	}

	ctx := context.Background()
	if err := d.EnsureReady(ctx); err != nil {
		return err
	}

	oldImage := d.Image
	newImage := replaceImageTag(oldImage, targetVersion)
	if err := d.pullImage(ctx, newImage); err != nil {
		return err
	}

	backupName := ""
	if _, err := d.Client.ContainerInspect(ctx, d.ContainerName); err == nil {
		timeout := 10
		_ = d.Client.ContainerStop(ctx, d.ContainerName, container.StopOptions{Timeout: &timeout})
		backupName = fmt.Sprintf("%s-backup-%d", d.ContainerName, time.Now().Unix())
		if err := d.Client.ContainerRename(ctx, d.ContainerName, backupName); err != nil {
			return err
		}
	}

	d.Image = newImage
	cfg, hostCfg, err := specFn()
	if err != nil {
		d.Image = oldImage
		if backupName != "" {
			_ = d.Client.ContainerRename(ctx, backupName, d.ContainerName)
		}
		return err
	}
	resp, err := d.createContainer(ctx, d.ContainerName, cfg, hostCfg)
	if err != nil {
		d.Image = oldImage
		if backupName != "" {
			_ = d.Client.ContainerRename(ctx, backupName, d.ContainerName)
		}
		return err
	}

	if err := d.Client.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		_ = d.Client.ContainerRemove(ctx, d.ContainerName, container.RemoveOptions{Force: true})
		d.Image = oldImage
		return d.restoreBackup(ctx, backupName)
	}

	if err := d.waitForHealthy(ctx, d.ContainerName); err != nil {
		_ = d.Client.ContainerRemove(ctx, d.ContainerName, container.RemoveOptions{Force: true})
		d.Image = oldImage
		return d.restoreBackup(ctx, backupName, err)
	}

	if backupName != "" {
		_ = d.Client.ContainerRemove(ctx, backupName, container.RemoveOptions{Force: true})
	}
	return nil
}

func (d *BaseDriver) restoreBackup(ctx context.Context, backupName string, cause ...error) error {
	var original error
	if len(cause) > 0 {
		original = cause[0]
	}
	if backupName == "" {
		return original
	}
	if err := d.Client.ContainerRename(ctx, backupName, d.ContainerName); err != nil {
		if original != nil {
			return fmt.Errorf("%w; restore backup rename failed: %v", original, err)
		}
		return err
	}
	if err := d.Client.ContainerStart(ctx, d.ContainerName, container.StartOptions{}); err != nil {
		if original != nil {
			return fmt.Errorf("%w; restore backup start failed: %v", original, err)
		}
		return err
	}
	return original
}

func (d *BaseDriver) pullImage(ctx context.Context, ref string) error {
	if d.Client == nil {
		return fmt.Errorf("docker client is not available")
	}
	reader, err := d.Client.ImagePull(ctx, ref, image.PullOptions{})
	if err != nil {
		return err
	}
	summary, err := collectPullProgress(reader)
	if err != nil {
		return err
	}
	if summary != "" {
		logger.Infof("docker pull %s: %s", ref, summary)
	}
	return nil
}

func collectPullProgress(reader io.ReadCloser) (string, error) {
	defer reader.Close()

	type pullStatus struct {
		Status   string `json:"status"`
		Error    string `json:"error"`
		ID       string `json:"id"`
		Progress string `json:"progress"`
	}

	decoder := json.NewDecoder(reader)
	last := ""
	lastPrint := ""
	for {
		var event pullStatus
		if err := decoder.Decode(&event); err != nil {
			if err == io.EOF {
				return last, nil
			}
			return last, err
		}
		if event.Error != "" {
			return last, fmt.Errorf("image pull failed: %s", event.Error)
		}

		// Keep original last summary string format for test compliance
		switch {
		case event.ID != "" && event.Status != "":
			last = fmt.Sprintf("%s: %s", event.ID, event.Status)
		case event.Progress != "" && event.Status != "":
			last = fmt.Sprintf("%s %s", event.Status, event.Progress)
		case event.Status != "":
			last = event.Status
		}

		var msg string
		switch {
		case event.ID != "" && event.Progress != "":
			msg = fmt.Sprintf("  -> [%s] %s %s", event.ID, event.Status, event.Progress)
		case event.ID != "":
			msg = fmt.Sprintf("  -> [%s] %s", event.ID, event.Status)
		case event.Progress != "":
			msg = fmt.Sprintf("  -> %s %s", event.Status, event.Progress)
		default:
			msg = fmt.Sprintf("  -> %s", event.Status)
		}

		if msg != lastPrint {
			logger.Infof("docker pull: %s", msg)
			lastPrint = msg
		}
	}
}

func (d *BaseDriver) waitForHealthy(ctx context.Context, containerName string) error {
	timeout := d.StartupTimeout
	if timeout <= 0 {
		timeout = 2 * time.Minute
	}
	interval := d.PollInterval
	if interval <= 0 {
		interval = 2 * time.Second
	}

	deadline := time.Now().Add(timeout)
	for {
		inspect, err := d.Client.ContainerInspect(ctx, containerName)
		if err != nil {
			return err
		}
		if inspect.State == nil {
			return fmt.Errorf("container %s has no state", containerName)
		}
		if inspect.State.Error != "" {
			return fmt.Errorf("container %s failed: %s", containerName, inspect.State.Error)
		}
		if !inspect.State.Running && inspect.State.Status != "created" {
			return fmt.Errorf("container %s is %s", containerName, inspect.State.Status)
		}
		if inspect.State.Health == nil {
			if inspect.State.Running {
				return nil
			}
		} else {
			switch inspect.State.Health.Status {
			case "healthy":
				return nil
			case "unhealthy":
				return fmt.Errorf("container %s is unhealthy", containerName)
			}
		}
		if time.Now().After(deadline) {
			if inspect.State.Health != nil {
				return fmt.Errorf("container %s health check timed out: %s", containerName, inspect.State.Health.Status)
			}
			return fmt.Errorf("container %s startup timed out", containerName)
		}
		time.Sleep(interval)
	}
}

func (d *BaseDriver) defaultExecInContainer(containerName string, cmd []string) (string, error) {
	if d.Client == nil {
		return "", fmt.Errorf("docker client is not available")
	}

	ctx := context.Background()
	created, err := d.Client.ContainerExecCreate(ctx, containerName, container.ExecOptions{
		AttachStdout: true,
		AttachStderr: true,
		Cmd:          cmd,
	})
	if err != nil {
		return "", err
	}

	attached, err := d.Client.ContainerExecAttach(ctx, created.ID, container.ExecAttachOptions{})
	if err != nil {
		return "", err
	}
	defer attached.Close()

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if _, err := stdcopy.StdCopy(&stdout, &stderr, attached.Reader); err != nil {
		return "", err
	}

	inspect, err := d.Client.ContainerExecInspect(ctx, created.ID)
	if err != nil {
		return "", err
	}
	if inspect.ExitCode != 0 {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		if msg == "" {
			msg = fmt.Sprintf("exit code %d", inspect.ExitCode)
		}
		return "", fmt.Errorf("exec failed: %s", msg)
	}

	return strings.TrimSpace(stdout.String()), nil
}

func replaceImageTag(image, targetVersion string) string {
	lastColon := strings.LastIndex(image, ":")
	lastSlash := strings.LastIndex(image, "/")
	if lastColon > lastSlash {
		return image[:lastColon+1] + targetVersion
	}
	return image + ":" + targetVersion
}

func (d *BaseDriver) TailLogs(lines int) (string, error) {
	if err := d.checkAndInstallDocker(); err != nil {
		return "", err
	}
	if d.Client == nil {
		return "", fmt.Errorf("docker client is not available")
	}
	ctx := context.Background()
	reader, err := d.Client.ContainerLogs(ctx, d.ContainerName, container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Tail:       strconv.Itoa(lines),
	})
	if err != nil {
		return "", err
	}
	defer reader.Close()

	var stdout, stderr bytes.Buffer
	_, err = stdcopy.StdCopy(&stdout, &stderr, reader)
	if err != nil {
		return "", err
	}
	return stdout.String() + stderr.String(), nil
}

func (d *BaseDriver) getResourceLimits() (float64, int64) {
	cpuStr := d.Config.GetString(d.Name + ".cpu_max")
	if cpuStr == "" {
		cpuStr = d.Config.GetString("docker.resource_limit.cpu_max")
	}
	memStr := d.Config.GetString(d.Name + ".mem_max")
	if memStr == "" {
		memStr = d.Config.GetString("docker.resource_limit.mem_max")
	}

	var cpu float64
	if cpuStr != "" {
		fmt.Sscanf(cpuStr, "%f", &cpu)
	}

	var mem int64
	if memStr != "" {
		memStr = strings.ToLower(strings.TrimSpace(memStr))
		var val float64
		if strings.HasSuffix(memStr, "g") {
			fmt.Sscanf(strings.TrimSuffix(memStr, "g"), "%f", &val)
			mem = int64(val * 1024 * 1024 * 1024)
		} else if strings.HasSuffix(memStr, "m") {
			fmt.Sscanf(strings.TrimSuffix(memStr, "m"), "%f", &val)
			mem = int64(val * 1024 * 1024)
		} else if strings.HasSuffix(memStr, "k") {
			fmt.Sscanf(strings.TrimSuffix(memStr, "k"), "%f", &val)
			mem = int64(val * 1024)
		} else {
			fmt.Sscanf(memStr, "%f", &val)
			mem = int64(val)
		}
	}
	return cpu, mem
}

func (d *BaseDriver) applyResources(hostCfg *container.HostConfig) {
	if hostCfg == nil {
		return
	}
	cpu, mem := d.getResourceLimits()
	if cpu > 0 {
		hostCfg.Resources.NanoCPUs = int64(cpu * 1e9)
	}
	if mem > 0 {
		hostCfg.Resources.Memory = mem
	}
	// Configure restart policy for container self-recovery (e.g. server reboot)
	hostCfg.RestartPolicy = container.RestartPolicy{
		Name: container.RestartPolicyAlways,
	}
}

// toDockerBind constructs a Docker bind-mount string "hostPath:containerPath".
// On Windows, Docker Desktop (via WSL2 or Hyper-V) requires forward slashes in
// the host path. filepath.Join produces backslashes on Windows, which would cause
// the Docker API to misparse the colon in "C:\path:containerPath" as a volume
// separator. This function normalises the host side to forward slashes.
func toDockerBind(hostPath, containerPath string) string {
	if runtime.GOOS == "windows" {
		hostPath = filepath.ToSlash(hostPath)
	}
	return hostPath + ":" + containerPath
}
