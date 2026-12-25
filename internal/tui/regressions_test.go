package tui

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Amarjyoti0Dev/DlBits/internal/app"
	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

func TestFilteredDownloadsDescendingSortEqualValuesStable(t *testing.T) {
	snap := app.Snapshot{
		Config: core.DefaultConfig("/dl"),
		Downloads: []core.Download{
			{ID: "1", Title: "a", Status: core.StatusPaused, DownloadSpeed: 0},
			{ID: "2", Title: "b", Status: core.StatusPaused, DownloadSpeed: 0},
			{ID: "3", Title: "c", Status: core.StatusActive, DownloadSpeed: 50},
		},
	}
	m := NewModel(newFakeService(snap))
	m.sortCol = sortSpeed
	m.sortDesc = true

	got := m.filteredDownloads()
	if len(got) != 3 {
		t.Fatalf("expected 3 downloads, got %d", len(got))
	}
	if got[0].ID != "3" || got[1].ID != "1" || got[2].ID != "2" {
		t.Fatalf("unexpected order: %s, %s, %s", got[0].ID, got[1].ID, got[2].ID)
	}
}

func TestThemeSaveErrorRevertsOptimisticTheme(t *testing.T) {
	cfg := core.DefaultConfig("/dl")
	cfg.Theme = "tokyo"
	svc := newFakeService(app.Snapshot{Config: cfg})
	m := NewModel(svc)
	m.themeName = "nord"
	m.snap.Config.Theme = "nord"

	next, _ := m.handleAsyncMsg(themeSaveMsg{err: errors.New("disk full")})
	updated := next.(Model)
	if updated.themeName != "tokyo" {
		t.Fatalf("expected theme reverted to tokyo, got %q", updated.themeName)
	}
}

func TestDirectMetadataProbeCmdNilCtx(t *testing.T) {
	svc := newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")})
	var nilCtx context.Context
	msg := directMetadataProbeCmd(nilCtx, svc, "https://example.com/file.bin", 7)()
	res, ok := msg.(addMetaProbeResultMsg)
	if !ok {
		t.Fatalf("unexpected msg type %T", msg)
	}
	if res.gen != 7 {
		t.Fatalf("expected gen 7, got %d", res.gen)
	}
}

func TestFocusedThemeRowKeepsSwatchDots(t *testing.T) {
	m := NewModel(newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")}))
	m.settings.theme = "tokyo"
	m.settings.focus = setFieldTheme
	line := m.renderSettingsField(setFieldTheme, 60)
	if !strings.Contains(line, "●") {
		t.Fatalf("expected swatch dots in focused theme row, got %q", line)
	}
}
