package tui

import (
	"strings"
	"testing"
)

func TestThemeAdaptiveTokensAndBadges(t *testing.T) {
	theme := DefaultTheme()

	tokens := []struct {
		name  string
		light string
		dark  string
	}{
		{"Primary", theme.Primary.Light, theme.Primary.Dark},
		{"Success", theme.Success.Light, theme.Success.Dark},
		{"Warning", theme.Warning.Light, theme.Warning.Dark},
		{"Danger", theme.Danger.Light, theme.Danger.Dark},
		{"Muted", theme.Muted.Light, theme.Muted.Dark},
		{"Surface", theme.Surface.Light, theme.Surface.Dark},
	}

	for _, tok := range tokens {
		if tok.light == "" || tok.dark == "" {
			t.Fatalf("token %s must define both light and dark colors, got light=%q dark=%q", tok.name, tok.light, tok.dark)
		}
	}

	cases := []struct {
		status     string
		wantPrefix string
	}{
		{"running", "● running"},
		{"healthy", "● healthy"},
		{"not installed", "▲ not installed"},
		{"stopped", "○ stopped"},
		{"exited", "○ exited"},
		{"error", "✕ error"},
		{"unknown", "✕ unknown"},
	}

	for _, tc := range cases {
		got := RenderStatusBadge(tc.status)
		if !strings.Contains(got, tc.wantPrefix) {
			t.Errorf("RenderStatusBadge(%q) = %q, want substring %q", tc.status, got, tc.wantPrefix)
		}
	}
}
