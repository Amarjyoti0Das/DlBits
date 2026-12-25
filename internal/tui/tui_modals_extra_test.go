package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestStaleAsyncModalResultsDoNotClobberReopenedModal(t *testing.T) {
	svc := newFakeService(app.Snapshot{Config: core.DefaultConfig("/tmp")})
	m := NewModel(svc)
	m.width = 100
	m.height = 30
	m.resizeInputs()

	m, _ = sendKey(m, "a")
	staleAddGen := m.add.submitGen
	m, _ = sendKey(m, "esc")
	m, _ = sendKey(m, "a")
	if m.modal != modalAdd {
		t.Fatalf("expected reopened add modal")
	}
	next, _ := m.Update(addResultMsg{gen: staleAddGen, added: []core.Download{{ID: "old"}}})
	m = next.(Model)
	if m.modal != modalAdd {
		t.Fatalf("stale addResultMsg should not close reopened add modal")
	}

	m, _ = sendKey(m, "esc")
	m, _ = sendKey(m, "s")
	staleSetGen := m.settings.saveGen
	m, _ = sendKey(m, "esc")
	m, _ = sendKey(m, "s")
	if m.modal != modalSettings {
		t.Fatalf("expected reopened settings modal")
	}
	next, _ = m.Update(settingsResultMsg{gen: staleSetGen, cfg: core.DefaultConfig("/tmp")})
	m = next.(Model)
	if m.modal != modalSettings {
		t.Fatalf("stale settingsResultMsg should not close reopened settings modal")
	}
}

func TestInspectorActionButtonsTabsBulkAndClearModal(t *testing.T) {
	cfg := core.DefaultConfig("/dl")
	svc := newFakeService(app.Snapshot{
		Config: cfg,
		Downloads: []core.Download{
			{
				ID:     "dl-fail",
				Title:  "Broken Video",
				Source: "https://example.com/broken.mp4",
				Dir:    "/dl",
				Engine: core.EngineYtDlp,
				Status: core.StatusFailed,
			},
			{
				ID:     "dl-active",
				Title:  "Live ISO",
				Source: "https://example.com/live.iso",
				Dir:    "/dl",
				Engine: core.EngineAria2,
				Status: core.StatusActive,
			},
			{
				ID:     "dl-done",
				Title:  "Finished Zip",
				Source: "https://example.com/done.zip",
				Dir:    "/dl",
				Engine: core.EngineAria2,
				Status: core.StatusCompleted,
			},
		},
	})
	m := NewModel(svc)
	m.width = 130
	m.height = 30
	m.inspectorOpen = true
	m.urlActive = false
	m.quickURLInput.Blur()

	viewPlain := sgrEscapeRe.ReplaceAllString(m.View(), "")
	for _, want := range []string{"[r Retry]", "[x Delete]", "[R Retry Failed]", "[X Clear]", "r retry", "x delete"} {
		if !strings.Contains(viewPlain, want) {
			t.Fatalf("expected view to contain %q:\n%s", want, viewPlain)
		}
	}

	tableW, sidebarW := m.splitPaneWidths(m.width)
	innerW := max(14, sidebarW-4)
	btns, _ := inspectorActionLayout(&svc.snap.Downloads[0], innerW)
	if len(btns) != 2 || btns[0].id != "r" || btns[1].id != "x" {
		t.Fatalf("unexpected inspector buttons for failed job: %+v", btns)
	}
	actionRowY := m.dashboardLayout().tablePaneStartRow + 4
	retryX := tableW + 1 + 2 + btns[0].start
	next, cmd := m.Update(tea.MouseMsg{X: retryX, Y: actionRowY, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = next.(Model)
	if cmd == nil {
		t.Fatalf("expected clicking [r Retry] to return a command")
	}
	_ = cmd()
	if len(svc.retriedIDs) != 1 || svc.retriedIDs[0] != "dl-fail" {
		t.Fatalf("expected Retry(dl-fail), got %v", svc.retriedIDs)
	}

	deleteX := tableW + 1 + 2 + btns[1].start
	next, _ = m.Update(tea.MouseMsg{X: deleteX, Y: actionRowY, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = next.(Model)
	if m.modal != modalDelete || m.del.id != "dl-fail" {
		t.Fatalf("expected clicking [x Delete] to open modalDelete for dl-fail, got modal=%v id=%q", m.modal, m.del.id)
	}
	m, _ = sendKey(m, "esc")

	m.selected = 1
	activeBtns, _ := inspectorActionLayout(&svc.snap.Downloads[1], innerW)
	if len(activeBtns) != 3 || activeBtns[0].id != "p" || activeBtns[1].id != "c" || activeBtns[2].id != "x" {
		t.Fatalf("unexpected inspector buttons for active job: %+v", activeBtns)
	}
	pauseX := tableW + 1 + 2 + activeBtns[0].start
	next, cmd = m.Update(tea.MouseMsg{X: pauseX, Y: actionRowY, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = next.(Model)
	if cmd == nil {
		t.Fatalf("expected clicking [p Pause] to return a command")
	}
	_ = cmd()
	if len(svc.pausedIDs) != 1 || svc.pausedIDs[0] != "dl-active" {
		t.Fatalf("expected Pause(dl-active), got %v", svc.pausedIDs)
	}

	_, tabBtns, _, showBtns, _ := m.tabActionButtonsLayout(m.width)
	if !showBtns || len(tabBtns) != 2 {
		t.Fatalf("expected 2 tab bulk buttons, got show=%v btns=%+v", showBtns, tabBtns)
	}
	next, cmd = m.Update(tea.MouseMsg{X: tabBtns[0].start, Y: m.dashboardLayout().tabsRow, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = next.(Model)
	if cmd == nil {
		t.Fatalf("expected clicking [R Retry Failed] to return a command")
	}
	_ = cmd()
	if svc.retryAllCalls != 1 {
		t.Fatalf("expected RetryAllFailed called once, got %d", svc.retryAllCalls)
	}

	next, _ = m.Update(tea.MouseMsg{X: tabBtns[1].start, Y: m.dashboardLayout().tabsRow, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = next.(Model)
	if m.modal != modalClear {
		t.Fatalf("expected clicking [X Clear] to open modalClear, got %v", m.modal)
	}
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
	m = next.(Model)
	if cmd != nil {
		_ = cmd()
	}
	if len(svc.clearedBatches) != 1 || len(svc.clearedBatches[0]) != 1 || svc.clearedBatches[0][0] != core.StatusCompleted {
		t.Fatalf("expected ClearByStatus(Completed), got %v", svc.clearedBatches)
	}

	m, _ = sendKey(m, "X")
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = next.(Model)
	if cmd != nil {
		_ = cmd()
	}
	if len(svc.clearedBatches) != 2 || len(svc.clearedBatches[1]) != 2 || svc.clearedBatches[1][0] != core.StatusFailed || svc.clearedBatches[1][1] != core.StatusCanceled {
		t.Fatalf("expected ClearByStatus(Failed, Canceled), got %v", svc.clearedBatches)
	}

	m, _ = sendKey(m, "X")
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	m = next.(Model)
	if cmd != nil {
		_ = cmd()
	}
	if len(svc.clearedBatches) != 3 || len(svc.clearedBatches[2]) != 3 {
		t.Fatalf("expected ClearByStatus(Completed, Failed, Canceled), got %v", svc.clearedBatches)
	}
}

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

func TestConsistentModalHeaders(t *testing.T) {
	svc := newFakeService(app.Snapshot{Config: core.Config{Theme: "tokyo"}})
	m := NewModel(svc)
	m.width = 100
	m.height = 30
	m.resizeInputs()

	m.initAddForm()
	m.modal = modalAdd
	addView := sgrEscapeRe.ReplaceAllString(m.View(), "")
	if !strings.Contains(addView, "◆ Add Download") {
		t.Fatalf("expected diamond header in Add modal:\n%s", addView)
	}

	m.formats.probe = core.ProbeResult{Title: "Sample Video"}
	m.modal = modalFormatPicker
	fmtView := sgrEscapeRe.ReplaceAllString(m.View(), "")
	if !strings.Contains(fmtView, "◆ Format Picker: Sample Video") {
		t.Fatalf("expected diamond header in Format Picker modal:\n%s", fmtView)
	}
}

func TestScrollableHelpModal(t *testing.T) {
	svc := newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")})
	m := NewModel(svc)
	m.width = 80
	m.height = 14
	m.urlActive = false
	m.quickURLInput.Blur()

	m, _ = sendKey(m, "?")
	if m.modal != modalHelp {
		t.Fatalf("expected help modal open")
	}
	viewTop := sgrEscapeRe.ReplaceAllString(m.renderHelpModal(m.height), "")
	if !strings.Contains(viewTop, "Keybindings (1-") {
		t.Fatalf("expected scroll range indicator in help modal header:\n%s", viewTop)
	}
	m, _ = sendKey(m, "j")
	if m.helpScroll != 1 {
		t.Fatalf("expected helpScroll to advance to 1, got %d", m.helpScroll)
	}
	m, _ = sendKey(m, "G")
	if m.helpScroll <= 1 {
		t.Fatalf("expected G to scroll help modal to bottom, got %d", m.helpScroll)
	}
	m, _ = sendKey(m, "g")
	if m.helpScroll != 0 {
		t.Fatalf("expected g to scroll help modal to top, got %d", m.helpScroll)
	}
}

func TestPaletteTabNavigation(t *testing.T) {
	svc := newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")})
	m := NewModel(svc)
	m.width = 100
	m.height = 24
	m.urlActive = false
	m.quickURLInput.Blur()

	m, _ = sendKey(m, ":")
	if m.modal != modalPalette {
		t.Fatalf("expected ':' to open palette modal")
	}
	m, _ = sendKey(m, "tab")
	if m.palette.cursor != 1 {
		t.Fatalf("expected tab to move palette cursor to 1, got %d", m.palette.cursor)
	}
	m, _ = sendKey(m, "shift+tab")
	if m.palette.cursor != 0 {
		t.Fatalf("expected shift+tab to move palette cursor back to 0, got %d", m.palette.cursor)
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
	m, _ = sendKey(m, "a")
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
	m, _ = sendKey(m, "a")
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
	m, _ = sendKey(m, "a")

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

func TestModalReopenPreservesActiveTheme(t *testing.T) {
	svc := newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")})
	m := NewModel(svc)
	m.applyTheme("dracula")
	want := stylesForTheme("dracula").inputText.GetForeground()

	m.initAddForm()
	if m.add.urlInput.TextStyle.GetForeground() != want ||
		m.add.dirInput.TextStyle.GetForeground() != want ||
		m.add.nameInput.TextStyle.GetForeground() != want {
		t.Error("add form inputs did not inherit active theme")
	}
	m.initSettingsForm()
	for i, ti := range m.settings.inputs {
		if ti.TextStyle.GetForeground() != want {
			t.Errorf("settings input %d did not inherit active theme", i)
		}
	}
	m.initPalette()
	if m.palette.input.TextStyle.GetForeground() != want {
		t.Error("palette input did not inherit active theme")
	}

	m.applyTheme("nord")
	nord := stylesForTheme("nord").inputText.GetForeground()
	if m.add.nameInput.TextStyle.GetForeground() != nord {
		t.Error("applyTheme must re-theme add name input")
	}
}
