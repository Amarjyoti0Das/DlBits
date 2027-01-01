package tui

import "github.com/Amarjyoti0Das/DlBits/internal/core"

type dashboardLayout struct {
	w                 int
	h                 int
	split             bool
	framed            bool
	navSidebar        bool
	navSidebarW       int
	tableStartX       int
	rowHeight         int
	tableW            int
	sidebarW          int
	showTabsBar       bool
	topDivider        bool
	showToolbar       bool
	toolbarRow        int
	actionBar         bool
	actionRow         int
	searchBar         bool
	tableFrameRows    int
	tableHeaderRows   int
	tableBodyRows     int
	inspectorRows     int
	promptRows        int
	tabsRow           int
	searchRow         int
	tablePaneStartRow int
	tableHeaderRow    int
	tableStartRow     int
	tableEndRow       int
	tablePaneEndRow   int
	inspectorStartRow int
	inspectorEndRow   int
	promptStartRow    int
	promptEndRow      int
	promptInputRow    int
}

func (m Model) dashboardLayout() dashboardLayout {
	return m.dashboardLayoutFor(max(1, m.width), max(1, m.height))
}

func (m Model) dashboardLayoutFor(w, h int) dashboardLayout {
	return m.dashboardLayoutForHasItems(w, h, len(m.filteredDownloads()) > 0)
}

func (m Model) dashboardLayoutForHasItems(w, h int, hasItems bool) dashboardLayout {
	w = max(1, w)
	h = max(1, h)
	navSidebar := m.hasNavSidebar(w)
	showTabsBar := !navSidebar
	promptRows := m.promptRowCount()
	doneCount, failedCount := m.finishedCounts()
	topDivider := promptRows > 0 && h >= 12
	showToolbar := h >= 12 && (m.hasActiveFilters() || len(m.multiSelected) > 0 || doneCount > 0 || failedCount > 0)
	searchBar := m.searchBarVisible()
	tabsRow := -1
	row := 0
	promptStartRow := -1
	promptEndRow := -1
	promptInputRow := -1
	if promptRows > 0 {
		promptStartRow = row
		promptEndRow = row + promptRows
		promptInputRow = row
		row += promptRows
		if topDivider {
			row++
		}
	}
	if showTabsBar {
		tabsRow = row
		row++
	}
	toolbarRow := -1
	if showToolbar {
		toolbarRow = row
		row++
	}
	searchRow := -1
	if searchBar {
		searchRow = row
		row++
	}

	l := dashboardLayout{
		w:              w,
		h:              h,
		split:          m.isSplitInspector(w),
		framed:         m.hasFramedPanes(),
		navSidebar:     navSidebar,
		showTabsBar:    showTabsBar,
		topDivider:     topDivider,
		showToolbar:    showToolbar,
		toolbarRow:     toolbarRow,
		actionBar:      false,
		actionRow:      -1,
		searchBar:      searchBar,
		tabsRow:        tabsRow,
		searchRow:      searchRow,
		promptRows:     promptRows,
		promptStartRow: promptStartRow,
		promptEndRow:   promptEndRow,
		promptInputRow: promptInputRow,
		rowHeight:      m.rowHeight(),
	}
	if l.navSidebar {
		l.navSidebarW = navSidebarWidth
		l.tableStartX = l.navSidebarW + 1
	}

	l.tablePaneStartRow = row
	if l.framed {
		l.tableFrameRows = 2
	}
	l.tableHeaderRows = m.tableHeaderRowsFor(hasItems)
	l.tableStartRow = l.tablePaneStartRow + boolRow(l.framed) + l.tableHeaderRows
	l.tableHeaderRow = -1
	if l.tableHeaderRows > 0 {
		l.tableHeaderRow = l.tableStartRow - 1
	}
	if l.split {
		_, l.sidebarW = m.splitPaneWidths(w)
	}
	if l.navSidebar {
		l.tableW = max(40, w-l.navSidebarW-1)
	} else {
		l.tableW = w
	}
	l.inspectorRows = 0
	if m.inspectorOpen && !l.split {
		l.inspectorRows = m.inspectorTotalHeight()
	}
	footerRows := 1
	if m.toast.text != "" {
		footerRows = 2
	}
	used := row + l.tableFrameRows + l.tableHeaderRows + l.inspectorRows + footerRows
	l.tableBodyRows = max(1, h-used)
	l.tableEndRow = l.tableStartRow + l.tableBodyRows
	l.tablePaneEndRow = l.tableEndRow
	if l.framed {
		l.tablePaneEndRow++
	}
	l.inspectorStartRow = l.tablePaneEndRow
	l.inspectorEndRow = l.inspectorStartRow + l.inspectorRows
	return l
}

func (m Model) tableBodyHeight() int {
	return m.dashboardLayout().tableBodyRows
}

func (l dashboardLayout) drawerLeft() int {
	return max(0, l.w-l.sidebarW)
}

func (l dashboardLayout) overInspector(x, y int, inspectorOpen bool) bool {
	return (l.split && x >= l.drawerLeft() && y >= l.tablePaneStartRow && y < l.tablePaneEndRow) ||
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

func (l dashboardLayout) overInspectorActionRowWithItems(x, y int, m Model, items []core.Download) bool {
	if !m.inspectorOpen {
		return false
	}
	extra := l.inspectorActionRowOffsetWithItems(m, items)
	if l.split {
		return x >= l.drawerLeft() && y == l.inspectorActionRow()+extra
	}
	return y == l.inspectorActionRow()+extra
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

func (l dashboardLayout) inspectorGeometry() (innerW, actionRowY, actionOriginX int) {
	if !l.split {
		row := l.inspectorStartRow + 3
		originX := 1
		if l.framed {
			row++
			originX = 2
		}
		return inspectorPanelInnerWidth(l.w), row, originX
	}
	_, innerW = inspectorContentWidths(l.sidebarW, l.framed)
	row := l.tablePaneStartRow + 3
	originX := l.drawerLeft() + 1
	if l.framed {
		row++
		originX++
	}
	return innerW, row, originX
}

func (l dashboardLayout) inspectorActionRow() int {
	_, row, _ := l.inspectorGeometry()
	return row
}

func (l dashboardLayout) hitInspectorTabWithItems(m Model, x, y int, items []core.Download) (int, bool) {
	if !m.inspectorOpen {
		return 0, false
	}
	if l.split && x < l.drawerLeft() {
		return 0, false
	}
	extra := l.inspectorActionRowOffsetWithItems(m, items)
	tabRow := l.inspectorActionRow() + extra + 1
	if y != tabRow {
		return 0, false
	}
	innerW, relX := l.inspectorActionRelX(x)
	var dlPtr *core.Download
	if dl, ok := m.selectedDownloadFrom(items); ok {
		dlPtr = &dl
	}
	return inspectorTabHitTest(dlPtr, innerW, relX, m.inspectorTab)
}

func (l dashboardLayout) inspectorActionRelX(x int) (int, int) {
	innerW, _, originX := l.inspectorGeometry()
	return innerW, x - originX
}

func (l dashboardLayout) hitTableHeaderWithCount(m Model, x, y, itemCount int) (sortColumn, bool) {
	if l.tableHeaderRow < 0 || y != l.tableHeaderRow || x < l.tableStartX || (l.split && x >= l.drawerLeft()) {
		return 0, false
	}
	innerW, relX := l.tableW, x-l.tableStartX
	if l.framed {
		innerW = max(1, l.tableW-2)
		relX = x - l.tableStartX - 1
	}
	return m.tableHeaderHitTestWithCount(innerW, relX, itemCount, l.tableBodyRows)
}
