package tui

import (
	"fmt"
	"strings"
	"testing"

	"OpsVault/internal/system"

	tea "github.com/charmbracelet/bubbletea"
)

func TestDoctorPanelLoadingAndResults(t *testing.T) {
	d := NewDoctorModel(DefaultTheme())
	d.SetSize(90, 22)

	// Initial empty state
	if view := d.View(); !strings.Contains(view, "[r]") {
		t.Fatalf("empty doctor view missing [r] hint: %q", view)
	}

	// Loading state with spinner
	cmd := d.Start()
	if cmd == nil || !d.IsRunning() {
		t.Fatal("expected Start() to return spinner tick cmd and mark running")
	}
	loadingView := d.View()
	if !strings.Contains(loadingView, "正在收集运行环境信息") {
		t.Fatalf("loading view missing loading text: %q", loadingView)
	}

	// Results state
	d.SetResults([]system.DiagnosticItem{
		{Name: "Docker Daemon", Status: system.StatusOk, Message: "Docker 28.5 running"},
		{Name: "Port 80", Status: system.StatusWarn, Message: "Port in use", Suggestion: "Check nginx"},
		{Name: "Systemd", Status: system.StatusFail, Message: "Not available"},
	})
	if d.IsRunning() {
		t.Fatal("expected IsRunning() to be false after SetResults")
	}
	resultView := d.View()
	for _, want := range []string{"Docker Daemon", "✔ PASS", "▲ WARN", "✕ FAIL", "Suggestion: Check nginx", "1 通过", "1 警告", "1 失败"} {
		if !strings.Contains(resultView, want) {
			t.Fatalf("result view missing %q:\n%s", want, resultView)
		}
	}
}

func TestDoctorPanelSplitLayoutAndPortFilter(t *testing.T) {
	d := NewDoctorModel(DefaultTheme())
	d.SetSize(112, 20)

	d.SetResults([]system.DiagnosticItem{
		{Name: "Docker Daemon", Status: system.StatusOk, Message: "Docker running"},
		{
			Name:    "关键运维端口占用",
			Status:  system.StatusFail,
			Message: "2 个关键端口中有 1 个被占用: 80(Nginx HTTP)",
			Ports: []system.PortCheckDetail{
				{Service: "Nginx HTTP", Port: 80, ConfigKey: "nginx", InUse: true, PID: 1234, Process: "nginx"},
				{Service: "MySQL 数据库", Port: 3306, ConfigKey: "mysql.port", InUse: false},
			},
		},
	})

	view := d.View()
	if lineCount := len(strings.Split(view, "\n")); lineCount > 20 {
		t.Fatalf("split Doctor View() lineCount = %d, want <= 20", lineCount)
	}
	for _, want := range []string{"环境检查项", "关键运维端口", "Nginx HTTP", "MySQL 数据库", "1234/nginx"} {
		if !strings.Contains(view, want) {
			t.Fatalf("split view missing %q:\n%s", want, view)
		}
	}

	d.ToggleOccupiedOnly()
	filteredView := d.View()
	if !strings.Contains(filteredView, "Nginx HTTP") {
		t.Fatalf("filtered view should still contain occupied port Nginx HTTP:\n%s", filteredView)
	}
	if strings.Contains(filteredView, "MySQL 数据库") {
		t.Fatalf("filtered view should hide unused port MySQL 数据库:\n%s", filteredView)
	}
}

func TestDoctorPanelBoundedHeightAndScroll(t *testing.T) {
	d := NewDoctorModel(DefaultTheme())
	d.SetSize(100, 14)

	var longTable []string
	for i := 1; i <= 30; i++ {
		longTable = append(longTable, fmt.Sprintf("| Service %02d | %d | unused |", i, 8000+i))
	}
	d.SetResults([]system.DiagnosticItem{
		{Name: "Ports", Status: system.StatusOk, Message: "Ports:\n" + strings.Join(longTable, "\n")},
	})

	view := d.View()
	lineCount := len(strings.Split(view, "\n"))
	if lineCount > 14 {
		t.Fatalf("Doctor View() lineCount = %d, want <= 14 so header/tabs stay visible", lineCount)
	}

	if d.YOffset() != 0 {
		t.Fatalf("initial YOffset = %d, want 0", d.YOffset())
	}
	d.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	if d.YOffset() == 0 {
		t.Fatal("expected Doctor viewport to scroll down on PgDown")
	}
}
