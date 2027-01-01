package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func renderHintBar(
	pairs [][2]string,
	w int,
	sp string,
	renderPair func(key, desc string) string,
	renderFallback func(text string) string,
) (string, int) {
	styledParts := make([]string, 0, len(pairs))
	used := 0
	for _, p := range pairs {
		segPlain := p[0] + " " + p[1]
		segW := lipgloss.Width(segPlain)
		if len(styledParts) > 0 {
			segW += 2
		}
		if used+segW > w {
			break
		}
		used += segW
		styledParts = append(styledParts, renderPair(p[0], p[1]))
	}
	if len(styledParts) > 0 {
		return strings.Join(styledParts, sp), used
	}
	if len(pairs) == 0 {
		return "", 0
	}
	fallback := truncateDisplay(pairs[0][0]+" "+pairs[0][1], w)
	return renderFallback(fallback), lipgloss.Width(fallback)
}

func (m Model) renderFooterHintBar(pairs [][2]string, w int) (string, int) {
	sp := m.styles.footerBar.Render("  ")
	sep := m.styles.footerBar.Render(" ")
	return renderHintBar(
		pairs,
		w,
		sp,
		func(k, d string) string {
			return m.styles.footerKeyCap.Render(k) + sep + m.styles.footerKeyDesc.Render(d)
		},
		func(s string) string { return m.styles.footerMuted.Render(s) },
	)
}

func (m Model) renderFooter(w int) string {
	var lines []string
	if m.toast.text != "" {
		prefix := " \u2139 "
		style := m.styles.toastInfo
		switch m.toast.kind {
		case toastSuccess:
			prefix = " \u2713 "
			style = m.styles.toastSuccess
		case toastError:
			prefix = " \u2717 "
			style = m.styles.toastError
		}
		lines = append(lines, style.Width(w).Render(truncateDisplay(prefix+core.SanitizeText(m.toast.text), w)))
	}

	lead := m.styles.footerBar.Render(" ")
	if len(m.multiSelected) > 0 {
		badge := fmt.Sprintf("%d selected", len(m.multiSelected))
		pairs := [][2]string{{"p", "pause/resume"}, {"d", "delete"}, {"Esc", "clear"}}
		hintBar, _ := m.renderFooterHintBar(pairs, max(1, w-lipgloss.Width(badge)-4))
		line := lead + m.styles.footerKeyCap.Render(badge) + m.styles.footerBar.Render("  |  ") + hintBar
		lines = append(lines, m.styles.footerBar.Width(w).Render(line))
		return strings.Join(lines, "\n")
	}
	if m.urlActive {
		pairs := [][2]string{{"Enter", "add"}, {"Ctrl+V", "paste"}, {"Ctrl+U", "clear"}, {"Esc", "cancel"}}
		hintBar, _ := m.renderFooterHintBar(pairs, max(1, w-1))
		lines = append(lines, m.styles.footerBar.Width(w).Render(lead+hintBar))
		return strings.Join(lines, "\n")
	}
	if m.searchActive {
		pairs := [][2]string{{"Enter", "apply"}, {"Esc", "clear"}}
		hintBar, _ := m.renderFooterHintBar(pairs, max(1, w-1))
		lines = append(lines, m.styles.footerBar.Width(w).Render(lead+hintBar))
		return strings.Join(lines, "\n")
	}
	if w < 55 {
		pairs := [][2]string{
			{"n", "add"}, {"?", "help"}, {"q", "quit"},
		}
		hintBar, _ := m.renderFooterHintBar(pairs, max(1, w-1))
		lines = append(lines, m.styles.footerBar.Width(w).Render(lead+hintBar))
		return strings.Join(lines, "\n")
	}
	if w < 80 {
		pairs := [][2]string{
			{"n", "add"}, {"/", "search"}, {"?", "help"}, {"q", "quit"},
		}
		hintBar, _ := m.renderFooterHintBar(pairs, max(1, w-1))
		lines = append(lines, m.styles.footerBar.Width(w).Render(lead+hintBar))
		return strings.Join(lines, "\n")
	}
	var pairs [][2]string
	if dl, ok := m.selectedDownload(); ok {
		primary := [2]string{"p", strings.ToLower(core.LabelPause)}
		switch dl.Status {
		case core.StatusPaused:
			primary = [2]string{"p", strings.ToLower(core.LabelResume)}
		case core.StatusFailed, core.StatusCanceled:
			primary = [2]string{"r", strings.ToLower(core.LabelRetry)}
		case core.StatusCompleted:
			primary = [2]string{"i", "details"}
		}
		pairs = [][2]string{primary, {"d", strings.ToLower(core.LabelDelete)}, {"n", "add"}, {"Ctrl+K", "cmds"}, {"?", "help"}}
	} else {
		pairs = [][2]string{
			{"n", "add"}, {"Ctrl+V", "paste"}, {"Ctrl+K", "cmds"}, {"?", "help"},
		}
	}
	if strings.TrimSpace(m.searchInput.Value()) != "" {
		pairs = append([][2]string{{"Esc", "clear filter"}}, pairs...)
		if w < 140 && len(pairs) > 7 {
			keepTail := 2
			keepHead := 7 - keepTail
			pairs = append(pairs[:keepHead], pairs[len(pairs)-keepTail:]...)
		}
	}
	hintBar, hintPlainLen := m.renderFooterHintBar(pairs, max(1, w-1))
	footerLine := lead + hintBar
	if w >= 88 {
		statusPlain, statusStyled := m.engineStatusText()
		st := m.snap.Stats
		rightPlain := statusPlain
		rightStyled := statusStyled
		if w >= 112 {
			midPlain := fmt.Sprintf("%s  \u2193 %s \u2191 %s  %dR/%dQ", statusPlain, core.FormatSpeed(st.DownloadSpeed), core.FormatSpeed(st.UploadSpeed), st.ActiveCount, st.QueuedCount)
			if 1+hintPlainLen+2+lipgloss.Width(midPlain)+1 <= w {
				rightPlain = midPlain
				rightStyled = statusStyled +
					m.styles.footerBar.Render("  ") +
					m.styles.footerSpeedDown.Render("\u2193 "+core.FormatSpeed(st.DownloadSpeed)) +
					m.styles.footerBar.Render(" ") +
					m.styles.footerSpeedUp.Render("\u2191 "+core.FormatSpeed(st.UploadSpeed)) +
					m.styles.footerMuted.Render(fmt.Sprintf("  %dR/%dQ", st.ActiveCount, st.QueuedCount))
			} else if compactPlain := fmt.Sprintf("%s  \u2193 %s", statusPlain, core.FormatSpeed(st.DownloadSpeed)); 1+hintPlainLen+2+lipgloss.Width(compactPlain)+1 <= w {
				rightPlain = compactPlain
				rightStyled = statusStyled +
					m.styles.footerBar.Render("  ") +
					m.styles.footerSpeedDown.Render("\u2193 "+core.FormatSpeed(st.DownloadSpeed))
			}
		} else {
			compactPlain := fmt.Sprintf("%s  \u2193 %s", statusPlain, core.FormatSpeed(st.DownloadSpeed))
			if 1+hintPlainLen+2+lipgloss.Width(compactPlain)+1 <= w {
				rightPlain = compactPlain
				rightStyled = statusStyled +
					m.styles.footerBar.Render("  ") +
					m.styles.footerSpeedDown.Render("\u2193 "+core.FormatSpeed(st.DownloadSpeed))
			}
		}
		rightW := lipgloss.Width(rightPlain)
		if 1+hintPlainLen+2+rightW+1 <= w {
			gap := w - 1 - hintPlainLen - rightW - 1
			footerLine = lead + hintBar + m.styles.footerBar.Render(strings.Repeat(" ", gap)) + rightStyled + lead
		}
	}
	lines = append(lines, m.styles.footerBar.Width(w).Render(footerLine))
	return strings.Join(lines, "\n")
}
