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
		btns = append(btns, actionButton{id: "p", label: "[p Resume]", accent: true})
	case core.StatusActive, core.StatusQueued, core.StatusProbing:
		btns = append(btns, actionButton{id: "p", label: "[p Pause]"})
	case core.StatusFailed, core.StatusCanceled:
		btns = append(btns, actionButton{id: "r", label: "[r Retry]", accent: true})
	}
	if canCancelStatus(dl.Status) {
		btns = append(btns, actionButton{id: "c", label: "[c Cancel]"})
	}
	return append(btns, actionButton{id: "x", label: "[x Delete]", danger: true})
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
	x := 0
	placed := make([]actionButton, 0, len(btns))
	for _, b := range btns {
		bw := lipgloss.Width(b.label)
		if x > 0 && x+gap+bw > innerW {
			break
		}
		if x > 0 {
			x += gap
		}
		b.start = x
		b.end = x + bw
		placed = append(placed, b)
		x = b.end
	}
	return placed, gap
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
	title = core.SanitizeText(dl.Title)
	if title == "" {
		title = "(untitled)"
	}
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
		mergeText := "Merging audio and video..."
		var mergeBar string
		if dl.MergeProgress != nil {
			mp := core.ClampProgress(*dl.MergeProgress)
			mergeText = fmt.Sprintf("Merging audio and video... %.0f%%", mp)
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

func (m Model) inspectorMetaLines(dl *core.Download, innerW int) []string {
	var lines []string
	kv := func(label, val string) string {
		lbl := padRightASCII(label, 8)
		return m.styles.kvLabel.Render(lbl) + m.styles.kvValue.Render(truncateDisplay(val, max(1, innerW-8)))
	}
	if strings.TrimSpace(dl.ErrorMessage) != "" {
		lines = append(lines, m.styles.errorBanner.Render(padRightASCII(truncateDisplay("✗ "+core.SanitizeText(dl.ErrorMessage), innerW), innerW)))
	}
	lines = append(lines, kv("Source", core.SanitizeText(dl.Source)))
	lines = append(lines, kv("Dir", core.SanitizeText(dl.Dir)))
	sizeVal := fmt.Sprintf("%s / %s", core.FormatBytes(dl.CompletedBytes), core.FormatBytes(dl.TotalBytes))
	lines = append(lines, kv("Size", sizeVal))
	var speedParts []string
	if dl.DownloadSpeed > 0 || dl.Status == core.StatusActive {
		speedParts = append(speedParts, "DL "+core.FormatSpeed(dl.DownloadSpeed))
	}
	if dl.ETA > 0 {
		speedParts = append(speedParts, "ETA "+core.FormatETA(dl.ETA))
	}
	if dl.UploadSpeed > 0 {
		speedParts = append(speedParts, "UL "+core.FormatSpeed(dl.UploadSpeed))
	}
	if dl.Connections > 0 {
		speedParts = append(speedParts, fmt.Sprintf("Conn %d", dl.Connections))
	}
	if dl.Seeders > 0 {
		speedParts = append(speedParts, fmt.Sprintf("Seed %d", dl.Seeders))
	}
	if dl.Peers > 0 {
		speedParts = append(speedParts, fmt.Sprintf("Peer %d", dl.Peers))
	}
	if len(speedParts) > 0 {
		lines = append(lines, kv("Speed", strings.Join(speedParts, "  ")))
	}
	if dl.PlaylistCount > 0 {
		lines = append(lines, kv("List", fmt.Sprintf("%d/%d", dl.PlaylistIndex, dl.PlaylistCount)))
	}
	if dl.Engine == core.EngineYtDlp {
		var mediaParts []string
		if p := strings.TrimSpace(core.SanitizeText(string(dl.Media.Preset))); p != "" {
			mediaParts = append(mediaParts, "preset="+p)
		}
		if f := strings.TrimSpace(core.SanitizeText(dl.Media.FormatID)); f != "" {
			mediaParts = append(mediaParts, "format="+f)
		}
		if dl.Media.Playlist {
			mediaParts = append(mediaParts, "playlist")
		}
		if a := strings.TrimSpace(core.SanitizeText(dl.Media.AudioFormat)); a != "" {
			mediaParts = append(mediaParts, "audio="+a)
		}
		if dl.Media.Subtitles {
			mediaParts = append(mediaParts, "subs")
		}
		if dl.Media.UseAria2Downloader {
			mediaParts = append(mediaParts, core.Aria2Binary)
		}
		if len(mediaParts) > 0 {
			lines = append(lines, kv("Media", strings.Join(mediaParts, " ")))
		}
	}
	return lines
}

func (m Model) inspectorLogLines(dl *core.Download, innerW, availLog int) []string {
	if len(dl.LogTail) == 0 || availLog <= 0 {
		return nil
	}
	end := len(dl.LogTail) - clampInt(m.logScroll, 0, max(0, len(dl.LogTail)-1))
	if availLog > 1 {
		logRows := availLog - 1
		start := max(0, end-logRows)
		logHeader := fmt.Sprintf("Logs (%d-%d/%d · [/] scroll)", start+1, end, len(dl.LogTail))
		lines := make([]string, 0, end-start+1)
		lines = append(lines, m.styles.divider.Render(truncateDisplay("── "+logHeader+" "+horizontalRule(max(1, innerW-lipgloss.Width(logHeader)-4)), innerW)))
		for i := start; i < end; i++ {
			lines = append(lines, m.styles.muted.Render(truncateDisplay("  "+core.SanitizeText(dl.LogTail[i]), innerW)))
		}
		return lines
	}
	start := max(0, end-availLog)
	lines := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		lines = append(lines, m.styles.muted.Render(truncateDisplay("Log: "+core.SanitizeText(dl.LogTail[i]), innerW)))
	}
	return lines
}

func (m Model) inspectorLines(innerW, innerH int, items []core.Download) []string {
	dl, ok := m.selectedDownloadFrom(items)
	if !ok {
		lines := []string{
			m.styles.muted.Render(truncateDisplay("No download selected.", innerW)),
			m.styles.muted.Render(truncateDisplay("Select a row to see details and logs.", innerW)),
		}
		for len(lines) < innerH {
			lines = append(lines, "")
		}
		return lines
	}

	info := make([]string, 0, innerH+10)
	info = append(info, m.inspectorHeaderLines(&dl, innerW)...)
	if innerH >= 10 {
		info = append(info, m.styles.divider.Render(horizontalRule(innerW)))
	}
	info = append(info, m.inspectorMetaLines(&dl, innerW)...)
	info = append(info, m.inspectorLogLines(&dl, innerW, max(0, innerH-len(info)))...)

	if len(info) > innerH {
		info = info[:innerH]
	}
	for len(info) < innerH {
		info = append(info, "")
	}
	return info
}

func (m Model) renderInspectorSidebarWithItems(w, totalH int, items []core.Download) string {
	framed := m.hasFramedPanes()
	contentW := w
	contentH := totalH
	innerW := max(16, w-2)
	if framed {
		contentW = max(16, w-2)
		contentH = max(1, totalH-2)
		innerW = max(14, contentW-2)
	}
	bodyH := max(1, contentH-1)
	lines := make([]string, 0, contentH)
	hdrText := " ◆ DETAILS"
	if contentW >= 18 {
		hdrText = alignPairASCII(" ◆ DETAILS", "[i] ", contentW)
	}
	header := m.styles.sidebarHeader.Width(contentW).Render(padRightASCII(hdrText, contentW))
	lines = append(lines, header)
	body := m.inspectorLines(innerW, bodyH, items)
	for _, l := range body {
		lines = append(lines, " "+l)
	}
	if len(lines) > contentH {
		lines = lines[:contentH]
	}
	out := strings.Join(lines, "\n")
	if framed {
		return m.styles.paneBox.Width(contentW).Render(out)
	}
	return out
}

func (m Model) renderInspectorWithItems(w int, items []core.Download) string {
	totalH := m.inspectorTotalHeight()
	innerH := max(1, totalH-2)
	innerW := max(20, w-4)
	info := m.inspectorLines(innerW, innerH, items)
	return m.styles.inspectorBox.Width(max(22, w-2)).Render(strings.Join(info, "\n"))
}
