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
	m.width = 120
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
	m = sendMouse(m, 10, tableRow0+1, tea.MouseButtonLeft)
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
	m = sendMouse(m, 10, tableRow0+1, tea.MouseButtonLeft)
	if !m.inspectorOpen {
		t.Fatalf("expected clicking already-selected row to open inspector")
	}

	m = sendMouse(m, 10, tableRow0, tea.MouseButtonWheelDown)
	if m.selected != 2 {
		t.Fatalf("expected wheel down on table to move selection to 2, got %d", m.selected)
	}
	m = sendMouse(m, 10, tableRow0, tea.MouseButtonWheelUp)
	m = sendMouse(m, 10, tableRow0, tea.MouseButtonWheelUp)
	if m.selected != 0 {
		t.Fatalf("expected wheel up twice on table to move selection to 0, got %d", m.selected)
	}

	tableW, _ := m.splitPaneWidths(m.width)
	inspX := tableW + 2
	inspY := tableRow0
	m = sendMouse(m, inspX, inspY, tea.MouseButtonWheelUp)
	if m.logScroll != 1 {
		t.Fatalf("expected wheel up over split inspector to scroll log to 1, got %d", m.logScroll)
	}
	m = sendMouse(m, inspX, inspY, tea.MouseButtonWheelDown)
	if m.logScroll != 0 {
		t.Fatalf("expected wheel down over split inspector to scroll log to 0, got %d", m.logScroll)
	}

	m.width = 90
	stackedInspY := m.dashboardLayout().inspectorStartRow + 1
	m = sendMouse(m, 10, stackedInspY, tea.MouseButtonWheelUp)
	if m.logScroll != 1 {
		t.Fatalf("expected wheel up over stacked inspector to scroll log to 1, got %d", m.logScroll)
	}
	m = sendMouse(m, 10, stackedInspY, tea.MouseButtonWheelDown)
	if m.logScroll != 0 {
		t.Fatalf("expected wheel down over stacked inspector to scroll log to 0, got %d", m.logScroll)
	}
	m.width = 120

	m, _ = sendKey(m, "esc")
	m, _ = sendKey(m, "s")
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
	if !strings.Contains(plain, "┃") {
		t.Fatalf("expected scrollbar thumb in overflowing table:\n%s", plain)
	}

	if idx, ok := m.tableRowToDownloadIndex(0); !ok || idx != 0 {
		t.Fatalf("expected row 0 to map to download 0, got %d (%v)", idx, ok)
	}
	if idx, ok := m.tableRowToDownloadIndex(1); !ok || idx != 0 {
		t.Fatalf("expected expanded subfile row 1 to map to download 0, got %d (%v)", idx, ok)
	}
	if idx, ok := m.tableRowToDownloadIndex(2); !ok || idx != 0 {
		t.Fatalf("expected expanded subfile row 2 to map to download 0, got %d (%v)", idx, ok)
	}
	if idx, ok := m.tableRowToDownloadIndex(3); !ok || idx != 1 {
		t.Fatalf("expected row 3 after expanded subfiles to map to download 1, got %d (%v)", idx, ok)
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

	if !m.compactPrompt() {
		t.Fatalf("expected compact prompt when downloads exist and quick URL bar is unfocused")
	}
	_, addStart, _ := m.quickURLBarLayout(m.width)
	promptRow := m.dashboardLayout().promptInputRow
	next, cmd := m.Update(tea.MouseMsg{X: addStart, Y: promptRow, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	m = next.(Model)
	if !m.urlActive {
		t.Fatalf("expected clicking + Add on compact prompt to focus URL bar")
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
	m.width = 120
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
	if m.styles.quickBtnHover.GetBackground() == m.styles.quickBtnIdle.GetBackground() {
		t.Fatalf("expected quickBtnHover style background to differ from quickBtnIdle")
	}

	segs, _ := m.tabSegments(m.width)
	tab2X := 1 + lipgloss.Width(segs[0]) + 2 + 1
	m = move(m, tab2X, m.dashboardLayout().tabsRow)
	if m.hover.kind != hoverTab || m.hover.tab != tabActive {
		t.Fatalf("expected hoverTab Active, got %+v", m.hover)
	}

	_, btns, _, showBtns, _ := m.tabActionButtonsLayout(m.width)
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
	m = move(m, 10, g.tableStartRow+1)
	if m.hover.kind != hoverTableRow || m.hover.rowIdx != 1 {
		t.Fatalf("expected hoverTableRow 1, got %+v", m.hover)
	}
	if !strings.Contains(sgrEscapeRe.ReplaceAllString(m.View(), ""), "▸") {
		t.Fatalf("expected hovered non-selected table row to show ▸ indicator")
	}

	_, sidebarW := m.splitPaneWidths(m.width)
	innerW := max(14, sidebarW-4)
	dl, _ := m.selectedDownload()
	placed, _ := inspectorActionLayout(&dl, innerW)
	inspX := g.tableW + 1 + 2 + placed[0].start + 1
	m = move(m, inspX, g.tablePaneStartRow+4)
	if m.hover.kind != hoverInspectorAction || m.hover.action != placed[0].id {
		t.Fatalf("expected hoverInspectorAction %q, got %+v", placed[0].id, m.hover)
	}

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
	m, _ = sendKey(m, "s")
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
	m.width = 120
	m.height = 30
	m.urlActive = false
	m.quickURLInput.Blur()

	actionLine := func() string {
		lines := strings.Split(sgrEscapeRe.ReplaceAllString(m.View(), ""), "\n")
		return lines[m.dashboardLayout().actionRow]
	}
	if m.dashboardLayout().tabsRow != 0 || m.dashboardLayout().actionRow != 1 {
		t.Fatalf("expected tabs row 0 and action row 1, got %d and %d", m.dashboardLayout().tabsRow, m.dashboardLayout().actionRow)
	}
	if !strings.Contains(actionLine(), "paused: 1") {
		t.Fatalf("expected paused count in action row, got %q", actionLine())
	}

	clickButton := func(b actionButton) tea.Cmd {
		next, _ := m.Update(tea.MouseMsg{X: b.start + 1, Y: m.dashboardLayout().actionRow, Action: tea.MouseActionMotion})
		m = next.(Model)
		if m.hover.kind != hoverQuickAction || m.hover.action != b.id {
			t.Fatalf("expected hoverQuickAction %q, got %+v", b.id, m.hover)
		}
		next, cmd := m.Update(tea.MouseMsg{X: b.start + 1, Y: m.dashboardLayout().actionRow, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
		m = next.(Model)
		return cmd
	}
	buttonByID := func(id string) actionButton {
		btns, _, ok := m.quickActionButtonsLayout(m.width)
		if !ok {
			t.Fatalf("expected quick action buttons to be visible")
		}
		for _, b := range btns {
			if b.id == id {
				return b
			}
		}
		t.Fatalf("expected button %q in %+v", id, btns)
		return actionButton{}
	}

	btns, _, ok := m.quickActionButtonsLayout(m.width)
	if !ok || len(btns) != 3 || btns[0].id != "p" || btns[1].id != "c" || btns[2].id != "x" {
		t.Fatalf("unexpected active quick action buttons: %+v", btns)
	}
	for _, label := range []string{"[p Pause]", "[c Cancel]", "[x Delete]"} {
		if !strings.Contains(actionLine(), label) {
			t.Fatalf("expected %q in action row, got %q", label, actionLine())
		}
	}
	if cmd := clickButton(buttonByID("p")); cmd != nil {
		_ = cmd()
	}
	if len(svc.pausedIDs) != 1 || svc.pausedIDs[0] != "active" {
		t.Fatalf("expected Pause(active) from action row, got %v", svc.pausedIDs)
	}
	if cmd := clickButton(buttonByID("c")); cmd != nil {
		_ = cmd()
	}
	if len(svc.canceledIDs) != 1 || svc.canceledIDs[0] != "active" {
		t.Fatalf("expected Cancel(active) from action row, got %v", svc.canceledIDs)
	}
	clickButton(buttonByID("x"))
	if m.modal != modalDelete || m.del.id != "active" {
		t.Fatalf("expected delete modal for active, got modal=%v id=%q", m.modal, m.del.id)
	}
	m, _ = sendKey(m, "esc")

	m.selected = 1
	btns, _, _ = m.quickActionButtonsLayout(m.width)
	if len(btns) != 3 || btns[0].id != "p" || !strings.Contains(actionLine(), "[p Resume]") {
		t.Fatalf("expected Resume button for paused job, got %+v in %q", btns, actionLine())
	}
	if cmd := clickButton(buttonByID("p")); cmd != nil {
		_ = cmd()
	}
	if len(svc.resumedIDs) != 1 || svc.resumedIDs[0] != "paused" {
		t.Fatalf("expected Resume(paused) from action row, got %v", svc.resumedIDs)
	}

	m.selected = 2
	btns, _, _ = m.quickActionButtonsLayout(m.width)
	if len(btns) != 2 || btns[0].id != "r" || btns[1].id != "x" {
		t.Fatalf("expected Retry and Delete for failed job, got %+v", btns)
	}
	if cmd := clickButton(buttonByID("r")); cmd != nil {
		_ = cmd()
	}
	if len(svc.retriedIDs) != 1 || svc.retriedIDs[0] != "failed" {
		t.Fatalf("expected Retry(failed) from action row, got %v", svc.retriedIDs)
	}

	m.selected = 3
	btns, _, _ = m.quickActionButtonsLayout(m.width)
	if len(btns) != 1 || btns[0].id != "x" || strings.Contains(actionLine(), "[c Cancel]") {
		t.Fatalf("expected only Delete for completed job, got %+v in %q", btns, actionLine())
	}

	m.inspectorOpen = true
	if btns, _, ok := m.quickActionButtonsLayout(m.width); ok || len(btns) != 0 {
		t.Fatalf("expected split inspector to deduplicate top quick actions, got %+v (ok=%v)", btns, ok)
	}
	if !strings.Contains(actionLine(), "paused: 1") {
		t.Fatalf("expected split inspector action row to retain paused status summary, got %q", actionLine())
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
	m.width = 104
	m.height = 30
	m.inspectorOpen = true
	l := m.dashboardLayout()
	innerW, _ := l.inspectorActionRelX(0)
	placed, _ := inspectorActionLayout(&dl, innerW)
	if len(placed) == 0 {
		t.Fatal("expected inspector action buttons")
	}
	actionY := l.inspectorActionRow() + l.inspectorActionRowOffset(m)
	actionX := l.tableW + 1 + 2 + placed[0].start + 1
	id, hit := l.hitInspectorAction(m, actionX, actionY)
	if !hit || id != placed[0].id {
		t.Fatalf("expected wrapped inspector action hit at (%d,%d) for %q, got id=%q hit=%v", actionX, actionY, placed[0].id, id, hit)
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
	m.width = 120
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
	if !lay.split {
		wantRow = lay.inspectorStartRow + 3 + merging
	}
	if wantRow < 0 || wantRow >= len(viewLines) || !strings.Contains(viewLines[wantRow], "[p Pause]") {
		t.Fatalf("expected [p Pause] on row %d when merging, got rows=%d line=%q", wantRow, len(viewLines), viewLines[max(0, min(wantRow, len(viewLines)-1))])
	}
}
