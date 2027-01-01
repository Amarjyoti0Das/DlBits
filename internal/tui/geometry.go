package tui

import (
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const (
	splitInspectorThreshold = 112
	navSidebarThreshold     = 120
	navSidebarWidth         = 20
)

func (m Model) rowHeight() int {
	if m.denseRows || m.height < 16 {
		return 1
	}
	return 2
}

func (m Model) hasNavSidebar(w int) bool {
	return w >= navSidebarThreshold && m.height >= 16
}

func (m Model) downloadRowSpan(_ *core.Download) int {
	return m.rowHeight()
}

func (m *Model) clampSelection() {
	items := m.filteredDownloads()
	if len(items) == 0 {
		m.selected = 0
		m.tableOffset = 0
		m.logScroll = 0
		return
	}
	rows := max(1, m.tableBodyHeight())
	m.selected, m.tableOffset = clampViewport(m.selected, m.tableOffset, len(items), max(1, rows/m.rowHeight()))
	for m.tableOffset < m.selected {
		used := 0
		for i := m.tableOffset; i <= m.selected; i++ {
			if i == m.selected {
				used += m.rowHeight()
			} else {
				used += m.downloadRowSpan(&items[i])
			}
		}
		if used <= rows {
			break
		}
		m.tableOffset++
	}
	maxLog := max(0, len(m.globalLogLines())-1)
	m.logScroll = clampInt(m.logScroll, 0, maxLog)
}

func (m *Model) modalBoxWidth() int {
	w := max(1, m.width)
	if w < 22 {
		return w
	}
	if w <= 84 {
		return w - 2
	}
	return min(92, w-4)
}

func (m *Model) modalInnerWidth(boxW int) int {
	return max(1, boxW-6)
}

func (m *Model) modalInputWidth() int {
	inner := m.modalInnerWidth(m.modalBoxWidth())
	return max(16, inner-20)
}

func (m *Model) settingsInputWidth() int {
	inner := m.modalInnerWidth(m.modalBoxWidth())
	labelW := clampInt(inner-12, 8, settingsLabelWidth)
	return max(8, inner-labelW-6)
}

func (m Model) isSplitInspector(w int) bool {
	return m.inspectorOpen && w >= splitInspectorThreshold
}

func (m Model) hasFramedPanes() bool {
	return false
}

func (m Model) tableHeaderRows() int {
	return m.tableHeaderRowsFor(len(m.filteredDownloads()) > 0)
}

func (m Model) tableHeaderRowsFor(hasItems bool) int {
	if m.height >= 12 && hasItems {
		return 1
	}
	return 0
}

func (m Model) compactPrompt() bool {
	return m.quickBatchInput == ""
}

func (m Model) promptVisible() bool {
	return m.height >= 8
}

func (m Model) promptRowCount() int {
	if !m.promptVisible() {
		return 0
	}
	if m.compactPrompt() {
		return 1
	}
	return 1
}

func (m Model) splitPaneWidths(w int) (tableW, sidebarW int) {
	avail := w
	if m.hasNavSidebar(w) {
		avail = max(40, w-navSidebarWidth-1)
	}
	sidebarW = clampInt(avail*34/100, 34, 52)
	tableW = max(40, avail-sidebarW-1)
	if tableW+1+sidebarW > avail {
		sidebarW = max(24, avail-tableW-1)
	}
	return tableW, sidebarW
}

func (m *Model) inspectorTotalHeight() int {
	if !m.inspectorOpen {
		return 0
	}
	h := max(1, m.height)
	maxAvail := max(3, h-m.promptRowCount()-5)
	if h <= 24 {
		return min(8, maxAvail)
	}
	return min(maxAvail, min(12, max(6, h/3)))
}

func (m Model) searchBarVisible() bool {
	return m.searchActive || strings.TrimSpace(m.searchInput.Value()) != ""
}

func boolRow(v bool) int {
	if v {
		return 1
	}
	return 0
}

func clampInt(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampViewport(cursor, offset, total, visible int) (int, int) {
	if total <= 0 {
		return 0, 0
	}
	if visible < 1 {
		visible = 1
	}
	cursor = clampInt(cursor, 0, total-1)
	maxOff := max(0, total-visible)
	offset = clampInt(offset, 0, maxOff)
	if cursor < offset {
		offset = cursor
	}
	if cursor >= offset+visible {
		offset = cursor - visible + 1
	}
	return cursor, offset
}

func moveViewportCursor(cursor, offset, total, visible, delta int) (int, int) {
	if total <= 0 {
		return 0, 0
	}
	if visible < 1 {
		visible = 1
	}
	cursor = clampInt(cursor+delta, 0, total-1)
	return clampViewport(cursor, offset, total, visible)
}
