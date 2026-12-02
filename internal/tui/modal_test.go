package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestModalUTF8InputAndBackspace(t *testing.T) {
	m := NewModalModel(DefaultTheme())
	m.SetSize(80, 24)
	m.OpenInput("test", "输入名称:", "", "example.com")

	// Type multibyte Chinese characters
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("测试域名")})
	if got := m.Value(); got != "测试域名" {
		t.Fatalf("after input got %q, want %q", got, "测试域名")
	}

	// Backspace should delete one full rune, not corrupt UTF-8 bytes
	m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	if got := m.Value(); got != "测试域" {
		t.Fatalf("after backspace got %q, want %q", got, "测试域")
	}

	// Submit with Enter
	res, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if res.Action != modalActionSubmitted || res.Value != "测试域" || res.State != "test" {
		t.Fatalf("unexpected submit result: %+v", res)
	}
	if m.IsActive() {
		t.Fatal("expected modal to close after submit")
	}
}

func TestModalCancelAndConfirm(t *testing.T) {
	m := NewModalModel(DefaultTheme())
	m.SetSize(80, 24)

	// Input cancel with Esc
	m.OpenInput("test", "Prompt", "initial", "")
	res, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if res.Action != modalActionCancelled || m.IsActive() {
		t.Fatalf("expected input modal to cancel, got %+v active=%v", res, m.IsActive())
	}

	// Confirm modal y/enter
	called := false
	m.OpenConfirm("DANGER: Delete?", func() tea.Cmd {
		called = true
		return nil
	})
	view := m.View()
	if !strings.Contains(view, "DANGER: Delete?") {
		t.Fatalf("confirm view missing prompt: %q", view)
	}
	res, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	if res.Action != modalActionConfirmed || !called || m.IsActive() {
		t.Fatalf("expected confirm to trigger callback and close, got %+v called=%v", res, called)
	}

	// Confirm modal n/esc
	called = false
	m.OpenConfirm("DANGER: Delete?", func() tea.Cmd {
		called = true
		return nil
	})
	res, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	if res.Action != modalActionCancelled || called || m.IsActive() {
		t.Fatalf("expected cancel not to trigger callback, got %+v called=%v", res, called)
	}
}
