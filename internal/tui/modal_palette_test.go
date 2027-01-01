package tui

import (
	"strings"
	"testing"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestPaletteTabNavigation(t *testing.T) {
	svc := newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")})
	m := NewModel(svc)
	m.width = 100
	m.height = 24
	m.urlActive = false
	m.quickURLInput.Blur()

	m, _ = sendKey(m, "ctrl+k")
	if m.modal != modalPalette {
		t.Fatalf("expected ctrl+k to open palette modal")
	}
	m, _ = sendKey(m, "tab")
	if m.palette.cursor != 1 {
		t.Fatalf("expected tab to move palette cursor to 1, got %d", m.palette.cursor)
	}
	m, _ = sendKey(m, "shift+tab")
	if m.palette.cursor != 0 {
		t.Fatalf("expected shift+tab to move palette cursor back to 0, got %d", m.palette.cursor)
	}
	m, _ = sendKey(m, "ctrl+k")
	if m.modal != modalNone {
		t.Fatalf("expected ctrl+k to close palette modal, got %v", m.modal)
	}
}

func TestModernizedShortcutInvariants(t *testing.T) {
	snap := app.Snapshot{
		Config: core.DefaultConfig("/dl"),
		Downloads: []core.Download{
			{ID: "dl-active", Title: "Active", Status: core.StatusActive},
			{ID: "dl-done", Title: "Done", Status: core.StatusCompleted},
		},
	}
	svc := newFakeService(snap)
	m := NewModel(svc)
	m.width = 120
	m.height = 30
	m.urlActive = false
	m.quickURLInput.Blur()
	m.snap = snap

	for _, legacy := range []string{"a", "u", "v", "m", ":", "s", "x", "X", "]"} {
		next, _ := sendKey(m, legacy)
		if next.modal != modalNone || next.urlActive || next.searchActive || next.inspectorOpen {
			t.Fatalf("expected legacy key %q to be a no-op, got modal=%v url=%v search=%v insp=%v",
				legacy, next.modal, next.urlActive, next.searchActive, next.inspectorOpen)
		}
	}

	m, _ = sendKey(m, "ctrl+l")
	if !m.urlActive {
		t.Fatalf("expected ctrl+l to focus quick URL bar")
	}
	m, _ = sendKey(m, "ctrl+k")
	if m.modal != modalPalette || m.urlActive {
		t.Fatalf("expected ctrl+k from quick URL bar to open palette")
	}
	m, _ = sendKey(m, "esc")
	m, _ = sendKey(m, "/")
	if !m.searchActive {
		t.Fatalf("expected / to focus search")
	}
	m, _ = sendKey(m, "ctrl+k")
	if m.modal != modalPalette || m.searchActive {
		t.Fatalf("expected ctrl+k from search to open palette")
	}
	m, _ = sendKey(m, "esc")

	m, _ = sendKey(m, "D")
	if m.modal != modalClear {
		t.Fatalf("expected D to open clear modal, got %v", m.modal)
	}
	m, _ = sendKey(m, "esc")

	help := strings.Join(m.helpModalBodyLines(100), "\n")
	for _, b := range tuiKeyBindings {
		if !strings.Contains(help, b.display) {
			t.Fatalf("expected help modal to contain registry binding %q", b.display)
		}
	}
}
