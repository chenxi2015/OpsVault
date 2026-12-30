package docker

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"OpsVault/internal/driver"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"
	"github.com/spf13/viper"
)

func testConfigWithRoot(dataRoot string) *viper.Viper {
	cfg := viper.New()
	cfg.Set("docker.data_root", dataRoot)
	cfg.Set("docker.network_name", "opsvault-net")
	cfg.Set("mysql.image", "mysql:8.0")
	cfg.Set("mysql.port", 3306)
	cfg.Set("redis.image", "redis:7-alpine")
	cfg.Set("redis.port", 6379)
	cfg.Set("rabbitmq.image", "rabbitmq:3-management")
	cfg.Set("rabbitmq.port", 5672)
	cfg.Set("rabbitmq.ui_port", 15672)
	cfg.Set("rocketmq.image", "apache/rocketmq:5.3.0")
	cfg.Set("rocketmq.namesrv_port", 9876)
	cfg.Set("rocketmq.broker_port", 10911)
	cfg.Set("postgres.image", "postgres:15")
	cfg.Set("postgres.port", 5432)
	cfg.Set("minio.image", "minio/minio:RELEASE.2024-05-10T01-39-39Z")
	cfg.Set("minio.port", 9000)
	cfg.Set("minio.console_port", 9001)
	cfg.Set("minio.root_user", "minioadmin")
	return cfg
}

func TestMySQLContainerSpec(t *testing.T) {
	drv := NewMySQLDriver(WrapClient(nil), testConfigWithRoot("/data/opsvault"), "secret")
	cfg, host, err := drv.containerSpec()
	if err != nil {
		t.Fatalf("containerSpec: %v", err)
	}
	if cfg.Image != "mysql:8.0" {
		t.Fatalf("image = %q", cfg.Image)
	}
	if len(cfg.Env) != 1 || cfg.Env[0] != "MYSQL_ROOT_PASSWORD=secret" {
		t.Fatalf("env = %#v", cfg.Env)
	}
	if len(host.Binds) != 2 ||
		host.Binds[0] != filepath.Join("/data/opsvault", "mysql", "data")+":/var/lib/mysql" ||
		host.Binds[1] != filepath.Join("/data/opsvault", "mysql", "conf", "my.cnf")+":/etc/mysql/conf.d/my.cnf" {
		t.Fatalf("binds = %#v", host.Binds)
	}
	port := nat.Port("3306/tcp")
	if host.PortBindings[port][0].HostPort != "3306" {
		t.Fatalf("port binding = %#v", host.PortBindings[port])
	}
}

func TestRedisContainerSpecWithPassword(t *testing.T) {
	drv := NewRedisDriver(WrapClient(nil), testConfigWithRoot("/data/opsvault"), "redispass")
	cfg, host, err := drv.containerSpec()
	if err != nil {
		t.Fatalf("containerSpec: %v", err)
	}
	wantCmd := []string{"redis-server", "/usr/local/etc/redis/redis.conf"}
	if len(cfg.Cmd) != len(wantCmd) {
		t.Fatalf("cmd = %#v", cfg.Cmd)
	}
	for i := range wantCmd {
		if cfg.Cmd[i] != wantCmd[i] {
			t.Fatalf("cmd[%d] = %q, want %q", i, cfg.Cmd[i], wantCmd[i])
		}
	}
	if len(host.Binds) != 2 ||
		host.Binds[0] != filepath.Join("/data/opsvault", "redis", "data")+":/data" ||
		host.Binds[1] != filepath.Join("/data/opsvault", "redis", "conf", "redis.conf")+":/usr/local/etc/redis/redis.conf" {
		t.Fatalf("binds = %#v", host.Binds)
	}
}

func TestRabbitMQContainerSpec(t *testing.T) {
	drv := NewRabbitMQDriver(WrapClient(nil), testConfigWithRoot("/data/opsvault"), "admin", "123456")
	cfg, host, err := drv.containerSpec()
	if err != nil {
		t.Fatalf("containerSpec: %v", err)
	}
	if cfg.Env[0] != "RABBITMQ_DEFAULT_USER=admin" || cfg.Env[1] != "RABBITMQ_DEFAULT_PASS=123456" {
		t.Fatalf("env = %#v", cfg.Env)
	}
	if host.PortBindings[nat.Port("15672/tcp")][0].HostPort != "15672" {
		t.Fatalf("port binding = %#v", host.PortBindings[nat.Port("15672/tcp")])
	}
}

func expectedNetworkRequests() []string {
	const list = "GET /v1.47/networks"
	requests := []string{list}
	if runtime.GOOS == "linux" {
		// CleanOrphanedBridges lists networks once before EnsureNetwork.
		requests = append(requests, list)
	}
	return append(requests, "POST /v1.47/networks/create")
}

func TestMySQLUpgradeRecreatesContainerWithNewTag(t *testing.T) {
	var requests []string
	var createImage string
	inspectCount := 0

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/networks"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[]`))
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/networks/create"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"Id":"opsvault-net-id","Warning":""}`))
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/images/create"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, "{\"status\":\"Pulling\"}\n")
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/containers/opsvault-mysql/json"):
			inspectCount++
			w.Header().Set("Content-Type", "application/json")
			if inspectCount == 1 {
				_, _ = io.WriteString(w, `{"Id":"old-container","State":{"Status":"running","Running":true,"Health":{"Status":"healthy"}}}`)
			} else {
				_, _ = io.WriteString(w, `{"Id":"new-container-id","State":{"Status":"running","Running":true,"Health":{"Status":"healthy"}}}`)
			}
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/stop"):
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/rename"):
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/containers/create"):
			var cfg container.Config
			if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
				t.Fatalf("decode create body: %v", err)
			}
			createImage = cfg.Image
			if _, ok := cfg.ExposedPorts["3306/tcp"]; !ok {
				t.Errorf("upgrade missing MySQL port: %v", cfg.ExposedPorts)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"Id":"new-container-id","Warnings":[]}`))
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/start"):
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete && strings.Contains(r.URL.Path, "/containers/opsvault-mysql-backup-"):
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	httpClient := server.Client()
	httpClient.Transport = &rewriteTransport{baseURL: server.URL, rt: httpClient.Transport}
	cli, err := client.NewClientWithOpts(
		client.WithHost(server.URL),
		client.WithVersion("1.47"),
		client.WithHTTPClient(httpClient),
	)
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	drv := NewMySQLDriver(WrapClient(cli), testConfigWithRoot(t.TempDir()), "secret")
	if err := drv.Upgrade("8.4"); err != nil {
		t.Fatalf("Upgrade: %v", err)
	}

	if createImage != "mysql:8.4" {
		t.Fatalf("create image = %q, want %q", createImage, "mysql:8.4")
	}
	wantRequests := append(expectedNetworkRequests(),
		"POST /v1.47/images/create",
		"GET /v1.47/containers/opsvault-mysql/json",
		"POST /v1.47/containers/opsvault-mysql/stop",
		"POST /v1.47/containers/opsvault-mysql/rename",
		"POST /v1.47/containers/create",
		"POST /v1.47/containers/new-container-id/start",
		"GET /v1.47/containers/opsvault-mysql/json",
	)
	if len(requests) != len(wantRequests)+1 || !slices.Equal(requests[:len(wantRequests)], wantRequests) ||
		!strings.HasPrefix(requests[len(wantRequests)], "DELETE /v1.47/containers/opsvault-mysql-backup-") {
		t.Fatalf("requests = %#v, want %#v followed by backup cleanup", requests, wantRequests)
	}
}

func TestMySQLUpgradeRestoresBackupWhenNewContainerFails(t *testing.T) {
	var requests []string
	inspectCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/networks"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[]`))
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/networks/create"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"Id":"opsvault-net-id","Warning":""}`))
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/images/create"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, "{\"status\":\"Pulling\"}\n")
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/containers/opsvault-mysql/json"):
			w.Header().Set("Content-Type", "application/json")
			inspectCount++
			if inspectCount == 1 {
				_, _ = io.WriteString(w, `{"Id":"old-container","State":{"Status":"running","Running":true,"Health":{"Status":"healthy"}}}`)
			} else {
				_, _ = io.WriteString(w, `{"Id":"new-container-id","State":{"Status":"exited","Running":false,"Error":"new image failed"}}`)
			}
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/stop"):
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/rename"):
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/containers/create"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"Id":"new-container-id","Warnings":[]}`))
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/containers/new-container-id/start"):
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete && strings.Contains(r.URL.Path, "/containers/opsvault-mysql"):
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/containers/opsvault-mysql/start"):
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	cli := testDockerClient(t, server)
	drv := NewMySQLDriver(WrapClient(cli), testConfigWithRoot(t.TempDir()), "secret")
	drv.PollInterval = time.Millisecond
	drv.StartupTimeout = 25 * time.Millisecond

	err := drv.Upgrade("8.4")
	if err == nil {
		t.Fatal("Upgrade succeeded, want error")
	}
	if !strings.Contains(err.Error(), "new image failed") {
		t.Fatalf("Upgrade error = %v, want failure from new image", err)
	}

	foundRestoreRename := false
	foundRestoreStart := false
	for _, request := range requests {
		if strings.Contains(request, "/containers/opsvault-mysql-backup-") && strings.Contains(request, "/rename") {
			foundRestoreRename = true
		}
		if strings.Contains(request, "/containers/opsvault-mysql/start") {
			foundRestoreStart = true
		}
	}
	if !foundRestoreRename {
		t.Fatalf("requests missing restore rename: %#v", requests)
	}
	if !foundRestoreStart {
		t.Fatalf("requests missing restore start: %#v", requests)
	}
}

func TestMySQLInstallPullsImageStartsContainerAndWaitsHealthy(t *testing.T) {
	var requests []string
	var createImage string
	var bindValue string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/networks"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[]`))
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/networks/create"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"Id":"opsvault-net-id","Warning":""}`))
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/images/create"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, "{\"status\":\"Pulling from library/mysql\"}\n{\"status\":\"Download complete\"}\n")
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/containers/create"):
			var payload struct {
				*container.Config
				HostConfig *container.HostConfig `json:"HostConfig"`
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Fatalf("decode create body: %v", err)
			}
			createImage = payload.Config.Image
			if _, ok := payload.ExposedPorts["3306/tcp"]; !ok {
				t.Errorf("install missing MySQL port: %v", payload.ExposedPorts)
			}
			if len(payload.HostConfig.Binds) > 0 {
				bindValue = payload.HostConfig.Binds[0]
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"Id":"new-container-id","Warnings":[]}`))
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/start"):
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/json"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"Id":"new-container-id","State":{"Status":"running","Running":true,"Health":{"Status":"healthy"}}}`)
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	cli := testDockerClient(t, server)
	drv := NewMySQLDriver(WrapClient(cli), testConfigWithRoot(t.TempDir()), "secret")
	drv.PollInterval = time.Millisecond
	drv.StartupTimeout = 25 * time.Millisecond

	if err := drv.Install(); err != nil {
		t.Fatalf("Install: %v", err)
	}

	if createImage != "mysql:8.0" {
		t.Fatalf("create image = %q, want %q", createImage, "mysql:8.0")
	}
	if !strings.HasSuffix(bindValue, ":/var/lib/mysql") {
		t.Fatalf("bind value = %q", bindValue)
	}
	wantRequests := append(expectedNetworkRequests(),
		"POST /v1.47/images/create",
		"POST /v1.47/containers/create",
		"POST /v1.47/containers/new-container-id/start",
		"GET /v1.47/containers/opsvault-mysql/json",
	)
	if !slices.Equal(requests, wantRequests) {
		t.Fatalf("requests = %#v, want %#v", requests, wantRequests)
	}
}

func TestMySQLInstallRollsBackContainerWhenHealthCheckFails(t *testing.T) {
	var removed bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/networks"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[]`))
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/networks/create"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"Id":"opsvault-net-id","Warning":""}`))
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/images/create"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, "{\"status\":\"Pulling\"}\n")
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/containers/create"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"Id":"new-container-id","Warnings":[]}`))
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/start"):
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/json"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"Id":"new-container-id","State":{"Status":"exited","Running":false,"Error":"boot failed"}}`)
		case r.Method == http.MethodDelete && strings.Contains(r.URL.Path, "/containers/opsvault-mysql"):
			removed = true
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	cli := testDockerClient(t, server)
	drv := NewMySQLDriver(WrapClient(cli), testConfigWithRoot(t.TempDir()), "secret")
	drv.PollInterval = time.Millisecond
	drv.StartupTimeout = 25 * time.Millisecond

	err := drv.Install()
	if err == nil {
		t.Fatal("Install succeeded, want error")
	}
	if !strings.Contains(err.Error(), "boot failed") {
		t.Fatalf("Install error = %v, want boot failure", err)
	}
	if !removed {
		t.Fatal("expected failed container to be removed")
	}
}

func TestRocketMQDLQStatParsesExecOutput(t *testing.T) {
	execCalls := 0
	drv := NewRocketMQDriver(WrapClient(nil), testConfigWithRoot(t.TempDir()))
	drv.execInContainer = func(_ string, cmd []string) (string, error) {
		execCalls++
		joined := strings.Join(cmd, " ")
		switch {
		case strings.Contains(joined, "topicList"):
			return "Topic:%DLQ%groupA\nTopic:%DLQ%groupB\nTopic:NormalTopic\n", nil
		case strings.Contains(joined, "topicStatus") && strings.Contains(joined, "%DLQ%groupA"):
			return "Broker Name                      #QueueId  #Min Offset           #Max Offset             #Last Updated\nbroker-a                         0         0                     3                       2026-07-02 12:00:00\nbroker-a                         1         5                     9                       2026-07-02 12:00:00\n", nil
		case strings.Contains(joined, "topicStatus") && strings.Contains(joined, "%DLQ%groupB"):
			return "Broker Name                      #QueueId  #Min Offset           #Max Offset             #Last Updated\nbroker-b                         0         7                     7                       2026-07-02 12:00:00\n", nil
		default:
			t.Fatalf("unexpected command: %s", joined)
			return "", nil
		}
	}

	stats, err := drv.DLQStat()
	if err != nil {
		t.Fatalf("DLQStat: %v", err)
	}
	if execCalls != 3 {
		t.Fatalf("execCalls = %d, want 3", execCalls)
	}
	if got := stats["dlq_topics"]; got != "2" {
		t.Fatalf("dlq_topics = %q, want 2", got)
	}
	if got := stats["total_messages"]; got != "7" {
		t.Fatalf("total_messages = %q, want 7", got)
	}
	if got := stats["%DLQ%groupA"]; got != "7" {
		t.Fatalf("groupA count = %q, want 7", got)
	}
	if got := stats["%DLQ%groupB"]; got != "0" {
		t.Fatalf("groupB count = %q, want 0", got)
	}
}

func TestCollectPullProgressSummarizesLastStatus(t *testing.T) {
	progress := bytes.NewBufferString("{\"status\":\"Pulling fs layer\"}\n{\"status\":\"Downloading\",\"progressDetail\":{\"current\":50,\"total\":100}}\n{\"status\":\"Download complete\"}\n")
	summary, err := collectPullProgress(io.NopCloser(progress))
	if err != nil {
		t.Fatalf("collectPullProgress: %v", err)
	}
	if summary != "Download complete" {
		t.Fatalf("summary = %q, want %q", summary, "Download complete")
	}
}

func testDockerClient(t *testing.T, server *httptest.Server) *client.Client {
	t.Helper()
	httpClient := server.Client()
	httpClient.Transport = &rewriteTransport{baseURL: server.URL, rt: httpClient.Transport}
	cli, err := client.NewClientWithOpts(
		client.WithHost(server.URL),
		client.WithVersion("1.47"),
		client.WithHTTPClient(httpClient),
	)
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	return cli
}

type rewriteTransport struct {
	baseURL string
	rt      http.RoundTripper
}

func (t *rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.URL.Scheme = "http"
	req.URL.Host = strings.TrimPrefix(t.baseURL, "http://")
	return t.rt.RoundTrip(req)
}

func TestDockerLogReaderCapability(t *testing.T) {
	drv := NewMySQLDriver(WrapClient(nil), testConfigWithRoot("/data/opsvault"), "secret")
	if _, ok := interface{}(drv).(driver.LogReader); !ok {
		t.Fatalf("MySQLDriver does not implement driver.LogReader")
	}
}

func TestMinIOContainerSpec(t *testing.T) {
	drv := NewMinIODriver(WrapClient(nil), testConfigWithRoot("/data/opsvault"), "miniopass")
	cfg, host, err := drv.containerSpec()
	if err != nil {
		t.Fatalf("containerSpec: %v", err)
	}
	if cfg.Image != "minio/minio:RELEASE.2024-05-10T01-39-39Z" {
		t.Fatalf("image = %q", cfg.Image)
	}
	var foundUser, foundPass bool
	for _, env := range cfg.Env {
		if env == "MINIO_ROOT_USER=minioadmin" {
			foundUser = true
		}
		if env == "MINIO_ROOT_PASSWORD=miniopass" {
			foundPass = true
		}
	}
	if !foundUser || !foundPass {
		t.Fatalf("env user/pass missing, env = %#v", cfg.Env)
	}
	if len(host.Binds) != 1 || host.Binds[0] != filepath.Join("/data/opsvault", "minio", "data")+":/data" {
		t.Fatalf("binds = %#v", host.Binds)
	}
	apiPort := nat.Port("9000/tcp")
	consolePort := nat.Port("9001/tcp")
	if host.PortBindings[apiPort][0].HostPort != "9000" {
		t.Fatalf("API port binding = %#v", host.PortBindings[apiPort])
	}
	if host.PortBindings[consolePort][0].HostPort != "9001" {
		t.Fatalf("Console port binding = %#v", host.PortBindings[consolePort])
	}
	if len(cfg.Healthcheck.Test) != 4 || cfg.Healthcheck.Test[0] != "CMD" || cfg.Healthcheck.Test[1] != "mc" || cfg.Healthcheck.Test[2] != "ready" || cfg.Healthcheck.Test[3] != "local" {
		t.Fatalf("healthcheck test = %#v", cfg.Healthcheck.Test)
	}
}

func TestMinIODriverCapability(t *testing.T) {
	drv := NewMinIODriver(WrapClient(nil), testConfigWithRoot("/data/opsvault"), "secret")
	if _, ok := interface{}(drv).(driver.LogReader); !ok {
		t.Fatalf("MinIODriver does not implement driver.LogReader")
	}
}

func TestPrometheusContainerSpec(t *testing.T) {
	drv := NewPrometheusDriver(WrapClient(nil), testConfigWithRoot("/data/opsvault"))
	cfg, host, err := drv.containerSpec()
	if err != nil {
		t.Fatalf("containerSpec: %v", err)
	}
	if cfg.Image != "prom/prometheus:latest" {
		t.Fatalf("image = %q", cfg.Image)
	}
	promPort := nat.Port("9090/tcp")
	if host.PortBindings[promPort][0].HostPort != "9090" {
		t.Fatalf("port binding = %#v", host.PortBindings[promPort])
	}
}

func TestGrafanaContainerSpec(t *testing.T) {
	drv := NewGrafanaDriver(WrapClient(nil), testConfigWithRoot("/data/opsvault"), "secret123")
	cfg, host, err := drv.containerSpec()
	if err != nil {
		t.Fatalf("containerSpec: %v", err)
	}
	if cfg.Image != "grafana/grafana:latest" {
		t.Fatalf("image = %q", cfg.Image)
	}
	var foundPass bool
	for _, env := range cfg.Env {
		if env == "GF_SECURITY_ADMIN_PASSWORD=secret123" {
			foundPass = true
		}
	}
	if !foundPass {
		t.Fatalf("env pass missing, env = %#v", cfg.Env)
	}
	grafPort := nat.Port("3000/tcp")
	if host.PortBindings[grafPort][0].HostPort != "3000" {
		t.Fatalf("port binding = %#v", host.PortBindings[grafPort])
	}
}

func TestNodeExporterContainerSpec(t *testing.T) {
	drv := NewNodeExporterDriver(WrapClient(nil), testConfigWithRoot("/data/opsvault"))
	cfg, host, err := drv.containerSpec()
	if err != nil {
		t.Fatalf("containerSpec: %v", err)
	}
	if cfg.Image != "prom/node-exporter:latest" {
		t.Fatalf("image = %q", cfg.Image)
	}
	if host.NetworkMode != "host" || host.PidMode != "host" {
		t.Fatalf("network/pid mode = %q / %q", host.NetworkMode, host.PidMode)
	}
}

func TestQdrantContainerSpec(t *testing.T) {
	drv := NewQdrantDriver(WrapClient(nil), testConfigWithRoot("/data/opsvault"), "secret_key")
	cfg, host, err := drv.containerSpec()
	if err != nil {
		t.Fatalf("containerSpec: %v", err)
	}
	if cfg.Image != "qdrant/qdrant:v1.13.0" {
		t.Fatalf("image = %q", cfg.Image)
	}
	if len(cfg.Env) != 1 || cfg.Env[0] != "QDRANT__SERVICE__API_KEY=secret_key" {
		t.Fatalf("env = %#v", cfg.Env)
	}
	if host.PortBindings[nat.Port("6333/tcp")][0].HostPort != "6333" {
		t.Fatalf("port binding = %#v", host.PortBindings[nat.Port("6333/tcp")])
	}
	if host.PortBindings[nat.Port("6334/tcp")][0].HostPort != "6334" {
		t.Fatalf("port binding = %#v", host.PortBindings[nat.Port("6334/tcp")])
	}
}

func TestOllamaContainerSpec(t *testing.T) {
	drv := NewOllamaDriver(WrapClient(nil), testConfigWithRoot("/data/opsvault"))
	cfg, host, err := drv.containerSpec()
	if err != nil {
		t.Fatalf("containerSpec: %v", err)
	}
	if cfg.Image != "ollama/ollama:latest" {
		t.Fatalf("image = %q", cfg.Image)
	}
	if host.PortBindings[nat.Port("11434/tcp")][0].HostPort != "11434" {
		t.Fatalf("port binding = %#v", host.PortBindings[nat.Port("11434/tcp")])
	}
}

func TestMilvusContainerSpec(t *testing.T) {
	drv := NewMilvusDriver(WrapClient(nil), testConfigWithRoot("/data/opsvault"))
	cfg, host, err := drv.containerSpec()
	if err != nil {
		t.Fatalf("containerSpec: %v", err)
	}
	if cfg.Image != "milvusdb/milvus:v2.4.15" {
		t.Fatalf("image = %q", cfg.Image)
	}
	if host.PortBindings[nat.Port("19530/tcp")][0].HostPort != "19530" {
		t.Fatalf("port binding = %#v", host.PortBindings[nat.Port("19530/tcp")])
	}
	if host.PortBindings[nat.Port("9091/tcp")][0].HostPort != "9091" {
		t.Fatalf("port binding = %#v", host.PortBindings[nat.Port("9091/tcp")])
	}
	if len(cfg.Cmd) != 3 || cfg.Cmd[0] != "milvus" || cfg.Cmd[1] != "run" || cfg.Cmd[2] != "standalone" {
		t.Fatalf("cmd = %#v", cfg.Cmd)
	}
	creds := drv.GetCredentials()
	if len(creds) != 2 {
		t.Fatalf("creds len = %d, expected 2", len(creds))
	}

	drv.SetAuthEnabled(true)
	authCfg, _, err := drv.containerSpec()
	if err != nil {
		t.Fatalf("containerSpec with auth: %v", err)
	}
	foundAuthEnv := false
	for _, env := range authCfg.Env {
		if env == "COMMON_SECURITY_AUTHORIZATIONENABLED=true" {
			foundAuthEnv = true
			break
		}
	}
	if !foundAuthEnv {
		t.Fatalf("expected COMMON_SECURITY_AUTHORIZATIONENABLED=true in env, got %#v", authCfg.Env)
	}
	authCreds := drv.GetCredentials()
	if len(authCreds) != 5 {
		t.Fatalf("auth creds len = %d, expected 5", len(authCreds))
	}
}
