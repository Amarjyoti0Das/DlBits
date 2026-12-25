package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Amarjyoti0Dev/DlBits/internal/app"
	"github.com/Amarjyoti0Dev/DlBits/internal/core"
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
		if strings.Count(plain, "●") != 5 {
			t.Fatalf("theme %q swatch expected 5 dots, got %q", name, plain)
		}
	}
}
