package tui

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

// KeyMap defines all global and panel keybindings for the OpsVault TUI.
type KeyMap struct {
	Up      key.Binding
	Down    key.Binding
	PrevTab key.Binding
	NextTab key.Binding
	Tab1    key.Binding
	Tab2    key.Binding
	Tab3    key.Binding
	Tab4    key.Binding
	Tab5    key.Binding
	Tab6    key.Binding
	Focus   key.Binding
	Enter   key.Binding
	Back    key.Binding
	Help    key.Binding
	Quit    key.Binding
	Drawer  key.Binding

	Start     key.Binding
	Stop      key.Binding
	Restart   key.Binding
	Reload    key.Binding
	Upgrade   key.Binding
	Install   key.Binding
	Logs      key.Binding
	Uninstall key.Binding
	Add       key.Binding
}

// DefaultKeyMap returns the standard OpsVault keymap.
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Up: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "up"),
		),
		Down: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "down"),
		),
		PrevTab: key.NewBinding(
			key.WithKeys("left"),
			key.WithHelp("←", "prev tab"),
		),
		NextTab: key.NewBinding(
			key.WithKeys("right"),
			key.WithHelp("→", "next tab"),
		),
		Tab1: key.NewBinding(
			key.WithKeys("1"),
			key.WithHelp("1-6", "jump tab"),
		),
		Tab2: key.NewBinding(
			key.WithKeys("2"),
			key.WithHelp("2", "nginx"),
		),
		Tab3: key.NewBinding(
			key.WithKeys("3"),
			key.WithHelp("3", "docker"),
		),
		Tab4: key.NewBinding(
			key.WithKeys("4"),
			key.WithHelp("4", "doctor"),
		),
		Tab5: key.NewBinding(
			key.WithKeys("5"),
			key.WithHelp("5", "config"),
		),
		Tab6: key.NewBinding(
			key.WithKeys("6"),
			key.WithHelp("6", "ansible"),
		),
		Focus: key.NewBinding(
			key.WithKeys("tab"),
			key.WithHelp("tab", "switch focus"),
		),
		Enter: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "select"),
		),
		Back: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "back/close"),
		),
		Help: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "toggle help"),
		),
		Quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c"),
			key.WithHelp("q", "quit"),
		),
		Drawer: key.NewBinding(
			key.WithKeys("t"),
			key.WithHelp("t", "drawer"),
		),
		Start: key.NewBinding(
			key.WithKeys("s"),
			key.WithHelp("s", "start/save"),
		),
		Stop: key.NewBinding(
			key.WithKeys("x"),
			key.WithHelp("x", "stop"),
		),
		Restart: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "restart/run"),
		),
		Reload: key.NewBinding(
			key.WithKeys("c"),
			key.WithHelp("c", "reload"),
		),
		Upgrade: key.NewBinding(
			key.WithKeys("u"),
			key.WithHelp("u", "upgrade"),
		),
		Install: key.NewBinding(
			key.WithKeys("i"),
			key.WithHelp("i", "install"),
		),
		Logs: key.NewBinding(
			key.WithKeys("l"),
			key.WithHelp("l", "logs"),
		),
		Uninstall: key.NewBinding(
			key.WithKeys("d"),
			key.WithHelp("d", "uninstall/del"),
		),
		Add: key.NewBinding(
			key.WithKeys("a"),
			key.WithHelp("a", "add"),
		),
	}
}

// ShortHelp returns bindings shown in single-line summary help mode.
func (k KeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Tab1, k.PrevTab, k.NextTab, k.Focus, k.Help, k.Quit}
}

// FullHelp returns bindings grouped in columns for expanded help mode.
func (k KeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down, k.PrevTab, k.NextTab, k.Tab1},
		{k.Focus, k.Enter, k.Back, k.Drawer},
		{k.Start, k.Stop, k.Restart, k.Reload, k.Logs},
		{k.Install, k.Upgrade, k.Uninstall, k.Add},
		{k.Help, k.Quit},
	}
}

// MatchTabJump checks whether msg is a 1-6 tab jump shortcut and returns the 0-based tab index.
func (k KeyMap) MatchTabJump(msg tea.KeyMsg) (int, bool) {
	switch {
	case key.Matches(msg, k.Tab1):
		return 0, true
	case key.Matches(msg, k.Tab2):
		return 1, true
	case key.Matches(msg, k.Tab3):
		return 2, true
	case key.Matches(msg, k.Tab4):
		return 3, true
	case key.Matches(msg, k.Tab5):
		return 4, true
	case key.Matches(msg, k.Tab6):
		return 5, true
	default:
		return -1, false
	}
}

// NewHelpModel creates a help.Model styled with the given Theme.
func NewHelpModel(theme Theme) help.Model {
	h := help.New()
	h.Styles.ShortKey = theme.HintKey
	h.Styles.ShortDesc = theme.HintDesc
	h.Styles.ShortSeparator = theme.MutedText
	h.Styles.FullKey = theme.HintKey
	h.Styles.FullDesc = theme.HintDesc
	h.Styles.FullSeparator = theme.MutedText
	return h
}
