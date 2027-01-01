package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestQuickURLMediaOpensAddModalOnPreset(t *testing.T) {
	svc := newFakeService(app.Snapshot{
		Config: core.DefaultConfig("/downloads"),
		Health: core.EngineHealth{Aria2Available: true, YtDlpAvailable: true},
	})
	m := NewModel(svc)
	m.width = 120
	m.height = 30
	m.quickURLInput.SetValue("https://www.youtube.com/watch?v=dQw4w9WgXcQ")
	m.urlActive = true
	m.quickURLInput.Focus()

	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if m.modal != modalAdd {
		t.Fatalf("expected modalAdd for media URL, got %v", m.modal)
	}
	_ = cmd
	if m.add.urlInput.Value() != "https://www.youtube.com/watch?v=dQw4w9WgXcQ" {
		t.Fatalf("expected prefilled URL, got %q", m.add.urlInput.Value())
	}
	if m.add.focus != addFieldPreset {
		t.Fatalf("expected focus on addFieldPreset, got %d", m.add.focus)
	}
	if len(svc.addedReqs) != 0 {
		t.Fatalf("expected svc.Add not to be called yet, got %d calls", len(svc.addedReqs))
	}

	m.modal = modalNone
	m.urlActive = true
	m.quickURLInput.SetValue("https://example.com/archive.tar.gz")
	m.quickURLInput.Focus()

	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if m.modal != modalAdd {
		t.Fatalf("expected modalAdd for aria2 URL, got %v", m.modal)
	}
	_ = cmd
	if m.add.focus != addFieldDir {
		t.Fatalf("expected focus on addFieldDir for aria2 URL, got %d", m.add.focus)
	}
	view := sgrEscapeRe.ReplaceAllString(m.View(), "")
	if !strings.Contains(strings.ToLower(view), "global connections/split/limits") {
		t.Fatalf("expected aria2 note in quick-add popup:\n%s", view)
	}
	if len(svc.addedReqs) != 0 {
		t.Fatalf("expected svc.Add not to be called yet, got %d calls", len(svc.addedReqs))
	}
}

func TestAddModalFileNameFetchAndRename(t *testing.T) {
	snap := app.Snapshot{
		Health: core.EngineHealth{Aria2Available: true, YtDlpAvailable: true, FFmpegAvailable: true},
		Config: core.DefaultConfig("/tmp/downloads"),
	}
	svc := newFakeService(snap)
	svc.probeResult = core.ProbeResult{
		Title:   "Me at the zoo",
		Ext:     "webm",
		Formats: []core.MediaFormat{{FormatID: "18", Ext: "webm"}},
	}
	m := NewModel(svc)
	m, _ = sendKey(m, "esc")
	m, _ = sendKey(m, "n")
	m = typeText(m, "https://youtube.com/watch?v=jNQXAC9IVRw")
	if !m.addRenameEligible() {
		t.Fatal("expected rename to be eligible for yt-dlp media URL")
	}
	if !strings.Contains(sgrEscapeRe.ReplaceAllString(m.View(), ""), "File name:") {
		t.Fatal("expected File name row in Add modal")
	}

	gen := m.add.probeGen
	m, nameCmd := m.startAddNameProbe(gen, "https://youtube.com/watch?v=jNQXAC9IVRw")
	m, _ = runCmd(t, m, nameCmd)
	if m.modal != modalAdd {
		t.Fatalf("expected auto name probe to stay in Add modal, got %v", m.modal)
	}
	if got := m.add.nameInput.Value(); got != "Me at the zoo.webm" {
		t.Fatalf("expected probe-derived file name, got %q", got)
	}
	if len(svc.probeURLs) != 1 {
		t.Fatalf("expected one probe call, got %v", svc.probeURLs)
	}

	m, _ = sendKey(m, "ctrl+u")
	m = typeText(m, "https://example.com/direct.mp4")
	if got := m.add.nameInput.Value(); got != "direct.mp4" {
		t.Fatalf("expected URL-derived name while probe pending, got %q", got)
	}
	staleGen := m.add.probeGen
	m, _ = sendKey(m, "ctrl+u")
	m = typeText(m, "https://example.com/other.mp4")
	next, _ := m.Update(probeResultMsg{
		gen:    staleGen,
		intent: probeIntentName,
		result: core.ProbeResult{Title: "Stale", Ext: "mp4"},
	})
	m = next.(Model)
	if got := m.add.nameInput.Value(); got != "other.mp4" {
		t.Fatalf("expected stale name probe to be ignored, got %q", got)
	}

	m, _ = sendKey(m, "tab")
	m, _ = sendKey(m, "tab")
	if m.add.focus != addFieldName {
		t.Fatalf("expected focus on addFieldName, got %d", m.add.focus)
	}
	m = typeText(m, "-renamed")
	if !m.add.nameEdited {
		t.Fatal("expected manual rename to mark nameEdited")
	}
	next, _ = m.Update(probeResultMsg{
		gen:    m.add.probeGen,
		intent: probeIntentFormats,
		result: core.ProbeResult{
			Title:   "Should Not Overwrite",
			Ext:     "mp4",
			Formats: []core.MediaFormat{{FormatID: "18", Ext: "mp4"}},
		},
	})
	m = next.(Model)
	if m.modal != modalFormatPicker {
		t.Fatalf("expected format probe to open picker, got %v", m.modal)
	}
	m, _ = sendKey(m, "esc")
	m, _ = sendKey(m, "n")
	m.add.urlInput.SetValue("https://example.com/other.mp4")
	m.add.nameInput.SetValue("Custom Name.%(ext)s")
	m.add.nameEdited = true
	var submitCmd tea.Cmd
	m, submitCmd = sendKey(m, "ctrl+s")
	m, _ = runCmd(t, m, submitCmd)
	svc.mu.Lock()
	reqs := append([]core.AddRequest(nil), svc.addedReqs...)
	svc.mu.Unlock()
	if len(reqs) != 1 || reqs[0].Media.OutputName != "Custom Name._(ext)s" {
		t.Fatalf("expected sanitized custom output name in AddRequest, got %+v", reqs)
	}
}

func TestAddModalFileNameFieldVisibility(t *testing.T) {
	snap := app.Snapshot{
		Health: core.EngineHealth{Aria2Available: true, YtDlpAvailable: true},
		Config: core.DefaultConfig("/tmp/downloads"),
	}
	svc := newFakeService(snap)
	m := NewModel(svc)
	m, _ = sendKey(m, "esc")
	m, _ = sendKey(m, "n")

	m = typeText(m, "https://example.com/file.zip")
	if !m.addRenameEligible() {
		t.Fatal("expected rename eligible for aria2 HTTP URL")
	}
	m, _ = sendKey(m, "ctrl+u")
	m = typeText(m, "magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567")
	if m.addRenameEligible() || strings.Contains(sgrEscapeRe.ReplaceAllString(m.View(), ""), "File name:") {
		t.Fatal("expected no File name field for magnet link")
	}
	m, _ = sendKey(m, "ctrl+u")
	m = typeText(m, "https://www.youtube.com/playlist?list=PL12345")
	if !m.addRenameEligible() || !strings.Contains(sgrEscapeRe.ReplaceAllString(m.View(), ""), "Folder name:") {
		t.Fatal("expected Folder name field for playlist URL")
	}
	m, _ = sendKey(m, "ctrl+u")
	m.add.batchInput = "https://example.com/a.bin\nhttps://example.com/b.bin"
	if m.addRenameEligible() || strings.Contains(sgrEscapeRe.ReplaceAllString(m.View(), ""), "File name:") {
		t.Fatal("expected no File name field for batch input")
	}
}

func TestQuickURLPasteAutoFetchesSingleURL(t *testing.T) {
	svc := newFakeService(app.Snapshot{
		Config: core.DefaultConfig("/downloads"),
		Health: core.EngineHealth{Aria2Available: true, YtDlpAvailable: true},
	})
	m := NewModel(svc)
	m.width = 120
	m.height = 30
	m.urlActive = true
	m.quickURLInput.Focus()

	next, cmd := m.Update(clipboardPasteMsg{
		target: pasteTargetQuickURL,
		text:   "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
	})
	m = next.(Model)
	if m.modal != modalAdd {
		t.Fatalf("expected clipboard paste of media URL to open modalAdd, got %v", m.modal)
	}
	if m.add.urlInput.Value() != "https://www.youtube.com/watch?v=dQw4w9WgXcQ" {
		t.Fatalf("expected prefilled URL in add modal, got %q", m.add.urlInput.Value())
	}
	if m.add.focus != addFieldPreset {
		t.Fatalf("expected focus on addFieldPreset, got %d", m.add.focus)
	}
	if cmd == nil {
		t.Fatal("expected clipboard paste to schedule auto-fetch")
	}

	m.modal = modalNone
	m.urlActive = true
	m.quickURLInput.Focus()
	next, _ = m.Update(clipboardPasteMsg{
		target: pasteTargetQuickURL,
		text:   "not a valid url",
	})
	m = next.(Model)
	if m.modal != modalNone {
		t.Fatalf("expected non-URL paste to stay on dashboard, got %v", m.modal)
	}
	if m.quickURLInput.Value() != "not a valid url" {
		t.Fatalf("expected non-URL paste in quickURLInput, got %q", m.quickURLInput.Value())
	}
}

func TestAddModalShowsResolvedQualityAndSubmitsMetadata(t *testing.T) {
	snap := app.Snapshot{
		Health: core.EngineHealth{Aria2Available: true, YtDlpAvailable: true, FFmpegAvailable: true},
		Config: core.DefaultConfig("/tmp/downloads"),
	}
	svc := newFakeService(snap)
	svc.probeResult = core.ProbeResult{
		Title: "Demo Clip",
		Ext:   "webm",
		Formats: []core.MediaFormat{
			{FormatID: "137", Ext: "mp4", Height: 1080, VCodec: "avc1", ACodec: "none", Filesize: 2048, TBR: 4000},
			{FormatID: "140", Ext: "m4a", VCodec: "none", ACodec: "mp4a", Filesize: 512, TBR: 128},
		},
	}
	m := NewModel(svc)
	m.width = 120
	m.height = 30
	m, _ = sendKey(m, "esc")
	m, _ = sendKey(m, "n")
	m = typeText(m, "https://youtube.com/watch?v=demo123")

	gen := m.add.probeGen
	m, nameCmd := m.startAddNameProbe(gen, "https://youtube.com/watch?v=demo123")
	m, _ = runCmd(t, m, nameCmd)

	view := sgrEscapeRe.ReplaceAllString(m.View(), "")
	if !strings.Contains(view, "MP4") || !strings.Contains(view, "2.5 KiB") {
		t.Fatalf("expected resolved format and size in add modal view:\n%s", view)
	}

	var submitCmd tea.Cmd
	m, submitCmd = sendKey(m, "ctrl+s")
	m, _ = runCmd(t, m, submitCmd)
	svc.mu.Lock()
	reqs := append([]core.AddRequest(nil), svc.addedReqs...)
	svc.mu.Unlock()
	if len(reqs) != 1 {
		t.Fatalf("expected 1 add request, got %d", len(reqs))
	}
	if reqs[0].TotalBytes != 2560 || reqs[0].Format != "1080p \u00b7 MP4" || reqs[0].Title != "Demo Clip.webm" {
		t.Fatalf("unexpected pre-probed AddRequest fields: title=%q total=%d format=%q", reqs[0].Title, reqs[0].TotalBytes, reqs[0].Format)
	}
}

func TestStartAddNameProbePlaylistDoesNotStickProbing(t *testing.T) {
	snap := app.Snapshot{
		Health: core.EngineHealth{Aria2Available: true, YtDlpAvailable: true, FFmpegAvailable: true},
		Config: core.DefaultConfig("/tmp/downloads"),
	}
	svc := newFakeService(snap)
	m := NewModel(svc)
	m.width = 120
	m.height = 30
	m, _ = sendKey(m, "esc")
	m, _ = sendKey(m, "n")
	m = typeText(m, "https://youtube.com/playlist?list=PL123456")
	m.add.playlist = true
	m.add.nameEdited = false

	m, cmd := m.startAddNameProbe(m.add.probeGen, "https://youtube.com/playlist?list=PL123456")
	if cmd != nil {
		t.Fatal("expected nil cmd for playlist name probe")
	}
	if m.add.probing {
		t.Fatal("expected probing to remain false for playlist")
	}
	if m.add.probeCancel != nil {
		t.Fatal("expected probeCancel to remain nil for playlist")
	}
}

func TestAvailablePresetsForProbeFiltersUnavailableQualities(t *testing.T) {
	if got := availablePresetsForProbe(nil); len(got) != len(presetCycle) {
		t.Fatalf("expected full presetCycle for nil probe, got %v", got)
	}
	probe := &core.ProbeResult{
		Formats: []core.MediaFormat{
			{FormatID: "399", Ext: "mp4", Height: 1080, VCodec: "av01", ACodec: "none"},
			{FormatID: "136", Ext: "mp4", Height: 720, VCodec: "avc1", ACodec: "none"},
			{FormatID: "251", Ext: "webm", VCodec: "none", ACodec: "opus"},
		},
	}
	got := availablePresetsForProbe(probe)
	want := []core.MediaPreset{
		core.PresetBest,
		core.Preset1080p,
		core.Preset720p,
		core.PresetAudio,
		core.PresetCustom,
	}
	if len(got) != len(want) {
		t.Fatalf("availablePresetsForProbe() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("availablePresetsForProbe()[%d] = %q, want %q", i, got[i], want[i])
		}
	}

	snap := app.Snapshot{
		Health: core.EngineHealth{Aria2Available: true, YtDlpAvailable: true, FFmpegAvailable: true},
		Config: core.DefaultConfig("/tmp/downloads"),
	}
	svc := newFakeService(snap)
	m := NewModel(svc)
	m.width = 120
	m.height = 30
	m, _ = sendKey(m, "esc")
	m, _ = sendKey(m, "n")
	m = typeText(m, "https://example.com/watch?v=1")
	m.add.preset = core.Preset2160p
	m.add.probeGen = 7
	nextModel, _ := m.handleProbeResult(probeResultMsg{
		gen:    7,
		intent: probeIntentName,
		result: *probe,
	})
	m = nextModel.(Model)
	if m.add.preset != core.PresetBest {
		t.Fatalf("expected unavailable preset 2160p to reset to best, got %q", m.add.preset)
	}
	m.add.focus = addFieldPreset
	nextModel, _ = m.cycleAddField(1)
	m = nextModel.(Model)
	if m.add.preset != core.Preset1080p {
		t.Fatalf("expected next available preset 1080p, got %q", m.add.preset)
	}
}

func TestCancelProbeClearsInlineMsgAndPlaylistGuard(t *testing.T) {
	a := addFormState{
		probing:     true,
		inlineMsg:   core.LabelFetchingFormats,
		inlineIsErr: true,
	}
	a.cancelProbe()
	if a.probing || a.inlineMsg != "" || a.inlineIsErr || a.probeGen != 1 {
		t.Fatalf("cancelProbe did not reset probe state: %+v", a)
	}

	snap := app.Snapshot{
		Health: core.EngineHealth{Aria2Available: true, YtDlpAvailable: true, FFmpegAvailable: true},
		Config: core.DefaultConfig("/tmp/downloads"),
	}
	m := NewModel(newFakeService(snap))
	m.width = 120
	m.height = 30
	m, _ = sendKey(m, "n")
	m.add.engine = core.EngineAria2
	nextModel, _ := m.applyPastedText(pasteTargetAddModal, "https://www.youtube.com/playlist?list=PL12345")
	m = nextModel.(Model)
	if m.add.playlist {
		t.Fatal("expected playlist flag false when engine is forced to aria2")
	}
}
