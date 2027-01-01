package tui

import (
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func (m Model) renderProgressBar(status core.Status, pct float64, width int, selected bool) string {
	return m.renderProgressBarBg(status, pct, width, selected, m.styles.rowSelectedBg)
}

func (m Model) renderProgressBarBg(status core.Status, pct float64, width int, hasBg bool, rowBg lipgloss.Style) string {
	if width < 1 {
		return ""
	}
	pct = core.ClampProgress(pct)
	totalHalves := width * 2
	halves := int(math.Round((pct / 100.0) * float64(totalHalves)))
	if pct > 0 && halves == 0 {
		halves = 1
	} else if pct < 100 && halves >= totalHalves {
		halves = totalHalves - 1
	}
	if halves < 0 {
		halves = 0
	} else if halves > totalHalves {
		halves = totalHalves
	}
	full := halves / 2
	half := halves % 2
	empty := width - full - half
	fillStyle := m.styleProgressStyle(status)
	trackStyle := m.styles.barMuted
	if hasBg {
		fillStyle = rowBg.Inherit(fillStyle)
		trackStyle = rowBg.Inherit(trackStyle)
	}
	filledStr := strings.Repeat("\u2501", full+half)
	if filledStr != "" && half == 1 && full+half > 0 {
		filledStr = strings.Repeat("\u2501", full) + "\u2578"
	}
	trackStr := strings.Repeat("\u2500", empty)
	return fillStyle.Render(filledStr) + trackStyle.Render(trackStr)
}

var sparklineGlyphs = []rune{'\u2581', '\u2582', '\u2583', '\u2584', '\u2585', '\u2586', '\u2587', '\u2588'}

func renderSparkline(samples []int64, width int) string {
	if width <= 0 || len(samples) == 0 {
		return ""
	}
	start := 0
	if len(samples) > width {
		start = len(samples) - width
	}
	view := samples[start:]
	var maxVal int64
	for _, v := range view {
		if v > maxVal {
			maxVal = v
		}
	}
	var b strings.Builder
	pad := width - len(view)
	for range pad {
		b.WriteRune(sparklineGlyphs[0])
	}
	for _, v := range view {
		if maxVal <= 0 || v <= 0 {
			b.WriteRune(sparklineGlyphs[0])
			continue
		}
		idx := int(math.Round((float64(v) / float64(maxVal)) * float64(len(sparklineGlyphs)-1)))
		idx = clampInt(idx, 0, len(sparklineGlyphs)-1)
		b.WriteRune(sparklineGlyphs[idx])
	}
	return b.String()
}

func renderThemeSwatch(name string) string {
	return renderThemeSwatchWithBg(name, false, lipgloss.NewStyle())
}

func renderThemeSwatchWithBg(name string, hasBg bool, bgStyle lipgloss.Style) string {
	p := paletteFor(name)
	dot := func(c lipgloss.TerminalColor) string {
		st := lipgloss.NewStyle().Foreground(c)
		if hasBg {
			st = bgStyle.Inherit(st)
		}
		return st.Render("\u25cf")
	}
	sp := " "
	if hasBg {
		sp = bgStyle.Render(" ")
	}
	return dot(p.Primary) + sp + dot(p.Secondary) + sp + dot(p.Success) + sp + dot(p.Warning) + sp + dot(p.Danger)
}

func (m Model) renderIndeterminateBar(width int, frame int, selected bool) string {
	return m.renderIndeterminateBarBg(width, frame, selected, m.styles.rowSelectedBg)
}

func (m Model) renderIndeterminateBarBg(width int, frame int, hasBg bool, rowBg lipgloss.Style) string {
	if width < 1 {
		return ""
	}
	pulseW := min(width, max(1, width/3))
	if width >= 4 && pulseW < 2 {
		pulseW = 2
	}
	pos := 0
	if width > pulseW {
		span := width - pulseW
		cycle := span * 2
		step := frame % cycle
		if step < 0 {
			step += cycle
		}
		if step <= span {
			pos = step
		} else {
			pos = cycle - step
		}
	}
	fillStyle := m.styles.barActive
	trackStyle := m.styles.barMuted
	if hasBg {
		fillStyle = rowBg.Inherit(fillStyle)
		trackStyle = rowBg.Inherit(trackStyle)
	}
	left := strings.Repeat("\u2500", pos)
	mid := strings.Repeat("\u2501", pulseW)
	right := strings.Repeat("\u2500", max(0, width-pos-pulseW))
	return trackStyle.Render(left) + fillStyle.Render(mid) + trackStyle.Render(right)
}

func (m Model) renderKeyHint(key, desc string) string {
	return m.styles.keyCap.Render(key) + " " + m.styles.keyDesc.Render(desc)
}

func (m Model) renderModalHeaderWithMeta(title, meta string, innerW int) string {
	prefix := m.styles.accentBar.Render("\u25c6 ")
	avail := max(1, innerW-2)
	metaClean := strings.TrimSpace(core.SanitizeText(meta))
	if metaClean == "" {
		escHint := "Esc close"
		if avail > lipgloss.Width(title)+lipgloss.Width(escHint)+4 {
			gap := avail - lipgloss.Width(title) - lipgloss.Width(escHint)
			return prefix + m.styles.modalTitleBar.Render(title) + strings.Repeat(" ", gap) + m.styles.muted.Render(escHint)
		}
		return prefix + m.styles.modalTitleBar.Render(truncateDisplay(title, avail))
	}
	metaW := lipgloss.Width(metaClean)
	if metaW+1 >= avail {
		return prefix + m.styles.modalTitleBar.Render(truncateDisplay(title+" "+metaClean, avail))
	}
	titleAvail := avail - metaW - 1
	return prefix + m.styles.modalTitleBar.Render(truncateDisplay(title, titleAvail)) + " " + m.styles.muted.Render(metaClean)
}

func (m Model) renderModalFrame(title, meta string, bodyLines []string, footerPairs [][2]string, boxW, maxH int) string {
	innerW := m.modalInnerWidth(boxW)
	lines := make([]string, 0, len(bodyLines)+4)
	lines = append(lines, m.renderModalHeaderWithMeta(title, meta, innerW))
	lines = append(lines, m.styles.divider.Render(horizontalRule(innerW)))
	lines = append(lines, bodyLines...)
	hintBar, _ := m.renderKeyHintBar(footerPairs, innerW)
	footer := []string{
		m.styles.divider.Render(horizontalRule(innerW)),
		hintBar,
	}
	if maxH > 0 {
		maxInner := max(6, maxH-4)
		if len(lines)+len(footer) > maxInner {
			keep := max(1, maxInner-len(footer))
			lines = lines[:min(len(lines), keep)]
		}
	}
	lines = append(lines, footer...)
	return m.styles.modalBox.Width(boxW - 2).Render(strings.Join(lines, "\n"))
}
