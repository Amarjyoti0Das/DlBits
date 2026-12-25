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
		return "●"
	case core.StatusQueued:
		return "○"
	case core.StatusPaused:
		return "‖"
	case core.StatusCompleted:
		return "✓"
	case core.StatusFailed:
		return "✗"
	case core.StatusProbing:
		return "◌"
	case core.StatusCanceled:
		return "⊘"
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

func (m Model) tableProgressBarCell(status core.Status, pctVal float64, col tableColLayout, selected, allowIndeterminate bool) string {
	if allowIndeterminate && (status == core.StatusProbing || status == core.StatusActive) && pctVal <= 0 {
		return m.renderIndeterminateBar(col.barW, m.spinnerIdx, selected)
	}
	return m.renderProgressBar(status, pctVal, col.barW, selected)
}

func (m Model) renderDownloadRow(
	dl core.Download,
	selected, hovered, hasTree, isCollapsed bool,
	col tableColLayout,
) string {
	cellStyle := func(st lipgloss.Style) lipgloss.Style {
		if selected {
			return m.styles.rowSelectedBg.Inherit(st)
		}
		return st
	}
	metrics := newTableRowMetrics(dl.Status, dl.Progress, dl.CompletedBytes, dl.TotalBytes, dl.DownloadSpeed, dl.ETA, tableStatusW, col.pctW)
	cursor := " "
	if selected {
		cursor = m.styles.selectedBar.Render("┃")
	} else if hovered {
		cursor = m.styles.selectedBar.Render("▸")
	}
	title := core.SanitizeText(dl.Title)
	if title == "" {
		title = core.SanitizeText(dl.Source)
	}
	if dl.PlaylistCount > 0 {
		title = fmt.Sprintf("[%d/%d] %s", dl.PlaylistIndex, dl.PlaylistCount, title)
	}
	if hasTree {
		if isCollapsed {
			title = "▸ " + title
		} else {
			title = "▾ " + title
		}
	}
	titleCell := padRightASCII(title, col.titleW)

	var styledTitle string
	var styledPct string
	if selected {
		styledTitle = cellStyle(m.styles.selectedRow).Render(titleCell)
		styledPct = cellStyle(m.styles.selectedRow).Render(metrics.pct)
	} else if hovered {
		styledTitle = m.styles.fieldActive.Render(titleCell)
		styledPct = metrics.pct
	} else {
		styledTitle = titleCell
		styledPct = metrics.pct
		switch dl.Status {
		case core.StatusCompleted, core.StatusCanceled:
			styledTitle = m.styles.muted.Render(titleCell)
			styledPct = m.styles.muted.Render(metrics.pct)
		case core.StatusFailed:
			styledTitle = m.styles.err.Render(titleCell)
		}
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
		cols = append(cols, m.tableProgressBarCell(dl.Status, metrics.pctVal, col, selected, true))
	}
	cols = append(cols, styledPct)
	if col.showSpeedETA {
		if metrics.speed != "" || metrics.eta != "" {
			rowSpeed := padLeftASCII(metrics.speed, col.speedW)
			rowETA := padLeftASCII(metrics.eta, col.etaW)
			var speedCell string
			if selected {
				speedCell = cellStyle(m.styles.selectedRow).Render(rowSpeed)
			} else if dl.DownloadSpeed > 0 && (dl.Status == core.StatusActive || dl.Status == core.StatusProbing) {
				speedCell = m.styles.speedDL.Render(rowSpeed)
			} else {
				speedCell = rowSpeed
			}
			cols = append(cols, speedCell, cellStyle(m.styles.muted).Render(rowETA))
		} else {
			ctxText, ctxStyle := m.rowContextCell(&dl, col.speedW+1+col.etaW)
			cols = append(cols, cellStyle(ctxStyle).Render(ctxText))
		}
	}

	sp := " "
	if selected {
		sp = m.styles.rowSelectedBg.Render(" ")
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
			label := "Merging..."
			if dl.MergeProgress != nil && *dl.MergeProgress > 0 {
				label = fmt.Sprintf("Merging %.0f%%", core.ClampProgress(*dl.MergeProgress))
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

func (m Model) renderSubfileRow(sf core.Subfile, isLast bool, col tableColLayout) string {
	branch := "├─ "
	if isLast {
		branch = "└─ "
	}
	metrics := newTableRowMetrics(sf.Status, sf.Progress, sf.CompletedBytes, sf.TotalBytes, sf.DownloadSpeed, sf.ETA, tableStatusW, col.pctW)
	subTitle := core.SanitizeText(sf.Title)
	subTitleCell := padRightASCII("  "+branch+subTitle, col.titleW)
	subCols := []string{
		" ",
		m.styleStatusBadge(sf.Status, metrics.icon),
		m.styles.muted.Render(subTitleCell),
	}
	if col.showEngine {
		subCols = append(subCols, strings.Repeat(" ", col.engW))
	}
	if col.showSize {
		subCols = append(subCols, m.styles.muted.Render(padLeftASCII(metrics.size, col.sizeW)))
	}
	if col.showBar {
		subCols = append(subCols, m.tableProgressBarCell(sf.Status, metrics.pctVal, col, false, false))
	}
	subCols = append(subCols, m.styles.muted.Render(metrics.pct))
	if col.showSpeedETA {
		subCols = append(subCols,
			m.styles.muted.Render(padLeftASCII(metrics.speed, col.speedW)),
			m.styles.muted.Render(padLeftASCII(metrics.eta, col.etaW)),
		)
	}
	return " " + strings.Join(subCols, " ") + " "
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
