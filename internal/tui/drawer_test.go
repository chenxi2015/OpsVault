package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestDrawerBoundedBufferAndScrolling(t *testing.T) {
	d := NewDrawerModel(DefaultTheme())
	d.SetSize(80, 10)
	d.SetMode(drawerTasks)
	d.SetFocused(true)

	// Append 550 lines; buffer should be capped at 500
	for i := 1; i <= 550; i++ {
		d.AppendLine(fmt.Sprintf("log line %03d", i))
	}

	if d.LineCount() != maxDrawerLines {
		t.Fatalf("LineCount() = %d, want %d", d.LineCount(), maxDrawerLines)
	}
	content := d.Content()
	if strings.Contains(content, "log line 001\n") {
		t.Fatal("expected oldest line 001 to be evicted")
	}
	if !strings.Contains(content, "log line 550") {
		t.Fatal("expected newest line 550 to be retained")
	}

	// Auto-scroll should place viewport at bottom
	bottomOffset := d.YOffset()
	if bottomOffset == 0 {
		t.Fatal("expected viewport to auto-scroll to bottom")
	}

	// Scroll up with PgUp when focused
	d.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	if d.YOffset() >= bottomOffset {
		t.Fatalf("expected YOffset to decrease on PgUp, got %d (was %d)", d.YOffset(), bottomOffset)
	}

	// Appending a new line should auto-scroll back to bottom
	d.AppendLine("log line 551")
	if d.YOffset() < bottomOffset {
		t.Fatalf("expected auto-scroll to bottom on new line, got %d (previous bottom %d)", d.YOffset(), bottomOffset)
	}
}
