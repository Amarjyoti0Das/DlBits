package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func (m Model) renderKVLine(label, val string, labelW, innerW int) string {
	lbl := padRightASCII(label, labelW)
	return m.styles.kvLabel.Render(lbl) + m.styles.kvValue.Render(truncateDisplay(val, max(1, innerW-labelW)))
}

func (m Model) inspectorMetaLines(dl *core.Download, innerW int) []string {
	var lines []string
	if strings.TrimSpace(dl.ErrorMessage) != "" {
		lines = append(lines, m.styles.errorBanner.Render(padRightASCII("\u2717 "+core.SanitizeText(dl.ErrorMessage), innerW)))
	}
	lines = append(lines, m.renderKVLine(core.LabelSource, core.SanitizeText(dl.Source), 10, innerW))
	lines = append(lines, m.renderKVLine(core.LabelSaveTo, core.SanitizeText(dl.Dir), 10, innerW))
	if sizeVal := formatTransferSize(dl.CompletedBytes, dl.TotalBytes); sizeVal != "--" {
		lines = append(lines, m.renderKVLine("Size", sizeVal, 10, innerW))
	}
	if f := strings.TrimSpace(core.SanitizeText(dl.Format)); f != "" {
		lines = append(lines, m.renderKVLine("Format", f, 10, innerW))
	}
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
		lines = append(lines, m.renderKVLine("Speed", strings.Join(speedParts, "  "), 10, innerW))
	}
	hist := m.itemSpeedHistory[dl.ID]
	if len(hist) == 0 {
		hist = m.speedHistory
	}
	if len(hist) > 0 && (dl.Status == core.StatusActive || dl.DownloadSpeed > 0) {
		sparkW := clampInt(innerW-10, 8, 24)
		spark := renderSparkline(hist, sparkW)
		lines = append(lines, m.styles.kvLabel.Render(padRightASCII("Activity", 10))+m.styles.speedDownload.Render(spark))
	}
	if cat := strings.TrimSpace(core.SanitizeText(dl.Category)); cat != "" {
		lines = append(lines, m.renderKVLine("Category", cat, 10, innerW))
	}
	if dl.SpeedLimit > 0 {
		lines = append(lines, m.renderKVLine("Limit", core.FormatSpeed(dl.SpeedLimit), 10, innerW))
	}
	if dl.PlaylistCount > 0 {
		lines = append(lines, m.renderKVLine("List", fmt.Sprintf("%d/%d", dl.PlaylistIndex, dl.PlaylistCount), 10, innerW))
	}
	if extID := strings.TrimSpace(core.SanitizeText(dl.ExternalID)); extID != "" {
		lines = append(lines, m.renderKVLine("Ext ID", extID, 10, innerW))
	}
	if !dl.AddedAt.IsZero() {
		addedStr := dl.AddedAt.Local().Format("2006-01-02 15:04:05")
		if !dl.UpdatedAt.IsZero() && dl.UpdatedAt.After(dl.AddedAt) {
			if dur := core.FormatETA(dl.UpdatedAt.Sub(dl.AddedAt)); dur != "--" {
				addedStr += "  (" + dur + ")"
			}
		}
		lines = append(lines, m.renderKVLine("Added", addedStr, 10, innerW))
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
			lines = append(lines, m.renderKVLine("Media", strings.Join(mediaParts, " "), 10, innerW))
		}
	}
	return lines
}

func (m Model) inspectorFilesLines(dl *core.Download, innerW int) []string {
	var lines []string
	if len(dl.Files) == 0 && len(dl.Subfiles) == 0 {
		return []string{m.styles.muted.Render(truncateDisplay("No files reported yet.", innerW))}
	}
	if len(dl.Subfiles) > 0 {
		if badge := formatSubfileBadge(dl.Subfiles); badge != "" {
			lines = append(lines, m.styles.kvLabel.Render(truncateDisplay(strings.Trim(badge, "[]"), innerW)))
		}
		for _, sf := range dl.Subfiles {
			pct := fmt.Sprintf("%3.0f%%", core.ClampProgress(sf.Progress))
			icon := statusIcon(sf.Status)
			prefix := icon + " " + pct + " "
			nameW := max(1, innerW-lipgloss.Width(prefix))
			line := m.styleStatusBadge(sf.Status, icon) + " " +
				m.styles.kvValue.Render(pct) + " " +
				m.styles.muted.Render(truncateDisplay(core.SanitizeText(sf.Title), nameW))
			lines = append(lines, line)
		}
	}
	if len(dl.Files) > 0 {
		if len(lines) > 0 {
			lines = append(lines, "")
			lines = append(lines, m.styles.kvLabel.Render(truncateDisplay(fmt.Sprintf("Output files (%d)", len(dl.Files)), innerW)))
		}
		for _, f := range dl.Files {
			lines = append(lines, m.styles.kvValue.Render(truncateDisplay("\u2022 "+core.SanitizeText(f), innerW)))
		}
	}
	return lines
}

func (m Model) inspectorActivityLines(dl *core.Download, innerW, innerH int) []string {
	var lines []string
	hist := m.itemSpeedHistory[dl.ID]
	if len(hist) == 0 {
		hist = m.speedHistory
	}
	if len(hist) > 0 {
		sparkW := clampInt(innerW-10, 8, 32)
		lines = append(lines, m.styles.kvLabel.Render(padRightASCII("Activity", 10))+m.styles.speedDownload.Render(renderSparkline(hist, sparkW)))
	}
	if strings.TrimSpace(dl.ErrorMessage) != "" {
		lines = append(lines, m.styles.errorBanner.Render(padRightASCII("\u2717 "+core.SanitizeText(dl.ErrorMessage), innerW)))
	}
	logs := m.globalLogLines()
	if len(logs) == 0 {
		lines = append(lines, m.styles.muted.Render(truncateDisplay("No activity logged yet.", innerW)))
		return lines
	}
	sid := strings.ToLower(core.ShortID(dl.ID))
	var filtered []string
	for _, entry := range logs {
		if sid != "" && strings.Contains(strings.ToLower(entry), sid) {
			filtered = append(filtered, entry)
		}
	}
	if len(filtered) == 0 {
		filtered = logs
	}
	maxLines := max(4, innerH-len(lines)-2)
	end := len(filtered) - clampInt(m.logScroll, 0, max(0, len(filtered)-1))
	start := max(0, end-maxLines)
	lines = append(lines, m.styles.kvLabel.Render(truncateDisplay(fmt.Sprintf("%s (%d)", core.LabelLogs, len(filtered)), innerW)))
	for _, entry := range filtered[start:end] {
		lines = append(lines, m.styles.muted.Render(truncateDisplay(core.SanitizeText(entry), innerW)))
	}
	return lines
}
