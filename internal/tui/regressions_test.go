package tui

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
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
	if !strings.Contains(line, "\u25cf") {
		t.Fatalf("expected swatch dots in focused theme row, got %q", line)
	}
}

func TestScheduleAddNameFetchMagnetIncludesURL(t *testing.T) {
	magnet := "magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567"
	m := NewModel(newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")}))
	m.initAddForm()
	m.modal = modalAdd
	m.add.urlInput.SetValue(magnet)

	cmd := m.scheduleAddNameFetch()
	if cmd == nil {
		t.Fatal("expected name probe cmd for magnet URI")
	}
	msg, ok := cmd().(addNameProbeMsg)
	if !ok {
		t.Fatalf("expected addNameProbeMsg, got %T", msg)
	}
	if msg.url != magnet {
		t.Fatalf("expected probe url %q, got %q", magnet, msg.url)
	}
}

func TestPlaylistURLSyncOnPasteAndQuickSubmit(t *testing.T) {
	playlistURL := "https://www.youtube.com/playlist?list=PL1234567890"
	m := NewModel(newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")}))
	m.initAddForm()
	m.modal = modalAdd

	next, _ := m.applyPastedText(pasteTargetAddModal, playlistURL)
	pasted := next.(Model)
	if !pasted.add.playlist {
		t.Fatalf("expected m.add.playlist=true after pasting playlist URL")
	}

	m2 := NewModel(newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")}))
	m2.quickURLInput.SetValue(playlistURL)
	next2, _ := m2.submitQuickURL()
	promoted := next2.(Model)
	if promoted.modal != modalAdd {
		t.Fatalf("expected modalAdd after quick-submitting playlist URL")
	}
	if !promoted.add.playlist {
		t.Fatalf("expected m.add.playlist=true after quick-submitting playlist URL")
	}
}

func TestHandleProbeResultClearsNameAndPlaylistState(t *testing.T) {
	m := NewModel(newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")}))
	m.initAddForm()
	m.modal = modalAdd
	m.add.probeGen = 7
	m.add.probing = true
	m.add.inlineMsg = "Fetching file details..."
	m.add.inlineIsErr = false

	next, _ := m.handleProbeResult(probeResultMsg{gen: 7, intent: probeIntentName})
	got := next.(Model)
	if got.add.probing || got.add.inlineMsg != "" {
		t.Fatalf("expected name probe cleared, got probing=%v inlineMsg=%q", got.add.probing, got.add.inlineMsg)
	}

	m2 := NewModel(newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")}))
	m2.initAddForm()
	m2.modal = modalAdd
	m2.add.playlist = true
	m2.add.probeGen = 9
	m2.add.probing = true
	m2.add.inlineMsg = "Fetching file details..."

	next2, _ := m2.handleProbeResult(probeResultMsg{gen: 9, intent: probeIntentName})
	got2 := next2.(Model)
	if got2.add.probing || got2.add.inlineMsg != "" {
		t.Fatalf("expected playlist probe cleared, got probing=%v inlineMsg=%q", got2.add.probing, got2.add.inlineMsg)
	}
}
