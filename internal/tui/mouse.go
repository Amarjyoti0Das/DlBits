package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func (m Model) hitTestHover(x, y int) hoverTarget {
	items := m.filteredDownloads()
	l := m.dashboardLayoutForHasItems(max(1, m.width), max(1, m.height), len(items) > 0)
	return m.hitTestHoverWithLayout(l, x, y, items)
}

func (m Model) hitTestHoverWithLayout(l dashboardLayout, x, y int, items []core.Download) hoverTarget {
	if l.promptRows > 0 && y == l.promptInputRow {
		if _, addStart, addEnd := m.quickURLBarLayout(l.w); addStart >= 0 && x >= addStart && x < addEnd {
			return hoverTarget{kind: hoverQuickAdd}
		}
	}
	if l.showTabsBar && y == l.tabsRow {
		if tab, ok := m.tabHitTest(l.w, x); ok {
			return hoverTarget{kind: hoverTab, tab: tab}
		}
		if actionID, ok := m.tabActionHitTestWithItems(l.w, x, items); ok {
			return hoverTarget{kind: hoverTabAction, action: actionID}
		}
		return hoverTarget{}
	}
	if l.showToolbar && y == l.toolbarRow {
		return m.toolbarHitTest(l.w, x)
	}
	if actionID, hit := l.hitInspectorActionWithItems(m, x, y, items); hit {
		return hoverTarget{kind: hoverInspectorAction, action: actionID}
	}
	if tabIdx, hit := l.hitInspectorTabWithItems(m, x, y, items); hit {
		return hoverTarget{kind: hoverInspectorTab, inspTab: tabIdx}
	}
	if m.searchBarVisible() && y == l.searchRow {
		return hoverTarget{kind: hoverSearchBar}
	}
	if l.navSidebar && x >= 0 && x < l.navSidebarW && y >= l.tablePaneStartRow && y < l.tablePaneEndRow {
		relY := y - l.tablePaneStartRow - boolRow(l.framed)
		paneContentH := l.tablePaneEndRow - l.tablePaneStartRow - l.tableFrameRows
		if relY == paneContentH-1 {
			return hoverTarget{kind: hoverNavSettings}
		}
		if hit := m.navSidebarHitTest(relY); hit.kind != hoverNone {
			return hit
		}
		return hoverTarget{}
	}
	if col, ok := l.hitTableHeaderWithCount(m, x, y, len(items)); ok {
		return hoverTarget{kind: hoverTableHeader, sortCol: col}
	}
	if y >= l.tableStartRow && y < l.tableEndRow && x >= l.tableStartX && (!l.split || x < l.drawerLeft()) {
		if idx, ok := m.tableRowToDownloadIndexWithItems(y-l.tableStartRow, items, l.tableBodyRows); ok {
			return hoverTarget{kind: hoverTableRow, rowIdx: idx}
		}
	}
	return hoverTarget{}
}

func (m Model) updateMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if msg.Action == tea.MouseActionMotion {
		if m.modal != modalNone {
			m.hover = hoverTarget{}
			return m, nil
		}
		m.hover = m.hitTestHover(msg.X, msg.Y)
		return m, nil
	}
	if msg.Action != tea.MouseActionPress {
		return m, nil
	}

	if m.modal != modalNone {
		return m.updateModalMouse(msg)
	}

	l := m.dashboardLayout()

	switch msg.Button {
	case tea.MouseButtonWheelUp:
		if l.overInspector(msg.X, msg.Y, m.inspectorOpen) {
			m.scrollInspectorLog(1)
			return m, nil
		}
		m.moveSelection(-1)
		return m, nil

	case tea.MouseButtonWheelDown:
		if l.overInspector(msg.X, msg.Y, m.inspectorOpen) {
			m.scrollInspectorLog(-1)
			return m, nil
		}
		m.moveSelection(1)
		return m, nil

	case tea.MouseButtonLeft:
		return m.handleDashboardLeftClick(l, msg.X, msg.Y)
	}

	return m, nil
}

func (m Model) handleDashboardLeftClick(l dashboardLayout, x, y int) (tea.Model, tea.Cmd) {
	m.clearToast()
	target := m.hitTestHoverWithLayout(l, x, y, m.filteredDownloads())
	m.hover = hoverTarget{}
	if l.promptRows > 0 && y >= l.promptStartRow && y < l.promptEndRow {
		m, _ = m.focusQuickURL()
		if target.kind == hoverQuickAdd {
			return m.submitQuickURL()
		}
		return m, nil
	}
	switch target.kind {
	case hoverTab, hoverNavTab:
		m.blurDashboardInputs()
		m.switchTab(target.tab)
		return m, nil
	case hoverNavEngine:
		m.blurDashboardInputs()
		m.engineFilter = target.engine
		m.resetSelection()
		return m, nil
	case hoverToolbarSort:
		m.blurDashboardInputs()
		m.cycleNextSort()
		return m, m.setToast("Sorted by "+m.sortLabel(), toastInfo)
	case hoverToolbarDensity:
		m.blurDashboardInputs()
		m.denseRows = !m.denseRows
		m.clampSelection()
		return m, nil
	case hoverToolbarInspector:
		m.blurDashboardInputs()
		return m.toggleInspector()
	case hoverToolbarClearFilter:
		m.blurDashboardInputs()
		m.tab = tabAll
		m.engineFilter = ""
		m.searchInput.SetValue("")
		m.resetSelection()
		return m, nil
	case hoverNavSettings:
		m.blurDashboardInputs()
		return m.openSettingsModal()
	case hoverTabAction:
		m.blurDashboardInputs()
		switch target.action {
		case "retry_all":
			return m.actionRetryAllFailed()
		case "clear":
			return m.actionClear()
		}
		return m, nil
	case hoverQuickAction, hoverInspectorAction:
		m.blurDashboardInputs()
		return m.executeInspectorAction(target.action)
	case hoverInspectorTab:
		m.blurDashboardInputs()
		m.inspectorTab = target.inspTab
		m.logScroll = 0
		return m, nil
	case hoverSearchBar:
		return m.focusSearch()
	case hoverTableHeader:
		m.blurDashboardInputs()
		m.setSort(target.sortCol)
		m.resetTableSelection()
		return m, m.setToast("Sorted by "+m.sortLabel(), toastInfo)
	case hoverTableRow:
		m.blurDashboardInputs()
		if target.rowIdx == m.selected {
			m.inspectorOpen = !m.inspectorOpen
		} else {
			m.selected = target.rowIdx
		}
		m.logScroll = 0
		m.clampSelection()
		return m, nil
	}
	if l.split && m.inspectorOpen && x < l.drawerLeft() && y >= l.tablePaneStartRow && y < l.tablePaneEndRow {
		m.inspectorOpen = false
		m.logScroll = 0
		return m, nil
	}
	if y >= l.tableStartRow && y < l.tableEndRow && x >= l.tableStartX && (!l.split || x < l.drawerLeft()) {
		m.blurDashboardInputs()
	}
	return m, nil
}

func (m Model) executeInspectorAction(actionID string) (tea.Model, tea.Cmd) {
	switch actionID {
	case "p":
		return m.actionTogglePause()
	case "c":
		return m.actionCancel()
	case "r":
		return m.actionRetry()
	case "x":
		return m.actionDelete()
	}
	return m, nil
}

func (m Model) updateModalMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	switch msg.Button {
	case tea.MouseButtonLeft:
		if left, top, boxW, boxH, ok := m.currentModalBounds(); ok {
			if msg.X < left || msg.X >= left+boxW || msg.Y < top || msg.Y >= top+boxH {
				return m.Update(tea.KeyMsg{Type: tea.KeyEsc})
			}
			if m.modal == modalPalette {
				return m.clickPalette(msg.Y, top)
			}
			if m.modal == modalFormatPicker {
				return m.clickFormatPicker(msg.Y, top)
			}
			if m.modal == modalSettings {
				return m.clickSettings(msg.X, msg.Y, left, top, boxW, boxH)
			}
		}
	case tea.MouseButtonWheelUp:
		m.scrollModal(-1)
	case tea.MouseButtonWheelDown:
		m.scrollModal(1)
	}
	return m, nil
}

func (m *Model) scrollModal(delta int) {
	switch m.modal {
	case modalFormatPicker:
		m.moveFormatCursor(delta)
	case modalSettings:
		m.moveSettingsFocus(delta)
	case modalAdd:
		m.moveAddFocus(delta)
	case modalPalette:
		m.movePaletteCursor(delta)
	case modalHelp:
		m.scrollHelp(delta)
	}
}

func (m Model) tableRowToDownloadIndex(relY int) (int, bool) {
	items := m.filteredDownloads()
	l := m.dashboardLayoutForHasItems(max(1, m.width), max(1, m.height), len(items) > 0)
	return m.tableRowToDownloadIndexWithItems(relY, items, l.tableBodyRows)
}

func (m Model) tableRowToDownloadIndexWithItems(relY int, items []core.Download, rows int) (int, bool) {
	if relY < 0 || len(items) == 0 {
		return 0, false
	}
	if relY >= rows {
		return 0, false
	}
	offset := clampInt(m.tableOffset, 0, len(items)-1)
	end := min(len(items), offset+rows)
	curRow := 0
	rh := m.rowHeight()
	for i := offset; i < end; i++ {
		if curRow >= rows {
			break
		}
		if relY >= curRow && relY < curRow+rh {
			return i, true
		}
		curRow += rh
	}
	return 0, false
}

func (m Model) tabHitTest(w, x int) (tabID, bool) {
	if x < 1 {
		return tabAll, false
	}
	segs, styled := m.tabSegments(w)
	gap := 1
	pad := 0
	if styled {
		pad = 2
	}
	col := 1
	for i, d := range dashboardTabDefs {
		end := col + lipgloss.Width(segs[i]) + pad
		if x >= col && x < end {
			return d.id, true
		}
		col = end + gap
	}
	return tabAll, false
}
