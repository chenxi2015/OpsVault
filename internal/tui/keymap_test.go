package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

func TestKeyMapBindingsAndHelp(t *testing.T) {
	km := DefaultKeyMap()

	// Verify KeyMap satisfies help.KeyMap
	var _ help.KeyMap = km

	if len(km.ShortHelp()) == 0 {
		t.Fatal("ShortHelp should not be empty")
	}
	if len(km.FullHelp()) == 0 {
		t.Fatal("FullHelp should not be empty")
	}

	// Verify 1-5 tab jump matching
	for i, r := range []rune{'1', '2', '3', '4', '5'} {
		idx, ok := km.MatchTabJump(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		if !ok || idx != i {
			t.Errorf("MatchTabJump(%q) = (%d, %v), want (%d, true)", r, idx, ok, i)
		}
	}

	// Verify ? help toggle matching
	if !key.Matches(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}}, km.Help) {
		t.Error("expected '?' to match Help binding")
	}

	// Verify help rendering in short and full modes
	h := NewHelpModel(DefaultTheme())
	h.Width = 100
	shortView := h.View(km)
	if !strings.Contains(shortView, "toggle help") {
		t.Errorf("short help view missing toggle help: %q", shortView)
	}

	h.ShowAll = true
	fullView := h.View(km)
	if !strings.Contains(fullView, "restart/run") {
		t.Errorf("full help view missing restart/run: %q", fullView)
	}
}
