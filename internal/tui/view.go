package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const (
	wideTableThreshold  = 96
	quickAddBtn         = "+ Add"
	quickURLPlaceholder = "Paste URL, magnet, .torrent, or path..."
)

func (m Model) View() string {
	w := max(1, m.width)
	h := max(1, m.height)

	var out string
	switch m.modal {
	case modalAdd:
		out = m.renderOverlay(w, h, m.renderAddModal(h))
	case modalFormatPicker:
		out = m.renderOverlay(w, h, m.renderFormatPickerModal(h))
	case modalSettings:
		out = m.renderOverlay(w, h, m.renderSettingsModal(h))
	case modalDelete:
		out = m.renderOverlay(w, h, m.renderDeleteModal())
	case modalClear:
		out = m.renderOverlay(w, h, m.renderClearModal())
	case modalQuit:
		out = m.renderOverlay(w, h, m.renderQuitModal())
	case modalHelp:
		out = m.renderOverlay(w, h, m.renderHelpModal(h))
	case modalPalette:
		out = m.renderOverlay(w, h, m.renderPaletteModal(h))
	default:
		out = m.renderDashboard(w, h)
	}
	return sanitizeViewOutput(out)
}

func (m Model) renderOverlay(w, h int, box string) string {
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, box)
}

func (m Model) renderDashboard(w, h int) string {
	items := m.filteredDownloads()
	l := m.dashboardLayoutForHasItems(w, h, len(items) > 0)
	sections := make([]string, 0, 8)
	sections = append(sections, m.renderTabs(w))
	if l.actionBar {
		sections = append(sections, m.renderActionBar(w))
	}
	if l.searchBar {
		sections = append(sections, m.renderSearchBar(w))
	}
	if l.split {
		paneH := l.tableHeaderRows + l.tableBodyRows + l.tableFrameRows
		left := m.renderTableWithItems(l.tableW, l.tableBodyRows, l.tableHeaderRows, items)
		right := m.renderInspectorSidebar(l.sidebarW, paneH)
		if l.framed {
			sections = append(sections, lipgloss.JoinHorizontal(lipgloss.Top, left, " ", right))
		} else {
			sepLines := make([]string, paneH)
			bar := m.styles.divider.Render("│")
			for i := range sepLines {
				sepLines[i] = bar
			}
			sep := strings.Join(sepLines, "\n")
			sections = append(sections, lipgloss.JoinHorizontal(lipgloss.Top, left, sep, right))
		}
	} else {
		sections = append(sections, m.renderTableWithItems(w, l.tableBodyRows, l.tableHeaderRows, items))
		if m.inspectorOpen {
			sections = append(sections, m.renderInspector(w))
		}
	}
	sections = append(sections, m.renderQuickURLBar(w))
	sections = append(sections, m.renderFooter(w))
	joined := strings.Join(sections, "\n")
	lines := strings.Split(joined, "\n")
	if len(lines) > h {
		lines = lines[:h]
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderKeyHintBar(pairs [][2]string, w int) string {
	plainParts := make([]string, 0, len(pairs))
	styledParts := make([]string, 0, len(pairs))
	for _, p := range pairs {
		plainParts = append(plainParts, p[0]+" "+p[1])
		styledParts = append(styledParts, m.renderKeyHint(p[0], p[1]))
	}
	plain := strings.Join(plainParts, "  ")
	if lipgloss.Width(plain) <= w {
		return strings.Join(styledParts, "  ")
	}
	return m.styles.muted.Render(truncateDisplay(plain, w))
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
