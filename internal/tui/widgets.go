package tui

import (
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func (m Model) renderProgressBar(status core.Status, pct float64, width int, selected bool) string {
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
	if selected {
		fillStyle = m.styles.rowSelectedBg.Inherit(fillStyle)
		trackStyle = m.styles.rowSelectedBg.Inherit(trackStyle)
	}
	filledStr := strings.Repeat("━", full)
	if half == 1 {
		filledStr += "╸"
	}
	trackStr := strings.Repeat("─", empty)
	return fillStyle.Render(filledStr) + trackStyle.Render(trackStr)
}

func renderThemeSwatch(name string) string {
	p := paletteFor(name)
	dot := func(c lipgloss.TerminalColor) string {
		return lipgloss.NewStyle().Foreground(c).Render("●")
	}
	return dot(p.Primary) + " " + dot(p.Secondary) + " " + dot(p.Success) + " " + dot(p.Warning) + " " + dot(p.Danger)
}

func (m Model) renderIndeterminateBar(width int, frame int, selected bool) string {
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
	if selected {
		fillStyle = m.styles.rowSelectedBg.Inherit(fillStyle)
		trackStyle = m.styles.rowSelectedBg.Inherit(trackStyle)
	}
	left := strings.Repeat("─", pos)
	var mid string
	if pulseW >= 3 {
		mid = "╺" + strings.Repeat("━", pulseW-2) + "╸"
	} else if pulseW == 2 {
		mid = "╺╸"
	} else {
		mid = "━"
	}
	right := strings.Repeat("─", max(0, width-pos-pulseW))
	return trackStyle.Render(left) + fillStyle.Render(mid) + trackStyle.Render(right)
}

func (m Model) renderKeyHint(key, desc string) string {
	return m.styles.keyCap.Render(key) + " " + m.styles.keyDesc.Render(desc)
}

func (m Model) renderModalHeaderWithMeta(title, meta string, innerW int) string {
	prefix := m.styles.accentBar.Render("◆ ")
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
	innerW := max(1, boxW-6)
	lines := make([]string, 0, len(bodyLines)+4)
	lines = append(lines, m.renderModalHeaderWithMeta(title, meta, innerW))
	lines = append(lines, m.styles.divider.Render(horizontalRule(innerW)))
	lines = append(lines, bodyLines...)
	footer := []string{
		m.styles.divider.Render(horizontalRule(innerW)),
		m.renderKeyHintBar(footerPairs, innerW),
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
