package tui

type dashboardLayout struct {
	w                 int
	h                 int
	split             bool
	framed            bool
	tableW            int
	sidebarW          int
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
	hasAction := m.hasActionBar(w)
	actionRow := -1
	if hasAction {
		actionRow = 1
	}
	l := dashboardLayout{
		w:         w,
		h:         h,
		split:     m.isSplitInspector(w),
		framed:    m.hasFramedPanes(),
		actionBar: hasAction,
		actionRow: actionRow,
		searchBar: m.searchBarVisible(),
		tabsRow:   0,
	}

	l.searchRow = 1 + boolRow(l.actionBar)
	l.tablePaneStartRow = l.searchRow
	if l.searchBar {
		l.tablePaneStartRow++
	}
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
		l.tableW, l.sidebarW = m.splitPaneWidths(w)
	} else {
		l.tableW = w
	}
	l.inspectorRows = 0
	if m.inspectorOpen && !l.split {
		l.inspectorRows = m.inspectorTotalHeight()
	}
	l.promptRows = m.promptRowCount()
	footerRows := 1
	if m.toast.text != "" {
		footerRows = 2
	}
	used := 1 + boolRow(l.actionBar) + boolRow(l.searchBar) +
		l.tableFrameRows + l.tableHeaderRows + l.inspectorRows + l.promptRows + footerRows
	l.tableBodyRows = max(1, h-used)
	l.tableEndRow = l.tableStartRow + l.tableBodyRows
	l.tablePaneEndRow = l.tableEndRow
	if l.framed {
		l.tablePaneEndRow++
	}
	l.inspectorStartRow = l.tablePaneEndRow
	l.inspectorEndRow = l.inspectorStartRow + l.inspectorRows
	l.promptStartRow = l.inspectorEndRow
	if l.split {
		l.promptStartRow = l.tablePaneEndRow
	}
	l.promptEndRow = l.promptStartRow + l.promptRows
	l.promptInputRow = l.promptStartRow + 1
	if m.compactPrompt() {
		l.promptInputRow = l.promptStartRow
	}
	return l
}

func (m Model) tableBodyHeight() int {
	return m.dashboardLayout().tableBodyRows
}
