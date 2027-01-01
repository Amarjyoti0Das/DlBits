package tui

import (
	"fmt"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func (m Model) navSidebarEngineItems() []string {
	return []string{"", core.Aria2Binary, core.YtDlpBinary}
}

func (m Model) engineCounts() map[string]int {
	counts := map[string]int{
		"":               len(m.snap.Downloads),
		core.Aria2Binary: 0,
		core.YtDlpBinary: 0,
	}
	for i := range m.snap.Downloads {
		eng := strings.ToLower(strings.TrimSpace(string(m.snap.Downloads[i].Engine)))
		switch eng {
		case string(core.EngineAria2), core.Aria2Binary:
			counts[core.Aria2Binary]++
		case string(core.EngineYtDlp), core.YtDlpBinary:
			counts[core.YtDlpBinary]++
		}
	}
	return counts
}

func (m Model) navSidebarHitTest(relY int) hoverTarget {
	if relY < 0 {
		return hoverTarget{}
	}
	if relY >= 1 && relY < 1+len(dashboardTabDefs) {
		return hoverTarget{kind: hoverNavTab, tab: dashboardTabDefs[relY-1].id}
	}
	engStart := 1 + len(dashboardTabDefs) + 2
	engines := m.navSidebarEngineItems()
	if relY >= engStart && relY < engStart+len(engines) {
		return hoverTarget{kind: hoverNavEngine, engine: engines[relY-engStart]}
	}
	return hoverTarget{}
}

func (m Model) renderNavSidebar(w, totalH int) string {
	framed := m.hasFramedPanes()
	contentW := w
	contentH := totalH
	if framed {
		contentW = max(12, w-2)
		contentH = max(1, totalH-2)
	}
	innerW := max(10, contentW-2)
	counts := m.tabCounts()
	engCounts := m.engineCounts()
	lines := make([]string, 0, contentH)

	lines = append(lines, m.styles.sidebarHeader.Render(padRightASCII(" Queue", contentW)))
	for _, d := range dashboardTabDefs {
		countStr := ""
		if counts[d.id] > 0 || d.id == m.tab {
			countStr = fmt.Sprintf("%d", counts[d.id])
		}
		if d.id == m.tab {
			label := "\u258e " + d.label
			line := alignPairASCII(label, countStr+" ", contentW)
			lines = append(lines, m.styles.rowSelectedBg.Inherit(m.styles.selectedRow).Render(padRightASCII(line, contentW)))
		} else if m.hover.kind == hoverNavTab && m.hover.tab == d.id {
			label := "  " + d.label
			line := alignPairASCII(label, countStr+" ", contentW)
			lines = append(lines, m.styles.rowHoverBg.Inherit(m.styles.fieldActive).Render(padRightASCII(line, contentW)))
		} else {
			label := "  " + d.label
			line := alignPairASCII(label, countStr+" ", contentW)
			lines = append(lines, m.styles.muted.Render(padRightASCII(line, contentW)))
		}
	}

	if len(lines)+2 < contentH {
		lines = append(lines, "")
		lines = append(lines, m.styles.sidebarHeader.Render(padRightASCII(" Engine", contentW)))
		for _, eng := range m.navSidebarEngineItems() {
			label := core.LabelAll
			if eng != "" {
				label = eng
			}
			active := strings.ToLower(m.engineFilter) == strings.ToLower(eng)
			marker := "  "
			if active {
				marker = "\u25cf "
			}
			countStr := ""
			if engCounts[eng] > 0 || active {
				countStr = fmt.Sprintf("%d", engCounts[eng])
			}
			line := alignPairASCII(marker+label, countStr+" ", contentW)
			text := padRightASCII(line, contentW)
			if active {
				lines = append(lines, m.styles.rowSelectedBg.Inherit(m.styles.selectedRow).Render(text))
			} else if m.hover.kind == hoverNavEngine && m.hover.engine == eng {
				lines = append(lines, m.styles.rowHoverBg.Inherit(m.styles.fieldActive).Render(text))
			} else {
				lines = append(lines, m.styles.muted.Render(text))
			}
		}
	}

	footerLines := 2
	for len(lines) < max(0, contentH-footerLines) {
		lines = append(lines, "")
	}
	if len(lines) < contentH {
		densityLabel := " \u2630 2-line view"
		if m.denseRows {
			densityLabel = " \u2500 Compact view"
		}
		lines = append(lines, m.styles.muted.Render(truncateDisplay(padRightASCII(densityLabel, innerW+2), contentW)))
	}
	if len(lines) < contentH {
		settingsLine := padRightASCII(" \u2699 Settings", contentW)
		if m.hover.kind == hoverNavSettings {
			lines = append(lines, m.styles.rowHoverBg.Inherit(m.styles.fieldActive).Render(settingsLine))
		} else {
			lines = append(lines, m.styles.muted.Render(settingsLine))
		}
	}
	if len(lines) > contentH {
		lines = lines[:contentH]
	}
	out := strings.Join(lines, "\n")
	if framed {
		box := m.styles.paneBox
		if m.focusPane == paneNav {
			box = m.styles.paneBoxFocused
		}
		return box.Width(contentW).Render(out)
	}
	return out
}
