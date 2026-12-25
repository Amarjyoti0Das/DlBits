package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func (l dashboardLayout) overInspector(x, y int, inspectorOpen bool) bool {
	return (l.split && x > l.tableW && y >= l.tablePaneStartRow && y < l.tablePaneEndRow) ||
		(!l.split && inspectorOpen && y >= l.inspectorStartRow && y < l.inspectorEndRow)
}

func (l dashboardLayout) inspectorActionRowOffset(m Model) int {
	return l.inspectorActionRowOffsetWithItems(m, m.filteredDownloads())
}

func (l dashboardLayout) inspectorActionRowOffsetWithItems(m Model, items []core.Download) int {
	dl, ok := m.selectedDownloadFrom(items)
	if !ok {
		return 0
	}
	innerW, _ := l.inspectorActionRelX(0)
	return inspectorActionRowOffsetFor(&dl, innerW)
}

func (l dashboardLayout) overInspectorActionRow(x, y int, m Model) bool {
	return l.overInspectorActionRowWithItems(x, y, m, m.filteredDownloads())
}

func (l dashboardLayout) overInspectorActionRowWithItems(x, y int, m Model, items []core.Download) bool {
	if !m.inspectorOpen {
		return false
	}
	extra := l.inspectorActionRowOffsetWithItems(m, items)
	if l.split {
		return x > l.tableW && y == l.inspectorActionRow()+extra
	}
	return y == l.inspectorStartRow+3+extra
}

func (l dashboardLayout) hitInspectorAction(m Model, x, y int) (string, bool) {
	return l.hitInspectorActionWithItems(m, x, y, m.filteredDownloads())
}

func (l dashboardLayout) hitInspectorActionWithItems(m Model, x, y int, items []core.Download) (string, bool) {
	if !l.overInspectorActionRowWithItems(x, y, m, items) {
		return "", false
	}
	dl, ok := m.selectedDownloadFrom(items)
	if !ok {
		return "", false
	}
	innerW, relX := l.inspectorActionRelX(x)
	return inspectorActionHitTest(&dl, innerW, relX)
}

func (l dashboardLayout) inspectorActionRow() int {
	row := l.tablePaneStartRow + 3
	if l.framed {
		row++
	}
	return row
}

func (l dashboardLayout) inspectorActionRelX(x int) (int, int) {
	if !l.split {
		return max(20, l.w-4), x - 2
	}
	if l.framed {
		return max(14, l.sidebarW-4), x - (l.tableW + 1) - 2
	}
	return max(16, l.sidebarW-2), x - (l.tableW + 1) - 1
}

func (l dashboardLayout) hitTableHeader(m Model, x, y int) (sortColumn, bool) {
	return l.hitTableHeaderWithCount(m, x, y, len(m.filteredDownloads()))
}

func (l dashboardLayout) hitTableHeaderWithCount(m Model, x, y, itemCount int) (sortColumn, bool) {
	if l.tableHeaderRow < 0 || y != l.tableHeaderRow || (l.split && x >= l.tableW) {
		return 0, false
	}
	innerW, relX := l.tableW, x
	if l.framed {
		innerW = max(1, l.tableW-2)
		relX = x - 1
	}
	return m.tableHeaderHitTestWithCount(innerW, relX, itemCount)
}

func (m Model) hitTestHover(x, y int) hoverTarget {
	l := m.dashboardLayout()
	if y == l.promptInputRow {
		if _, addStart, addEnd := m.quickURLBarLayout(l.w); addStart >= 0 && x >= addStart && x < addEnd {
			return hoverTarget{kind: hoverQuickAdd}
		}
	}
	if y == l.tabsRow {
		if tab, ok := m.tabHitTest(l.w, x); ok {
			return hoverTarget{kind: hoverTab, tab: tab}
		}
		if actionID, ok := m.tabActionHitTest(l.w, x); ok {
			return hoverTarget{kind: hoverTabAction, action: actionID}
		}
		return hoverTarget{}
	}
	if y == l.actionRow {
		if actionID, ok := m.quickActionHitTest(l.w, x); ok {
			return hoverTarget{kind: hoverQuickAction, action: actionID}
		}
		return hoverTarget{}
	}
	items := m.filteredDownloads()
	if actionID, hit := l.hitInspectorActionWithItems(m, x, y, items); hit {
		return hoverTarget{kind: hoverInspectorAction, action: actionID}
	}
	if m.searchBarVisible() && y == l.searchRow {
		return hoverTarget{kind: hoverSearchBar}
	}
	if col, ok := l.hitTableHeaderWithCount(m, x, y, len(items)); ok {
		return hoverTarget{kind: hoverTableHeader, sortCol: col}
	}
	if y >= l.tableStartRow && y < l.tableEndRow && (!l.split || x < l.tableW) {
		if idx, ok := m.tableRowToDownloadIndexWithItems(y-l.tableStartRow, items); ok {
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
	if y >= l.promptStartRow && y < l.promptEndRow {
		_, addStart, addEnd := m.quickURLBarLayout(l.w)
		inputRow := l.promptInputRow
		m, _ = m.focusQuickURL()
		if y == inputRow && addStart >= 0 && x >= addStart && x < addEnd {
			return m.submitQuickURL()
		}
		return m, nil
	}
	if y == l.tabsRow {
		if tab, ok := m.tabHitTest(l.w, x); ok {
			m.blurDashboardInputs()
			m.switchTab(tab)
			return m, nil
		}
		if actionID, ok := m.tabActionHitTest(l.w, x); ok {
			m.blurDashboardInputs()
			switch actionID {
			case "retry_all":
				return m.actionRetryAllFailed()
			case "clear":
				return m.actionClear()
			}
		}
		return m, nil
	}
	if y == l.actionRow {
		if actionID, ok := m.quickActionHitTest(l.w, x); ok {
			m.blurDashboardInputs()
			return m.executeInspectorAction(actionID)
		}
		return m, nil
	}
	if l.overInspectorActionRow(x, y, m) {
		if actionID, hit := l.hitInspectorAction(m, x, y); hit {
			m.blurDashboardInputs()
			return m.executeInspectorAction(actionID)
		}
		return m, nil
	}
	if m.searchBarVisible() && y == l.searchRow {
		return m.focusSearch()
	}
	if col, ok := l.hitTableHeader(m, x, y); ok {
		m.blurDashboardInputs()
		m.setSort(col)
		m.resetTableSelection()
		return m, m.setToast("Sorted by "+m.sortLabel(), toastInfo)
	}
	if y >= l.tableStartRow && y < l.tableEndRow && (!l.split || x < l.tableW) {
		m.blurDashboardInputs()
		if idx, ok := m.tableRowToDownloadIndex(y - l.tableStartRow); ok {
			if idx == m.selected {
				m.inspectorOpen = !m.inspectorOpen
			} else {
				m.selected = idx
			}
			m.logScroll = 0
			m.clampSelection()
		}
		return m, nil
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

func (m Model) currentModalBox() string {
	switch m.modal {
	case modalAdd:
		return m.renderAddModal(m.height)
	case modalFormatPicker:
		return m.renderFormatPickerModal(m.height)
	case modalSettings:
		return m.renderSettingsModal(m.height)
	case modalDelete:
		return m.renderDeleteModal()
	case modalClear:
		return m.renderClearModal()
	case modalQuit:
		return m.renderQuitModal()
	case modalHelp:
		return m.renderHelpModal(m.height)
	case modalPalette:
		return m.renderPaletteModal(m.height)
	default:
		return ""
	}
}

func (m Model) modalBounds(box string) (left, top, boxW, boxH int) {
	boxW = lipgloss.Width(box)
	boxH = lipgloss.Height(box)
	left = max(0, (max(1, m.width)-boxW)/2)
	top = max(0, (max(1, m.height)-boxH)/2)
	return left, top, boxW, boxH
}

func (m Model) updateModalMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	switch msg.Button {
	case tea.MouseButtonLeft:
		box := m.currentModalBox()
		if box != "" {
			left, top, boxW, boxH := m.modalBounds(box)
			if msg.X < left || msg.X >= left+boxW || msg.Y < top || msg.Y >= top+boxH {
				return m.Update(tea.KeyMsg{Type: tea.KeyEsc})
			}
			if m.modal == modalPalette {
				cmds := m.filteredPaletteCommands()
				row := msg.Y - top - (modalFrameHeaderRows + 2)
				if row >= 0 && len(cmds) > 0 {
					visible := m.paletteVisibleRows()
					off := clampInt(m.palette.offset, 0, max(0, len(cmds)-visible))
					idx := off + row
					if row < visible && idx < len(cmds) {
						m.palette.cursor = idx
						return m.Update(tea.KeyMsg{Type: tea.KeyEnter})
					}
				}
				return m, nil
			}
			if m.modal == modalSettings {
				return m.clickSettings(msg.X, msg.Y, left, top, boxW, boxH)
			}
		}
	case tea.MouseButtonWheelUp:
		switch m.modal {
		case modalFormatPicker:
			m.moveFormatCursor(-1)
		case modalSettings:
			m.moveSettingsFocus(-1)
		case modalAdd:
			m.moveAddFocus(-1)
		case modalPalette:
			m.movePaletteCursor(-1)
		case modalHelp:
			if m.helpScroll > 0 {
				m.helpScroll--
			}
		}
	case tea.MouseButtonWheelDown:
		switch m.modal {
		case modalFormatPicker:
			m.moveFormatCursor(1)
		case modalSettings:
			m.moveSettingsFocus(1)
		case modalAdd:
			m.moveAddFocus(1)
		case modalPalette:
			m.movePaletteCursor(1)
		case modalHelp:
			m.scrollHelp(1)
		}
	}
	return m, nil
}

func (m Model) tableRowToDownloadIndex(relY int) (int, bool) {
	return m.tableRowToDownloadIndexWithItems(relY, m.filteredDownloads())
}

func (m Model) tableRowToDownloadIndexWithItems(relY int, items []core.Download) (int, bool) {
	if relY < 0 || len(items) == 0 {
		return 0, false
	}
	rows := m.tableBodyHeight()
	if relY >= rows {
		return 0, false
	}
	offset := clampInt(m.tableOffset, 0, len(items)-1)
	end := min(len(items), offset+rows)
	curRow := 0
	for i := offset; i < end; i++ {
		if curRow >= rows {
			break
		}
		if relY == curRow {
			return i, true
		}
		curRow++
		dl := items[i]
		if len(dl.Subfiles) > 1 && !m.collapsed[dl.ID] {
			for range dl.Subfiles {
				if curRow >= rows {
					break
				}
				if relY == curRow {
					return i, true
				}
				curRow++
			}
		}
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
