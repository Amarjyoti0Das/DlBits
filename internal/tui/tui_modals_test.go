package tui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Amarjyoti0Dev/DlBits/internal/app"
	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

func TestModelAddModalAndPlaylistFormatGuard(t *testing.T) {
	snap := app.Snapshot{
		Health: core.EngineHealth{Aria2Available: true, YtDlpAvailable: true, FFmpegAvailable: true},
		Config: core.DefaultConfig("/tmp/downloads"),
	}
	svc := newFakeService(snap)
	svc.probeResult = core.ProbeResult{
		Title: "Sample Video",
		Formats: []core.MediaFormat{
			{FormatID: "248", Ext: "webm", Resolution: "1920x1080", FPS: 30, VCodec: "vp9", ACodec: "none"},
			{FormatID: "140", Ext: "m4a", Resolution: "audio only", VCodec: "none", ACodec: "mp4a"},
		},
	}

	m := NewModel(svc)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = next.(Model)
	m, _ = sendKey(m, "esc")

	m, _ = sendKey(m, "a")
	m = typeText(m, "https://example.com/archive.iso")
	view := sgrEscapeRe.ReplaceAllString(m.View(), "")
	if !strings.Contains(strings.ToLower(view), "aria2") {
		t.Fatalf("expected live auto-detection badge for aria2:\n%s", view)
	}
	if !strings.Contains(strings.ToLower(view), "global connections/split/limits") {
		t.Fatalf("expected aria2 settings note in add modal:\n%s", view)
	}

	m, _ = sendKey(m, "ctrl+u")
	m = typeText(m, "https://youtube.com/watch?v=test123")
	view = sgrEscapeRe.ReplaceAllString(m.View(), "")
	if !strings.Contains(strings.ToLower(view), "ytdlp") {
		t.Fatalf("expected live auto-detection badge for ytdlp:\n%s", view)
	}
	if strings.Contains(view, "Cookies") || strings.Contains(view, "Subtitles") || strings.Contains(view, "Use aria2c") || strings.Contains(view, "Audio Fmt") {
		t.Fatalf("expected simplified yt-dlp add modal without per-download overrides:\n%s", view)
	}

	var cmd tea.Cmd
	m, cmd = sendKey(m, "ctrl+f")
	m, _ = runCmd(t, m, cmd)
	if len(svc.probeURLs) != 1 || svc.probeURLs[0] != "https://youtube.com/watch?v=test123" {
		t.Fatalf("expected ProbeMedia call in Single mode, got %v", svc.probeURLs)
	}
	if m.modal != modalFormatPicker {
		t.Fatalf("expected format picker modal after probe, got %v", m.modal)
	}
	m, _ = sendKey(m, "j")
	m, _ = sendKey(m, "enter")
	if m.modal != modalAdd {
		t.Fatalf("expected return to add modal, got %v", m.modal)
	}
	if m.add.preset != core.PresetCustom || m.add.formatID != "140" {
		t.Fatalf("expected PresetCustom with format 140, got preset=%q formatID=%q", m.add.preset, m.add.formatID)
	}

	m.add.urlInput.SetValue("https://www.youtube.com/playlist?list=PL123")
	m.add.playlist = true
	m.add.focus = addFieldPreset
	m.syncAddFocus()

	m, cmd = sendKey(m, "f")
	if cmd != nil {
		m, _ = runCmd(t, m, cmd)
	}
	if len(svc.probeURLs) != 1 {
		t.Fatalf("expected ProbeMedia NOT to be called in Playlist mode, got %v", svc.probeURLs)
	}
	view = sgrEscapeRe.ReplaceAllString(m.View(), "")
	if !strings.Contains(view, "Fetch formats is available in Single mode only; playlists use quality presets.") {
		t.Fatalf("expected playlist fetch formats guard note:\n%s", view)
	}

	m, cmd = sendKey(m, "ctrl+s")
	m, _ = runCmd(t, m, cmd)
	if len(svc.addedReqs) != 1 {
		t.Fatalf("expected 1 add request, got %d", len(svc.addedReqs))
	}
	got := svc.addedReqs[0]
	if got.Media.Preset != core.PresetCustom || got.Media.FormatID != "140" || !got.Media.Playlist {
		t.Fatalf("unexpected MediaOptions submitted: %+v", got.Media)
	}
	if got.Media.AudioFormat != "mp3" || got.Media.Subtitles || !got.Media.UseAria2Downloader {
		t.Fatalf("expected yt-dlp defaults from config, got %+v", got.Media)
	}
}

func TestModelSettingsRestartNotice(t *testing.T) {
	cfg := core.DefaultConfig("/tmp/downloads")
	cfg.ExternalRPCURL = "http://127.0.0.1/jsonrpc"
	cfg.ExternalRPCSecret = "secret-token"
	snap := app.Snapshot{
		Health: core.EngineHealth{Aria2Available: true, Aria2External: true, YtDlpAvailable: true, FFmpegAvailable: true},
		Config: cfg,
	}
	svc := newFakeService(snap)
	m := NewModel(svc)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = next.(Model)
	m, _ = sendKey(m, "esc")

	m, _ = sendKey(m, "s")
	view := sgrEscapeRe.ReplaceAllString(m.View(), "")
	if !strings.Contains(strings.ToLower(view), "read-only") {
		t.Fatalf("expected external aria2 read-only note in settings:\n%s", view)
	}
	lower := strings.ToLower(view)
	if strings.Contains(lower, "rpc url") || strings.Contains(lower, "rpc secret") {
		t.Fatalf("expected RPC fields removed from settings:\n%s", view)
	}

	var cmd tea.Cmd
	m, cmd = sendKey(m, "ctrl+s")
	m, _ = runCmd(t, m, cmd)

	if len(svc.updatedCfgs) != 1 {
		t.Fatalf("expected UpdateConfig called once, got %d", len(svc.updatedCfgs))
	}
	if svc.updatedCfgs[0].ExternalRPCURL != "http://127.0.0.1/jsonrpc" || svc.updatedCfgs[0].ExternalRPCSecret != "secret-token" {
		t.Fatalf("expected existing RPC config to be preserved, got url=%q secret=%q", svc.updatedCfgs[0].ExternalRPCURL, svc.updatedCfgs[0].ExternalRPCSecret)
	}
	view = sgrEscapeRe.ReplaceAllString(m.View(), "")
	assertStrictASCII(t, "settings save toast", view)
	if !strings.Contains(view, "Settings saved.") {
		t.Fatalf("expected settings saved toast in view:\n%s", view)
	}
	if strings.Contains(view, "Restart dlbits to apply external RPC changes.") {
		t.Fatalf("did not expect RPC restart toast in view:\n%s", view)
	}

	svc.updateErr = errors.New("save boom")
	m, _ = sendKey(m, "s")
	m, cmd = sendKey(m, "ctrl+s")
	m, _ = runCmd(t, m, cmd)
	if m.modal != modalSettings {
		t.Fatal("expected settings modal to stay open on UpdateConfig error")
	}
}

func TestModelStaleProbeAsyncModalGuardsAndBatchFileBadge(t *testing.T) {
	snap := app.Snapshot{
		Health: core.EngineHealth{Aria2Available: true, YtDlpAvailable: true, FFmpegAvailable: true},
		Config: core.DefaultConfig("/tmp/downloads"),
	}
	svc := newFakeService(snap)
	m := NewModel(svc)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m = next.(Model)
	m, _ = sendKey(m, "esc")

	m, _ = sendKey(m, "a")
	m = typeText(m, "/tmp/urls.txt")
	addView := sgrEscapeRe.ReplaceAllString(m.View(), "")
	if !strings.Contains(addView, "[batch file: .txt]") {
		t.Fatalf("expected [batch file: .txt] badge for .txt path:\n%s", addView)
	}
	if strings.Contains(addView, "[detect: invalid source]") {
		t.Fatalf("unexpected invalid source badge for .txt path:\n%s", addView)
	}

	m, _ = sendKey(m, "ctrl+u")
	m = typeText(m, "magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567&dn=list.txt")
	magnetView := sgrEscapeRe.ReplaceAllString(m.View(), "")
	if strings.Contains(magnetView, "[batch file: .txt]") {
		t.Fatalf("expected magnet URI ending in .txt not detected as batch file:\n%s", magnetView)
	}
	if !strings.Contains(magnetView, "magnet") {
		t.Fatalf("expected magnet detection badge:\n%s", magnetView)
	}

	m, _ = sendKey(m, "ctrl+u")
	m = typeText(m, "https://youtube.com/watch?v=stale")
	m, _ = sendKey(m, "ctrl+f")
	staleGen := m.add.probeGen
	m, _ = sendKey(m, "esc")
	m, _ = sendKey(m, "a")
	m = typeText(m, "https://youtube.com/watch?v=fresh")
	next, _ = m.Update(probeResultMsg{
		gen: staleGen,
		result: core.ProbeResult{
			Title:   "Stale",
			Formats: []core.MediaFormat{{FormatID: "18", Ext: "mp4"}},
		},
	})
	m = next.(Model)
	if m.modal != modalAdd {
		t.Fatalf("expected stale probe result to be ignored, modal=%v", m.modal)
	}

	m, _ = sendKey(m, "ctrl+f")
	playlistGen := m.add.probeGen
	m.add.playlist = true
	m.add.cancelProbe()
	m.add.inlineMsg = ""
	next, _ = m.Update(probeResultMsg{
		gen: playlistGen,
		result: core.ProbeResult{
			Title:   "Should Ignore",
			Formats: []core.MediaFormat{{FormatID: "22", Ext: "mp4"}},
		},
	})
	m = next.(Model)
	if m.modal != modalAdd {
		t.Fatalf("expected probe result after playlist toggle to be ignored, modal=%v", m.modal)
	}

	m, _ = sendKey(m, "esc")
	m, _ = sendKey(m, "?")
	next, _ = m.Update(addResultMsg{added: []core.Download{{ID: "x1"}}})
	m = next.(Model)
	if m.modal != modalHelp {
		t.Fatalf("expected addResultMsg success not to close Help modal, got %v", m.modal)
	}
	if !strings.Contains(m.toast.text, "Added 1 download(s).") {
		t.Fatalf("expected success toast for addResultMsg, got %q", m.toast.text)
	}

	next, _ = m.Update(addResultMsg{err: errors.New("add failed")})
	m = next.(Model)
	if m.modal != modalHelp {
		t.Fatalf("expected addResultMsg error not to close Help modal, got %v", m.modal)
	}
	if m.add.inlineMsg != "" {
		t.Fatalf("expected add inlineMsg untouched while Help modal active, got %q", m.add.inlineMsg)
	}
	if !strings.Contains(m.toast.text, "add failed") {
		t.Fatalf("expected error toast for addResultMsg, got %q", m.toast.text)
	}

	next, _ = m.Update(settingsResultMsg{cfg: snap.Config})
	m = next.(Model)
	if m.modal != modalHelp {
		t.Fatalf("expected settingsResultMsg success not to close Help modal, got %v", m.modal)
	}
	if !strings.Contains(m.toast.text, "Settings saved.") {
		t.Fatalf("expected success toast for settingsResultMsg, got %q", m.toast.text)
	}

	next, _ = m.Update(settingsResultMsg{err: errors.New("settings failed")})
	m = next.(Model)
	if m.modal != modalHelp {
		t.Fatalf("expected settingsResultMsg error not to close Help modal, got %v", m.modal)
	}
	if m.settings.inlineErr != "" {
		t.Fatalf("expected settings inlineErr untouched while Help modal active, got %q", m.settings.inlineErr)
	}
	if !strings.Contains(m.toast.text, "settings failed") {
		t.Fatalf("expected error toast for settingsResultMsg, got %q", m.toast.text)
	}
}

func TestCtrlCInModalAndDoubleSubmitAndArrowNav(t *testing.T) {
	svc := newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")})
	m := NewModel(svc)
	m, _ = sendKey(m, "esc")

	m, _ = sendKey(m, "a")
	if m.modal != modalAdd {
		t.Fatalf("expected modalAdd, got %v", m.modal)
	}
	if m.add.focus != addFieldURL {
		t.Fatalf("expected initial focus addFieldURL, got %d", m.add.focus)
	}
	m, _ = sendKey(m, "down")
	if m.add.focus != addFieldDir {
		t.Fatalf("expected down from URL input to move to addFieldDir, got %d", m.add.focus)
	}
	m, _ = sendKey(m, "up")
	if m.add.focus != addFieldURL {
		t.Fatalf("expected up from Dir input to move back to addFieldURL, got %d", m.add.focus)
	}

	m.add.urlInput.SetValue("https://example.com/file.iso")
	m, cmd1 := sendKey(m, "enter")
	if cmd1 == nil || !m.add.submitting {
		t.Fatalf("expected first submit to set submitting and return cmd")
	}
	var cmd2 tea.Cmd
	m, cmd2 = sendKey(m, "enter")
	if cmd2 != nil {
		t.Fatalf("expected duplicate submit while submitting to be ignored")
	}
	next, _ := m.Update(cmd1())
	m = next.(Model)
	if m.add.submitting {
		t.Fatalf("expected submitting flag reset after addResultMsg")
	}

	m, _ = sendKey(m, "s")
	if m.modal != modalSettings {
		t.Fatalf("expected modalSettings, got %v", m.modal)
	}
	var quitCmd tea.Cmd
	m, quitCmd = sendKey(m, "ctrl+c")
	if quitCmd == nil {
		t.Fatalf("expected ctrl+c in settings modal with no active jobs to quit")
	}

	svc.hasActive = true
	m, _ = sendKey(m, "s")
	m, quitCmd = sendKey(m, "ctrl+c")
	if m.modal != modalQuit || quitCmd != nil {
		t.Fatalf("expected ctrl+c with active jobs to open modalQuit, got modal=%v cmd=%v", m.modal, quitCmd)
	}
	_, quitCmd = sendKey(m, "ctrl+c")
	if quitCmd == nil {
		t.Fatalf("expected second ctrl+c in modalQuit to quit")
	}
}

func TestLayoutUXTabsSearchSizeAndModalScroll(t *testing.T) {
	downloads := make([]core.Download, 0, 15)
	for i := 0; i < 15; i++ {
		st := core.StatusQueued
		switch i {
		case 0:
			st = core.StatusActive
		case 1:
			st = core.StatusCompleted
		case 2:
			st = core.StatusFailed
		}
		downloads = append(downloads, core.Download{
			ID:             "job-" + string(rune('a'+i)),
			Source:         "https://example.com/file.bin",
			Engine:         core.EngineAria2,
			Title:          "Download Item",
			TotalBytes:     1024 * 1024,
			CompletedBytes: 512 * 1024,
			Progress:       50,
			Status:         st,
		})
	}
	svc := newFakeService(app.Snapshot{
		Config:    core.DefaultConfig("/dl"),
		Downloads: downloads,
	})
	m := NewModel(svc)
	m.width = 130
	m.height = 24

	wideView := m.View()
	assertStrictASCII(t, "wide dashboard", wideView)
	widePlain := sgrEscapeRe.ReplaceAllString(wideView, "")
	for _, want := range []string{"All Tasks (15)", "Running (1)", "Pending (12)", "Completed (1)", "Failed (1)", "512.0 KiB/1.0 MiB"} {
		if !strings.Contains(widePlain, want) {
			t.Fatalf("expected %q in wide view:\n%s", want, widePlain)
		}
	}

	m.width = 80
	narrowView := m.View()
	assertStrictASCII(t, "narrow dashboard", narrowView)
	narrowPlain := sgrEscapeRe.ReplaceAllString(narrowView, "")
	if strings.Contains(narrowPlain, "512.0 KiB/1.0 MiB") {
		t.Fatalf("expected SIZE column hidden on narrow width:\n%s", narrowPlain)
	}

	m, _ = sendKey(m, "esc")
	m, _ = sendKey(m, "l")
	if m.tab != tabActive {
		t.Fatalf("expected l to advance tab to Active, got %v", m.tab)
	}
	m, _ = sendKey(m, "h")
	if m.tab != tabAll {
		t.Fatalf("expected h to move tab back to All, got %v", m.tab)
	}
	m, _ = sendKey(m, "h")
	if m.tab != tabFailed {
		t.Fatalf("expected h from All to wrap to Failed, got %v", m.tab)
	}
	m, _ = sendKey(m, "1")

	m, _ = sendKey(m, "/")
	m = typeText(m, "nope")
	m, _ = sendKey(m, "enter")
	if m.searchInput.Value() != "nope" {
		t.Fatalf("expected kept search filter 'nope', got %q", m.searchInput.Value())
	}
	m, _ = sendKey(m, "esc")
	if m.searchInput.Value() != "" {
		t.Fatalf("expected Esc in normal mode to clear search filter, got %q", m.searchInput.Value())
	}

	m.height = 14
	m, _ = sendKey(m, "s")
	settingsView := m.View()
	assertStrictASCII(t, "settings modal", settingsView)
	settingsPlain := sgrEscapeRe.ReplaceAllString(settingsView, "")
	if !strings.Contains(settingsPlain, "Settings (1-") || !strings.Contains(settingsPlain, "/8)") {
		t.Fatalf("expected scroll range indicator in settings title:\n%s", settingsPlain)
	}
	m.settings.focus = setFieldAdvanced
	m.clampSettingsOffset()
	m.syncSettingsFocus()
	settingsPlain = sgrEscapeRe.ReplaceAllString(m.View(), "")
	if !strings.Contains(settingsPlain, "Advanced options") {
		t.Fatalf("expected simplified settings to show advanced toggle:\n%s", settingsPlain)
	}
}

func TestCommandPalette(t *testing.T) {
	svc := newFakeService(app.Snapshot{
		Config: core.DefaultConfig("/dl"),
		Downloads: []core.Download{
			{ID: "job-1", Title: "One", Status: core.StatusActive},
		},
	})
	m := NewModel(svc)
	m.width = 120
	m.height = 30

	m, _ = sendKey(m, "m")
	if m.modal != modalPalette {
		t.Fatalf("expected 'm' to open command palette, got %v", m.modal)
	}
	palView := m.View()
	assertStrictASCII(t, "command palette", palView)
	palPlain := sgrEscapeRe.ReplaceAllString(palView, "")
	if !strings.Contains(palPlain, "Command Palette") {
		t.Fatalf("expected Command Palette header, got:\n%s", palPlain)
	}

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(Model)
	if m.modal != modalNone {
		t.Fatalf("expected Esc to close command palette, got %v", m.modal)
	}

	m, _ = sendKey(m, "m")
	for _, r := range "settings" {
		next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = next.(Model)
	}
	filtered := m.filteredPaletteCommands()
	if len(filtered) != 1 || filtered[0].id != "settings" {
		t.Fatalf("expected filtered command 'settings', got %+v", filtered)
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if m.modal != modalSettings {
		t.Fatalf("expected Enter on settings command to open settings modal, got %v", m.modal)
	}
}

func TestClipboardPasteMultilineAndAddModal(t *testing.T) {
	origReader := clipboardReader
	t.Cleanup(func() {
		clipboardReader = origReader
	})
	clipboardReader = func(context.Context) (string, error) {
		return "https://example.com/a.zip\r\nhttps://example.com/b.zip\r\n", nil
	}

	svc := newFakeService(app.Snapshot{
		Config: core.DefaultConfig("/dl"),
	})
	m := NewModel(svc)
	m.width = 100
	m.height = 30
	m.resizeInputs()
	m, _ = sendKey(m, "esc")

	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'v'}})
	m = next.(Model)
	if cmd == nil {
		t.Fatalf("expected 'v' to trigger clipboard paste")
	}
	next, _ = m.Update(cmd())
	m = next.(Model)
	if !strings.Contains(m.quickBatchInput, "a.zip") || !strings.Contains(m.quickBatchInput, "b.zip") {
		t.Fatalf("expected multi-line batch paste in quickBatchInput, got %q", m.quickBatchInput)
	}

	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(Model)
	m, _ = sendKey(m, "a")
	if m.modal != modalAdd {
		t.Fatalf("expected Add modal open")
	}
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyCtrlV})
	m = next.(Model)
	if cmd == nil {
		t.Fatalf("expected Ctrl+V in Add modal to trigger clipboard paste")
	}
	next, _ = m.Update(cmd())
	m = next.(Model)
	if !strings.Contains(m.add.batchInput, "a.zip") || !strings.Contains(m.add.batchInput, "b.zip") {
		t.Fatalf("expected multi-line batch paste in add.batchInput, got %q", m.add.batchInput)
	}

	clipboardReader = func(context.Context) (string, error) {
		return "", errors.New("clipboard unavailable")
	}
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyCtrlV})
	m = next.(Model)
	next, _ = m.Update(cmd())
	m = next.(Model)
	if m.toast.kind != toastError || !strings.Contains(m.toast.text, "Paste failed") {
		t.Fatalf("expected paste error toast, got kind=%v text=%q", m.toast.kind, m.toast.text)
	}
}

func TestThemeCyclingPaletteAndSettingsPersistence(t *testing.T) {
	cfg := core.DefaultConfig("/dl")
	svc := newFakeService(app.Snapshot{
		Config: cfg,
		Downloads: []core.Download{
			{
				ID:             "dl-1",
				Title:          "Alpha",
				Source:         "https://example.com/alpha.iso",
				Dir:            "/dl",
				Engine:         core.EngineAria2,
				Status:         core.StatusActive,
				Progress:       50,
				CompletedBytes: 512,
				TotalBytes:     1024,
				DownloadSpeed:  2048,
			},
		},
		Stats: core.GlobalStats{DownloadSpeed: 2048, ActiveCount: 1},
	})
	m := NewModel(svc)
	m.width = 120
	m.height = 30
	m.urlActive = false
	m.quickURLInput.Blur()

	if m.themeName != "auto" {
		t.Fatalf("expected initial theme auto, got %q", m.themeName)
	}
	viewPlain := sgrEscapeRe.ReplaceAllString(m.View(), "")
	if !strings.Contains(viewPlain, "TITLE") || !strings.Contains(viewPlain, "PROGRESS") {
		t.Fatalf("expected table header columns TITLE/PROGRESS:\n%s", viewPlain)
	}

	m, _ = sendKey(m, "t")
	if m.themeName != "tokyo" {
		t.Fatalf("expected 't' to cycle to tokyo, got %q", m.themeName)
	}
	if !strings.Contains(m.toast.text, "Theme: tokyo") {
		t.Fatalf("expected theme toast, got %q", m.toast.text)
	}

	m, _ = sendKey(m, "m")
	for _, r := range "theme" {
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = next.(Model)
	}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if m.themeName != "catppuccin" {
		t.Fatalf("expected palette theme command to cycle to catppuccin, got %q", m.themeName)
	}

	m, _ = sendKey(m, "s")
	if m.modal != modalSettings {
		t.Fatalf("expected settings modal to open")
	}
	m.settings.focus = setFieldTheme
	m.syncSettingsFocus()
	m.clampSettingsOffset()
	m, _ = sendKey(m, "right")
	if m.settings.theme != "nord" {
		t.Fatalf("expected toggling theme right from catppuccin to pick nord, got %q", m.settings.theme)
	}
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = next.(Model)
	if cmd == nil {
		t.Fatalf("expected save settings command")
	}
	msg := cmd()
	next, _ = m.Update(msg)
	m = next.(Model)
	if m.themeName != "nord" {
		t.Fatalf("expected saved settings to apply theme nord, got %q", m.themeName)
	}
	if svc.Snapshot().Config.Theme != "nord" {
		t.Fatalf("expected persisted config theme nord, got %q", svc.Snapshot().Config.Theme)
	}
}
