package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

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

	m, _ = sendKey(m, "ctrl+k")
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

	m, _ = sendKey(m, "ctrl+k")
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

	m, _ = sendKey(m, "ctrl+k")
	for _, r := range "theme" {
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = next.(Model)
	}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if m.themeName != "catppuccin" {
		t.Fatalf("expected palette theme command to cycle to catppuccin, got %q", m.themeName)
	}

	m, _ = sendKey(m, ",")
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
	for _, want := range []string{" r Retry ", " d Delete ", " Retry Failed ", " Clear ", "r retry", "d delete"} {
		if !strings.Contains(viewPlain, want) {
			t.Fatalf("expected view to contain %q:\n%s", want, viewPlain)
		}
	}

	g := m.dashboardLayout()
	innerW, actionRowY, actionOriginX := g.inspectorGeometry()
	btns, _ := inspectorActionLayout(&svc.snap.Downloads[0], innerW)
	if len(btns) != 2 || btns[0].id != "r" || btns[1].id != "x" {
		t.Fatalf("unexpected inspector buttons for failed job: %+v", btns)
	}
	retryX := actionOriginX + btns[0].start
	next, cmd := m.Update(tea.MouseMsg{X: retryX, Y: actionRowY, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = next.(Model)
	if cmd == nil {
		t.Fatalf("expected clicking [r Retry] to return a command")
	}
	_ = cmd()
	if len(svc.retriedIDs) != 1 || svc.retriedIDs[0] != "dl-fail" {
		t.Fatalf("expected Retry(dl-fail), got %v", svc.retriedIDs)
	}

	deleteX := actionOriginX + btns[1].start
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
	pauseX := actionOriginX + activeBtns[0].start
	next, cmd = m.Update(tea.MouseMsg{X: pauseX, Y: actionRowY, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = next.(Model)
	if cmd == nil {
		t.Fatalf("expected clicking [p Pause] to return a command")
	}
	_ = cmd()
	if len(svc.pausedIDs) != 1 || svc.pausedIDs[0] != "dl-active" {
		t.Fatalf("expected Pause(dl-active), got %v", svc.pausedIDs)
	}

	toolbarBtns := m.queueToolbarButtons(m.width)
	if len(toolbarBtns) < 2 || toolbarBtns[0].id != "retry_all" || toolbarBtns[1].id != "clear" {
		t.Fatalf("expected retry_all and clear buttons in queue toolbar, got %+v", toolbarBtns)
	}
	next, cmd = m.Update(tea.MouseMsg{X: toolbarBtns[0].start, Y: m.dashboardLayout().toolbarRow, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = next.(Model)
	if cmd == nil {
		t.Fatalf("expected clicking [R Retry Failed] to return a command")
	}
	_ = cmd()
	if svc.retryAllCalls != 1 {
		t.Fatalf("expected RetryAllFailed called once, got %d", svc.retryAllCalls)
	}

	next, _ = m.Update(tea.MouseMsg{X: toolbarBtns[1].start, Y: m.dashboardLayout().toolbarRow, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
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

	m, _ = sendKey(m, "D")
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = next.(Model)
	if cmd != nil {
		_ = cmd()
	}
	if len(svc.clearedBatches) != 2 || len(svc.clearedBatches[1]) != 2 || svc.clearedBatches[1][0] != core.StatusFailed || svc.clearedBatches[1][1] != core.StatusCanceled {
		t.Fatalf("expected ClearByStatus(Failed, Canceled), got %v", svc.clearedBatches)
	}

	m, _ = sendKey(m, "D")
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	m = next.(Model)
	if cmd != nil {
		_ = cmd()
	}
	if len(svc.clearedBatches) != 3 || len(svc.clearedBatches[2]) != 3 {
		t.Fatalf("expected ClearByStatus(Completed, Failed, Canceled), got %v", svc.clearedBatches)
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
	if !strings.Contains(addView, "\u25c6 Add Download") {
		t.Fatalf("expected diamond header in Add modal:\n%s", addView)
	}

	m.formats.probe = core.ProbeResult{Title: "Sample Video"}
	m.modal = modalFormatPicker
	fmtView := sgrEscapeRe.ReplaceAllString(m.View(), "")
	if !strings.Contains(fmtView, "\u25c6 Format Picker: Sample Video") {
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
	if !strings.Contains(viewTop, core.LabelShortcuts+" (1-") {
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
		if settingsFieldSpecs[i].isToggle {
			continue
		}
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
