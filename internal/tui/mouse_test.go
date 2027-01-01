package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestMouseInteractivity(t *testing.T) {
	svc := newFakeService(app.Snapshot{
		Config: core.DefaultConfig("/dl"),
		Downloads: []core.Download{
			{ID: "job-1", Title: "One", Status: core.StatusActive, LogTail: []string{"l1", "l2", "l3", "l4", "l5", "l6"}},
			{ID: "job-2", Title: "Two", Status: core.StatusQueued},
			{ID: "job-3", Title: "Three", Status: core.StatusCompleted},
		},
	})
	m := NewModel(svc)
	m.width = 100
	m.height = 30

	segs, _ := m.tabSegments(m.width)
	tab2X := 1 + lipgloss.Width(segs[0]) + 2 + 1
	m = sendMouse(m, tab2X, m.dashboardLayout().tabsRow, tea.MouseButtonLeft)
	if m.tab != tabActive {
		t.Fatalf("expected clicking second tab to switch to Active, got %v", m.tab)
	}

	tab1X := 1
	m = sendMouse(m, tab1X, m.dashboardLayout().tabsRow, tea.MouseButtonLeft)
	if m.tab != tabAll {
		t.Fatalf("expected clicking first tab to switch to All, got %v", m.tab)
	}

	m, _ = sendKey(m, "/")
	if !m.searchActive {
		t.Fatalf("expected '/' to activate search")
	}
	m = sendMouse(m, 5, m.dashboardLayout().searchRow, tea.MouseButtonLeft)
	if !m.searchActive {
		t.Fatalf("expected clicking search row to keep search active")
	}

	tableRow0 := m.dashboardLayout().tableStartRow
	tableClickX := m.dashboardLayout().tableStartX + 10
	m = sendMouse(m, tableClickX, tableRow0+m.rowHeight(), tea.MouseButtonLeft)
	if m.searchActive {
		t.Fatalf("expected clicking table row to blur search")
	}
	if m.selected != 1 {
		t.Fatalf("expected clicking row 1 to select index 1, got %d", m.selected)
	}
	if m.inspectorOpen {
		t.Fatalf("expected selecting new row not to open inspector")
	}

	tableRow0 = m.dashboardLayout().tableStartRow
	m = sendMouse(m, tableClickX, tableRow0+m.rowHeight(), tea.MouseButtonLeft)
	if !m.inspectorOpen {
		t.Fatalf("expected clicking already-selected row to open inspector")
	}

	m = sendMouse(m, tableClickX, tableRow0, tea.MouseButtonWheelDown)
	if m.selected != 2 {
		t.Fatalf("expected wheel down on table to move selection to 2, got %d", m.selected)
	}
	m = sendMouse(m, tableClickX, tableRow0, tea.MouseButtonWheelUp)
	m = sendMouse(m, tableClickX, tableRow0, tea.MouseButtonWheelUp)
	if m.selected != 0 {
		t.Fatalf("expected wheel up twice on table to move selection to 0, got %d", m.selected)
	}

	g := m.dashboardLayout()
	inspX := g.tableStartX + g.tableW + 2
	inspY := tableRow0
	m = sendMouse(m, inspX, inspY, tea.MouseButtonWheelUp)
	if m.logScroll != 0 {
		t.Fatalf("expected wheel up over split inspector not to scroll global log, got %d", m.logScroll)
	}
	m = sendMouse(m, inspX, inspY, tea.MouseButtonWheelDown)
	if m.logScroll != 0 {
		t.Fatalf("expected wheel down over split inspector not to scroll global log, got %d", m.logScroll)
	}

	m.width = 90
	stackedInspY := m.dashboardLayout().inspectorStartRow + 1
	m = sendMouse(m, 10, stackedInspY, tea.MouseButtonWheelUp)
	if m.logScroll != 0 {
		t.Fatalf("expected wheel up over stacked inspector not to scroll global log, got %d", m.logScroll)
	}
	m = sendMouse(m, 10, stackedInspY, tea.MouseButtonWheelDown)
	if m.logScroll != 0 {
		t.Fatalf("expected wheel down over stacked inspector to scroll log to 0, got %d", m.logScroll)
	}
	m.width = 120

	m, _ = sendKey(m, "esc")
	m, _ = sendKey(m, ",")
	m = sendMouse(m, 20, 10, tea.MouseButtonWheelDown)
	if m.settings.focus != 1 {
		t.Fatalf("expected wheel down in settings modal to move focus to 1, got %d", m.settings.focus)
	}
	m = sendMouse(m, 20, 10, tea.MouseButtonWheelUp)
	if m.settings.focus != 0 {
		t.Fatalf("expected wheel up in settings modal to move focus to 0, got %d", m.settings.focus)
	}
}

func TestSettingsModalClickToFocus(t *testing.T) {
	svc := newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")})
	m := NewModel(svc)
	m.width = 100
	m.height = 30
	m.resizeInputs()
	m.initSettingsForm()
	m.modal = modalSettings
	m.settings.showAdvanced = true
	m.syncSettingsFocus()
	m.clampSettingsOffset()

	box := m.renderSettingsModal(m.height)
	boxW := m.modalBoxWidth()
	boxH := lipgloss.Height(box)
	left := (m.width - boxW) / 2
	top := (m.height - boxH) / 2
	lines := strings.Split(sgrEscapeRe.ReplaceAllString(box, ""), "\n")
	themeRow := -1
	for i, line := range lines {
		if strings.Contains(line, "Theme:") {
			themeRow = i
			break
		}
	}
	if themeRow < 0 {
		t.Fatalf("expected Theme row in settings modal:\n%s", strings.Join(lines, "\n"))
	}
	m = sendMouse(m, left+10, top+themeRow, tea.MouseButtonLeft)
	if m.settings.focus != setFieldTheme {
		t.Fatalf("expected clicking Theme row to focus %d, got %d", setFieldTheme, m.settings.focus)
	}
	m = sendMouse(m, left+10, top, tea.MouseButtonLeft)
	if m.settings.focus != setFieldTheme {
		t.Fatalf("expected clicking modal border not to change focus, got %d", m.settings.focus)
	}
}

func TestQuickURLBarMouseAdd(t *testing.T) {
	svc := newFakeService(app.Snapshot{
		Config: core.DefaultConfig("/dl"),
	})
	m := NewModel(svc)
	m.width = 100
	m.height = 30
	m.resizeInputs()

	_, addStart, addEnd := m.quickURLBarLayout(m.width)
	promptInputRow := m.dashboardLayout().promptInputRow
	view := sgrEscapeRe.ReplaceAllString(m.View(), "")
	urlLine := strings.Split(view, "\n")[promptInputRow]
	sliceCols := func(line string, start, end int) string {
		var b strings.Builder
		col := 0
		for _, r := range line {
			rw := lipgloss.Width(string(r))
			if col >= start && col < end {
				b.WriteRune(r)
			}
			col += rw
		}
		return b.String()
	}
	if strings.Contains(urlLine, "  Paste  ") || strings.Contains(urlLine, "Paste  + Add") {
		t.Fatalf("expected Paste button to be removed, got %q", urlLine)
	}
	if got := sliceCols(urlLine, addStart, addEnd); got != " + Add " {
		t.Fatalf("expected padded + Add button at cols %d:%d, got %q in %q", addStart, addEnd, got, urlLine)
	}

	m.quickURLInput.SetValue("https://example.com/added.tar.gz")
	next, cmd := m.Update(tea.MouseMsg{X: addStart + 1, Y: promptInputRow, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = next.(Model)
	if m.modal != modalAdd {
		t.Fatalf("expected add modal after clicking + Add, got %v", m.modal)
	}
	_ = cmd
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if cmd == nil {
		t.Fatalf("expected Enter in add popup to submit")
	}
	next, _ = m.Update(cmd())
	m = next.(Model)

	svc.mu.Lock()
	defer svc.mu.Unlock()
	if len(svc.addedReqs) != 1 || svc.addedReqs[0].Input != "https://example.com/added.tar.gz" {
		t.Fatalf("unexpected add requests after mouse + Add: %+v", svc.addedReqs)
	}
}

func TestTableScrollbarAndExpandedSubfileHitTest(t *testing.T) {
	downloads := make([]core.Download, 0, 20)
	for i := 0; i < 20; i++ {
		downloads = append(downloads, core.Download{
			ID:     fmt.Sprintf("dl-%d", i),
			Title:  fmt.Sprintf("Item %d", i),
			Status: core.StatusQueued,
		})
	}
	downloads[0].Subfiles = []core.Subfile{
		{Title: "part1.bin", Status: core.StatusQueued},
		{Title: "part2.bin", Status: core.StatusQueued},
	}
	svc := newFakeService(app.Snapshot{
		Config:    core.DefaultConfig("/dl"),
		Downloads: downloads,
	})
	m := NewModel(svc)
	m.width = 100
	m.height = 18
	m.urlActive = false
	m.quickURLInput.Blur()

	plain := sgrEscapeRe.ReplaceAllString(m.renderTable(100), "")
	if !strings.Contains(plain, "\u258e") {
		t.Fatalf("expected scrollbar thumb in overflowing table:\n%s", plain)
	}

	rh := m.rowHeight()
	if idx, ok := m.tableRowToDownloadIndex(0); !ok || idx != 0 {
		t.Fatalf("expected row 0 to map to download 0, got %d (%v)", idx, ok)
	}
	if idx, ok := m.tableRowToDownloadIndex(rh); !ok || idx != 1 {
		t.Fatalf("expected row %d to map to download 1, got %d (%v)", rh, idx, ok)
	}
	if idx, ok := m.tableRowToDownloadIndex(rh * 2); !ok || idx != 2 {
		t.Fatalf("expected row %d to map to download 2, got %d (%v)", rh*2, idx, ok)
	}
}

func TestPaddedTabHitTest(t *testing.T) {
	svc := newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")})
	m := NewModel(svc)
	m.width = 100
	m.height = 24
	if tab, ok := m.tabHitTest(100, 1); !ok || tab != tabAll {
		t.Fatalf("expected x=1 to hit All Tasks tab, got %v (%v)", tab, ok)
	}
	segs, styled := m.tabSegments(100)
	if !styled {
		t.Fatal("expected styled tab segments at width 100")
	}
	nextX := 1 + lipgloss.Width(segs[0]) + 2 + 1
	if tab, ok := m.tabHitTest(100, nextX); !ok || tab != tabActive {
		t.Fatalf("expected x=%d to hit Running tab pill, got %v (%v)", nextX, tab, ok)
	}
}

func TestCompactPromptMouseClickAdd(t *testing.T) {
	svc := newFakeService(app.Snapshot{
		Config:    core.DefaultConfig("/dl"),
		Downloads: []core.Download{{ID: "d1", Title: "Existing", Status: core.StatusCompleted}},
	})
	m := NewModel(svc)
	m.width = 100
	m.height = 30
	m.resizeInputs()

	if m.promptRowCount() != 1 {
		t.Fatalf("expected always-visible single-line omnibox prompt, got %d", m.promptRowCount())
	}
	m, _ = sendKey(m, "ctrl+l")
	if !m.urlActive {
		t.Fatalf("expected pressing u to open and focus quick URL bar")
	}
	_, addStart, _ := m.quickURLBarLayout(m.width)
	promptRow := m.dashboardLayout().promptInputRow
	next, cmd := m.Update(tea.MouseMsg{X: addStart, Y: promptRow, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = next.(Model)
	if !m.urlActive {
		t.Fatalf("expected clicking + Add on prompt to keep URL bar focused")
	}
	if cmd == nil {
		t.Fatalf("expected clicking + Add on compact prompt at col %d to return toast cmd", addStart)
	}
	if m.toast.kind != toastError {
		t.Fatalf("expected empty-URL error toast from compact prompt + Add click, got %+v", m.toast)
	}
	m.quickURLInput.SetValue("https://example.com/compact.bin")
	g := m.dashboardLayout()
	_, addStart, _ = m.quickURLBarLayout(m.width)
	next, cmd = m.Update(tea.MouseMsg{X: addStart + 1, Y: g.promptInputRow, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = next.(Model)
	if m.modal != modalAdd {
		t.Fatalf("expected add modal after clicking + Add, got %v", m.modal)
	}
	_ = cmd
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if cmd == nil {
		t.Fatalf("expected Enter in add popup to submit")
	}
	next, _ = m.Update(cmd())
	m = next.(Model)

	svc.mu.Lock()
	defer svc.mu.Unlock()
	if len(svc.addedReqs) != 1 || svc.addedReqs[0].Input != "https://example.com/compact.bin" {
		t.Fatalf("unexpected add requests from compact prompt + Add click: %+v", svc.addedReqs)
	}
}

func TestMouseHoverHighlightsAllClickables(t *testing.T) {
	cfg := core.DefaultConfig("/dl")
	cfg.Theme = "tokyo"
	svc := newFakeService(app.Snapshot{
		Config: cfg,
		Downloads: []core.Download{
			{ID: "job-1", Title: "One", Status: core.StatusActive},
			{ID: "job-2", Title: "Two", Status: core.StatusFailed},
		},
	})
	m := NewModel(svc)
	m.width = 100
	m.height = 30
	m.inspectorOpen = true
	m.searchInput.SetValue("job")
	m.resizeInputs()

	move := func(cur Model, x, y int) Model {
		next, _ := cur.Update(tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionMotion})
		return next.(Model)
	}

	if m.styles.hoverTab.GetBackground() == m.styles.inactiveTab.GetBackground() {
		t.Fatalf("expected hoverTab style background to differ from inactiveTab")
	}
	if m.styles.chipHover.GetBackground() == m.styles.chipPrimary.GetBackground() {
		t.Fatalf("expected chipHover style background to differ from chipPrimary")
	}
	if m.styles.chipDangerHover.GetBackground() == m.styles.chipDanger.GetBackground() {
		t.Fatalf("expected chipDangerHover style background to differ from chipDanger")
	}
	if m.styles.quickBtnReady.GetBackground() == m.styles.quickBtnIdle.GetBackground() {
		t.Fatalf("expected quickBtnReady style background to differ from quickBtnIdle")
	}

	segs, _ := m.tabSegments(m.width)
	tab2X := 1 + lipgloss.Width(segs[0]) + 2 + 1
	m = move(m, tab2X, m.dashboardLayout().tabsRow)
	if m.hover.kind != hoverTab || m.hover.tab != tabActive {
		t.Fatalf("expected hoverTab Active, got %+v", m.hover)
	}

	tabLayout := m.tabActionButtonsLayout(m.width)
	btns, showBtns := tabLayout.buttons, tabLayout.showButtons
	if !showBtns || len(btns) == 0 {
		t.Fatalf("expected visible tab action buttons")
	}
	m = move(m, btns[0].start+1, m.dashboardLayout().tabsRow)
	if m.hover.kind != hoverTabAction || m.hover.action != btns[0].id {
		t.Fatalf("expected hoverTabAction %q, got %+v", btns[0].id, m.hover)
	}

	m = move(m, 5, m.dashboardLayout().searchRow)
	if m.hover.kind != hoverSearchBar {
		t.Fatalf("expected hoverSearchBar, got %+v", m.hover)
	}

	g := m.dashboardLayout()
	m = move(m, g.tableStartX+10, g.tableStartRow+m.rowHeight())
	if m.hover.kind != hoverTableRow || m.hover.rowIdx != 1 {
		t.Fatalf("expected hoverTableRow 1, got %+v", m.hover)
	}
	if !strings.Contains(sgrEscapeRe.ReplaceAllString(m.View(), ""), "\u25b8") {
		t.Fatalf("expected hovered non-selected table row to show \u25b8 indicator")
	}

	innerW, actionRowY, actionOriginX := g.inspectorGeometry()
	dl, _ := m.selectedDownload()
	placed, _ := inspectorActionLayout(&dl, innerW)
	inspX := actionOriginX + placed[0].start + 1
	m = move(m, inspX, actionRowY)
	if m.hover.kind != hoverInspectorAction || m.hover.action != placed[0].id {
		t.Fatalf("expected hoverInspectorAction %q, got %+v", placed[0].id, m.hover)
	}

	m, _ = sendKey(m, "ctrl+l")
	g = m.dashboardLayout()
	_, addStart, _ := m.quickURLBarLayout(m.width)
	m = move(m, addStart+1, g.promptInputRow)
	if m.hover.kind != hoverQuickAdd {
		t.Fatalf("expected hoverQuickAdd, got %+v", m.hover)
	}

	m = move(m, 0, 0)
	if m.hover.kind != hoverNone {
		t.Fatalf("expected moving off clickables to clear hover, got %+v", m.hover)
	}

	m = move(m, addStart+1, g.promptInputRow)
	if m.hover.kind != hoverQuickAdd {
		t.Fatalf("expected hoverQuickAdd before opening modal, got %+v", m.hover)
	}
	m.modal = modalHelp
	m = move(m, addStart+1, g.promptInputRow)
	if m.hover.kind != hoverNone {
		t.Fatalf("expected modal open to clear hover on mouse motion, got %+v", m.hover)
	}
}

func TestModalMouseWheelScrolling(t *testing.T) {
	svc := newFakeService(app.Snapshot{Config: core.DefaultConfig("/tmp")})
	m := NewModel(svc)
	m.width = 100
	m.height = 16
	m.resizeInputs()

	m, _ = sendKey(m, "esc")
	m, _ = sendKey(m, ",")
	if m.settings.focus != 0 {
		t.Fatalf("expected initial settings focus 0, got %d", m.settings.focus)
	}
	next, _ := m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown})
	m = next.(Model)
	if m.settings.focus != 1 {
		t.Fatalf("expected wheel down in settings to move focus to 1, got %d", m.settings.focus)
	}
	next, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelUp})
	m = next.(Model)
	if m.settings.focus != 0 {
		t.Fatalf("expected wheel up in settings to move focus back to 0, got %d", m.settings.focus)
	}

	m, _ = sendKey(m, "esc")
	m, _ = sendKey(m, "?")
	next, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelDown})
	m = next.(Model)
	if m.helpScroll != 1 {
		t.Fatalf("expected wheel down in help modal to scroll to 1, got %d", m.helpScroll)
	}
	next, _ = m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelUp})
	m = next.(Model)
	if m.helpScroll != 0 {
		t.Fatalf("expected wheel up in help modal to scroll back to 0, got %d", m.helpScroll)
	}
}

func TestQuickActionRowHoverAndClick(t *testing.T) {
	svc := newFakeService(app.Snapshot{
		Config: core.DefaultConfig("/dl"),
		Health: core.EngineHealth{Aria2Available: true, YtDlpAvailable: true, FFmpegAvailable: true},
		Downloads: []core.Download{
			{ID: "active", Title: "Active", Status: core.StatusActive},
			{ID: "paused", Title: "Paused", Status: core.StatusPaused},
			{ID: "failed", Title: "Failed", Status: core.StatusFailed},
			{ID: "done", Title: "Done", Status: core.StatusCompleted},
		},
	})
	m := NewModel(svc)
	m.width = 100
	m.height = 30
	m.urlActive = false
	m.quickURLInput.Blur()

	g := m.dashboardLayout()
	if g.promptInputRow != 0 || g.actionRow != -1 {
		t.Fatalf("expected omnibox at row 0 and actionRow=-1, got prompt=%d action=%d", g.promptInputRow, g.actionRow)
	}
	if g.tabsRow < 0 {
		t.Fatalf("expected narrow tabs bar visible when nav sidebar is hidden")
	}

	m.inspectorOpen = true
	g = m.dashboardLayout()
	if g.actionRow != -1 {
		t.Fatalf("expected no standalone action bar with split inspector open, got actionRow=%d", g.actionRow)
	}
	btns := m.queueToolbarButtons(m.width)
	if len(btns) == 0 || btns[0].id != "retry_all" {
		t.Fatalf("expected batch action buttons in queue toolbar, got %+v", btns)
	}
	retryBtn := btns[0]
	next, _ := m.Update(tea.MouseMsg{X: retryBtn.start + 1, Y: g.toolbarRow, Action: tea.MouseActionMotion})
	m = next.(Model)
	if m.hover.kind != hoverTabAction || m.hover.action != retryBtn.id {
		t.Fatalf("expected hoverTabAction %q, got %+v", retryBtn.id, m.hover)
	}
	next, cmd := m.Update(tea.MouseMsg{X: retryBtn.start + 1, Y: g.toolbarRow, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = next.(Model)
	if cmd != nil {
		_ = cmd()
	}
	if svc.retryAllCalls != 1 {
		t.Fatalf("expected RetryAllFailed called once from top tab bar, got %d", svc.retryAllCalls)
	}
}

func TestInspectorAdaptiveHeaderAndHitTest(t *testing.T) {
	dl := core.Download{
		ID:     "long-job",
		Title:  "Very Long Download Title That Should Not Crush In Narrow Sidebar",
		Status: core.StatusActive,
		Engine: core.EngineAria2,
	}
	if !inspectorUsesTwoLineHeader(&dl, 34) {
		t.Fatal("expected narrow sidebar with long title to wrap inspector header to two lines")
	}
	if inspectorUsesTwoLineHeader(&dl, 80) {
		t.Fatal("expected wide pane to keep inspector header on one line")
	}

	svc := newFakeService(app.Snapshot{
		Config:    core.DefaultConfig("/dl"),
		Downloads: []core.Download{dl},
	})
	m := NewModel(svc)
	m.width = splitInspectorThreshold
	m.height = 30
	m.inspectorOpen = true
	l := m.dashboardLayout()
	innerW, actionY, originX := l.inspectorGeometry()
	placed, _ := inspectorActionLayout(&dl, innerW)
	if len(placed) == 0 {
		t.Fatal("expected inspector action buttons")
	}
	actionY += l.inspectorActionRowOffset(m)
	actionX := originX + placed[0].start + 1
	id, hit := l.hitInspectorAction(m, actionX, actionY)
	if !hit || id != placed[0].id {
		t.Fatalf("expected wrapped inspector action hit at (%d,%d) for %q, got id=%q hit=%v", actionX, actionY, placed[0].id, id, hit)
	}
}

func TestSplitInspectorThresholdAndStaggeredColumns(t *testing.T) {
	m := NewModel(newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")}))
	m.inspectorOpen = true
	if m.isSplitInspector(104) || m.isSplitInspector(111) {
		t.Fatal("expected split inspector disabled below threshold 112")
	}
	if !m.isSplitInspector(112) {
		t.Fatal("expected split inspector enabled at threshold 112")
	}

	cases := []struct {
		innerW     int
		showBar    bool
		showSpeed  bool
		showSize   bool
		showEngine bool
	}{
		{50, false, false, false, false},
		{60, true, false, false, false},
		{76, true, true, false, false},
		{94, true, true, true, false},
		{108, true, true, true, true},
	}
	for _, tc := range cases {
		col := m.tableColumnLayout(tc.innerW, 5, 10)
		if col.showBar != tc.showBar || col.showSpeedETA != tc.showSpeed || col.showSize != tc.showSize || col.showEngine != tc.showEngine {
			t.Fatalf("width %d: got bar=%v speed=%v size=%v eng=%v", tc.innerW, col.showBar, col.showSpeedETA, col.showSize, col.showEngine)
		}
		m.height = 24
		if tc.showSize {
			if sortCol, ok := m.tableHeaderHitTestWithCount(tc.innerW, col.sizeStart, 5, 10); !ok || sortCol != sortSize {
				t.Fatalf("width %d: expected size header hit at x=%d, got %v %v", tc.innerW, col.sizeStart, sortCol, ok)
			}
		}
		if tc.showSpeed {
			if sortCol, ok := m.tableHeaderHitTestWithCount(tc.innerW, col.speedStart, 5, 10); !ok || sortCol != sortSpeed {
				t.Fatalf("width %d: expected speed header hit at x=%d, got %v %v", tc.innerW, col.speedStart, sortCol, ok)
			}
		}
		if tc.showBar {
			if sortCol, ok := m.tableHeaderHitTestWithCount(tc.innerW, col.barStart, 5, 10); !ok || sortCol != sortProgress {
				t.Fatalf("width %d: expected progress header hit at x=%d, got %v %v", tc.innerW, col.barStart, sortCol, ok)
			}
		}
	}
}

func TestTopBarTabLabelTiers(t *testing.T) {
	svc := newFakeService(app.Snapshot{
		Config: core.DefaultConfig("/dl"),
		Downloads: []core.Download{
			{ID: "a", Status: core.StatusActive},
			{ID: "b", Status: core.StatusPaused},
			{ID: "c", Status: core.StatusCompleted},
			{ID: "d", Status: core.StatusFailed},
		},
	})
	m := NewModel(svc)
	m.width = 120
	m.height = 24

	fullCounts, styled := m.tabSegments(100)
	if !styled || fullCounts[0] != "All Tasks (4)" || fullCounts[1] != "Running (1)" || fullCounts[2] != "Pending (1)" || fullCounts[3] != "Completed (1)" || fullCounts[4] != "Failed (1)" {
		t.Fatalf("unexpected full tab labels at width 100: %v (%v)", fullCounts, styled)
	}
	full, styled := m.tabSegments(60)
	if !styled || full[0] != "All Tasks" || full[2] != "Pending" || full[3] != "Completed" {
		t.Fatalf("unexpected count-free tab labels at width 60: %v (%v)", full, styled)
	}
	short, styled := m.tabSegments(40)
	if !styled || short[0] != "All" || short[1] != "Run" || short[2] != "Pend" || short[3] != "Done" || short[4] != "Fail" {
		t.Fatalf("unexpected short tab labels at width 40: %v (%v)", short, styled)
	}
	if _, styled := m.tabSegments(25); styled {
		t.Fatal("expected unstyled tab fallback at width 25")
	}

	for _, w := range []int{100, 60, 40} {
		segs, ok := m.tabSegments(w)
		if !ok {
			t.Fatalf("expected styled tabs at width %d", w)
		}
		col := 1
		for i, d := range dashboardTabDefs {
			end := col + lipgloss.Width(segs[i]) + 2
			got, hit := m.tabHitTest(w, col+1)
			if !hit || got != d.id {
				t.Fatalf("width %d x=%d: expected tab %v, got %v (%v)", w, col+1, d.id, got, hit)
			}
			col = end + 1
		}
	}
}

func TestInspectorActionRowOffsetAccountsForMerging(t *testing.T) {
	svc := newFakeService(app.Snapshot{
		Downloads: []core.Download{
			{ID: "m1", Title: "video.mp4", Engine: core.EngineYtDlp, Status: core.StatusActive, IsMerging: false},
		},
	})
	m := NewModel(svc)
	m.width = 100
	m.height = 30
	m.inspectorOpen = true
	m.selected = 0
	lay := m.dashboardLayout()
	base := lay.inspectorActionRowOffset(m)

	svc.mu.Lock()
	svc.snap.Downloads[0].IsMerging = true
	svc.mu.Unlock()
	m.snap = svc.Snapshot()
	merging := lay.inspectorActionRowOffset(m)
	if merging != base+2 {
		t.Fatalf("expected merging offset %d, got %d", base+2, merging)
	}
	viewLines := strings.Split(sgrEscapeRe.ReplaceAllString(m.View(), ""), "\n")
	wantRow := lay.inspectorActionRow() + merging
	if wantRow < 0 || wantRow >= len(viewLines) || !strings.Contains(viewLines[wantRow], " p Pause ") {
		t.Fatalf("expected p Pause on row %d when merging, got rows=%d line=%q", wantRow, len(viewLines), viewLines[max(0, min(wantRow, len(viewLines)-1))])
	}
}

func TestFormatPickerClickSelectsRow(t *testing.T) {
	svc := newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")})
	m := NewModel(svc)
	m.width = 100
	m.height = 30
	m.initAddForm()
	m.formats.probe = core.ProbeResult{
		Title: "Clip",
		Formats: []core.MediaFormat{
			{FormatID: "18", Ext: "mp4", Resolution: "640x360"},
			{FormatID: "22", Ext: "mp4", Resolution: "1280x720"},
		},
	}
	m.modal = modalFormatPicker

	left, top, _, _, ok := m.currentModalBounds()
	if !ok {
		t.Fatal("expected format picker bounds")
	}
	next, _ := m.Update(tea.MouseMsg{
		X:      left + 4,
		Y:      top + modalFrameHeaderRows + 2,
		Button: tea.MouseButtonLeft,
		Action: tea.MouseActionPress,
	})
	got := next.(Model)
	if got.modal != modalAdd {
		t.Fatalf("expected clicking format row to return to modalAdd, got %v", got.modal)
	}
	if got.add.formatID != "22" || got.add.preset != core.PresetCustom {
		t.Fatalf("expected format 22 selected, got id=%q preset=%q", got.add.formatID, got.add.preset)
	}
}

func TestSettingsClickTogglesBooleanField(t *testing.T) {
	svc := newFakeService(app.Snapshot{Config: core.DefaultConfig("/dl")})
	m := NewModel(svc)
	m.width = 100
	m.height = 30
	m.initSettingsForm()
	m.modal = modalSettings
	before := m.settings.subtitles

	left, top, _, _, ok := m.currentModalBounds()
	if !ok {
		t.Fatal("expected settings modal bounds")
	}
	vp := m.settingsViewport(m.height)
	targetRelY := -1
	for relY, field := range vp.fieldAt {
		if field == setFieldYtDlpSubtitles {
			targetRelY = relY
			break
		}
	}
	if targetRelY < 0 {
		t.Fatal("expected subtitles field visible in settings viewport")
	}
	next, _ := m.Update(tea.MouseMsg{
		X:      left + 4,
		Y:      top + modalFrameHeaderRows + targetRelY,
		Button: tea.MouseButtonLeft,
		Action: tea.MouseActionPress,
	})
	got := next.(Model)
	if got.settings.focus != setFieldYtDlpSubtitles {
		t.Fatalf("expected focus on subtitles field, got %d", got.settings.focus)
	}
	if got.settings.subtitles == before {
		t.Fatalf("expected clicking subtitles toggle to flip from %v", before)
	}
}

func TestSelectedRowLeadingCursorSharesBackground(t *testing.T) {
	cfg := core.DefaultConfig("/dl")
	cfg.Theme = "tokyo"
	svc := newFakeService(app.Snapshot{
		Config: cfg,
		Downloads: []core.Download{
			{ID: "job-1", Title: "Alpha", Status: core.StatusActive, Engine: core.EngineAria2},
		},
	})
	m := NewModel(svc)
	col := m.tableColumnLayout(80, 1, 10)
	row := m.renderDownloadRow(svc.snap.Downloads[0], true, false, col)
	wantBg := m.styles.rowSelectedBg.Inherit(m.styles.selectedBar).Render("\u258e")
	if !strings.Contains(row, wantBg) {
		t.Fatalf("expected selected cursor to inherit rowSelectedBg, got %q", row)
	}
}
