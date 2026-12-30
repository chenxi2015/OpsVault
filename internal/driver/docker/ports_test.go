package docker

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/go-connections/nat"
)

// Check the final Docker API request, after the individual service builds its spec.
func TestPublishedPortsOnCreate(t *testing.T) {
	want := map[string]map[nat.Port]string{
		"opsvault-milvus":        {"19530/tcp": "29530", "9091/tcp": "9091"},
		"opsvault-elasticsearch": {"9200/tcp": "9200"},
		"opsvault-kibana":        {"5601/tcp": "5601"},
		"opsvault-logstash":      {"5044/tcp": "5044"},
		"opsvault-node-exporter": {},
	}
	var created []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch path := r.URL.Path; {
		case strings.HasSuffix(path, "/networks"):
			io.WriteString(w, `[{"Name":"opsvault-net"}]`)
		case strings.HasSuffix(path, "/images/create"):
			io.WriteString(w, `{"status":"Downloaded"}`)
		case strings.HasSuffix(path, "/containers/create"):
			name := r.URL.Query().Get("name")
			created = append(created, name)
			var req struct {
				ExposedPorts     nat.PortSet
				HostConfig       container.HostConfig
				NetworkingConfig network.NetworkingConfig
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if name == "opsvault-node-exporter" {
				if !req.HostConfig.NetworkMode.IsHost() || len(req.NetworkingConfig.EndpointsConfig) != 0 {
					t.Error("node exporter should only use host networking")
				}
			} else if _, ok := req.NetworkingConfig.EndpointsConfig["opsvault-net"]; !ok {
				t.Errorf("%s missing bridge network", name)
			}
			if len(req.ExposedPorts) != len(want[name]) || len(req.HostConfig.PortBindings) != len(want[name]) {
				t.Errorf("%s exposed=%v bindings=%v, want %v", name, req.ExposedPorts, req.HostConfig.PortBindings, want[name])
			}
			for port, host := range want[name] {
				if _, ok := req.ExposedPorts[port]; !ok {
					t.Errorf("%s missing ExposedPorts[%s]", name, port)
				}
				b := req.HostConfig.PortBindings[port]
				if len(b) != 1 || b[0].HostPort != host || b[0].HostIP != "127.0.0.1" {
					t.Errorf("%s %s binding=%v, want 127.0.0.1:%s", name, port, b, host)
				}
			}
			io.WriteString(w, `{"Id":"new-container-id"}`)
		case strings.HasSuffix(path, "/json"):
			io.WriteString(w, `{"State":{"Status":"running","Running":true,"Health":{"Status":"healthy"}}}`)
		case r.Method == http.MethodDelete, strings.HasSuffix(path, "/start"), strings.HasSuffix(path, "/stop"), strings.HasSuffix(path, "/rename"):
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected Docker request %s %s", r.Method, path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	cli := WrapClient(testDockerClient(t, server))
	cfg := testConfigWithRoot(t.TempDir())
	cfg.Set("milvus.port", 29530)
	cfg.Set("docker.bind_ip", "127.0.0.1")
	milvus := NewMilvusDriver(cli, cfg)
	if err := milvus.Install(); err != nil {
		t.Fatal(err)
	}
	if err := milvus.Upgrade("v2.4.15"); err != nil {
		t.Fatal(err)
	}
	if err := NewELKDriver(cli, cfg).Install(); err != nil {
		t.Fatal(err)
	}
	if err := NewNodeExporterDriver(cli, cfg).Install(); err != nil {
		t.Fatal(err)
	}
	wantCreated := []string{
		"opsvault-milvus", "opsvault-milvus", "opsvault-elasticsearch",
		"opsvault-kibana", "opsvault-logstash", "opsvault-node-exporter",
	}
	if !slices.Equal(created, wantCreated) {
		t.Fatalf("created containers = %v", created)
	}
}

func TestPublishedPortsPreserveExistingDeclarations(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var cfg container.Config
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			t.Error(err)
		}
		for _, port := range []nat.Port{"8080/tcp", "53/udp"} {
			if _, ok := cfg.ExposedPorts[port]; !ok {
				t.Errorf("missing %s in %v", port, cfg.ExposedPorts)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"Id":"new-container-id"}`)
	}))
	defer server.Close()
	d := NewBaseDriver("example", testDockerClient(t, server), testConfigWithRoot(t.TempDir()), "example", nil)
	cfg := &container.Config{Image: d.Image, ExposedPorts: nat.PortSet{"8080/tcp": {}}}
	host := &container.HostConfig{PortBindings: nat.PortMap{"53/udp": {{HostPort: "1053"}}}}
	if _, err := d.createContainer(t.Context(), d.ContainerName, cfg, host); err != nil {
		t.Fatal(err)
	}
}

func TestMilvusPublishedPortStatus(t *testing.T) {
	for _, tc := range []struct {
		name, inspect string
		ports         []string
		warning       string
	}{
		{
			"healthy without published ports",
			`{"State":{"Running":true,"Health":{"Status":"healthy"}},"HostConfig":{"PortBindings":{"19530/tcp":[{"HostPort":"29530"}]}},"NetworkSettings":{"Ports":{}}}`,
			nil, "29530:19530, 9091:9091",
		},
		{
			"partial",
			`{"State":{"Running":true},"NetworkSettings":{"Ports":{"19530/tcp":[{"HostPort":"29530"}],"9091/tcp":null}}}`,
			[]string{"29530:19530"}, "9091:9091",
		},
		{
			"changed and additional bindings",
			`{"State":{"Running":true},"NetworkSettings":{"Ports":{"19530/tcp":[{"HostPort":"39530"},{"HostPort":"49530"}],"9091/tcp":[{"HostPort":"9091"}],"53/udp":[{"HostPort":"1053"}]}}}`,
			[]string{"9091:9091", "1053:53/udp", "39530:19530", "49530:19530"}, "29530:19530",
		},
		{
			"dual stack",
			`{"State":{"Running":true},"NetworkSettings":{"Ports":{"9091/tcp":[{"HostPort":"9091"}],"19530/tcp":[{"HostIp":"0.0.0.0","HostPort":"29530"},{"HostIp":"::","HostPort":"29530"}]}}}`,
			[]string{"29530:19530", "9091:9091"}, "",
		},
		{
			"stopped",
			`{"State":{"Status":"exited","Running":false},"NetworkSettings":{"Ports":{"19530/tcp":[{"HostPort":"29530"}]}}}`,
			nil, "",
		},
		{
			"host network",
			`{"State":{"Running":true},"HostConfig":{"NetworkMode":"host"}}`,
			nil, "",
		},
		{
			"no network settings",
			`{"State":{"Running":true}}`,
			nil, "29530:19530, 9091:9091",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				io.WriteString(w, tc.inspect)
			}))
			defer server.Close()
			cfg := testConfigWithRoot(t.TempDir())
			cfg.Set("milvus.port", 29530)
			d := NewMilvusDriver(WrapClient(testDockerClient(t, server)), cfg)
			status, err := d.Status()
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(status.Ports, tc.ports) {
				t.Errorf("ports=%v want %v", status.Ports, tc.ports)
			}
			wantWarning := ""
			if tc.warning != "" {
				wantWarning = "Not published: " + tc.warning
			}
			if got := status.Details["port_warning"]; got != wantWarning {
				t.Errorf("warning=%q want %q", got, wantWarning)
			}
		})
	}
}

func TestELKPublishedPortStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(r.URL.Path, "elasticsearch"):
			io.WriteString(w, `{"State":{"Running":true},"NetworkSettings":{"Ports":{"9200/tcp":[{"HostPort":"19200"}]}}}`)
		case strings.Contains(r.URL.Path, "kibana"):
			io.WriteString(w, `{"State":{"Running":true},"NetworkSettings":{"Ports":{"5601/tcp":[{"HostPort":"5601"}]}}}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	d := NewELKDriver(WrapClient(testDockerClient(t, server)), testConfigWithRoot(t.TempDir()))
	st, err := d.Status()
	if err != nil {
		t.Fatal(err)
	}
	if st.Status != "degraded" || !slices.Equal(st.Ports, []string{"5601:5601", "19200:9200"}) || st.Details["port_warning"] != "Not published: 9200:9200, 5044:5044" {
		t.Fatalf("ELK status = %+v", st)
	}
}
