package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func canCancelStatus(st core.Status) bool {
	switch st {
	case core.StatusActive, core.StatusQueued, core.StatusProbing, core.StatusPaused:
		return true
	default:
		return false
	}
}

func inspectorActionButtons(dl *core.Download) []actionButton {
	var btns []actionButton
	switch dl.Status {
	case core.StatusPaused:
		btns = append(btns, actionButton{id: "p", label: " p " + core.LabelResume + " ", accent: true})
	case core.StatusActive, core.StatusQueued, core.StatusProbing:
		btns = append(btns, actionButton{id: "p", label: " p " + core.LabelPause + " "})
	case core.StatusFailed, core.StatusCanceled:
		btns = append(btns, actionButton{id: "r", label: " r " + core.LabelRetry + " ", accent: true})
	}
	if canCancelStatus(dl.Status) {
		btns = append(btns, actionButton{id: "c", label: " c " + core.LabelCancel + " "})
	}
	return append(btns, actionButton{id: "x", label: " d " + core.LabelDelete + " ", danger: true})
}

func inspectorActionGap(innerW int) int {
	if innerW >= 34 {
		return 2
	}
	return 1
}

func inspectorActionLayout(dl *core.Download, innerW int) ([]actionButton, int) {
	btns := inspectorActionButtons(dl)
	gap := inspectorActionGap(innerW)
	return placeButtons(btns, 0, gap, innerW), gap
}

func inspectorActionHitTest(dl *core.Download, innerW, relX int) (string, bool) {
	if relX < 0 {
		return "", false
	}
	placed, _ := inspectorActionLayout(dl, innerW)
	return hitActionButton(placed, relX)
}

func (m Model) renderActionChip(b actionButton, hovered bool) string {
	switch {
	case b.danger && hovered:
		return m.styles.chipDangerHover.Render(b.label)
	case b.danger:
		return m.styles.chipDanger.Render(b.label)
	case hovered:
		return m.styles.chipHover.Render(b.label)
	case b.accent:
		return m.styles.chipPrimary.Render(b.label)
	default:
		return m.styles.chipMuted.Render(b.label)
	}
}

func (m Model) renderInspectorActionRow(dl *core.Download, innerW int) string {
	placed, gap := inspectorActionLayout(dl, innerW)
	sep := strings.Repeat(" ", gap)
	parts := make([]string, 0, len(placed))
	for _, b := range placed {
		hovered := m.hover.kind == hoverInspectorAction && m.hover.action == b.id
		parts = append(parts, m.renderActionChip(b, hovered))
	}
	return strings.Join(parts, sep)
}

func inspectorHeaderMeta(dl *core.Download) (title, pillText, engText, metaPlain string) {
	title = displayTitle(dl, "(untitled)")
	badge := core.FormatStatusBadge(dl.Status)
	pillText = " " + badge + " "
	engText = core.SanitizeText(string(dl.Engine))
	if engText != "" {
		metaPlain = "  " + pillText + "  " + engText
	} else {
		metaPlain = "  " + pillText
	}
	return title, pillText, engText, metaPlain
}

func inspectorUsesTwoLineHeader(dl *core.Download, innerW int) bool {
	title, _, _, metaPlain := inspectorHeaderMeta(dl)
	titleMax := innerW - lipgloss.Width(metaPlain)
	return titleMax < 12 || (lipgloss.Width(title) > titleMax && innerW < 46)
}

func inspectorActionRowOffsetFor(dl *core.Download, innerW int) int {
	extra := 0
	if inspectorUsesTwoLineHeader(dl, innerW) {
		extra++
	}
	if dl.IsMerging {
		extra += 2
	}
	return extra
}

func (m Model) inspectorHeaderLines(dl *core.Download, innerW int) []string {
	var lines []string
	title, pillText, engText, metaPlain := inspectorHeaderMeta(dl)
	if inspectorUsesTwoLineHeader(dl, innerW) {
		lines = append(lines, m.styles.title.Render(truncateDisplay(title, innerW)))
		metaLine := m.renderStatusPill(dl.Status, pillText)
		if engText != "" {
			metaLine += "  " + m.styleEngineTag(dl.Engine, engText)
		}
		lines = append(lines, metaLine)
	} else {
		titleMax := max(1, innerW-lipgloss.Width(metaPlain))
		header := m.styles.title.Render(truncateDisplay(title, titleMax)) + "  " + m.renderStatusPill(dl.Status, pillText)
		if engText != "" {
			header += "  " + m.styleEngineTag(dl.Engine, engText)
		}
		lines = append(lines, header)
	}

	pctVal := core.ClampProgress(dl.Progress)
	pctLabel := fmt.Sprintf(" %.0f%%", pctVal)
	barW := clampInt(innerW-lipgloss.Width(pctLabel)-2, 6, 36)
	var bar string
	if (dl.Status == core.StatusProbing || dl.Status == core.StatusActive) && pctVal <= 0 {
		bar = m.renderIndeterminateBar(barW, m.spinnerIdx, false)
	} else {
		bar = m.renderProgressBar(dl.Status, pctVal, barW, false)
	}
	lines = append(lines, bar+m.styles.kvValue.Render(pctLabel))
	if dl.IsMerging {
		mergeText := core.StatusMergingProgress
		var mergeBar string
		if dl.MergeProgress != nil {
			mp := core.ClampProgress(*dl.MergeProgress)
			mergeText = fmt.Sprintf("%s %.0f%%", core.StatusMergingProgress, mp)
			mergeBar = m.renderProgressBar(core.StatusActive, mp, barW, false)
		} else {
			mergeBar = m.renderIndeterminateBar(barW, m.spinnerIdx, false)
		}
		lines = append(lines, m.styles.warn.Render(truncateDisplay(mergeText, innerW)))
		lines = append(lines, mergeBar)
	}
	lines = append(lines, m.renderInspectorActionRow(dl, innerW))
	return lines
}

var inspectorTabLabels = [inspectorTabCount]string{
	inspectorTabOverview: "\u25ce Overview",
	inspectorTabFiles:    "\u25eb Files",
	inspectorTabActivity: "\u2261 " + core.LabelActivity,
}

func inspectorTabDisplayLabel(dl *core.Download, tab int) string {
	base := inspectorTabLabels[tab]
	if dl == nil {
		return base
	}
	if tab == inspectorTabFiles {
		count := len(dl.Subfiles)
		if count == 0 {
			count = len(dl.Files)
		}
		if count > 0 {
			return fmt.Sprintf("%s (%d)", base, count)
		}
	}
	return base
}

type placedInspectorTab struct {
	index int
	label string
	start int
	end   int
}

func inspectorTabLayout(dl *core.Download, innerW, activeTab int) []placedInspectorTab {
	placed := make([]placedInspectorTab, 0, inspectorTabCount)
	x := 0
	for i := range inspectorTabCount {
		raw := inspectorTabDisplayLabel(dl, i)
		text := " " + raw + " "
		if i == activeTab {
			text = "[" + raw + "]"
		}
		tw := lipgloss.Width(text)
		if len(placed) > 0 && x+1+tw > innerW {
			break
		}
		if len(placed) > 0 {
			x++
		}
		placed = append(placed, placedInspectorTab{
			index: i,
			label: raw,
			start: x,
			end:   x + tw,
		})
		x += tw
	}
	return placed
}

func inspectorTabHitTest(dl *core.Download, innerW, relX int, activeTab int) (int, bool) {
	if relX < 0 {
		return 0, false
	}
	for _, tab := range inspectorTabLayout(dl, innerW, activeTab) {
		if relX >= tab.start && relX < tab.end {
			return tab.index, true
		}
	}
	return 0, false
}

func (m Model) renderInspectorTabBar(dl *core.Download, innerW int) string {
	placed := inspectorTabLayout(dl, innerW, m.inspectorTab)
	parts := make([]string, 0, len(placed))
	for _, tab := range placed {
		if tab.index == m.inspectorTab {
			parts = append(parts, m.styles.activeTab.Render(tab.label))
		} else if m.hover.kind == hoverInspectorTab && m.hover.inspTab == tab.index {
			parts = append(parts, m.styles.hoverTab.Render(tab.label))
		} else {
			parts = append(parts, m.styles.inactiveTab.Render(tab.label))
		}
	}
	return truncateDisplay(strings.Join(parts, " "), innerW)
}

func (m Model) inspectorLines(innerW, innerH int, items []core.Download) []string {
	dl, ok := m.selectedDownloadFrom(items)
	if !ok {
		lines := []string{
			m.styles.muted.Render(truncateDisplay("No download selected.", innerW)),
			m.styles.muted.Render(truncateDisplay("Select a row to see details.", innerW)),
		}
		for len(lines) < innerH {
			lines = append(lines, "")
		}
		return lines
	}

	info := make([]string, 0, innerH+10)
	info = append(info, m.inspectorHeaderLines(&dl, innerW)...)
	if innerH >= 8 {
		info = append(info, m.renderInspectorTabBar(&dl, innerW))
	}
	if innerH >= 10 {
		info = append(info, m.styles.divider.Render(horizontalRule(innerW)))
	}
	switch m.inspectorTab {
	case inspectorTabFiles:
		info = append(info, m.inspectorFilesLines(&dl, innerW)...)
	case inspectorTabActivity:
		info = append(info, m.inspectorActivityLines(&dl, innerW, innerH)...)
	default:
		info = append(info, m.inspectorMetaLines(&dl, innerW)...)
	}

	if len(info) > innerH {
		info = info[:innerH]
	}
	for len(info) < innerH {
		info = append(info, "")
	}
	return info
}

func inspectorContentWidths(sidebarW int, framed bool) (contentW, innerW int) {
	if framed {
		contentW = max(16, sidebarW-2)
		return contentW, max(14, contentW-2)
	}
	return sidebarW, max(16, sidebarW-2)
}

func inspectorPanelInnerWidth(w int) int {
	return max(20, w-4)
}

func (m Model) renderInspectorHeader(width int, items []core.Download) string {
	marker := "Details"
	hdrText := " " + marker
	rightHint := "Esc "
	if dl, ok := m.selectedDownloadFrom(items); ok && width >= 30 {
		if sid := core.ShortID(dl.ID); sid != "" {
			rightHint = "#" + sid + "  Esc "
		}
	}
	if width >= 18 {
		hdrText = alignPairASCII(" "+marker, rightHint, width)
	}
	return m.styles.sidebarHeader.Width(width).Render(padRightASCII(hdrText, width))
}

func (m Model) renderInspectorSidebarWithItems(w, totalH int, items []core.Download) string {
	framed := m.hasFramedPanes()
	contentW, innerW := inspectorContentWidths(w, framed)
	contentH := totalH
	if framed {
		contentH = max(1, totalH-2)
	}
	bodyH := max(1, contentH-1)
	lines := make([]string, 0, contentH)
	lines = append(lines, m.renderInspectorHeader(contentW, items))
	body := m.inspectorLines(innerW, bodyH, items)
	for _, l := range body {
		lines = append(lines, " "+l)
	}
	if len(lines) > contentH {
		lines = lines[:contentH]
	}
	out := strings.Join(lines, "\n")
	if framed {
		box := m.styles.paneBox
		if m.focusPane == paneInspector {
			box = m.styles.paneBoxFocused
		}
		return box.Width(contentW).Render(out)
	}
	return out
}

func (m Model) renderInspectorWithItems(w int, items []core.Download) string {
	totalH := m.inspectorTotalHeight()
	framed := m.hasFramedPanes()
	innerW := inspectorPanelInnerWidth(w)
	contentH := totalH
	if framed {
		contentH = max(1, totalH-2)
	}
	bodyH := max(1, contentH-1)
	lines := make([]string, 0, contentH)
	if !framed {
		lines = append(lines, m.renderInspectorHeader(w, items))
		for _, l := range m.inspectorLines(innerW, bodyH, items) {
			lines = append(lines, " "+l)
		}
		if len(lines) > contentH {
			lines = lines[:contentH]
		}
		return strings.Join(lines, "\n")
	}
	lines = append(lines, m.renderInspectorHeader(innerW, items))
	lines = append(lines, m.inspectorLines(innerW, bodyH, items)...)
	if len(lines) > contentH {
		lines = lines[:contentH]
	}
	return m.styles.inspectorBox.Width(max(22, w-2)).Render(strings.Join(lines, "\n"))
}
