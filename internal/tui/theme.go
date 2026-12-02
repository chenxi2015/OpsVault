package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Theme holds adaptive semantic colors and prebuilt styles for the TUI.
type Theme struct {
	Primary lipgloss.AdaptiveColor
	Success lipgloss.AdaptiveColor
	Warning lipgloss.AdaptiveColor
	Danger  lipgloss.AdaptiveColor
	Muted   lipgloss.AdaptiveColor
	Surface lipgloss.AdaptiveColor
	Text    lipgloss.AdaptiveColor

	Header             lipgloss.Style
	TabActive          lipgloss.Style
	TabInactive        lipgloss.Style
	PanelTitle         lipgloss.Style
	Divider            lipgloss.Style
	SelectedRow        lipgloss.Style
	ActiveRow          lipgloss.Style
	FocusedBorder      lipgloss.Style
	UnfocusedBorder    lipgloss.Style
	ModalInputBorder   lipgloss.Style
	ModalConfirmBorder lipgloss.Style
	StatusSuccess      lipgloss.Style
	StatusWarning      lipgloss.Style
	StatusMuted        lipgloss.Style
	StatusDanger       lipgloss.Style
	HintKey            lipgloss.Style
	HintDesc           lipgloss.Style
	MutedText          lipgloss.Style
	ErrorText          lipgloss.Style
}

// DefaultTheme builds the default light/dark adaptive theme.
func DefaultTheme() Theme {
	primary := lipgloss.AdaptiveColor{Light: "#005CC5", Dark: "#38BDF8"}
	success := lipgloss.AdaptiveColor{Light: "#16A34A", Dark: "#4ADE80"}
	warning := lipgloss.AdaptiveColor{Light: "#D97706", Dark: "#FBBF24"}
	danger := lipgloss.AdaptiveColor{Light: "#DC2626", Dark: "#F87171"}
	muted := lipgloss.AdaptiveColor{Light: "#6B7280", Dark: "#9CA3AF"}
	surface := lipgloss.AdaptiveColor{Light: "#F3F4F6", Dark: "#1F2937"}
	text := lipgloss.AdaptiveColor{Light: "#111827", Dark: "#F9FAFB"}
	selectedFg := lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#0F172A"}

	return Theme{
		Primary: primary,
		Success: success,
		Warning: warning,
		Danger:  danger,
		Muted:   muted,
		Surface: surface,
		Text:    text,

		Header: lipgloss.NewStyle().
			Bold(true).
			Foreground(primary).
			Background(surface).
			Padding(0, 2),

		TabActive: lipgloss.NewStyle().
			Bold(true).
			Foreground(success).
			Background(surface).
			Padding(0, 2),

		TabInactive: lipgloss.NewStyle().
			Foreground(muted).
			Padding(0, 2),

		PanelTitle: lipgloss.NewStyle().
			Bold(true).
			Foreground(primary),

		Divider: lipgloss.NewStyle().
			Foreground(muted),

		SelectedRow: lipgloss.NewStyle().
			Bold(true).
			Foreground(selectedFg).
			Background(success),

		ActiveRow: lipgloss.NewStyle().
			Bold(true).
			Foreground(primary),

		FocusedBorder: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(primary).
			Padding(1, 2),

		UnfocusedBorder: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(muted).
			Padding(1, 2),

		ModalInputBorder: lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(warning).
			Padding(1, 2),

		ModalConfirmBorder: lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(danger).
			Bold(true).
			Padding(1, 2),

		StatusSuccess: lipgloss.NewStyle().
			Bold(true).
			Foreground(success),

		StatusWarning: lipgloss.NewStyle().
			Foreground(warning),

		StatusMuted: lipgloss.NewStyle().
			Foreground(muted),

		StatusDanger: lipgloss.NewStyle().
			Bold(true).
			Foreground(danger),

		HintKey: lipgloss.NewStyle().
			Bold(true).
			Foreground(success),

		HintDesc: lipgloss.NewStyle().
			Foreground(muted),

		MutedText: lipgloss.NewStyle().
			Foreground(muted),

		ErrorText: lipgloss.NewStyle().
			Bold(true).
			Foreground(danger),
	}
}

// RenderStatusBadge formats a service or diagnostic status with semantic styling.
func (t Theme) RenderStatusBadge(status string) string {
	normalized := strings.ToLower(strings.TrimSpace(status))
	switch normalized {
	case "running", "healthy", "ok", "up", "https enabled":
		return t.StatusSuccess.Render("● " + status)
	case "not installed", "uninstalled", "starting", "warn", "warning":
		return t.StatusWarning.Render("▲ " + status)
	case "stopped", "exited", "down", "http only":
		return t.StatusMuted.Render("○ " + status)
	default:
		return t.StatusDanger.Render("✕ " + status)
	}
}

// RenderStatusBadge formats a status using the default adaptive theme.
func RenderStatusBadge(status string) string {
	return DefaultTheme().RenderStatusBadge(status)
}

func clampInt(v, minV, maxV int) int {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}

// splitPaneWidths computes responsive sidebar and detail widths for two-column panels.
func splitPaneWidths(totalWidth int) (sidebarW, detailW int) {
	if totalWidth <= 0 {
		totalWidth = 100
	}
	sidebarW = clampInt(totalWidth*28/100, 24, 34)
	detailW = totalWidth - sidebarW - 6
	if detailW < 24 {
		detailW = 24
	}
	return sidebarW, detailW
}
