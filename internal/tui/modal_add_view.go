package tui

import (
	"fmt"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const (
	badgeKindOK    = "ok"
	badgeKindErr   = "err"
	badgeKindWarn  = "warn"
	badgeKindMuted = "muted"
)

func (m Model) renderAddModal(h int) string {
	boxW := m.modalBoxWidth()
	innerW := max(20, m.modalInnerWidth(boxW))
	body := make([]string, 0, 14)

	badgeText, badgeKind := m.addDetectionBadge()
	badgeIcon := "\u25cb "
	pillStyle := m.styles.statusPillMuted
	switch badgeKind {
	case badgeKindOK:
		badgeIcon = "\u2713 "
		pillStyle = m.styles.statusPillDone
	case badgeKindErr:
		badgeIcon = "\u2717 "
		pillStyle = m.styles.statusPillFailed
	case badgeKindWarn:
		badgeIcon = "! "
		pillStyle = m.styles.statusPillPaused
	}
	pillText := truncateDisplay(" "+badgeIcon+badgeText+" ", innerW)
	body = append(body, pillStyle.Render(pillText))

	if m.add.batchInput != "" {
		count := len(core.ParseBatchLines(m.add.batchInput))
		batchLabel := fmt.Sprintf("[batch: %d entries] (Ctrl+U to clear)", count)
		body = append(body, m.formatFieldLine(addFieldURL, core.LabelSource, batchLabel, innerW))
	} else {
		body = append(body, m.formatInputLine(addFieldURL, core.LabelSource, m.add.urlInput.View()))
	}
	body = append(body, m.formatInputLine(addFieldDir, core.LabelSaveTo, m.add.dirInput.View()))
	effEngine := m.addEffectiveEngine()
	isPlaylist := effEngine == core.EngineYtDlp && (m.add.playlist || core.IsPlaylistURL(m.addRawInput()))
	if m.addRenameEligible() {
		nameLabel := core.LabelFileName
		fetchingLabel := "Fetching file name..."
		if isPlaylist {
			nameLabel = core.LabelFolderName
			fetchingLabel = "Fetching folder name..."
		}
		body = append(body, m.formatInputLine(addFieldName, nameLabel, m.add.nameInput.View()))
		if m.add.probing && m.add.probeIntent == probeIntentName {
			body = append(body, m.styles.muted.Render(truncateDisplay(fetchingLabel, innerW)))
		}
	}
	if effEngine == core.EngineAria2 {
		body = append(body, m.styles.muted.Render(truncateDisplay(core.Aria2Binary+": uses global connections/split/limits from Settings.", innerW)))
	} else if effEngine == core.EngineYtDlp {
		presetVal := "< " + presetLabel(m.add.preset) + " >"
		if m.add.preset == core.PresetBest && !isPlaylist && m.add.bestRes != "" {
			presetVal = "< Best (" + core.SanitizeText(m.add.bestRes) + ") >"
		} else if m.add.preset == core.PresetCustom && strings.TrimSpace(m.add.formatID) != "" {
			presetVal = "< Custom (" + core.SanitizeText(m.add.formatID) + ") >"
		}
		if m.add.probing && !isPlaylist {
			presetVal = "(fetching qualities...)"
		} else if !isPlaylist && m.add.probe != nil {
			resolved := core.ResolvePresetQuality(*m.add.probe, m.add.preset, m.add.formatID, m.snap.Config.YtDlpAudioFormat)
			var parts []string
			if resolved.Format != "" {
				parts = append(parts, resolved.Format)
			}
			if resolved.TotalBytes > 0 {
				sizeLabel := core.FormatBytes(resolved.TotalBytes)
				if resolved.IsApprox {
					sizeLabel = "~" + sizeLabel
				}
				parts = append(parts, sizeLabel)
			}
			if len(parts) > 0 {
				presetVal += " \u00b7 " + strings.Join(parts, " \u00b7 ")
			}
		}
		body = append(body, m.formatFieldLine(addFieldPreset, core.LabelQuality, presetVal, innerW))
		if isPlaylist {
			body = append(body, m.styles.muted.Render(truncateDisplay("Playlist detected: saves videos in a playlist folder.", innerW)))
		}
		if m.add.preset == core.PresetCustom && !isPlaylist {
			btnText := core.LabelFetchFormats
			if m.add.probing {
				btnText = core.LabelFetchingFormats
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

	body = append(body, m.styles.divider.Render(horizontalRule(innerW)))
	hintPairs := [][2]string{
		{"Tab", "move"},
		{"Ctrl+V", "paste"},
	}
	if effEngine == core.EngineYtDlp {
		hintPairs = append(hintPairs, [2]string{"Left/Right", "change"})
		if !isPlaylist {
			hintPairs = append(hintPairs, [2]string{"f", "formats"})
		}
	}
	hintPairs = append(hintPairs, [2]string{"Enter", "add"}, [2]string{"Esc", "close"})
	return m.renderModalFrame(core.LabelAddDownload, "", body, hintPairs, boxW, h)
}

func (m Model) formatFieldLine(field int, label, val string, innerW int) string {
	marker := " "
	if m.add.focus == field {
		marker = "\u25b8"
	}
	line := fmt.Sprintf("%s %-14s %s", marker, label+":", core.SanitizeText(val))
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
		marker = "\u25b8"
		lblStyle = m.styles.fieldActive
	}
	prefix := fmt.Sprintf("%s %-14s ", marker, label+":")
	return lblStyle.Render(prefix) + inputView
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
