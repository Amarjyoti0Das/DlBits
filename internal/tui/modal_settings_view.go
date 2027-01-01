package tui

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const settingsLabelWidth = 24

type settingsViewportInfo struct {
	offset        int
	visible       int
	editableCount int
	lines         []string
	fieldAt       map[int]int
}

func (m Model) settingsVisibleRows() int {
	return m.settingsViewport(m.height).visible
}

func (m Model) settingsFitFor(h, focusRow, desiredOffset int) (int, int) {
	fields := m.settingsDisplayedFieldIndices()
	if len(fields) == 0 {
		return 0, 0
	}
	budget := max(1, h-8)
	for visible := min(len(fields), budget); visible >= 1; visible-- {
		_, off := clampViewport(focusRow, desiredOffset, len(fields), visible)
		lines, _ := m.settingsBodyLines(fields[off:min(len(fields), off+visible)])
		if len(lines) <= budget {
			return off, visible
		}
	}
	_, off := clampViewport(focusRow, desiredOffset, len(fields), 1)
	return off, 1
}

func (m Model) settingsViewport(h int) settingsViewportInfo {
	fields := m.settingsDisplayedFieldIndices()
	if len(fields) == 0 {
		lines, fieldAt := m.settingsBodyLines(nil)
		return settingsViewportInfo{lines: lines, fieldAt: fieldAt}
	}
	focusRow := 0
	for i, idx := range fields {
		if idx == m.settings.focus {
			focusRow = i
			break
		}
	}
	off, visible := m.settingsFitFor(h, focusRow, m.settings.offset)
	end := min(len(fields), off+visible)
	lines, fieldAt := m.settingsBodyLines(fields[off:end])
	editableCount := len(m.settingsEditableFieldIndices())
	return settingsViewportInfo{
		offset:        off,
		visible:       visible,
		editableCount: editableCount,
		lines:         lines,
		fieldAt:       fieldAt,
	}
}

func (m Model) settingsMeta(vp settingsViewportInfo) string {
	if vp.visible >= len(m.settingsDisplayedFieldIndices()) && vp.editableCount <= vp.visible {
		return ""
	}
	fields := m.settingsDisplayedFieldIndices()
	start := 1
	for _, idx := range fields[:min(vp.offset, len(fields))] {
		if m.settingsFieldEditable(idx) {
			start++
		}
	}
	end := start - 1
	for _, idx := range fields[min(vp.offset, len(fields)):min(len(fields), vp.offset+vp.visible)] {
		if m.settingsFieldEditable(idx) {
			end++
		}
	}
	if end < start || vp.editableCount == 0 {
		return ""
	}
	return fmt.Sprintf("(%d-%d/%d)", start, end, vp.editableCount)
}

func (m Model) settingsBodyLines(fields []int) ([]string, map[int]int) {
	innerW := max(20, m.modalInnerWidth(m.modalBoxWidth()))
	lines := make([]string, 0, len(fields)+6)
	fieldAt := make(map[int]int, len(fields))
	if note := m.settingsExternalNotice(innerW); note != "" {
		lines = append(lines, m.styles.warn.Render(note))
	}
	if m.settings.saving {
		lines = append(lines, m.styles.muted.Render(truncateDisplay("Saving...", innerW)))
	}
	lastGroup := settingsGroup(-1)
	for _, idx := range fields {
		group := settingsFieldSpecs[idx].group
		if group != lastGroup {
			if lastGroup != settingsGroup(-1) {
				lines = append(lines, "")
			}
			lines = append(lines, m.renderSettingsSectionHeader(group, innerW))
			lastGroup = group
		}
		fieldAt[len(lines)] = idx
		lines = append(lines, m.renderSettingsField(idx, innerW))
	}
	if m.settings.inlineErr != "" {
		lines = append(lines, m.styles.err.Render(truncateDisplay("Error: "+core.SanitizeText(m.settings.inlineErr), innerW)))
	}
	if globalLogs := m.globalLogLines(); len(globalLogs) > 0 {
		lines = append(lines, "")
		header := fmt.Sprintf("%s (%d)", core.LabelLogs, len(globalLogs))
		ruleW := max(1, innerW-lipgloss.Width(header)-1)
		lines = append(lines, m.styles.modalSection.Render(header)+m.styles.divider.Render(" "+horizontalRule(ruleW)))
		end := len(globalLogs) - clampInt(m.logScroll, 0, max(0, len(globalLogs)-1))
		start := max(0, end-6)
		for i := start; i < end; i++ {
			lines = append(lines, m.styles.muted.Render(truncateDisplay("  "+globalLogs[i], innerW)))
		}
	}
	return lines, fieldAt
}

func (m Model) globalLogLines() []string {
	var out []string
	for _, dl := range m.snap.Downloads {
		id := core.ShortID(dl.ID)
		for _, line := range dl.LogTail {
			clean := core.SanitizeText(line)
			if clean == "" {
				continue
			}
			if id != "" {
				out = append(out, "["+id+"] "+clean)
			} else {
				out = append(out, clean)
			}
		}
	}
	return out
}

func (m Model) settingsExternalNotice(innerW int) string {
	if !m.snap.Health.Aria2External {
		return ""
	}
	host := ""
	raw := strings.TrimSpace(m.snap.Config.ExternalRPCURL)
	if u, err := url.Parse(raw); err == nil {
		host = core.SanitizeText(u.Host)
		if host == "" {
			host = core.SanitizeText(raw)
		}
	}
	if host != "" {
		return truncateDisplay("External aria2 @ "+host+": global options read-only, RPC fixed.", innerW)
	}
	return truncateDisplay("External aria2: global options read-only, RPC fixed.", innerW)
}

func (m Model) renderSettingsSectionHeader(group settingsGroup, innerW int) string {
	title := settingsGroupLabel(group)
	ruleW := max(1, innerW-lipgloss.Width(title)-1)
	return m.styles.modalSection.Render(title) + m.styles.divider.Render(" "+horizontalRule(ruleW))
}

func (m Model) settingsToggleValue(field int) string {
	switch field {
	case setFieldYtDlpUseAria2:
		return "< " + boolWord(m.settings.useAria2, "On", "Off") + " >"
	case setFieldYtDlpAudioFormat:
		return "< " + core.SanitizeText(m.settings.audioFormat) + " >"
	case setFieldYtDlpVideoFormat:
		return "< " + core.SanitizeText(m.settings.videoFormat) + " >"
	case setFieldYtDlpSubtitles:
		return "< " + boolWord(m.settings.subtitles, "On", "Off") + " >"
	case setFieldTheme:
		return "< " + core.SanitizeText(m.settings.theme) + " >"
	case setFieldAdvanced:
		return "< " + boolWord(m.settings.showAdvanced, "Shown", "Hidden") + " >"
	default:
		return ""
	}
}

func (m Model) settingsToggleStyle(field int) lipgloss.Style {
	switch field {
	case setFieldYtDlpUseAria2:
		if m.settings.useAria2 {
			return m.styles.ok
		}
		return m.styles.muted
	case setFieldYtDlpSubtitles:
		if m.settings.subtitles {
			return m.styles.ok
		}
		return m.styles.muted
	case setFieldAdvanced:
		if m.settings.showAdvanced {
			return m.styles.ok
		}
		return m.styles.muted
	default:
		return m.styles.kvValue
	}
}

func (m Model) renderSettingsField(idx int, innerW int) string {
	spec := settingsFieldSpecs[idx]
	focused := m.settingsFieldEditable(idx) && idx == m.settings.focus
	readOnly := m.snap.Health.Aria2External && spec.externalReadOnly
	marker := " "
	labelStyle := m.styles.kvLabel
	if focused {
		marker = "\u25b8"
		labelStyle = m.styles.fieldActive
	}
	labelW := clampInt(innerW-12, 8, settingsLabelWidth)
	label := truncateDisplay(spec.label+":", labelW)
	prefix := fmt.Sprintf("%s %-*s ", marker, labelW, label)
	switch {
	case readOnly:
		val := nonEmptyOrDash(strings.TrimSpace(m.settingsValue(idx))) + "  (read-only)"
		return m.styles.muted.Render(truncateDisplay(prefix+val, innerW))
	case spec.isToggle:
		val := m.settingsToggleValue(idx)
		if idx == setFieldTheme {
			swatchPlain := "\u25cf \u25cf \u25cf \u25cf \u25cf"
			swatchStyled := renderThemeSwatchWithBg(m.settings.theme, focused, m.styles.menuSelected)
			left := truncateDisplay(prefix+val, max(1, innerW-lipgloss.Width(swatchPlain)-1))
			gap := max(1, innerW-lipgloss.Width(left)-lipgloss.Width(swatchPlain))
			if focused {
				return m.styles.menuSelected.Render(left+strings.Repeat(" ", gap)) + swatchStyled
			}
			valAvail := max(0, innerW-lipgloss.Width(swatchPlain)-1-lipgloss.Width(prefix))
			valFitted := truncateDisplay(val, valAvail)
			left = prefix + valFitted
			gap = max(1, innerW-lipgloss.Width(left)-lipgloss.Width(swatchPlain))
			return labelStyle.Render(prefix) + m.settingsToggleStyle(idx).Render(valFitted) + strings.Repeat(" ", gap) + swatchStyled
		}
		if focused {
			plain := truncateDisplay(prefix+val, innerW)
			return m.styles.menuSelected.Render(padRightASCII(plain, innerW))
		}
		valAvail := max(0, innerW-lipgloss.Width(prefix))
		valFitted := truncateDisplay(val, valAvail)
		return labelStyle.Render(prefix) + m.settingsToggleStyle(idx).Render(valFitted)
	default:
		if idx >= 0 && idx < settingsFieldCount && !spec.isToggle {
			return labelStyle.Render(prefix) + m.settings.inputs[idx].View()
		}
		return labelStyle.Render(truncateDisplay(prefix, innerW))
	}
}

func (m Model) renderSettingsModal(h int) string {
	vp := m.settingsViewport(h)
	boxW := m.modalBoxWidth()
	hints := [][2]string{
		{"Tab", "move"},
		{"\u2190/\u2192/Space", "change"},
		{"Enter/Ctrl+S", "save"},
		{"Esc", "cancel"},
	}
	if len(m.settingsDisplayedFieldIndices()) > vp.visible {
		hints[0] = [2]string{"Tab/PgUp/Dn", "move"}
	}
	return m.renderModalFrame("Settings", m.settingsMeta(vp), vp.lines, hints, boxW, h)
}
