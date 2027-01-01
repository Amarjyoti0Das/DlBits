package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestDraculaAndRosepineThemesAndCyclePersistence(t *testing.T) {
	cfg := core.DefaultConfig("/dl")
	svc := newFakeService(app.Snapshot{
		Config: cfg,
		Downloads: []core.Download{
			{ID: "dl-1", Title: "Sample", Status: core.StatusActive, Progress: 40},
		},
	})
	m := NewModel(svc)
	m.width = 120
	m.height = 30
	m.urlActive = false
	m.quickURLInput.Blur()

	for _, name := range []string{"dracula", "rosepine"} {
		m.applyTheme(name)
		if m.themeName != name {
			t.Fatalf("expected theme %q, got %q", name, m.themeName)
		}
		if out := sgrEscapeRe.ReplaceAllString(m.View(), ""); !strings.Contains(out, "Sample") {
			t.Fatalf("expected view with theme %q to contain download title", name)
		}
	}

	m.applyTheme("gruvbox")
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'t'}})
	m = next.(Model)
	if m.themeName != "dracula" {
		t.Fatalf("expected cycling from gruvbox to yield dracula, got %q", m.themeName)
	}
	if cmd == nil {
		t.Fatalf("expected cycle theme command to return save batch")
	}
	batchMsg := cmd()
	if batch, ok := batchMsg.(tea.BatchMsg); ok {
		for _, sub := range batch {
			if sub == nil {
				continue
			}
			msg := sub()
			if saveMsg, ok := msg.(themeSaveMsg); ok {
				next, _ = m.Update(saveMsg)
				m = next.(Model)
			}
		}
	}
	if svc.Snapshot().Config.Theme != "dracula" {
		t.Fatalf("expected persisted theme dracula, got %q", svc.Snapshot().Config.Theme)
	}
}

func TestThemeSwatchAllThemes(t *testing.T) {
	for _, name := range core.ThemeNames() {
		swatch := renderThemeSwatch(name)
		plain := sgrEscapeRe.ReplaceAllString(swatch, "")
		if strings.Count(plain, "\u25cf") != 5 {
			t.Fatalf("theme %q swatch expected 5 dots, got %q", name, plain)
		}
	}
}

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
