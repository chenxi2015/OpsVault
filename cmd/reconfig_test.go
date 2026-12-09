package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestReconfigCommandDryRunAndMerge(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "default.yaml")
	bakDir := filepath.Join(tmpDir, "bak")

	initial := `mysql:
  image: mysql:8.0
  port: 3308
  root_password: "KeepMe123!"
`
	if err := os.WriteFile(cfgPath, []byte(initial), 0o644); err != nil {
		t.Fatalf("write initial config: %v", err)
	}

	v := viper.New()
	cmd := newReconfigCommand(v)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"--config-path", cfgPath, "--backup-dir", bakDir, "--dry-run"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("reconfig dry-run failed: %v", err)
	}
	if !strings.Contains(out.String(), "Dry-Run Preview") || !strings.Contains(out.String(), "- [missing]") {
		t.Errorf("expected dry-run preview with diff comparison in output, got:\n%s", out.String())
	}

	// Execute real merge
	out.Reset()
	cmd2 := newReconfigCommand(v)
	cmd2.SetOut(&out)
	cmd2.SetErr(&out)
	cmd2.SetArgs([]string{"--config-path", cfgPath, "--backup-dir", bakDir})
	if err := cmd2.Execute(); err != nil {
		t.Fatalf("reconfig execute failed: %v", err)
	}
	if !strings.Contains(out.String(), "Backup:") || !strings.Contains(out.String(), "preserved") {
		t.Errorf("expected backup and preserved summary in output, got:\n%s", out.String())
	}

	updated, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("read updated config: %v", err)
	}
	if !strings.Contains(string(updated), "KeepMe123!") {
		t.Errorf("expected existing password to be preserved")
	}
	if !strings.Contains(string(updated), "qdrant:") {
		t.Errorf("expected missing middleware section qdrant to be added")
	}
}

func TestPostUpgradeDiffRendering(t *testing.T) {
	v := viper.New()
	cmd := newUpgradeCommand(v)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)

	// Case 1: No differences -> silently ignored
	renderPostUpgradeDiff(cmd, "✓ Configuration is already up-to-date: /data/opsvault/configs/default.yaml (all 42 existing keys preserved, no missing fields)\n")
	if out.Len() != 0 {
		t.Errorf("expected empty output when config is up-to-date, got:\n%s", out.String())
	}

	// Case 2: Differences detected -> highlighted comparison and strong prompt
	dryRunOutput := `╭──────────────────────────────────────────────────╮
│ ★ Dry-Run Preview: Configuration differences     │
│ Target:    /data/opsvault/configs/default.yaml   │
│ Preserved: 40 existing keys preserved            │
│ Added:     2 new fields                          │
│   - [missing] qdrant.image  ->  + qdrant.image: qdrant/qdrant:latest │
│   - [missing] qdrant.port   ->  + qdrant.port: 6333 │
╰──────────────────────────────────────────────────╯`
	renderPostUpgradeDiff(cmd, dryRunOutput)
	rendered := out.String()
	for _, want := range []string{
		"Configuration Differences Detected",
		"qdrant.image",
		"qdrant.port",
		"ACTION REQUIRED",
		"opsvault reconfig",
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("expected %q in rendered diff output, got:\n%s", want, rendered)
		}
	}
}
