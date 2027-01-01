package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const (
	wideTableThreshold  = 96
	quickAddBtn         = "+ Add"
	quickURLPlaceholder = "Search or paste URL, magnet, .torrent..."
)

func (m Model) View() string {
	w := max(1, m.width)
	h := max(1, m.height)

	if box := m.currentModalBox(); box != "" {
		return sanitizeViewOutput(m.renderOverlay(w, h, box))
	}
	return sanitizeViewOutput(m.renderDashboard(w, h))
}

func stripANSI(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	inEsc := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inEsc {
			if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') {
				inEsc = false
			}
			continue
		}
		if c == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			inEsc = true
			i++
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

func sliceColumnsPlain(s string, start, end int) string {
	if start >= end {
		return ""
	}
	var b strings.Builder
	col := 0
	for _, r := range s {
		rw := lipgloss.Width(string(r))
		if col >= end {
			break
		}
		if col+rw > start && col < end {
			if col >= start && col+rw <= end {
				b.WriteRune(r)
			} else {
				b.WriteByte(' ')
			}
		}
		col += rw
	}
	for col < end {
		if col >= start {
			b.WriteByte(' ')
		}
		col++
	}
	return b.String()
}

func (m Model) renderOverlay(w, h int, box string) string {
	bg := m.renderDashboard(w, h)
	bgLines := strings.Split(bg, "\n")
	for len(bgLines) < h {
		bgLines = append(bgLines, "")
	}
	if len(bgLines) > h {
		bgLines = bgLines[:h]
	}
	boxLines := strings.Split(box, "\n")
	boxH := len(boxLines)
	boxW := lipgloss.Width(box)
	if boxW >= w || boxH >= h {
		return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, box)
	}
	left := (w - boxW) / 2
	top := (h - boxH) / 2
	out := make([]string, h)
	for y := range h {
		plainBg := padRightASCII(stripANSI(bgLines[y]), w)
		if y < top || y >= top+boxH {
			out[y] = m.styles.muted.Render(plainBg)
			continue
		}
		bLine := boxLines[y-top]
		bw := lipgloss.Width(bLine)
		rightPad := max(0, w-left-bw)
		leftPart := m.styles.muted.Render(sliceColumnsPlain(plainBg, 0, left))
		rightPart := m.styles.muted.Render(sliceColumnsPlain(plainBg, left+bw, left+bw+rightPad))
		out[y] = leftPart + bLine + rightPart
	}
	return strings.Join(out, "\n")
}

func (m Model) verticalDivider(height int) string {
	sepLines := make([]string, height)
	bar := m.styles.divider.Render("\u2502")
	for i := range sepLines {
		sepLines[i] = bar
	}
	return strings.Join(sepLines, "\n")
}

func (m Model) renderInspectorDrawer(w, h int, bg, drawer string, drawerTop int) string {
	bgLines := strings.Split(bg, "\n")
	for len(bgLines) < h {
		bgLines = append(bgLines, "")
	}
	if len(bgLines) > h {
		bgLines = bgLines[:h]
	}
	dLines := strings.Split(drawer, "\n")
	dH := len(dLines)
	dW := lipgloss.Width(drawer)
	if dW >= w {
		return lipgloss.Place(w, h, lipgloss.Right, lipgloss.Top, drawer)
	}
	left := max(0, w-dW-1)
	bar := m.styles.divider.Render("\u2502")
	out := make([]string, h)
	for y := range h {
		plainBg := padRightASCII(stripANSI(bgLines[y]), w)
		if y < drawerTop || y >= drawerTop+dH {
			out[y] = bgLines[y]
			continue
		}
		dLine := dLines[y-drawerTop]
		leftPart := m.styles.muted.Render(sliceColumnsPlain(plainBg, 0, left))
		out[y] = leftPart + bar + dLine
	}
	return strings.Join(out, "\n")
}

func (m Model) renderDashboard(w, h int) string {
	items := m.filteredDownloads()
	l := m.dashboardLayoutForHasItems(w, h, len(items) > 0)
	sections := make([]string, 0, 8)
	if l.promptRows > 0 {
		sections = append(sections, m.renderTopOmniboxBar(w))
		if l.topDivider {
			sections = append(sections, m.styles.divider.Render(horizontalRule(w)))
		}
	}
	if l.showTabsBar {
		sections = append(sections, m.renderTabsWithCount(w, len(items)))
	}
	if l.showToolbar {
		sections = append(sections, m.renderQueueToolbar(w, len(items)))
	}
	if l.searchBar {
		sections = append(sections, m.renderSearchBarWithCount(w, len(items)))
	}
	paneH := l.tableHeaderRows + l.tableBodyRows + l.tableFrameRows
	tablePane := m.renderTableWithItems(l.tableW, l.tableBodyRows, l.tableHeaderRows, items)
	if l.navSidebar {
		nav := m.renderNavSidebar(l.navSidebarW, paneH)
		if l.framed {
			tablePane = lipgloss.JoinHorizontal(lipgloss.Top, nav, " ", tablePane)
		} else {
			tablePane = lipgloss.JoinHorizontal(lipgloss.Top, nav, m.verticalDivider(paneH), tablePane)
		}
	}
	sections = append(sections, tablePane)
	if !l.split && m.inspectorOpen {
		sections = append(sections, m.renderInspectorWithItems(w, items))
	}
	sections = append(sections, m.renderFooter(w))
	joined := strings.Join(sections, "\n")
	lines := strings.Split(joined, "\n")
	if len(lines) > h {
		lines = lines[:h]
	}
	base := strings.Join(lines, "\n")
	if l.split && m.inspectorOpen {
		drawer := m.renderInspectorSidebarWithItems(l.sidebarW, paneH, items)
		return m.renderInspectorDrawer(w, h, base, drawer, l.tablePaneStartRow)
	}
	return base
}

func (m Model) renderKeyHintBar(pairs [][2]string, w int) (string, int) {
	return renderHintBar(
		pairs,
		w,
		"  ",
		m.renderKeyHint,
		func(s string) string { return m.styles.muted.Render(s) },
	)
}

func alignPairASCII(left, right string, width int) string {
	if lipgloss.Width(left)+1+lipgloss.Width(right) <= width {
		return left + strings.Repeat(" ", width-lipgloss.Width(left)-lipgloss.Width(right)) + right
	}
	return truncateDisplay(left+" "+right, width)
}

func boolWord(v bool, yes, no string) string {
	if v {
		return yes
	}
	return no
}

func nonEmptyOrDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}
