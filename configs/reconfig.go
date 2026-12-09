package configs

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// ReconfigOptions configures how default.yaml is reconciled against the embedded template.
type ReconfigOptions struct {
	TargetPath string
	BackupDir  string
	DryRun     bool
	ForceReset bool
}

// ConfigDiffItem represents a missing configuration key and its template default value.
type ConfigDiffItem struct {
	Key          string
	DefaultValue string
}

// ReconfigResult summarizes the outcome of reconciling default.yaml.
type ReconfigResult struct {
	TargetPath     string
	BackupPath     string
	AddedKeys      []string
	AddedDiffs     []ConfigDiffItem
	PreservedCount int
	Created        bool
	Changed        bool
}

// ReconfigDefaultConfig merges missing keys from DefaultConfigTemplate into TargetPath
// while preserving all existing user values (such as passwords, ports, and custom settings).
// When changes are written to an existing file, a timestamped backup is created first.
func ReconfigDefaultConfig(opts ReconfigOptions) (*ReconfigResult, error) {
	if strings.TrimSpace(opts.TargetPath) == "" {
		return nil, fmt.Errorf("target config path is required")
	}

	res := &ReconfigResult{
		TargetPath: opts.TargetPath,
	}

	existingData, err := os.ReadFile(opts.TargetPath)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("read config %s: %w", opts.TargetPath, err)
		}
		res.Created = true
		res.Changed = true
		res.AddedDiffs = collectTemplateLeafDiffs(DefaultConfigTemplate)
		res.AddedKeys = diffKeys(res.AddedDiffs)
		if opts.DryRun {
			return res, nil
		}
		if err := os.MkdirAll(filepath.Dir(opts.TargetPath), 0o755); err != nil {
			return nil, fmt.Errorf("create config directory: %w", err)
		}
		if err := os.WriteFile(opts.TargetPath, DefaultConfigTemplate, 0o644); err != nil {
			return nil, fmt.Errorf("write config %s: %w", opts.TargetPath, err)
		}
		return res, nil
	}

	if opts.ForceReset {
		res.Changed = true
		res.AddedDiffs = collectTemplateLeafDiffs(DefaultConfigTemplate)
		res.AddedKeys = diffKeys(res.AddedDiffs)
		if opts.DryRun {
			return res, nil
		}
		bakPath, err := backupConfigFile(opts.TargetPath, opts.BackupDir, existingData)
		if err != nil {
			return nil, err
		}
		res.BackupPath = bakPath
		if err := os.WriteFile(opts.TargetPath, DefaultConfigTemplate, 0o644); err != nil {
			return nil, fmt.Errorf("reset config %s: %w", opts.TargetPath, err)
		}
		return res, nil
	}

	mergedBytes, addedDiffs, preserved, err := mergeYAMLWithTemplate(existingData, DefaultConfigTemplate)
	if err != nil {
		return nil, err
	}
	res.AddedDiffs = addedDiffs
	res.AddedKeys = diffKeys(addedDiffs)
	res.PreservedCount = preserved
	res.Changed = len(addedDiffs) > 0

	if !res.Changed || opts.DryRun {
		return res, nil
	}

	bakPath, err := backupConfigFile(opts.TargetPath, opts.BackupDir, existingData)
	if err != nil {
		return nil, err
	}
	res.BackupPath = bakPath

	if err := os.WriteFile(opts.TargetPath, mergedBytes, 0o644); err != nil {
		return nil, fmt.Errorf("write merged config %s: %w", opts.TargetPath, err)
	}
	return res, nil
}

func backupConfigFile(targetPath, backupDir string, data []byte) (string, error) {
	if strings.TrimSpace(backupDir) == "" {
		backupDir = filepath.Dir(targetPath)
	}
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		return "", fmt.Errorf("create backup directory %s: %w", backupDir, err)
	}
	stamp := time.Now().Format("20060102-150405")
	base := filepath.Base(targetPath)
	backupPath := filepath.Join(backupDir, fmt.Sprintf("%s.bak.%s", base, stamp))
	if _, err := os.Stat(backupPath); err == nil {
		backupPath = filepath.Join(backupDir, fmt.Sprintf("%s.bak.%s.%d", base, stamp, time.Now().UnixNano()%10000))
	}
	if err := os.WriteFile(backupPath, data, 0o600); err != nil {
		return "", fmt.Errorf("write config backup %s: %w", backupPath, err)
	}
	return backupPath, nil
}

func mergeYAMLWithTemplate(existingData, templateData []byte) ([]byte, []ConfigDiffItem, int, error) {
	var tmplDoc yaml.Node
	if err := yaml.Unmarshal(templateData, &tmplDoc); err != nil {
		return nil, nil, 0, fmt.Errorf("parse embedded template yaml: %w", err)
	}

	if len(bytes.TrimSpace(existingData)) == 0 {
		return templateData, collectLeafDiffsFromNode(unwrapDoc(&tmplDoc), ""), 0, nil
	}

	var existDoc yaml.Node
	if err := yaml.Unmarshal(existingData, &existDoc); err != nil {
		return nil, nil, 0, fmt.Errorf("parse existing yaml: %w", err)
	}

	existRoot := unwrapDoc(&existDoc)
	tmplRoot := unwrapDoc(&tmplDoc)
	if existRoot == nil || existRoot.Kind != yaml.MappingNode {
		return nil, nil, 0, fmt.Errorf("existing yaml root must be a mapping")
	}
	if tmplRoot == nil || tmplRoot.Kind != yaml.MappingNode {
		return nil, nil, 0, fmt.Errorf("template yaml root must be a mapping")
	}

	var added []ConfigDiffItem
	var preserved int
	mergeMappingNodes(existRoot, tmplRoot, "", &added, &preserved)

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&existDoc); err != nil {
		return nil, nil, 0, fmt.Errorf("encode merged yaml: %w", err)
	}
	if err := enc.Close(); err != nil {
		return nil, nil, 0, fmt.Errorf("close yaml encoder: %w", err)
	}
	return buf.Bytes(), added, preserved, nil
}

func unwrapDoc(doc *yaml.Node) *yaml.Node {
	if doc == nil {
		return nil
	}
	if doc.Kind == yaml.DocumentNode && len(doc.Content) > 0 {
		return doc.Content[0]
	}
	return doc
}

func mergeMappingNodes(dst, src *yaml.Node, prefix string, added *[]ConfigDiffItem, preserved *int) {
	existingIndex := make(map[string]*yaml.Node, len(dst.Content)/2)
	for i := 0; i+1 < len(dst.Content); i += 2 {
		existingIndex[dst.Content[i].Value] = dst.Content[i+1]
	}

	for i := 0; i+1 < len(src.Content); i += 2 {
		srcKey := src.Content[i]
		srcVal := src.Content[i+1]
		fullKey := srcKey.Value
		if prefix != "" {
			fullKey = prefix + "." + srcKey.Value
		}

		dstVal, exists := existingIndex[srcKey.Value]
		if !exists {
			dst.Content = append(dst.Content, srcKey, srcVal)
			*added = append(*added, collectLeafDiffsFromNode(srcVal, fullKey)...)
			continue
		}

		if dstVal.Kind == yaml.MappingNode && srcVal.Kind == yaml.MappingNode {
			mergeMappingNodes(dstVal, srcVal, fullKey, added, preserved)
			continue
		}
		*preserved++
	}
}

func collectTemplateLeafDiffs(templateData []byte) []ConfigDiffItem {
	var doc yaml.Node
	if err := yaml.Unmarshal(templateData, &doc); err != nil {
		return nil
	}
	return collectLeafDiffsFromNode(unwrapDoc(&doc), "")
}

func collectLeafDiffsFromNode(node *yaml.Node, prefix string) []ConfigDiffItem {
	if node == nil {
		return nil
	}
	if node.Kind != yaml.MappingNode || len(node.Content) == 0 {
		if prefix == "" {
			return nil
		}
		return []ConfigDiffItem{{
			Key:          prefix,
			DefaultValue: formatYAMLNodeValue(node),
		}}
	}
	var diffs []ConfigDiffItem
	for i := 0; i+1 < len(node.Content); i += 2 {
		k := node.Content[i].Value
		v := node.Content[i+1]
		full := k
		if prefix != "" {
			full = prefix + "." + k
		}
		diffs = append(diffs, collectLeafDiffsFromNode(v, full)...)
	}
	return diffs
}

func diffKeys(diffs []ConfigDiffItem) []string {
	keys := make([]string, len(diffs))
	for i, d := range diffs {
		keys[i] = d.Key
	}
	return keys
}

func formatYAMLNodeValue(node *yaml.Node) string {
	if node == nil {
		return ""
	}
	if node.Kind == yaml.AliasNode && node.Alias != nil {
		node = node.Alias
	}
	switch node.Kind {
	case yaml.ScalarNode:
		if node.Tag == "!!str" && node.Value == "" {
			return `""`
		}
		return node.Value
	case yaml.SequenceNode:
		if len(node.Content) == 0 {
			return "[]"
		}
		parts := make([]string, 0, len(node.Content))
		for _, item := range node.Content {
			if item.Kind == yaml.ScalarNode {
				parts = append(parts, item.Value)
			} else {
				parts = append(parts, "{...}")
			}
		}
		joined := "[" + strings.Join(parts, ", ") + "]"
		if len(joined) > 60 {
			return fmt.Sprintf("[%s, ... (%d items)]", parts[0], len(parts))
		}
		return joined
	case yaml.MappingNode:
		return "{}"
	default:
		return ""
	}
}
