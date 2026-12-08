package cluster

import (
	"context"
	"strings"
	"testing"

	"OpsVault/internal/driver/ansible"
)

func TestBuildRigSSHDefaults(t *testing.T) {
	ssh := BuildRigSSH(ansible.HostConfig{
		IP:          "10.0.0.5",
		SSHPassword: "secret",
	})
	if ssh.Address != "10.0.0.5" {
		t.Fatalf("expected address 10.0.0.5, got %s", ssh.Address)
	}
	if ssh.Port != 22 {
		t.Fatalf("expected default port 22, got %d", ssh.Port)
	}
	if ssh.User != "root" {
		t.Fatalf("expected default user root, got %s", ssh.User)
	}
	if ssh.PasswordCallback == nil || len(ssh.AuthMethods) == 0 {
		t.Fatalf("expected password auth methods to be configured")
	}
}

func TestResolveHostsFiltering(t *testing.T) {
	cfg := &ansible.Config{
		Groups: []ansible.GroupConfig{
			{
				Name: "web",
				Hosts: []ansible.HostConfig{
					{IP: "10.0.0.1"},
					{IP: "10.0.0.2"},
				},
			},
			{
				Name: "db",
				Hosts: []ansible.HostConfig{
					{IP: "10.0.0.3"},
				},
			},
		},
	}
	r := NewRunner(cfg)

	targets, err := r.ResolveHosts("web", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(targets) != 2 {
		t.Fatalf("expected 2 hosts in web, got %d", len(targets))
	}

	limited, err := r.ResolveHosts("all", "10.0.0.2, 10.0.0.3")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(limited) != 2 || limited[0].Host.IP != "10.0.0.2" || limited[1].Host.IP != "10.0.0.3" {
		t.Fatalf("unexpected limited targets: %+v", limited)
	}

	if _, err := r.ResolveHosts("missing", ""); err == nil || !strings.Contains(err.Error(), "group not found") {
		t.Fatalf("expected group not found error, got %v", err)
	}
}

func TestForEachHostCanceledContext(t *testing.T) {
	cfg := &ansible.Config{
		Groups: []ansible.GroupConfig{
			{Name: "web", Hosts: []ansible.HostConfig{{IP: "10.0.0.1"}}},
		},
	}
	r := NewRunner(cfg)
	targets, err := r.ResolveHosts("web", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	results := r.ForEachHost(ctx, targets, func(_ context.Context, _ *HostTarget) (string, error) {
		return "ok", nil
	})
	if len(results) != 1 || results[0].Success || results[0].Err == nil {
		t.Fatalf("expected canceled error result, got %+v", results)
	}
}
