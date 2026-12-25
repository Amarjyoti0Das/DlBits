package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (l dashboardLayout) overInspector(x, y int, inspectorOpen bool) bool {
	return (l.split && x > l.tableW && y >= l.tablePaneStartRow && y < l.tablePaneEndRow) ||
		(!l.split && inspectorOpen && y >= l.inspectorStartRow && y < l.inspectorEndRow)
}

func (l dashboardLayout) inspectorActionRowOffset(m Model) int {
	dl, ok := m.selectedDownload()
	if !ok {
		return 0
	}
	extra := 0
	innerW, _ := l.inspectorActionRelX(0)
	if inspectorUsesTwoLineHeader(&dl, innerW) {
		extra++
	}
	if dl.IsMerging {
		extra++
	}
	return extra
}

func (l dashboardLayout) overInspectorActionRow(x, y int, m Model) bool {
	if !m.inspectorOpen {
		return false
	}
	extra := l.inspectorActionRowOffset(m)
	if l.split {
		return x > l.tableW && y == l.inspectorActionRow()+extra
	}
	return y == l.inspectorStartRow+3+extra
}

func (l dashboardLayout) hitInspectorAction(m Model, x, y int) (string, bool) {
	if !l.overInspectorActionRow(x, y, m) {
		return "", false
	}
	dl, ok := m.selectedDownload()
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
	if l.tableHeaderRow < 0 || y != l.tableHeaderRow || (l.split && x >= l.tableW) {
		return 0, false
	}
	innerW, relX := l.tableW, x
	if l.framed {
		innerW = max(1, l.tableW-2)
		relX = x - 1
	}
	return m.tableHeaderHitTest(innerW, relX)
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
	if actionID, hit := l.hitInspectorAction(m, x, y); hit {
		return hoverTarget{kind: hoverInspectorAction, action: actionID}
	}
	if m.searchBarVisible() && y == l.searchRow {
		return hoverTarget{kind: hoverSearchBar}
	}
	if col, ok := l.hitTableHeader(m, x, y); ok {
		return hoverTarget{kind: hoverTableHeader, sortCol: col}
	}
	if y >= l.tableStartRow && y < l.tableEndRow && (!l.split || x < l.tableW) {
		if idx, ok := m.tableRowToDownloadIndex(y - l.tableStartRow); ok {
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
		if m.selected > 0 {
			m.selected--
			m.logScroll = 0
			m.clampSelection()
		}
		return m, nil

	case tea.MouseButtonWheelDown:
		if l.overInspector(msg.X, msg.Y, m.inspectorOpen) {
			m.scrollInspectorLog(-1)
			return m, nil
		}
		items := m.filteredDownloads()
		if len(items) > 0 && m.selected < len(items)-1 {
			m.selected++
			m.logScroll = 0
			m.clampSelection()
		}
		return m, nil

	case tea.MouseButtonLeft:
		m.clearToast()
		if msg.Y >= l.promptStartRow && msg.Y < l.promptEndRow {
			_, addStart, addEnd := m.quickURLBarLayout(l.w)
			inputRow := l.promptInputRow
			m, _ = m.focusQuickURL()
			if msg.Y == inputRow && addStart >= 0 && msg.X >= addStart && msg.X < addEnd {
				return m.submitQuickURL()
			}
			return m, nil
		}
		if msg.Y == l.tabsRow {
			if tab, ok := m.tabHitTest(l.w, msg.X); ok {
				m.blurDashboardInputs()
				m.switchTab(tab)
				return m, nil
			}
			if actionID, ok := m.tabActionHitTest(l.w, msg.X); ok {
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
		if msg.Y == l.actionRow {
			if actionID, ok := m.quickActionHitTest(l.w, msg.X); ok {
				m.blurDashboardInputs()
				return m.executeInspectorAction(actionID)
			}
			return m, nil
		}
		if l.overInspectorActionRow(msg.X, msg.Y, m) {
			if actionID, hit := l.hitInspectorAction(m, msg.X, msg.Y); hit {
				m.blurDashboardInputs()
				return m.executeInspectorAction(actionID)
			}
			return m, nil
		}
		if m.searchBarVisible() && msg.Y == l.searchRow {
			return m.focusSearch()
		}
		if col, ok := l.hitTableHeader(m, msg.X, msg.Y); ok {
			m.blurDashboardInputs()
			m.setSort(col)
			m.resetTableSelection()
			return m, m.setToast("Sorted by "+m.sortLabel(), toastInfo)
		}
		if msg.Y >= l.tableStartRow && msg.Y < l.tableEndRow && (!l.split || msg.X < l.tableW) {
			m.blurDashboardInputs()
			if idx, ok := m.tableRowToDownloadIndex(msg.Y - l.tableStartRow); ok {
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
		}
		if m.modal == modalSettings {
			return m.clickSettings(msg.X, msg.Y)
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
	if relY < 0 {
		return 0, false
	}
	items := m.filteredDownloads()
	if len(items) == 0 {
		return 0, false
	}
	rows := m.tableBodyHeight()
	if relY >= rows {
		return 0, false
	}
	offset := clampInt(m.tableOffset, 0, max(0, len(items)-rows))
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
