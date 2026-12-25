package tui

import (
	"fmt"
	"net/url"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

const settingsLabelWidth = 22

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
	innerW := max(20, m.modalBoxWidth()-6)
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
				lines = append(lines, m.styles.divider.Render(horizontalRule(innerW)))
			}
			lines = append(lines, m.renderSettingsSectionHeader(group, innerW))
			lastGroup = group
		}
		fieldAt[len(lines)] = idx
		lines = append(lines, m.renderSettingsField(idx, innerW))
		if idx == setFieldAdvanced && m.settings.showAdvanced {
			lines = append(lines, m.styles.divider.Render(horizontalRule(innerW)))
		}
	}
	if m.settings.inlineErr != "" {
		lines = append(lines, m.styles.err.Render(truncateDisplay("Error: "+core.SanitizeText(m.settings.inlineErr), innerW)))
	}
	return lines, fieldAt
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
	return m.styles.fieldActive.Render(title) + m.styles.divider.Render(" "+horizontalRule(ruleW))
}

func (m Model) settingsToggleValue(field int) string {
	switch field {
	case setFieldYtDlpUseAria2:
		return "< " + boolWord(m.settings.useAria2, "On", "Off") + " >"
	case setFieldYtDlpAudioFormat:
		return "< " + core.SanitizeText(m.settings.audioFormat) + " >"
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

func (m Model) renderSettingsField(idx int, innerW int) string {
	spec := settingsFieldSpecs[idx]
	focused := m.settingsFieldEditable(idx) && idx == m.settings.focus
	readOnly := m.snap.Health.Aria2External && spec.externalReadOnly
	marker := " "
	labelStyle := m.styles.fieldLabel
	if focused {
		marker = "▸"
		labelStyle = m.styles.fieldActive
	}
	labelW := clampInt(innerW-12, 8, settingsLabelWidth)
	prefix := fmt.Sprintf("%s %-*s ", marker, labelW, spec.label+":")
	switch {
	case readOnly:
		val := nonEmptyOrDash(strings.TrimSpace(m.settingsValue(idx))) + "  [read-only]"
		return m.styles.muted.Render(truncateDisplay(prefix+val, innerW))
	case spec.isToggle:
		val := m.settingsToggleValue(idx)
		if idx == setFieldTheme {
			swatchPlain := "● ● ● ● ●"
			swatchStyled := renderThemeSwatch(m.settings.theme)
			left := truncateDisplay(prefix+val, max(1, innerW-lipgloss.Width(swatchPlain)-1))
			gap := max(1, innerW-lipgloss.Width(left)-lipgloss.Width(swatchPlain))
			if focused {
				return m.styles.menuSelected.Render(left+strings.Repeat(" ", gap)) + swatchStyled
			}
			return labelStyle.Render(left) + strings.Repeat(" ", gap) + swatchStyled
		}
		plain := truncateDisplay(prefix+val, innerW)
		if focused {
			return m.styles.menuSelected.Render(padRightASCII(plain, innerW))
		}
		return labelStyle.Render(plain)
	default:
		if ti, ok := m.settings.inputs[idx]; ok {
			return labelStyle.Render(prefix) + ti.View()
		}
		return labelStyle.Render(prefix)
	}
}

func (m Model) renderSettingsModal(h int) string {
	vp := m.settingsViewport(h)
	boxW := m.modalBoxWidth()
	hints := [][2]string{
		{"Tab", "move"},
		{"←/→/Space", "change"},
		{"Enter/Ctrl+S", "save"},
		{"Esc", "cancel"},
	}
	if len(m.settingsDisplayedFieldIndices()) > vp.visible {
		hints[0] = [2]string{"Tab/PgUp/Dn", "move"}
	}
	return m.renderModalFrame("Settings", m.settingsMeta(vp), vp.lines, hints, boxW, h)
}

const modalFrameHeaderRows = 3

func (m Model) clickSettings(x, y int) (tea.Model, tea.Cmd) {
	box := m.renderSettingsModal(m.height)
	boxW := m.modalBoxWidth()
	boxH := lipgloss.Height(box)
	left := max(0, (max(1, m.width)-boxW)/2)
	top := max(0, (max(1, m.height)-boxH)/2)
	if x < left+1 || x >= left+boxW-1 || y < top+1 || y >= top+boxH-1 {
		return m, nil
	}
	vp := m.settingsViewport(m.height)
	if field, ok := vp.fieldAt[y-top-modalFrameHeaderRows]; ok && m.settingsFieldEditable(field) {
		m.settings.focus = field
		m.clampSettingsOffset()
		m.syncSettingsFocus()
	}
	return m, nil
}
