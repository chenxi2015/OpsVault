package clustercmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestNewCommandSubcommands(t *testing.T) {
	v := viper.New()
	cmd := NewCommand(v)

	expected := []string{"list", "ping", "exec", "doctor", "push", "pull", "deploy", "uninstall", "reload", "status"}
	for _, name := range expected {
		sub, _, err := cmd.Find([]string{name})
		if err != nil || sub == nil || sub.Name() != name {
			t.Fatalf("expected subcommand %q to be registered, got err=%v", name, err)
		}
	}
}

func TestExecDryRunSafeAndDangerous(t *testing.T) {
	v := viper.New()
	cmd := NewCommand(v)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)

	cmd.SetArgs([]string{"exec", "--group", "web", "--cmd", "uptime", "--dry-run"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("expected dry-run safe command to succeed, got %v", err)
	}
	if !strings.Contains(out.String(), "[dry-run]") {
		t.Fatalf("expected dry-run output, got %s", out.String())
	}

	out.Reset()
	cmd2 := NewCommand(v)
	cmd2.SetOut(&out)
	cmd2.SetErr(&out)
	cmd2.SetArgs([]string{"exec", "--group", "web", "--cmd", "rm -rf /data/opsvault/mysql"})
	err := cmd2.Execute()
	if err == nil || !strings.Contains(err.Error(), "refused") {
		t.Fatalf("expected dangerous command to be refused without --allow-destructive, got %v", err)
	}
}
