package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type sseStatusProvider interface {
	SSEConnected() bool
}

func (m Model) engineStatusText() (plain, styled string) {
	if sp, ok := m.svc.(sseStatusProvider); ok && !sp.SSEConnected() {
		return "Reconnecting", m.styles.badgeWarn.Render("Reconnecting")
	}
	h := m.snap.Health
	if !h.Aria2Available && !h.YtDlpAvailable {
		return "Offline", m.styles.muted.Render("Offline")
	}
	if !h.Aria2Available || !h.YtDlpAvailable || strings.TrimSpace(h.HistoryWarning) != "" {
		return "Error", m.styles.err.Render("Error")
	}
	return "Online", m.styles.ok.Render("Online")
}

func (m Model) renderTopStatus() (plain, styled string) {
	return m.renderTopStatusFor(m.width)
}

func (m Model) renderTopStatusFor(w int) (plain, styled string) {
	st := m.snap.Stats
	var plainParts []string
	var styledParts []string
	if m.hasSpinnerWork() {
		spin := spinnerFrames[m.spinnerIdx%len(spinnerFrames)]
		plainParts = append(plainParts, spin)
		styledParts = append(styledParts, m.styles.spinner.Render(spin))
	}
	if w >= 136 && len(m.speedHistory) > 0 {
		spark := renderSparkline(m.speedHistory, 8)
		plainParts = append(plainParts, spark)
		styledParts = append(styledParts, m.styles.speedDownload.Render(spark))
	}
	dlPart := "\u2193 " + core.FormatSpeed(st.DownloadSpeed)
	ulPart := "\u2191 " + core.FormatSpeed(st.UploadSpeed)
	plainParts = append(plainParts, dlPart, ulPart)
	styledParts = append(styledParts, m.styles.speedDownload.Render(dlPart), m.styles.speedUpload.Render(ulPart))
	return strings.Join(plainParts, "  "), strings.Join(styledParts, "  ")
}

func isVersionString(s string) bool {
	if s == "" {
		return false
	}
	if s[0] >= '0' && s[0] <= '9' {
		return true
	}
	if (s[0] == 'n' || s[0] == 'N' || s[0] == 'v' || s[0] == 'V') && len(s) >= 2 {
		if s[1] >= '0' && s[1] <= '9' {
			return true
		}
		if s[1] == '-' && len(s) >= 3 && s[2] >= '0' && s[2] <= '9' {
			return true
		}
	}
	return false
}

func formatBadgeWithVersion(prefix, name, msg string) string {
	ver := strings.TrimSpace(core.SanitizeText(msg))
	if isVersionString(ver) {
		return prefix + " " + name + " " + ver
	}
	return prefix + " " + name
}

func (m Model) aria2BadgeText() string {
	if !m.snap.Health.Aria2Available {
		return "\u25cb " + core.Aria2Binary
	}
	prefix := "\u25cf"
	if m.snap.Health.Aria2External {
		prefix = "\u25d0"
	}
	return formatBadgeWithVersion(prefix, core.Aria2Binary, m.snap.Health.Aria2Message)
}

func (m Model) ytDlpBadgeText() string {
	h := m.snap.Health
	if h.YtDlpAvailable {
		base := formatBadgeWithVersion("\u25cf", core.YtDlpBinary, h.YtDlpMessage)
		if h.YtDlpUpdating {
			return base + " updating"
		}
		if h.YtDlpUpdateAvailable {
			return base + " \u2191"
		}
		return base
	}
	return "\u25cb " + core.YtDlpBinary
}

func (m Model) ffmpegBadgeText() string {
	if m.snap.Health.FFmpegAvailable {
		return formatBadgeWithVersion("\u25cf", core.FFmpegBinary, m.snap.Health.FFmpegMessage)
	}
	return "\u25cb " + core.FFmpegBinary
}

func (m Model) tabCounts() [5]int {
	var counts [5]int
	for i := range m.snap.Downloads {
		st := m.snap.Downloads[i].Status
		counts[tabAll]++
		if matchesTab(st, tabActive) {
			counts[tabActive]++
		}
		if matchesTab(st, tabQueued) {
			counts[tabQueued]++
		}
		if matchesTab(st, tabDone) {
			counts[tabDone]++
		}
		if matchesTab(st, tabFailed) {
			counts[tabFailed]++
		}
	}
	return counts
}

type tabDef struct {
	id    tabID
	label string
	short string
}

var dashboardTabDefs = []tabDef{
	{tabAll, core.LabelTabAll, core.LabelAll},
	{tabActive, core.LabelTabRunning, "Run"},
	{tabQueued, core.LabelTabPending, "Pend"},
	{tabDone, core.LabelTabCompleted, "Done"},
	{tabFailed, core.LabelTabFailed, "Fail"},
}

func (m Model) tabSegments(w int) ([]string, bool) {
	counts := m.tabCounts()
	build := func(withCounts, short bool) ([]string, int) {
		segs := make([]string, 0, len(dashboardTabDefs))
		plainLen := 1
		for _, d := range dashboardTabDefs {
			label := d.label
			if short {
				label = d.short
			}
			if withCounts && counts[d.id] > 0 {
				label = fmt.Sprintf("%s (%d)", label, counts[d.id])
			}
			segs = append(segs, label)
			plainLen += lipgloss.Width(label) + 2
		}
		plainLen += len(dashboardTabDefs) - 1
		return segs, plainLen
	}
	for _, tier := range []struct {
		counts bool
		short  bool
	}{{true, false}, {false, false}, {false, true}} {
		if segs, plainLen := build(tier.counts, tier.short); plainLen <= w {
			return segs, true
		}
	}
	short := make([]string, 0, len(dashboardTabDefs))
	for _, d := range dashboardTabDefs {
		if d.id == m.tab {
			short = append(short, "\u25cf"+d.short)
		} else {
			short = append(short, d.short)
		}
	}
	return short, false
}

func (m Model) renderAllHealthBadges() (plain, styled string) {
	h := m.snap.Health
	entries := []struct {
		text  string
		style lipgloss.Style
	}{
		{
			text: m.aria2BadgeText(),
			style: func() lipgloss.Style {
				if !h.Aria2Available {
					return m.styles.badgeErr
				}
				if h.Aria2External {
					return m.styles.badgeWarn
				}
				return m.styles.ok
			}(),
		},
		{
			text: m.ytDlpBadgeText(),
			style: func() lipgloss.Style {
				if !h.YtDlpAvailable {
					return m.styles.badgeErr
				}
				if h.YtDlpUpdating || h.YtDlpUpdateAvailable {
					return m.styles.badgeWarn
				}
				return m.styles.ok
			}(),
		},
		{
			text: m.ffmpegBadgeText(),
			style: func() lipgloss.Style {
				if !h.FFmpegAvailable {
					return m.styles.badgeErr
				}
				return m.styles.ok
			}(),
		},
	}
	plainParts := make([]string, len(entries))
	styledParts := make([]string, len(entries))
	for i, e := range entries {
		plainParts[i] = e.text
		styledParts[i] = e.style.Render(e.text)
	}
	return strings.Join(plainParts, "  "), strings.Join(styledParts, "  ")
}

func (m Model) omniboxModeBadge() (label string, isAdd bool) {
	raw := strings.TrimSpace(m.quickRawInput())
	if raw == "" {
		return "", false
	}
	if m.quickBatchInput != "" {
		n := len(core.ParseBatchLines(m.quickBatchInput))
		return fmt.Sprintf("Batch (%d)", n), true
	}
	res := core.ClassifyInput(raw, core.EngineAuto)
	switch {
	case res.IsBatch:
		return fmt.Sprintf("Batch (%d)", len(res.Items)), true
	case res.Valid:
		return "Add URL", true
	default:
		return "Filter", false
	}
}

func (m Model) renderTopOmniboxBar(w int) string {
	brand := ""
	brandW := 0
	if w >= 72 {
		brand = m.styles.title.Render(core.AppName) + " "
		brandW = lipgloss.Width(core.AppName) + 1
	}
	avail := max(12, w-brandW-2)
	addBtn := m.styles.quickBtnIdle
	if m.hover.kind == hoverQuickAdd || strings.TrimSpace(m.quickRawInput()) != "" {
		addBtn = m.styles.quickBtnReady
	} else if m.urlActive {
		addBtn = m.styles.quickBtnFocused
	}
	addStr := addBtn.Render(quickAddBtn)
	addW := lipgloss.Width(quickAddBtn) + 2

	badgeStr := ""
	badgeW := 0
	if badgeLabel, isAdd := m.omniboxModeBadge(); badgeLabel != "" && w >= 64 {
		style := m.styles.chipMuted
		if isAdd {
			style = m.styles.chipPrimary
		}
		badgeStr = style.Render(" " + badgeLabel + " ")
		badgeW = lipgloss.Width(badgeStr) + 1
	}

	inputW := max(8, avail-addW-badgeW-2)
	var fieldContent string
	if m.quickBatchInput != "" {
		count := len(core.ParseBatchLines(m.quickBatchInput))
		batchLabel := fmt.Sprintf("\u276f batch: %d entries (Enter add, Ctrl+U clear)", count)
		fieldContent = m.styles.warn.Render(truncateDisplay(batchLabel, inputW))
	} else if m.urlActive || strings.TrimSpace(m.quickURLInput.Value()) != "" {
		fieldContent = m.quickURLInput.View()
	} else {
		hint := quickURLPlaceholder
		fieldContent = m.styles.muted.Render(truncateDisplay("\u2315 "+hint, inputW))
	}
	field := lipgloss.NewStyle().Width(inputW).MaxWidth(inputW).Render(fieldContent)
	if badgeStr != "" {
		return " " + brand + field + " " + badgeStr + " " + addStr + " "
	}
	return " " + brand + field + "  " + addStr + " "
}

func (m Model) renderTabsWithCount(w, itemCount int) string {
	layout := m.tabActionButtonsLayoutWithCount(w, itemCount)
	if !layout.styled {
		return layout.left
	}
	var rightParts []string
	var rightW int
	if layout.showButtons {
		rendered := make([]string, 0, len(layout.buttons))
		for i, b := range layout.buttons {
			if i > 0 {
				rightW++
			}
			bw := lipgloss.Width(b.label)
			rightW += bw
			hovered := m.hover.kind == hoverTabAction && m.hover.action == b.id
			rendered = append(rendered, m.renderActionChip(b, hovered))
		}
		rightParts = append(rightParts, strings.Join(rendered, " "))
	}
	if layout.counter != "" {
		if len(rightParts) > 0 {
			rightW += 2
		}
		rightW += lipgloss.Width(layout.counter)
		rightParts = append(rightParts, m.styles.muted.Render(layout.counter))
	}

	if len(rightParts) == 0 {
		return layout.left
	}
	right := strings.Join(rightParts, "  ") + " "
	gap := max(0, w-lipgloss.Width(layout.left)-rightW-1)
	return layout.left + strings.Repeat(" ", gap) + right
}

func (m Model) renderSearchBarWithCount(w, shown int) string {
	val := strings.TrimSpace(m.searchInput.Value())
	if m.searchActive {
		return " " + m.styles.fieldActive.Render("Filter: ") + m.searchInput.View()
	}
	total := len(m.snap.Downloads)
	msg := fmt.Sprintf(" Filter: %s  %d/%d shown  / edit  Esc clear", val, shown, total)
	if m.hover.kind == hoverSearchBar {
		return m.styles.fieldActive.Render(truncateDisplay(msg, w))
	}
	return m.styles.muted.Render(truncateDisplay(msg, w))
}
