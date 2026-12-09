package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	ansiblecmd "OpsVault/cmd/ansible"
	clustercmd "OpsVault/cmd/cluster"
	"OpsVault/cmd/elk"
	"OpsVault/cmd/gitlab"
	"OpsVault/cmd/grafana"
	"OpsVault/cmd/jenkins"
	kafkacmd "OpsVault/cmd/kafka"
	k8scmd "OpsVault/cmd/k8s"
	"OpsVault/cmd/milvus"
	"OpsVault/cmd/minio"
	"OpsVault/cmd/mysql"
	"OpsVault/cmd/nacos"
	"OpsVault/cmd/nginx"
	"OpsVault/cmd/nodeexporter"
	"OpsVault/cmd/ollama"
	"OpsVault/cmd/postgres"
	"OpsVault/cmd/prometheus"
	"OpsVault/cmd/qdrant"
	"OpsVault/cmd/rabbitmq"
	"OpsVault/cmd/redis"
	"OpsVault/cmd/rocketmq"
	"OpsVault/internal/driver"

	"OpsVault/pkg/dockercli"
	"OpsVault/pkg/fileutil"
	"OpsVault/pkg/logger"

	"github.com/docker/docker/client"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	// Version is injected at build time via -ldflags "-X OpsVault/cmd.Version=vX.Y.Z"
	Version = "dev"

	cfgFile string
	debug   bool
	config  = viper.New()

	dockerFactory = newDockerClient

	_UI_ = `
 ██████╗ ██████╗ ███████╗██╗   ██╗ █████╗ ██╗   ██╗██╗  ████████╗
██╔═══██╗██╔══██╗██╔════╝██║   ██║██╔══██╗██║   ██║██║  ╚══██╔══╝
██║   ██║██████╔╝███████╗██║   ██║███████║██║   ██║██║     ██║   
██║   ██║██╔═══╝ ╚════██║╚██╗ ██╔╝██╔══██║██║   ██║██║     ██║   
╚██████╔╝██║     ███████║ ╚████╔╝ ██║  ██║╚██████╔╝███████╗██║   
 ╚═════╝ ╚═╝     ╚══════╝  ╚═══╝  ╚═╝  ╚═╝ ╚═════╝ ╚══════╝╚═╝   	
`
)

var rootCmd = &cobra.Command{
	Use:           "opsvault",
	Version:       Version,
	Short:         "OpsVault 运维百宝箱",
	Long:          "OpsVault 是一站式 CentOS 中间件与 Web 服务运维 CLI/TUI 工具集。",
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
		if err := initConfig(); err != nil {
			return err
		}
		logger.Configure(debug)
		// Initialize audit log to the configured log storage path
		logDir := config.GetString("log.storage_path")
		if logDir == "" {
			if runtime.GOOS == "windows" {
				logDir = filepath.Join(windowsDefaultRootDir(), "logs")
			} else {
				logDir = "/data/opsvault/logs"
			}
		}
		logger.ConfigureAudit(logDir)
		return nil
	},
}

// shouldPrintBanner reports whether stdout is an interactive terminal.
func shouldPrintBanner() bool {
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

func Execute() {
	if shouldPrintBanner() {
		fmt.Printf("\u001B[34m%s\u001B[0m\n", _UI_)
	}
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize()

	rootCmd.SetOut(os.Stdout)
	rootCmd.SetErr(os.Stderr)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file path")
	rootCmd.PersistentFlags().BoolVar(&debug, "debug", false, "enable debug logging")
	rootCmd.PersistentFlags().String("mode", string(driver.ModeDocker), "driver mode: docker|binary")
	rootCmd.PersistentFlags().String("bind-ip", "", "Docker port bind address: 0.0.0.0 (all interfaces) or 127.0.0.1 (localhost only)")

	if err := config.BindPFlag("mode", rootCmd.PersistentFlags().Lookup("mode")); err != nil {
		panic(err)
	}
	if err := config.BindPFlag("docker.bind_ip", rootCmd.PersistentFlags().Lookup("bind-ip")); err != nil {
		panic(err)
	}

	rootCmd.AddCommand(newTUICommand())
	rootCmd.AddCommand(newVersionCommand())
	rootCmd.AddCommand(newUpgradeCommand(config))
	rootCmd.AddCommand(newReconfigCommand(config))
	rootCmd.AddCommand(newDoctorCommand(config, dockerFactory))
	rootCmd.AddCommand(newInitCommand(config, dockerFactory))
	rootCmd.AddCommand(nginx.NewCommand(config))
	rootCmd.AddCommand(mysql.NewCommand(config, dockerFactory))
	rootCmd.AddCommand(redis.NewCommand(config, dockerFactory))
	rootCmd.AddCommand(rocketmq.NewCommand(config, dockerFactory))
	rootCmd.AddCommand(rabbitmq.NewCommand(config, dockerFactory))
	rootCmd.AddCommand(kafkacmd.NewCommand(config, dockerFactory))
	rootCmd.AddCommand(postgres.NewCommand(config, dockerFactory))
	rootCmd.AddCommand(elk.NewCommand(config, dockerFactory))
	rootCmd.AddCommand(jenkins.NewCommand(config, dockerFactory))
	rootCmd.AddCommand(gitlab.NewCommand(config, dockerFactory))
	rootCmd.AddCommand(minio.NewCommand(config, dockerFactory))
	rootCmd.AddCommand(nacos.NewCommand(config, dockerFactory))
	rootCmd.AddCommand(prometheus.NewCommand(config, dockerFactory))
	rootCmd.AddCommand(grafana.NewCommand(config, dockerFactory))
	rootCmd.AddCommand(nodeexporter.NewCommand(config, dockerFactory))
	rootCmd.AddCommand(newBakCommand(config))
	rootCmd.AddCommand(newMigrateCommand(config))
	rootCmd.AddCommand(ansiblecmd.NewCommand(config))
	rootCmd.AddCommand(clustercmd.NewCommand(config))
	rootCmd.AddCommand(k8scmd.NewCommand(config))
	rootCmd.AddCommand(qdrant.NewCommand(config, dockerFactory))
	rootCmd.AddCommand(milvus.NewCommand(config, dockerFactory))
	rootCmd.AddCommand(ollama.NewCommand(config, dockerFactory))
}

func initConfig() error {
	config.SetConfigType("yaml")
	applyDefaultConfig(config)

	if cfgFile != "" {
		config.SetConfigFile(cfgFile)
	} else {
		config.SetConfigName("default")
		for _, path := range fileutil.GetConfigSearchPaths() {
			config.AddConfigPath(path)
		}
	}

	err := config.ReadInConfig()
	if err != nil {
		var configNotFound viper.ConfigFileNotFoundError
		if errors.As(err, &configNotFound) && cfgFile == "" {
			// fallback to read optional private ansible configuration even if default config not found
		} else {
			return fmt.Errorf("read config: %w", err)
		}
	}

	resolveFallbackPaths(config)
	return nil
}

func AppConfig() *viper.Viper {
	return config
}

func DockerClient() (*client.Client, error) {
	return dockerFactory()
}

func CurrentMode(v *viper.Viper) driver.Mode {
	mode := strings.ToLower(v.GetString("mode"))
	if mode == "" {
		return driver.ModeDocker
	}
	return driver.Mode(mode)
}

func applyDefaultConfig(v *viper.Viper) {
	// Choose platform-appropriate default root directory.
	// On Linux/macOS we use the conventional /data/opsvault;
	// on Windows that path is awkward (requires admin rights on C:\), so we
	// fall back to a directory beside the executable, or the current working
	// directory, which is always writable without elevation.
	defaultRootDir := "/data/opsvault"
	if runtime.GOOS == "windows" {
		defaultRootDir = windowsDefaultRootDir()
	}
	v.SetDefault("system.root_dir", defaultRootDir)
	v.SetDefault("docker.name_prefix", "opsvault")
	v.SetDefault("docker.network_name", "opsvault-net")
	v.SetDefault("docker.cidr", "172.28.0.0/16")
	v.SetDefault("docker.data_root", "")
	v.SetDefault("docker.bind_ip", "0.0.0.0")
	v.SetDefault("docker.resource_limit.cpu_max", "2")
	v.SetDefault("docker.resource_limit.mem_max", "2g")

	v.SetDefault("mysql.image", "mysql:8.0")
	v.SetDefault("mysql.port", 3306)
	v.SetDefault("mysql.root_password", "root")

	v.SetDefault("redis.image", "redis:7-alpine")
	v.SetDefault("redis.port", 6379)
	v.SetDefault("redis.password", "")

	v.SetDefault("rocketmq.image", "apache/rocketmq:5.3.0")
	v.SetDefault("rocketmq.namesrv_port", 9876)
	v.SetDefault("rocketmq.broker_port", 10911)

	v.SetDefault("kafka.image", "apache/kafka:3.7.0")
	v.SetDefault("kafka.port", 9092)
	v.SetDefault("kafka.controller_port", 9093)

	v.SetDefault("rabbitmq.image", "rabbitmq:3-management")
	v.SetDefault("rabbitmq.port", 5672)
	v.SetDefault("rabbitmq.ui_port", 15672)
	v.SetDefault("rabbitmq.admin_user", "admin")
	v.SetDefault("rabbitmq.admin_pwd", "password")

	v.SetDefault("postgres.image", "postgres:15")
	v.SetDefault("postgres.port", 5432)
	v.SetDefault("postgres.password", "")
	v.SetDefault("nginx.install_path", "/usr/local/nginx")
	v.SetDefault("nginx.www_root", "")
	v.SetDefault("nginx.ssl_root", "")
	v.SetDefault("nginx.wwwlogs_root", "")
	v.SetDefault("nginx.source_root", "/usr/local/src/opsvault-nginx")
	v.SetDefault("nginx.version", "1.31.0")
	v.SetDefault("nginx.pcre_version", "8.45")
	v.SetDefault("nginx.openssl_version", "1.1.1w")
	v.SetDefault("nginx.run_user", "www")
	v.SetDefault("nginx.run_group", "www")
	v.SetDefault("nginx.systemd_unit_path", "/lib/systemd/system/nginx.service")
	v.SetDefault("nginx.logrotate_path", "/etc/logrotate.d/nginx")
	v.SetDefault("nginx.log_rotate.strategy", "daily")
	v.SetDefault("nginx.log_rotate.size", "100M")
	v.SetDefault("nginx.log_rotate.rotate", 30)
	v.SetDefault("nginx.log_rotate.compress", true)
	v.SetDefault("nginx.log_rotate.dateext", true)
	v.SetDefault("elk.elasticsearch_image", "elasticsearch:8.12.0")
	v.SetDefault("elk.elasticsearch_port", 9200)
	v.SetDefault("elk.kibana_image", "kibana:8.12.0")
	v.SetDefault("elk.kibana_port", 5601)
	v.SetDefault("elk.logstash_image", "logstash:8.12.0")
	v.SetDefault("elk.logstash_port", 5044)
	v.SetDefault("elk.es_java_opts", "-Xms512m -Xmx512m")
	v.SetDefault("jenkins.image", "jenkins/jenkins:lts")
	v.SetDefault("jenkins.port", 8080)
	v.SetDefault("jenkins.agent_port", 50000)
	v.SetDefault("gitlab.image", "gitlab/gitlab-ce:latest")
	v.SetDefault("gitlab.port", 8082)
	v.SetDefault("gitlab.ssh_port", 2222)
	v.SetDefault("gitlab.https_port", 8443)
	v.SetDefault("gitlab.puma_workers", 2)
	v.SetDefault("gitlab.external_url", "")
	v.SetDefault("minio.image", "minio/minio:RELEASE.2024-05-10T01-39-39Z")
	v.SetDefault("minio.port", 9000)
	v.SetDefault("minio.console_port", 9001)
	v.SetDefault("minio.root_user", "minioadmin")
	v.SetDefault("minio.root_password", "")
	v.SetDefault("nacos.image", "nacos/nacos-server:v2.3.2")
	v.SetDefault("nacos.port", 8848)
	v.SetDefault("nacos.grpc_port_1", 9848)
	v.SetDefault("nacos.grpc_port_2", 9849)
	v.SetDefault("nacos.auth_enable", true)
	v.SetDefault("nacos.auth_token", "")

	v.SetDefault("prometheus.image", "prom/prometheus:latest")
	v.SetDefault("prometheus.port", 9090)

	v.SetDefault("grafana.image", "grafana/grafana:latest")
	v.SetDefault("grafana.port", 3000)
	v.SetDefault("grafana.admin_user", "admin")
	v.SetDefault("grafana.admin_password", "")

	v.SetDefault("node_exporter.image", "prom/node-exporter:latest")
	v.SetDefault("node_exporter.port", 9100)

	v.SetDefault("qdrant.image", "qdrant/qdrant:v1.13.0")
	v.SetDefault("qdrant.port", 6333)
	v.SetDefault("qdrant.grpc_port", 6334)
	v.SetDefault("qdrant.api_key", "")

	v.SetDefault("milvus.image", "milvusdb/milvus:v2.4.15")
	v.SetDefault("milvus.port", 19530)
	v.SetDefault("milvus.metrics_port", 9091)
	v.SetDefault("milvus.auth_enabled", false)

	v.SetDefault("ollama.image", "ollama/ollama:latest")
	v.SetDefault("ollama.port", 11434)

	v.SetDefault("log.level", "info")

	v.SetDefault("log.storage_path", "")
	v.SetDefault("backup.storage_path", "")

	v.SetDefault("ansible.bin_path", "ansible")
	v.SetDefault("ansible.playbook_bin_path", "ansible-playbook")
	v.SetDefault("ansible.temp_dir", "")
}

func resolveFallbackPaths(v *viper.Viper) {
	rootDir := v.GetString("system.root_dir")
	if rootDir == "" {
		if runtime.GOOS == "windows" {
			rootDir = windowsDefaultRootDir()
		} else {
			rootDir = "/data/opsvault"
		}
		v.SetDefault("system.root_dir", rootDir)
	}

	if v.GetString("docker.data_root") == "" {
		v.Set("docker.data_root", rootDir)
	}

	// k8s.data_dir: 留空时自动派生为 {root_dir}/k3s
	if v.GetString("k8s.data_dir") == "" {
		v.Set("k8s.data_dir", filepath.Join(rootDir, "k3s"))
	}

	// nginx 相关数据路径: 留空时自动派生自 root_dir
	if v.GetString("nginx.ssl_root") == "" {
		v.Set("nginx.ssl_root", filepath.Join(rootDir, "ssl"))
	}
	if v.GetString("nginx.www_root") == "" {
		if legacy := v.GetString("nginx.data_root"); legacy != "" {
			v.Set("nginx.www_root", legacy)
		} else {
			v.Set("nginx.www_root", filepath.Join(rootDir, "wwwroot"))
		}
	}
	if v.GetString("nginx.wwwlogs_root") == "" {
		if legacy := v.GetString("nginx.datalogs_root"); legacy != "" {
			v.Set("nginx.wwwlogs_root", legacy)
		} else {
			v.Set("nginx.wwwlogs_root", filepath.Join(rootDir, "wwwlogs"))
		}
	}
	if v.GetString("nginx.data_root") == "" {
		v.Set("nginx.data_root", v.GetString("nginx.www_root"))
	}
	if v.GetString("nginx.datalogs_root") == "" {
		v.Set("nginx.datalogs_root", v.GetString("nginx.wwwlogs_root"))
	}

	backupPath := v.GetString("backup.storage_path")
	if backupPath == "" {
		backupPath = filepath.Join(rootDir, "bak")
	}

	tempDir := v.GetString("ansible.temp_dir")
	if tempDir == "" {
		tempDir = filepath.Join(rootDir, "ansible", "tmp")
	}

	logPath := v.GetString("log.storage_path")
	if logPath == "" {
		logPath = filepath.Join(rootDir, "logs")
	}

	// 针对本地需要创建读写的目录，若无权限写入（例如在 macOS 上系统根目录只读），则自动优雅回退到当前工作目录下的 opsvault_data 目录中
	localFallbackRoot := "./opsvault_data"

	if !isPathWritable(backupPath) {
		backupPath = filepath.Join(localFallbackRoot, "bak")
	}
	v.Set("backup.storage_path", backupPath)

	if !isPathWritable(tempDir) {
		tempDir = filepath.Join(localFallbackRoot, "ansible", "tmp")
	}
	v.Set("ansible.temp_dir", tempDir)

	if !isPathWritable(logPath) {
		logPath = filepath.Join(localFallbackRoot, "logs")
	}
	v.Set("log.storage_path", logPath)
}

func isPathWritable(path string) bool {
	if path == "" {
		return false
	}
	current := path
	for {
		info, err := os.Stat(current)
		if err == nil {
			if !info.IsDir() {
				return false
			}
			// 尝试创建测试文件以判断目录是否可写
			tmpFile := filepath.Join(current, ".opsvault_write_test")
			f, err := os.OpenFile(tmpFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
			if err != nil {
				return false
			}
			f.Close()
			_ = os.Remove(tmpFile)
			return true
		}

		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}
	return false
}

func newDockerClient() (*client.Client, error) {
	return dockercli.New()
}

// windowsDefaultRootDir returns a sensible default data root on Windows.
// It prefers a directory next to the executable so no admin elevation is
// needed; if that cannot be determined it falls back to ./opsvault_data
// relative to the current working directory.
func windowsDefaultRootDir() string {
	if exePath, err := os.Executable(); err == nil {
		if realPath, err := filepath.EvalSymlinks(exePath); err == nil {
			exePath = realPath
		}
		candidate := filepath.Join(filepath.Dir(exePath), "opsvault_data")
		if isPathWritable(candidate) {
			return candidate
		}
	}
	return filepath.Join(".", "opsvault_data")
}

func resetConfigForTest() {
	*config = *viper.New()
	if rootCmd.PersistentFlags().Lookup("mode") != nil {
		_ = config.BindPFlag("mode", rootCmd.PersistentFlags().Lookup("mode"))
	}
	if rootCmd.PersistentFlags().Lookup("bind-ip") != nil {
		_ = config.BindPFlag("docker.bind_ip", rootCmd.PersistentFlags().Lookup("bind-ip"))
	}
}

