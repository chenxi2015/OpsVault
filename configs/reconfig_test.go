package configs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestReconfigDefaultConfigPreservesSecretsAndAddsMissing(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "default.yaml")
	bakDir := filepath.Join(tmpDir, "bak")

	initial := `system:
  root_dir: /custom/opsvault # keep my custom path
mysql:
  image: mysql:8.0
  port: 3307
  root_password: "SuperSecretPassword!" # keep my password
`
	if err := os.WriteFile(cfgPath, []byte(initial), 0o644); err != nil {
		t.Fatalf("write initial config: %v", err)
	}

	// DryRun must not modify file or create backup
	dryRes, err := ReconfigDefaultConfig(ReconfigOptions{
		TargetPath: cfgPath,
		BackupDir:  bakDir,
		DryRun:     true,
	})
	if err != nil {
		t.Fatalf("dry-run reconfig failed: %v", err)
	}
	if !dryRes.Changed || len(dryRes.AddedKeys) == 0 || len(dryRes.AddedDiffs) != len(dryRes.AddedKeys) {
		t.Fatalf("expected dry-run to report added keys and diffs, got keys=%d diffs=%d", len(dryRes.AddedKeys), len(dryRes.AddedDiffs))
	}
	if dryRes.AddedDiffs[0].Key == "" || dryRes.AddedDiffs[0].DefaultValue == "" {
		t.Fatalf("expected non-empty diff key and default value, got %+v", dryRes.AddedDiffs[0])
	}
	if dryRes.BackupPath != "" {
		t.Fatalf("expected no backup on dry-run, got %s", dryRes.BackupPath)
	}

	// Actual reconfig
	res, err := ReconfigDefaultConfig(ReconfigOptions{
		TargetPath: cfgPath,
		BackupDir:  bakDir,
	})
	if err != nil {
		t.Fatalf("reconfig failed: %v", err)
	}
	if !res.Changed || res.BackupPath == "" {
		t.Fatalf("expected changed=true and backup path, got %+v", res)
	}
	if _, err := os.Stat(res.BackupPath); err != nil {
		t.Fatalf("expected backup file at %s: %v", res.BackupPath, err)
	}

	mergedBytes, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("read merged config: %v", err)
	}
	var parsed map[string]any
	if err := yaml.Unmarshal(mergedBytes, &parsed); err != nil {
		t.Fatalf("unmarshal merged yaml: %v", err)
	}

	mysqlMap := parsed["mysql"].(map[string]any)
	if mysqlMap["root_password"] != "SuperSecretPassword!" {
		t.Errorf("expected mysql.root_password preserved, got %v", mysqlMap["root_password"])
	}
	if mysqlMap["port"] != 3307 {
		t.Errorf("expected mysql.port=3307 preserved, got %v", mysqlMap["port"])
	}
	if _, ok := parsed["qdrant"]; !ok {
		t.Errorf("expected new middleware section 'qdrant' to be added")
	}
	if !strings.Contains(string(mergedBytes), "keep my password") {
		t.Errorf("expected existing YAML comments to be preserved")
	}

	// Second run should be idempotent (Changed == false, no extra backup)
	res2, err := ReconfigDefaultConfig(ReconfigOptions{
		TargetPath: cfgPath,
		BackupDir:  bakDir,
	})
	if err != nil {
		t.Fatalf("second reconfig failed: %v", err)
	}
	if res2.Changed || res2.BackupPath != "" {
		t.Errorf("expected idempotent second run, got %+v", res2)
	}
}

func TestReconfigForceResetCreatesBackup(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "default.yaml")
	bakDir := filepath.Join(tmpDir, "bak")

	if err := os.WriteFile(cfgPath, []byte("mysql:\n  root_password: old\n"), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	res, err := ReconfigDefaultConfig(ReconfigOptions{
		TargetPath: cfgPath,
		BackupDir:  bakDir,
		ForceReset: true,
	})
	if err != nil {
		t.Fatalf("force reset failed: %v", err)
	}
	if res.BackupPath == "" {
		t.Fatalf("expected backup file before force reset")
	}
	bakBytes, err := os.ReadFile(res.BackupPath)
	if err != nil || !strings.Contains(string(bakBytes), "old") {
		t.Fatalf("expected backup to contain old config, got %q (%v)", string(bakBytes), err)
	}
}
