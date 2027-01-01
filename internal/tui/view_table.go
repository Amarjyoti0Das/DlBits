package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const (
	tableStatusW          = 1
	tableBarThreshold     = 52
	tableSpeedThreshold   = 72
	tableSizeThreshold    = 92
	tableEngineThreshold  = 104
	tableWideBarThreshold = 115
	tableEngColW          = 6
	tableSizeColW         = 17
	tablePctColW          = 4
	tableSpeedColW        = 12
	tableETAColW          = 6
)

type tableColLayout struct {
	innerW       int
	titleW       int
	engW         int
	sizeW        int
	barW         int
	pctW         int
	speedW       int
	etaW         int
	showEngine   bool
	showSize     bool
	showBar      bool
	showSpeedETA bool
	showScroll   bool
	titleStart   int
	titleEnd     int
	sizeStart    int
	sizeEnd      int
	barStart     int
	barEnd       int
	speedStart   int
	speedEnd     int
}

func (m Model) tableColumnLayout(innerW int, itemCount, rows int) tableColLayout {
	showEngine := innerW >= tableEngineThreshold
	showSize := innerW >= tableSizeThreshold
	showSpeedETA := innerW >= tableSpeedThreshold
	showBar := innerW >= tableBarThreshold
	curW := 1
	statusW := tableStatusW
	engW := tableEngColW
	sizeW := tableSizeColW
	barW := 0
	switch {
	case innerW >= tableWideBarThreshold:
		barW = 14
	case innerW >= wideTableThreshold:
		barW = 12
	case innerW >= tableSpeedThreshold:
		barW = 10
	case innerW >= tableBarThreshold:
		barW = 8
	}
	pctW := tablePctColW
	speedW := tableSpeedColW
	etaW := tableETAColW

	fixedW := 1 + curW + 1 + statusW + 1 + 1 + pctW + 1
	if showEngine {
		fixedW += 1 + engW
	}
	if showSize {
		fixedW += 1 + sizeW
	}
	if showBar {
		fixedW += 1 + barW
	}
	if showSpeedETA {
		fixedW += 1 + speedW + 1 + etaW
	}
	showScroll := itemCount > rows
	if showScroll {
		fixedW++
	}
	titleW := max(1, innerW-fixedW)

	col := tableColLayout{
		innerW:       innerW,
		titleW:       titleW,
		engW:         engW,
		sizeW:        sizeW,
		barW:         barW,
		pctW:         pctW,
		speedW:       speedW,
		etaW:         etaW,
		showEngine:   showEngine,
		showSize:     showSize,
		showBar:      showBar,
		showSpeedETA: showSpeedETA,
		showScroll:   showScroll,
		sizeStart:    -1,
		sizeEnd:      -1,
		barStart:     -1,
		barEnd:       -1,
		speedStart:   -1,
		speedEnd:     -1,
	}
	assignColumnHitRanges(&col, curW, statusW)
	return col
}

func assignColumnHitRanges(col *tableColLayout, curW, statusW int) {
	x := 1 + curW + 1 + statusW + 1
	col.titleStart = x
	col.titleEnd = x + col.titleW
	x = col.titleEnd + 1
	if col.showEngine {
		x += col.engW + 1
	}
	if col.showSize {
		col.sizeStart = x
		col.sizeEnd = x + col.sizeW
		x = col.sizeEnd + 1
	}
	if col.showBar {
		col.barStart = x
		col.barEnd = x + col.barW
		x = col.barEnd + 1
	}
	x += col.pctW + 1
	if col.showSpeedETA {
		col.speedStart = x
		col.speedEnd = x + col.speedW
	}
}

func (m Model) tableHeaderHitTestWithCount(innerW, relX, itemCount, bodyRows int) (sortColumn, bool) {
	if relX < 0 || m.tableHeaderRowsFor(itemCount > 0) == 0 || itemCount == 0 {
		return sortAdded, false
	}
	col := m.tableColumnLayout(innerW, itemCount, bodyRows)
	switch {
	case relX >= col.titleStart && relX < col.titleEnd:
		return sortTitle, true
	case col.showSize && relX >= col.sizeStart && relX < col.sizeEnd:
		return sortSize, true
	case col.showBar && relX >= col.barStart && relX < col.barEnd:
		return sortProgress, true
	case col.showSpeedETA && relX >= col.speedStart && relX < col.speedEnd:
		return sortSpeed, true
	}
	return sortAdded, false
}

func (m Model) renderHeaderCell(label string, col sortColumn, width int, rightAlign bool) string {
	text := label
	isSorted := m.sortCol == col
	if isSorted {
		arrow := " \u25b2"
		if m.sortDesc {
			arrow = " \u25bc"
		}
		if lipgloss.Width(text+arrow) <= width {
			text += arrow
		}
	}
	if rightAlign {
		text = padLeftASCII(text, width)
	} else {
		text = padRightASCII(text, width)
	}
	if m.hover.kind == hoverTableHeader && m.hover.sortCol == col {
		return m.styles.tableHeaderHover.Render(text)
	}
	if isSorted {
		return m.styles.tableHeaderActive.Render(text)
	}
	return m.styles.tableHeader.Render(text)
}

func (m Model) renderTableWithItems(w, rows, hdrRows int, items []core.Download) string {
	framed := m.hasFramedPanes()
	innerW := w
	if framed {
		innerW = max(1, w-2)
	}
	col := m.tableColumnLayout(innerW, len(items), rows)
	sel, offset, end := m.tableWindow(len(items), rows)
	totalRows, offsetRows := m.tableExpandedRows(items, offset)
	scrollChar := m.tableScrollCharFunc(col.showScroll, totalRows, rows, offsetRows)

	lines := make([]string, 0, rows+hdrRows)
	if hdrRows > 0 {
		lines = append(lines, m.renderTableHeaderLine(col))
	}

	if len(items) == 0 {
		return m.wrapTablePane(framed, innerW, m.renderEmptyTable(innerW, rows, lines))
	}

	rh := m.rowHeight()
	for i := offset; i < end && len(lines) < rows+hdrRows; i++ {
		dl := items[i]
		isSelected := i == sel
		isHovered := m.hover.kind == hoverTableRow && m.hover.rowIdx == i
		if rh == 2 {
			line1, line2 := m.renderDownloadProRow(dl, isSelected, isHovered, col)
			lines = append(lines, line1+scrollChar(len(lines)-hdrRows))
			if len(lines) < rows+hdrRows {
				lines = append(lines, line2+scrollChar(len(lines)-hdrRows))
			}
		} else {
			row := m.renderDownloadRow(dl, isSelected, isHovered, col)
			lines = append(lines, row+scrollChar(len(lines)-hdrRows))
		}
	}

	for len(lines) < rows+hdrRows {
		if col.showScroll {
			lines = append(lines, strings.Repeat(" ", max(0, innerW-1))+scrollChar(len(lines)-hdrRows))
		} else {
			lines = append(lines, "")
		}
	}
	return m.wrapTablePane(framed, innerW, strings.Join(lines, "\n"))
}

func (m Model) tableWindow(itemCount, rows int) (sel, offset, end int) {
	if itemCount == 0 {
		return 0, 0, 0
	}
	sel = clampInt(m.selected, 0, itemCount-1)
	offset = clampInt(m.tableOffset, 0, itemCount-1)
	end = min(itemCount, offset+rows)
	return sel, offset, end
}

func (m Model) tableExpandedRows(items []core.Download, offset int) (total, before int) {
	base := m.rowHeight()
	total = len(items) * base
	before = min(offset, len(items)) * base
	return total, before
}

func (m Model) tableScrollCharFunc(showScroll bool, itemCount, rows, offset int) func(int) string {
	scrollStart, scrollSize := 0, 0
	if showScroll {
		scrollSize = max(1, (rows*rows)/itemCount)
		maxOff := max(1, itemCount-rows)
		scrollStart = clampInt((offset*(rows-scrollSize))/maxOff, 0, max(0, rows-scrollSize))
	}
	return func(bodyRow int) string {
		if !showScroll {
			return ""
		}
		if bodyRow >= scrollStart && bodyRow < scrollStart+scrollSize {
			return m.styles.scrollThumb.Render("\u2503")
		}
		return m.styles.scrollTrack.Render("\u2502")
	}
}

func (m Model) renderTableHeaderLine(col tableColLayout) string {
	sp := m.styles.tableHeader.Render(" ")
	hdrCols := []string{
		m.styles.tableHeader.Render(" "),
		m.styles.tableHeader.Render(" "),
		m.renderHeaderCell("TITLE", sortTitle, col.titleW, false),
	}
	if col.showEngine {
		hdrCols = append(hdrCols, m.styles.tableHeader.Render(padLeftASCII("ENG", col.engW)))
	}
	if col.showSize {
		hdrCols = append(hdrCols, m.renderHeaderCell("SIZE", sortSize, col.sizeW, true))
	}
	if col.showBar {
		hdrCols = append(hdrCols, m.renderHeaderCell("PROGRESS", sortProgress, col.barW, false))
	}
	hdrCols = append(hdrCols, m.styles.tableHeader.Render(padLeftASCII("PCT", col.pctW)))
	if col.showSpeedETA {
		hdrCols = append(hdrCols,
			m.renderHeaderCell("SPEED", sortSpeed, col.speedW, true),
			m.styles.tableHeader.Render(padLeftASCII("ETA", col.etaW)),
		)
	}
	hdrLine := sp + strings.Join(hdrCols, sp) + sp
	if col.showScroll {
		hdrLine += sp
	}
	return hdrLine
}

func (m Model) wrapTablePane(framed bool, innerW int, body string) string {
	if !framed {
		return body
	}
	box := m.styles.paneBox
	if m.focusPane == paneTable && !m.urlActive && !m.searchActive {
		box = m.styles.paneBoxFocused
	}
	return box.Width(innerW).Render(body)
}

func (m Model) fitMuted(w int, plain, styled string) (string, string) {
	if lipgloss.Width(plain) > w {
		plain = truncateDisplay(plain, w)
		styled = m.styles.muted.Render(plain)
	}
	return plain, styled
}

func (m Model) renderEmptyOnboarding(w, rows int, center func(string, string) string) []string {
	sub := "Universal downloader \u00b7 " + core.Aria2Binary + " + " + core.YtDlpBinary
	hintPlain := "Paste a URL, magnet, or .torrent below, or press n to add"
	hintStyled := m.styles.muted.Render("Paste a URL, magnet, or .torrent below, or press ") +
		m.styles.keyCap.Render("n") +
		m.styles.muted.Render(" to add")
	hintPlain, hintStyled = m.fitMuted(w, hintPlain, hintStyled)
	depsPlain, depsStyled := m.renderAllHealthBadges()
	depsPlain, depsStyled = m.fitMuted(w, depsPlain, depsStyled)
	block := []string{
		center(core.AppName, m.styles.title.Render(core.AppName)),
		center(sub, m.styles.muted.Render(truncateDisplay(sub, w))),
	}
	if rows >= 6 {
		block = append(block, "")
	}
	return append(block,
		center(hintPlain, hintStyled),
		center(depsPlain, depsStyled),
	)
}

func (m Model) renderEmptyFiltered(w int, center func(string, string) string) []string {
	msg := core.LabelNoMatching
	var plainParts []string
	var styledParts []string
	if m.tab != tabAll {
		plainParts = append(plainParts, "Press 1 for "+core.LabelTabAll)
		styledParts = append(styledParts, m.styles.muted.Render("Press ")+m.styles.keyCap.Render("1")+m.styles.muted.Render(" for "+core.LabelTabAll))
	}
	if strings.TrimSpace(m.searchInput.Value()) != "" {
		plainParts = append(plainParts, "Esc to clear search")
		styledParts = append(styledParts, m.styles.keyCap.Render("Esc")+m.styles.muted.Render(" to clear search"))
	}
	hintPlain, hintStyled := m.fitMuted(w, strings.Join(plainParts, "  or  "), strings.Join(styledParts, m.styles.muted.Render("  or  ")))
	return []string{
		center(msg, m.styles.muted.Render(truncateDisplay(msg, w))),
		center(hintPlain, hintStyled),
	}
}

func (m Model) renderEmptyTable(w, rows int, lines []string) string {
	center := func(plain, styled string) string {
		pw := lipgloss.Width(plain)
		if pw >= w {
			return styled
		}
		return strings.Repeat(" ", (w-pw)/2) + styled
	}
	var block []string
	if len(m.snap.Downloads) == 0 {
		block = m.renderEmptyOnboarding(w, rows, center)
	} else {
		block = m.renderEmptyFiltered(w, center)
	}
	target := rows + len(lines)
	topPad := max(0, (rows-len(block))/2)
	for i := 0; i < topPad && len(lines) < target; i++ {
		lines = append(lines, "")
	}
	for i := 0; i < len(block) && len(lines) < target; i++ {
		lines = append(lines, block[i])
	}
	for len(lines) < target {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

type tableRowMetrics struct {
	status core.Status
	icon   string
	pctVal float64
	pct    string
	size   string
	speed  string
	eta    string
}
