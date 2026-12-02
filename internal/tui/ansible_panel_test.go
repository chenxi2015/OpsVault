package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"OpsVault/internal/driver/ansible"

	tea "github.com/charmbracelet/bubbletea"
)

func TestAnsibleConfigSaveAndLoadRoundTrip(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "ansible.yaml")

	original := &ansible.Config{
		BinPath:         "/usr/local/bin/ansible",
		PlaybookBinPath: "/usr/local/bin/ansible-playbook",
		TempDir:         "/tmp/ans_tmp",
		Groups: []ansible.GroupConfig{
			{
				Name: "db_servers",
				Hosts: []ansible.HostConfig{
					{
						IP:                "10.0.0.10",
						Port:              2222,
						User:              "ops",
						SSHPrivateKey:     "/root/.ssh/id_ed25519",
						PythonInterpreter: "/usr/bin/python3",
					},
				},
			},
		},
	}

	if err := ansible.SaveConfigToFile(cfgPath, original); err != nil {
		t.Fatalf("SaveConfigToFile failed: %v", err)
	}

	loaded, err := ansible.LoadConfigFromFile(cfgPath, nil)
	if err != nil {
		t.Fatalf("LoadConfigFromFile failed: %v", err)
	}

	if loaded.BinPath != original.BinPath || loaded.PlaybookBinPath != original.PlaybookBinPath || loaded.TempDir != original.TempDir {
		t.Fatalf("global fields mismatch: got %+v, want %+v", loaded, original)
	}
	if len(loaded.Groups) != 1 || loaded.Groups[0].Name != "db_servers" {
		t.Fatalf("groups mismatch: got %+v", loaded.Groups)
	}
	if len(loaded.Groups[0].Hosts) != 1 || loaded.Groups[0].Hosts[0].IP != "10.0.0.10" || loaded.Groups[0].Hosts[0].Port != 2222 {
		t.Fatalf("hosts mismatch: got %+v", loaded.Groups[0].Hosts)
	}
}

func TestRootModelAnsibleTabAddGroupAndHost(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "ansible.yaml")

	model := NewRootModel(StaticStatusProvider{})
	model.ansiblePanel.SetConfigPath(cfgPath)
	model.ansiblePanel.Reload(nil)

	// Press '6' to switch to Ansible tab
	updated, _ := (&model).Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("6")})
	root := updated.(*RootModel)
	if root.active != 5 {
		t.Fatalf("active tab = %d, want 5", root.active)
	}
	view := root.View()
	if !strings.Contains(view, "6:Ansible") || !strings.Contains(view, "ANSIBLE GLOBAL SETTINGS") {
		t.Fatalf("ansible view missing expected headers:\n%s", view)
	}

	// Add a group via 'a' in sidebar
	_, _ = root.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	if !root.modal.IsInput() || root.modal.State() != "ansible_group_add" {
		t.Fatalf("expected ansible_group_add modal, got active=%v state=%q", root.modal.IsActive(), root.modal.State())
	}
	for _, r := range "prod_web" {
		_, _ = root.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	_, _ = root.Update(tea.KeyMsg{Type: tea.KeyEnter})

	grp, grpIdx, ok := root.ansiblePanel.SelectedGroup()
	if !ok || grpIdx != 0 || grp.Name != "prod_web" {
		t.Fatalf("expected selected group prod_web, got ok=%v grp=%+v", ok, grp)
	}
	if root.focus != focusDetail {
		t.Fatalf("expected focusDetail after adding group, got %v", root.focus)
	}

	// Add a host via 'a' in detail pane
	_, _ = root.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	if root.modal.State() != "ansible_host_ip" {
		t.Fatalf("expected ansible_host_ip modal, got %q", root.modal.State())
	}
	submitModalText := func(text string, clearFirst bool) {
		if clearFirst {
			for i := 0; i < 20; i++ {
				_, _ = root.Update(tea.KeyMsg{Type: tea.KeyBackspace})
			}
		}
		for _, r := range text {
			_, _ = root.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		}
		_, _ = root.Update(tea.KeyMsg{Type: tea.KeyEnter})
	}

	submitModalText("192.168.10.50", false)
	submitModalText("2222", true)
	submitModalText("deploy", true)
	submitModalText("/root/.ssh/id_rsa", false)
	submitModalText("", false)
	submitModalText("/usr/bin/python3", false)

	host, _, ok := root.ansiblePanel.SelectedHost()
	if !ok {
		t.Fatal("expected added host to be selected")
	}
	if host.IP != "192.168.10.50" || host.Port != 2222 || host.User != "deploy" || host.SSHPrivateKey != "/root/.ssh/id_rsa" {
		t.Fatalf("unexpected host config: %+v", host)
	}

	// Save to disk via Save() and verify persistence
	if err := root.ansiblePanel.Save(); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	reloaded, err := ansible.LoadConfigFromFile(cfgPath, nil)
	if err != nil {
		t.Fatalf("LoadConfigFromFile failed: %v", err)
	}
	if len(reloaded.Groups) != 1 || len(reloaded.Groups[0].Hosts) != 1 || reloaded.Groups[0].Hosts[0].IP != "192.168.10.50" {
		t.Fatalf("persisted config mismatch: %+v", reloaded)
	}
}

func TestAnsibleModelDeleteAndGlobalEdit(t *testing.T) {
	model := NewAnsibleModel(DefaultTheme(), nil)
	model.SetConfigPath(filepath.Join(t.TempDir(), "ansible.yaml"))
	model.Reload(nil)
	model.SetGlobalField("bin_path", "/opt/ansible/bin/ansible")
	if k, v, ok := model.SelectedGlobalKey(); !ok || k != "bin_path" || v != "/opt/ansible/bin/ansible" {
		t.Fatalf("unexpected global key/val: ok=%v k=%q v=%q", ok, k, v)
	}
	if !model.IsDirty() {
		t.Fatal("expected model to be dirty after SetGlobalField")
	}

	if !model.AddGroup("g1") || model.AddGroup("g1") {
		t.Fatal("expected AddGroup to succeed once and reject duplicate")
	}
	model.UpsertHost(0, -1, ansible.HostConfig{IP: "10.0.0.1"})
	if !model.DeleteSelectedHost() {
		t.Fatal("expected DeleteSelectedHost to succeed")
	}
	if len(model.Config().Groups[0].Hosts) != 0 {
		t.Fatalf("expected 0 hosts after delete, got %d", len(model.Config().Groups[0].Hosts))
	}
	if !model.DeleteSelectedGroup() {
		t.Fatal("expected DeleteSelectedGroup to succeed")
	}
	if len(model.Config().Groups) != 0 {
		t.Fatalf("expected 0 groups after delete, got %d", len(model.Config().Groups))
	}
}
