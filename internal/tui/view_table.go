package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

const tableStatusW = 1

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
	showEngine := innerW >= wideTableThreshold
	showSize := innerW >= wideTableThreshold
	showSpeedETA := innerW >= 72
	showBar := innerW >= 52
	curW := 1
	statusW := tableStatusW
	engW := 6
	sizeW := 17
	barW := 0
	switch {
	case innerW >= 115:
		barW = 14
	case innerW >= 96:
		barW = 12
	case innerW >= 72:
		barW = 10
	case innerW >= 52:
		barW = 8
	}
	pctW := 4
	speedW := 12
	etaW := 6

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

	x := 1 + curW + 1 + statusW + 1
	col.titleStart = x
	col.titleEnd = x + titleW
	x = col.titleEnd + 1
	if showEngine {
		x += engW + 1
	}
	if showSize {
		col.sizeStart = x
		col.sizeEnd = x + sizeW
		x = col.sizeEnd + 1
	}
	if showBar {
		col.barStart = x
		col.barEnd = x + barW
		x = col.barEnd + 1
	}
	x += pctW + 1
	if showSpeedETA {
		col.speedStart = x
		col.speedEnd = x + speedW
	}
	return col
}

func (m Model) tableHeaderHitTest(innerW, relX int) (sortColumn, bool) {
	if relX < 0 || m.tableHeaderRows() == 0 {
		return sortAdded, false
	}
	items := m.filteredDownloads()
	if len(items) == 0 {
		return sortAdded, false
	}
	col := m.tableColumnLayout(innerW, len(items), m.tableBodyHeight())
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
		arrow := " ▲"
		if m.sortDesc {
			arrow = " ▼"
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

func (m Model) renderTable(w int) string {
	items := m.filteredDownloads()
	l := m.dashboardLayoutForHasItems(max(1, m.width), max(1, m.height), len(items) > 0)
	return m.renderTableWithItems(w, l.tableBodyRows, l.tableHeaderRows, items)
}

func (m Model) renderTableWithItems(w, rows, hdrRows int, items []core.Download) string {
	framed := m.hasFramedPanes()
	innerW := w
	if framed {
		innerW = max(1, w-2)
	}
	col := m.tableColumnLayout(innerW, len(items), rows)
	showEngine := col.showEngine
	showSize := col.showSize
	showBar := col.showBar
	showSpeedETA := col.showSpeedETA
	showScroll := col.showScroll
	engW := col.engW
	sizeW := col.sizeW
	barW := col.barW
	pctW := col.pctW
	speedW := col.speedW
	etaW := col.etaW
	titleW := col.titleW

	sel := 0
	offset := 0
	end := 0
	if len(items) > 0 {
		sel = clampInt(m.selected, 0, len(items)-1)
		offset = clampInt(m.tableOffset, 0, max(0, len(items)-rows))
		end = min(len(items), offset+rows)
	}
	scrollStart, scrollSize := 0, 0
	if showScroll {
		scrollSize = max(1, (rows*rows)/len(items))
		maxOff := max(1, len(items)-rows)
		scrollStart = (offset * (rows - scrollSize)) / maxOff
	}
	scrollChar := func(bodyRow int) string {
		if !showScroll {
			return ""
		}
		if bodyRow >= scrollStart && bodyRow < scrollStart+scrollSize {
			return m.styles.scrollThumb.Render("┃")
		}
		return m.styles.scrollTrack.Render("│")
	}

	lines := make([]string, 0, rows+hdrRows)

	if hdrRows > 0 {
		sp := m.styles.tableHeader.Render(" ")
		hdrCols := []string{
			m.styles.tableHeader.Render(" "),
			m.styles.tableHeader.Render(" "),
			m.renderHeaderCell("TITLE", sortTitle, titleW, false),
		}
		if showEngine {
			hdrCols = append(hdrCols, m.styles.tableHeader.Render(padLeftASCII("ENG", engW)))
		}
		if showSize {
			hdrCols = append(hdrCols, m.renderHeaderCell("SIZE", sortSize, sizeW, true))
		}
		if showBar {
			hdrCols = append(hdrCols, m.renderHeaderCell("PROGRESS", sortProgress, barW, false))
		}
		hdrCols = append(hdrCols, m.styles.tableHeader.Render(padLeftASCII("PCT", pctW)))
		if showSpeedETA {
			hdrCols = append(hdrCols,
				m.renderHeaderCell("SPEED", sortSpeed, speedW, true),
				m.styles.tableHeader.Render(padLeftASCII("ETA", etaW)),
			)
		}
		hdrLine := sp + strings.Join(hdrCols, sp) + sp
		if showScroll {
			hdrLine += sp
		}
		lines = append(lines, hdrLine)
	}

	if len(items) == 0 {
		body := m.renderEmptyTable(innerW, rows, lines)
		if !framed {
			return body
		}
		box := m.styles.paneBox
		if !m.urlActive && !m.searchActive {
			box = m.styles.paneBoxFocused
		}
		return box.Width(innerW).Render(body)
	}

	for i := offset; i < end; i++ {
		if len(lines) >= rows+hdrRows {
			break
		}
		dl := items[i]
		isSelected := i == sel
		isHovered := m.hover.kind == hoverTableRow && m.hover.rowIdx == i
		hasTree := len(dl.Subfiles) > 1
		isCollapsed := hasTree && m.collapsed[dl.ID]
		row := m.renderDownloadRow(dl, isSelected, isHovered, hasTree, isCollapsed, col)
		lines = append(lines, row+scrollChar(len(lines)-hdrRows))

		if hasTree && !isCollapsed {
			for sIdx, sf := range dl.Subfiles {
				if len(lines) >= rows+hdrRows {
					break
				}
				subRow := m.renderSubfileRow(sf, sIdx == len(dl.Subfiles)-1, col)
				lines = append(lines, subRow+scrollChar(len(lines)-hdrRows))
			}
		}
	}

	for len(lines) < rows+hdrRows {
		if showScroll {
			lines = append(lines, strings.Repeat(" ", max(0, innerW-1))+scrollChar(len(lines)-hdrRows))
		} else {
			lines = append(lines, "")
		}
	}
	body := strings.Join(lines, "\n")
	if !framed {
		return body
	}
	box := m.styles.paneBox
	if !m.urlActive && !m.searchActive {
		box = m.styles.paneBoxFocused
	}
	return box.Width(innerW).Render(body)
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
		sub := "Universal downloader · aria2c + yt-dlp"
		hint := "Paste a URL, magnet, or .torrent below, or press a to add"
		depsPlain, depsStyled := m.renderAllHealthBadges()
		if lipgloss.Width(depsPlain) > w {
			depsPlain = truncateDisplay(depsPlain, w)
			depsStyled = m.styles.muted.Render(depsPlain)
		}
		block = []string{
			center("DlBits", m.styles.title.Render("DlBits")),
			center(sub, m.styles.muted.Render(truncateDisplay(sub, w))),
			center(hint, m.styles.muted.Render(truncateDisplay(hint, w))),
			center(depsPlain, depsStyled),
		}
	} else {
		msg := "No matching downloads"
		var parts []string
		if m.tab != tabAll {
			parts = append(parts, "Press 1 for All Tasks")
		}
		if strings.TrimSpace(m.searchInput.Value()) != "" {
			parts = append(parts, "Esc to clear search")
		}
		hint := strings.Join(parts, "  or  ")
		block = []string{
			center(msg, m.styles.muted.Render(truncateDisplay(msg, w))),
			center(hint, m.styles.muted.Render(truncateDisplay(hint, w))),
		}
	}
	topPad := max(0, (rows-len(block))/2)
	for i := 0; i < topPad && len(lines) < rows; i++ {
		lines = append(lines, "")
	}
	for i := 0; i < len(block) && len(lines) < rows; i++ {
		lines = append(lines, block[i])
	}
	for len(lines) < rows {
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
