package tui

import (
	"fmt"
	"strings"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

func (m Model) renderAddModal(h int) string {
	boxW := m.modalBoxWidth()
	innerW := max(20, boxW-6)
	body := make([]string, 0, 14)

	badgeText, badgeKind := m.addDetectionBadge()
	badgeIcon := "○ "
	switch badgeKind {
	case "ok":
		badgeIcon = "✓ "
	case "err":
		badgeIcon = "✗ "
	case "warn":
		badgeIcon = "! "
	}
	badgeFit := truncateDisplay(badgeIcon+badgeText, innerW)
	switch badgeKind {
	case "ok":
		body = append(body, m.styles.ok.Render(badgeFit))
	case "err":
		body = append(body, m.styles.err.Render(badgeFit))
	case "warn":
		body = append(body, m.styles.warn.Render(badgeFit))
	default:
		body = append(body, m.styles.muted.Render(badgeFit))
	}

	if m.add.batchInput != "" {
		count := len(core.ParseBatchLines(m.add.batchInput))
		batchLabel := fmt.Sprintf("[batch: %d entries] (Ctrl+U to clear)", count)
		body = append(body, m.formatFieldLine(addFieldURL, "Source", batchLabel, innerW))
	} else {
		body = append(body, m.formatInputLine(addFieldURL, "Source", m.add.urlInput.View()))
	}
	body = append(body, m.formatInputLine(addFieldDir, "Save to", m.add.dirInput.View()))
	if m.addRenameEligible() {
		isPlaylist := m.add.playlist || core.IsPlaylistURL(m.addRawInput())
		nameLabel := "File name"
		fetchingLabel := "Fetching file name..."
		if isPlaylist {
			nameLabel = "Folder name"
			fetchingLabel = "Fetching folder name..."
		}
		body = append(body, m.formatInputLine(addFieldName, nameLabel, m.add.nameInput.View()))
		if m.add.probing && m.add.probeIntent == probeIntentName {
			body = append(body, m.styles.muted.Render(truncateDisplay(fetchingLabel, innerW)))
		}
	}
	if m.addEffectiveEngine() == core.EngineAria2 {
		body = append(body, m.styles.muted.Render(truncateDisplay("aria2: uses global connections/split/limits from Settings.", innerW)))
	} else if m.addEffectiveEngine() == core.EngineYtDlp {
		isPlaylist := m.add.playlist || core.IsPlaylistURL(m.addRawInput())
		presetVal := "< " + presetLabel(m.add.preset) + " >"
		if m.add.preset == core.PresetBest && !isPlaylist && m.add.bestRes != "" {
			presetVal = "< Best (" + core.SanitizeText(m.add.bestRes) + ") >"
		} else if m.add.preset == core.PresetCustom && strings.TrimSpace(m.add.formatID) != "" {
			presetVal = "< Custom (" + core.SanitizeText(m.add.formatID) + ") >"
		}
		if m.add.probing && !isPlaylist {
			presetVal = "(fetching qualities...)"
		}
		body = append(body, m.formatFieldLine(addFieldPreset, "Quality", presetVal, innerW))
		if isPlaylist {
			body = append(body, m.styles.muted.Render(truncateDisplay("Playlist detected: saves videos in a playlist folder.", innerW)))
		}
		if m.add.preset == core.PresetCustom && !isPlaylist {
			btnText := "[f] Fetch formats"
			if m.add.probing {
				btnText = "Fetching formats..."
			}
			body = append(body, m.formatFieldLine(addFieldFetchFormats, "Formats", btnText, innerW))
		}
	}

	if m.add.inlineMsg != "" {
		msg := truncateDisplay(core.SanitizeText(m.add.inlineMsg), innerW)
		if m.add.inlineIsErr {
			body = append(body, m.styles.err.Render(msg))
		} else {
			body = append(body, m.styles.warn.Render(msg))
		}
	}

	hintPairs := [][2]string{
		{"Tab", "move"},
		{"Ctrl+V", "paste"},
		{"Left/Right", "change"},
		{"f", "formats"},
		{"Enter", "add"},
		{"Esc", "close"},
	}
	return m.renderModalFrame("Add Download", "", body, hintPairs, boxW, h)
}

func (m Model) formatFieldLine(field int, label, val string, innerW int) string {
	marker := " "
	if m.add.focus == field {
		marker = "▸"
	}
	line := fmt.Sprintf("%s %-12s %s", marker, label+":", core.SanitizeText(val))
	fitted := truncateDisplay(line, innerW)
	if m.add.focus == field {
		return m.styles.menuSelected.Render(padRightASCII(fitted, innerW))
	}
	return m.styles.fieldLabel.Render(fitted)
}

func (m Model) formatInputLine(field int, label, inputView string) string {
	marker := " "
	lblStyle := m.styles.fieldLabel
	if m.add.focus == field {
		marker = "▸"
		lblStyle = m.styles.fieldActive
	}
	prefix := fmt.Sprintf("%s %-12s ", marker, label+":")
	return lblStyle.Render(prefix) + inputView
}

func engineLabel(e core.Engine) string {
	switch e {
	case core.EngineAria2:
		return core.Aria2Binary
	case core.EngineYtDlp:
		return core.YtDlpBinary
	default:
		return "Auto"
	}
}

func bestPresetResolution(formats []core.MediaFormat) string {
	bestCapped := 0
	bestAny := 0
	for _, f := range formats {
		if f.VCodec == "" || f.VCodec == "none" || f.Height <= 0 {
			continue
		}
		if f.Height > bestAny {
			bestAny = f.Height
		}
		if f.Height <= core.BestPresetMaxHeight && f.Height > bestCapped {
			bestCapped = f.Height
		}
	}
	h := bestCapped
	if h == 0 {
		h = bestAny
	}
	if h <= 0 {
		return ""
	}
	return fmt.Sprintf("%dp", h)
}

func presetLabel(p core.MediaPreset) string {
	switch p {
	case core.PresetBest:
		return "Best"
	case core.Preset2160p:
		return "2160p"
	case core.Preset1440p:
		return "1440p"
	case core.Preset1080p:
		return "1080p"
	case core.Preset720p:
		return "720p"
	case core.Preset480p:
		return "480p"
	case core.Preset360p:
		return "360p"
	case core.Preset240p:
		return "240p"
	case core.Preset144p:
		return "144p"
	case core.PresetAudio:
		return "Audio"
	case core.PresetCustom:
		return "Custom"
	default:
		return "Best"
	}
}
