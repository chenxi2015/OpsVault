package tui

import (
	"strings"
	"testing"

	"OpsVault/internal/driver"

	tea "github.com/charmbracelet/bubbletea"
)

func TestDashboardTableRenderingAndNavigation(t *testing.T) {
	reg := []ServiceRef{
		{Name: "nginx"},
		{Name: "mysql"},
		{Name: "redis"},
		{Name: "postgres"},
	}
	d := NewDashboardModel(DefaultTheme(), reg)
	d.SetSize(100, 20)
	d.SetFocused(true)
	d.SetData(reg, []driver.ServiceStatus{
		{Name: "nginx", Status: "running", Version: "1.31.0", Ports: []string{"80", "443"}},
		{Name: "mysql", Status: "healthy", Version: "8.0", Ports: []string{"3306"}},
		{Name: "redis", Status: "stopped", Version: "7-alpine"},
		{Name: "postgres", Status: "not installed"},
	}, nil, nil)

	view := d.View()
	for _, want := range []string{"Service", "Status", "Version", "Ports", "nginx", "running", "healthy", "stopped", "not installed"} {
		if !strings.Contains(view, want) {
			t.Fatalf("dashboard view missing %q:\n%s", want, view)
		}
	}

	if d.Cursor() != 0 {
		t.Fatalf("initial cursor = %d, want 0", d.Cursor())
	}

	d.Update(tea.KeyMsg{Type: tea.KeyDown})
	if d.Cursor() != 1 {
		t.Fatalf("cursor after Down = %d, want 1", d.Cursor())
	}
	svc, ok := d.SelectedService()
	if !ok || svc.Name != "mysql" {
		t.Fatalf("SelectedService() = (%v, %v), want mysql", svc, ok)
	}
}
