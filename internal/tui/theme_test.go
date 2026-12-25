package tui

import (
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

func TestPaletteFor(t *testing.T) {
	themes := core.ThemeNames()
	seen := make(map[Palette]string, len(themes))

	for _, name := range themes {
		t.Run(name, func(t *testing.T) {
			p := paletteFor(name)
			fields := map[string]lipgloss.TerminalColor{
				"primary":   p.Primary,
				"secondary": p.Secondary,
				"success":   p.Success,
				"warning":   p.Warning,
				"danger":    p.Danger,
				"text":      p.Text,
				"muted":     p.Muted,
				"border":    p.Border,
				"elevated":  p.Elevated,
				"pillBg":    p.PillBg,
				"pillFg":    p.PillFg,
				"amber":     p.Amber,
				"blue":      p.Blue,
			}
			for field, color := range fields {
				if color == nil {
					t.Errorf("theme %s missing %s color", name, field)
				}
			}
			if other, ok := seen[p]; ok {
				t.Errorf("theme %s has identical palette to %s", name, other)
			}
			seen[p] = name
		})
	}

	if got := paletteFor("unknown-theme"); got != paletteFor("auto") {
		t.Fatal("unknown theme should fall back to auto palette")
	}
	if got := paletteFor(""); got != paletteFor("auto") {
		t.Fatal("empty theme should fall back to auto palette")
	}
}

func TestSpinnerFrames(t *testing.T) {
	if len(spinnerFrames) < 2 {
		t.Fatalf("expected multiple spinner frames, got %d", len(spinnerFrames))
	}
	seen := make(map[string]struct{}, len(spinnerFrames))
	for _, frame := range spinnerFrames {
		if frame == "" {
			t.Fatal("spinner frame must not be empty")
		}
		if _, ok := seen[frame]; ok {
			t.Fatalf("duplicate spinner frame %q", frame)
		}
		seen[frame] = struct{}{}
	}
}
