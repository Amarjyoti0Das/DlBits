package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

func (m Model) engineStatusText() (plain, styled string) {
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
	st := m.snap.Stats
	var plainParts []string
	var styledParts []string
	if m.hasSpinnerWork() {
		spin := spinnerFrames[m.spinnerIdx%len(spinnerFrames)]
		plainParts = append(plainParts, spin)
		styledParts = append(styledParts, m.styles.spinner.Render(spin))
	}
	dlPart := "↓ " + core.FormatSpeed(st.DownloadSpeed)
	ulPart := "↑ " + core.FormatSpeed(st.UploadSpeed)
	plainParts = append(plainParts, dlPart, ulPart)
	styledParts = append(styledParts, m.styles.speedDL.Render(dlPart), m.styles.speedUL.Render(ulPart))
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
	ver := strings.TrimSpace(msg)
	if isVersionString(ver) {
		return prefix + " " + name + " " + ver
	}
	return prefix + " " + name
}

func (m Model) aria2BadgeText() string {
	if !m.snap.Health.Aria2Available {
		return "○ " + core.Aria2Binary
	}
	prefix := "●"
	if m.snap.Health.Aria2External {
		prefix = "◐"
	}
	return formatBadgeWithVersion(prefix, core.Aria2Binary, m.snap.Health.Aria2Message)
}

func (m Model) ytdlpBadgeText() string {
	if m.snap.Health.YtDlpAvailable {
		return formatBadgeWithVersion("●", core.YtDlpBinary, m.snap.Health.YtDlpMessage)
	}
	return "○ " + core.YtDlpBinary
}

func (m Model) ffmpegBadgeText() string {
	if m.snap.Health.FFmpegAvailable {
		return formatBadgeWithVersion("●", core.FFmpegBinary, m.snap.Health.FFmpegMessage)
	}
	return "○ " + core.FFmpegBinary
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
	{tabAll, "All Tasks", "All"},
	{tabActive, "Running", "Run"},
	{tabQueued, "Pending", "Pend"},
	{tabDone, "Completed", "Done"},
	{tabFailed, "Failed", "Fail"},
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
			short = append(short, "●"+d.short)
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
			text: m.ytdlpBadgeText(),
			style: func() lipgloss.Style {
				if !h.YtDlpAvailable {
					return m.styles.badgeErr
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

func (m Model) renderTabs(w int) string {
	left, buttons, counter, showButtons, styled := m.tabActionButtonsLayout(w)
	if !styled {
		return left
	}
	var rightParts []string
	var rightW int
	if showButtons {
		rendered := make([]string, 0, len(buttons))
		for i, b := range buttons {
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
	if counter != "" {
		if len(rightParts) > 0 {
			rightW += 2
		}
		rightW += lipgloss.Width(counter)
		rightParts = append(rightParts, m.styles.muted.Render(counter))
	}
	statusPlain, statusStyled := m.topBarStatus()
	statusW := lipgloss.Width(statusPlain)
	needed := lipgloss.Width(left) + 2 + rightW + statusW + 1
	if len(rightParts) > 0 {
		needed += 2
	}
	if needed <= w {
		if len(rightParts) > 0 {
			rightW += 2
		}
		rightW += statusW
		rightParts = append(rightParts, statusStyled)
	}

	if len(rightParts) == 0 {
		return left
	}
	right := strings.Join(rightParts, "  ") + " "
	gap := max(0, w-lipgloss.Width(left)-rightW-1)
	return left + strings.Repeat(" ", gap) + right
}

func (m Model) renderSearchBar(w int) string {
	val := strings.TrimSpace(m.searchInput.Value())
	if m.searchActive {
		return " " + m.styles.fieldActive.Render("Filter: ") + m.searchInput.View()
	}
	shown := len(m.filteredDownloads())
	total := len(m.snap.Downloads)
	msg := fmt.Sprintf(" Filter: %s  %d/%d shown  / edit  Esc clear", val, shown, total)
	if m.hover.kind == hoverSearchBar {
		return m.styles.fieldActive.Render(truncateDisplay(msg, w))
	}
	return m.styles.muted.Render(truncateDisplay(msg, w))
}

func (m Model) renderFooter(w int) string {
	var lines []string
	if m.toast.text != "" {
		prefix := " ℹ "
		style := m.styles.toastInfo
		switch m.toast.kind {
		case toastSuccess:
			prefix = " ✓ "
			style = m.styles.toastSuccess
		case toastError:
			prefix = " ✗ "
			style = m.styles.toastError
		}
		lines = append(lines, style.Width(w).Render(truncateDisplay(prefix+core.SanitizeText(m.toast.text), w)))
	}

	if m.urlActive {
		pairs := [][2]string{{"Enter", "add"}, {"Ctrl+V", "paste"}, {"Ctrl+U", "clear"}, {"Esc", "cancel"}}
		lines = append(lines, m.styles.footerBar.Width(w).Render(" "+m.renderKeyHintBar(pairs, max(1, w-1))))
		return strings.Join(lines, "\n")
	}
	if m.searchActive {
		pairs := [][2]string{{"Enter", "apply"}, {"Esc", "clear"}}
		lines = append(lines, m.styles.footerBar.Width(w).Render(" "+m.renderKeyHintBar(pairs, max(1, w-1))))
		return strings.Join(lines, "\n")
	}
	if w < 55 {
		pairs := [][2]string{
			{"a", "add"}, {"?", "help"}, {"q", "quit"},
		}
		lines = append(lines, m.styles.footerBar.Width(w).Render(" "+m.renderKeyHintBar(pairs, max(1, w-1))))
		return strings.Join(lines, "\n")
	}
	if w < 80 {
		pairs := [][2]string{
			{"a", "add"}, {"/", "search"}, {"?", "help"}, {"q", "quit"},
		}
		lines = append(lines, m.styles.footerBar.Width(w).Render(" "+m.renderKeyHintBar(pairs, max(1, w-1))))
		return strings.Join(lines, "\n")
	}
	var pairs [][2]string
	if dl, ok := m.selectedDownload(); ok {
		primary := [2]string{"p", "pause"}
		switch dl.Status {
		case core.StatusPaused:
			primary = [2]string{"p", "resume"}
		case core.StatusFailed, core.StatusCanceled:
			primary = [2]string{"r", "retry"}
		case core.StatusCompleted:
			primary = [2]string{"i", "details"}
		}
		pairs = [][2]string{primary, {"x", "delete"}}
		if primary[0] != "i" {
			pairs = append(pairs, [2]string{"i", "details"})
		}
		pairs = append(pairs, [2]string{"a", "add"}, [2]string{"o", "sort"}, [2]string{"m", "cmds"}, [2]string{"?", "help"}, [2]string{"q", "quit"})
		if w >= 110 && canCancelStatus(dl.Status) {
			pairs = append(pairs[:1], append([][2]string{{"c", "cancel"}}, pairs[1:]...)...)
		}
	} else {
		pairs = [][2]string{
			{"a", "add"}, {"v", "paste"}, {"o", "sort"}, {"s", "settings"}, {"t", "theme"}, {"m", "cmds"}, {"?", "help"}, {"q", "quit"},
		}
	}
	if strings.TrimSpace(m.searchInput.Value()) != "" {
		pairs = append([][2]string{{"Esc", "clear filter"}}, pairs...)
		if len(pairs) > 7 {
			keepTail := 2
			keepHead := 7 - keepTail
			pairs = append(pairs[:keepHead], pairs[len(pairs)-keepTail:]...)
		}
	}
	hintBar := m.renderKeyHintBar(pairs, max(1, w-1))
	footerLine := " " + hintBar
	if w >= 100 {
		themePlain := "theme: " + m.themeName
		hintPlainLen := 0
		for i, p := range pairs {
			if i > 0 {
				hintPlainLen += 2
			}
			hintPlainLen += lipgloss.Width(p[0]) + 1 + lipgloss.Width(p[1])
		}
		themeW := lipgloss.Width(themePlain)
		if 1+hintPlainLen+2+themeW+1 <= w {
			gap := w - 1 - hintPlainLen - themeW - 1
			footerLine = " " + hintBar + strings.Repeat(" ", gap) + m.styles.muted.Render(themePlain) + " "
		}
	}
	lines = append(lines, m.styles.footerBar.Width(w).Render(footerLine))
	return strings.Join(lines, "\n")
}
