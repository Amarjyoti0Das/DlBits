package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func statusIcon(status core.Status) string {
	switch status {
	case core.StatusActive:
		return "\u25cf"
	case core.StatusQueued:
		return "\u25cb"
	case core.StatusPaused:
		return "\u2016"
	case core.StatusCompleted:
		return "\u2713"
	case core.StatusFailed:
		return "\u2717"
	case core.StatusProbing:
		return "\u25cc"
	case core.StatusCanceled:
		return "\u2298"
	default:
		return "?"
	}
}

func newTableRowMetrics(status core.Status, progress float64, completed, total, speed int64, eta time.Duration, statusW, pctW int) tableRowMetrics {
	pctVal := core.ClampProgress(progress)
	size := ""
	if total > 0 || completed > 0 {
		size = formatTransferSize(completed, total)
	}
	speedText, etaText := "", ""
	if speed > 0 {
		speedText = core.FormatSpeed(speed)
	}
	if eta > 0 {
		etaText = core.FormatETA(eta)
	}
	return tableRowMetrics{
		status: status,
		icon:   padRightASCII(statusIcon(status), statusW),
		pctVal: pctVal,
		pct:    padLeftASCII(fmt.Sprintf("%.0f%%", pctVal), pctW),
		size:   size,
		speed:  speedText,
		eta:    etaText,
	}
}

func (m Model) rowCellStyler(selected, hovered bool) (func(lipgloss.Style) lipgloss.Style, string) {
	cellStyle := func(st lipgloss.Style) lipgloss.Style {
		if selected {
			return m.styles.rowSelectedBg.Inherit(st)
		}
		if hovered {
			return m.styles.rowHoverBg.Inherit(st)
		}
		return st
	}
	sp := " "
	if selected {
		sp = m.styles.rowSelectedBg.Render(" ")
	} else if hovered {
		sp = m.styles.rowHoverBg.Render(" ")
	}
	return cellStyle, sp
}

func (m Model) renderRowCursor(id string, selected, hovered bool, cellStyle func(lipgloss.Style) lipgloss.Style) string {
	if m.multiSelected[id] {
		return cellStyle(m.styles.selectedBar).Render("\u25a3")
	}
	if len(m.multiSelected) > 0 {
		return cellStyle(m.styles.muted).Render("\u25a2")
	}
	if selected {
		return m.styles.rowSelectedBg.Inherit(m.styles.selectedBar).Render("\u258e")
	}
	if hovered {
		return m.styles.rowHoverBg.Inherit(m.styles.selectedBar).Render("\u25b8")
	}
	return " "
}

func formatSubfileBadge(subfiles []core.Subfile) string {
	total := len(subfiles)
	if total <= 1 {
		return ""
	}
	allStreams := true
	done := 0
	for _, sf := range subfiles {
		if sf.Kind != "video" && sf.Kind != "audio" && sf.Kind != "subtitle" {
			allStreams = false
		}
		if sf.Status == core.StatusCompleted {
			done++
		}
	}
	noun := "files"
	if allStreams {
		noun = "streams"
	}
	if done > 0 && done < total {
		return fmt.Sprintf("[%d/%d %s]", done, total, noun)
	}
	return fmt.Sprintf("[%d %s]", total, noun)
}

func formatRowTitle(dl core.Download) string {
	title := core.SanitizeText(dl.Title)
	if title == "" {
		title = core.SanitizeText(dl.Source)
	}
	if dl.PlaylistCount > 0 {
		title = fmt.Sprintf("[%d/%d] %s", dl.PlaylistIndex, dl.PlaylistCount, title)
	}
	if badge := formatSubfileBadge(dl.Subfiles); badge != "" {
		title = title + " " + badge
	}
	return title
}

func (m Model) renderStyledRowTitle(titleCell string, status core.Status, selected, hovered bool, cellStyle func(lipgloss.Style) lipgloss.Style) string {
	if selected {
		return cellStyle(m.styles.selectedRow).Render(titleCell)
	}
	if hovered {
		return cellStyle(m.styles.fieldActive).Render(titleCell)
	}
	switch status {
	case core.StatusCompleted, core.StatusCanceled:
		return m.styles.muted.Render(titleCell)
	case core.StatusFailed:
		return m.styles.err.Render(titleCell)
	default:
		return titleCell
	}
}

func (m Model) renderRowSpeedCell(rowSpeed string, dl core.Download, selected bool, cellStyle func(lipgloss.Style) lipgloss.Style) string {
	if selected {
		return cellStyle(m.styles.selectedRow).Render(rowSpeed)
	}
	if dl.DownloadSpeed > 0 && (dl.Status == core.StatusActive || dl.Status == core.StatusProbing) {
		return cellStyle(m.styles.speedDownload).Render(rowSpeed)
	}
	return cellStyle(lipgloss.NewStyle()).Render(rowSpeed)
}

func (m Model) tableProgressBarCell(status core.Status, pctVal float64, barW int, selected, hovered, allowIndeterminate bool) string {
	var rowBg lipgloss.Style
	hasBg := false
	if selected {
		rowBg = m.styles.rowSelectedBg
		hasBg = true
	} else if hovered {
		rowBg = m.styles.rowHoverBg
		hasBg = true
	}
	if allowIndeterminate && (status == core.StatusProbing || status == core.StatusActive) && pctVal <= 0 {
		return m.renderIndeterminateBarBg(barW, m.spinnerIdx, hasBg, rowBg)
	}
	return m.renderProgressBarBg(status, pctVal, barW, hasBg, rowBg)
}

func (m Model) renderDownloadProRow(
	dl core.Download,
	selected, hovered bool,
	col tableColLayout,
) (string, string) {
	cellStyle, sp := m.rowCellStyler(selected, hovered)
	metrics := newTableRowMetrics(dl.Status, dl.Progress, dl.CompletedBytes, dl.TotalBytes, dl.DownloadSpeed, dl.ETA, tableStatusW, col.pctW)
	cursor := m.renderRowCursor(dl.ID, selected, hovered, cellStyle)
	title := formatRowTitle(dl)

	usableW := col.innerW
	if col.showScroll {
		usableW = max(1, usableW-1)
	}
	rightParts := ""
	engPart := ""
	if col.showEngine {
		engPart = core.SanitizeText(string(dl.Engine))
	}
	if col.showSpeedETA && (metrics.speed != "" || metrics.eta != "") {
		rightParts = padLeftASCII(metrics.speed, col.speedW) + " " + padLeftASCII(metrics.eta, col.etaW)
	}
	rightReserve := 0
	if engPart != "" {
		rightReserve += lipgloss.Width(engPart) + 2
	}
	if rightParts != "" {
		rightReserve += lipgloss.Width(rightParts) + 2
	}
	titleW := max(1, usableW-6-rightReserve)
	styledTitle := m.renderStyledRowTitle(padRightASCII(title, titleW), dl.Status, selected, hovered, cellStyle)

	line1 := sp + cursor + sp + cellStyle(m.styleStatusStyle(dl.Status)).Render(metrics.icon) + sp + styledTitle
	if engPart != "" {
		line1 += sp + sp + cellStyle(m.styleEngineStyle(dl.Engine)).Render(engPart)
	}
	if rightParts != "" {
		rowSpeed := padLeftASCII(metrics.speed, col.speedW)
		rowETA := padLeftASCII(metrics.eta, col.etaW)
		speedCell := m.renderRowSpeedCell(rowSpeed, dl, selected, cellStyle)
		line1 += sp + sp + speedCell + sp + cellStyle(m.styles.muted).Render(rowETA)
	}
	line1 += sp

	indent := "    "
	if selected {
		indent = m.styles.rowSelectedBg.Inherit(m.styles.selectedBar).Render("\u258e") + m.styles.rowSelectedBg.Render("   ")
	} else if hovered {
		indent = m.styles.rowHoverBg.Render("    ")
	}
	barW := clampInt(usableW/3, 12, 34)
	bar := m.tableProgressBarCell(dl.Status, metrics.pctVal, barW, selected, hovered, true)
	pctStyled := cellStyle(m.styles.muted).Render(metrics.pct)
	if selected {
		pctStyled = cellStyle(m.styles.selectedRow).Render(metrics.pct)
	}
	sizeText := ""
	if col.showSize && metrics.size != "" {
		sizeText = metrics.size
	}
	sizeStyled := cellStyle(m.styles.muted).Render(sizeText)
	ctxReserve := 0
	if sizeText != "" {
		ctxReserve = lipgloss.Width(sizeText) + 2
	}
	ctxAvail := max(0, usableW-4-barW-1-col.pctW-2-ctxReserve)
	ctxPlain, ctxStyle := m.rowContextCell(&dl, ctxAvail)
	if strings.TrimSpace(ctxPlain) == "" {
		ctxPlain = padLeftASCII(core.FormatStatusBadge(dl.Status), ctxAvail)
		ctxStyle = m.styles.muted
	}
	left2 := sp + indent + bar + sp + pctStyled
	if sizeText != "" {
		left2 += sp + sp + sizeStyled
	}
	remW := max(0, usableW-lipgloss.Width(stripANSI(left2))-1)
	line2 := left2 + cellStyle(ctxStyle).Render(padLeftASCII(strings.TrimSpace(ctxPlain), remW)) + sp
	return line1, line2
}

func (m Model) renderDownloadRow(
	dl core.Download,
	selected, hovered bool,
	col tableColLayout,
) string {
	cellStyle, sp := m.rowCellStyler(selected, hovered)
	metrics := newTableRowMetrics(dl.Status, dl.Progress, dl.CompletedBytes, dl.TotalBytes, dl.DownloadSpeed, dl.ETA, tableStatusW, col.pctW)
	cursor := m.renderRowCursor(dl.ID, selected, hovered, cellStyle)
	titleCell := padRightASCII(formatRowTitle(dl), col.titleW)
	styledTitle := m.renderStyledRowTitle(titleCell, dl.Status, selected, hovered, cellStyle)

	styledPct := metrics.pct
	if selected {
		styledPct = cellStyle(m.styles.selectedRow).Render(metrics.pct)
	} else if hovered {
		styledPct = cellStyle(lipgloss.NewStyle()).Render(metrics.pct)
	} else if dl.Status == core.StatusCompleted || dl.Status == core.StatusCanceled {
		styledPct = m.styles.muted.Render(metrics.pct)
	}

	cols := []string{
		cursor,
		cellStyle(m.styleStatusStyle(dl.Status)).Render(metrics.icon),
		styledTitle,
	}
	if col.showEngine {
		engText := padLeftASCII(core.SanitizeText(string(dl.Engine)), col.engW)
		cols = append(cols, cellStyle(m.styleEngineStyle(dl.Engine)).Render(engText))
	}
	if col.showSize {
		cols = append(cols, cellStyle(m.styles.muted).Render(padLeftASCII(metrics.size, col.sizeW)))
	}
	if col.showBar {
		cols = append(cols, m.tableProgressBarCell(dl.Status, metrics.pctVal, col.barW, selected, hovered, true))
	}
	cols = append(cols, styledPct)
	if col.showSpeedETA {
		if metrics.speed != "" || metrics.eta != "" {
			rowSpeed := padLeftASCII(metrics.speed, col.speedW)
			rowETA := padLeftASCII(metrics.eta, col.etaW)
			cols = append(cols, m.renderRowSpeedCell(rowSpeed, dl, selected, cellStyle), cellStyle(m.styles.muted).Render(rowETA))
		} else {
			ctxText, ctxStyle := m.rowContextCell(&dl, col.speedW+1+col.etaW)
			cols = append(cols, cellStyle(ctxStyle).Render(ctxText))
		}
	}
	return sp + strings.Join(cols, sp) + sp
}

func startupStatusText(dl *core.Download) string {
	switch dl.Status {
	case core.StatusProbing:
		if dl.SourceKind == core.SourceMagnet {
			return "Fetching metadata..."
		}
		return "Preparing..."
	case core.StatusActive:
		if dl.CompletedBytes == 0 && !dl.IsMerging {
			if dl.SourceKind == core.SourceMagnet || dl.SourceKind == core.SourceTorrentFile {
				return "Finding peers..."
			}
			return "Connecting..."
		}
	}
	return ""
}

func (m Model) rowContextCell(dl *core.Download, rightW int) (string, lipgloss.Style) {
	switch dl.Status {
	case core.StatusFailed:
		reason := strings.TrimSpace(core.SanitizeText(dl.ErrorMessage))
		if reason == "" {
			reason = "Failed"
		}
		return padRightASCII(reason, rightW), m.styles.err
	case core.StatusPaused:
		return padLeftASCII("Paused", rightW), m.styles.warn
	case core.StatusQueued:
		return padLeftASCII("Queued", rightW), m.styles.muted
	case core.StatusProbing:
		return padLeftASCII(startupStatusText(dl), rightW), m.styles.spinner
	case core.StatusActive:
		if dl.IsMerging {
			label := core.StatusMergingProgress
			if dl.MergeProgress != nil && *dl.MergeProgress > 0 {
				label = fmt.Sprintf("%s %.0f%%", core.LabelMerging, core.ClampProgress(*dl.MergeProgress))
			}
			return padLeftASCII(label, rightW), m.styles.spinner
		}
		if info := startupStatusText(dl); info != "" {
			return padLeftASCII(info, rightW), m.styles.spinner
		}
		return strings.Repeat(" ", rightW), m.styles.muted
	default:
		return strings.Repeat(" ", rightW), m.styles.muted
	}
}

func formatTransferSize(done, total int64) string {
	if total > 0 && done >= total {
		return core.FormatBytes(total)
	}
	if total > 0 {
		return core.FormatBytes(done) + "/" + core.FormatBytes(total)
	}
	if done > 0 {
		return core.FormatBytes(done)
	}
	return "--"
}
