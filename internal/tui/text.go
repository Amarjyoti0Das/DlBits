package tui

import (
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func hitActionButton(buttons []actionButton, x int) (string, bool) {
	for _, b := range buttons {
		if x >= b.start && x < b.end {
			return b.id, true
		}
	}
	return "", false
}

func horizontalRule(width int) string {
	if width < 1 {
		width = 1
	}
	return strings.Repeat("\u2500", width)
}

func truncateDisplay(s string, width int) string {
	clean := core.SanitizeText(s)
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(clean) <= width {
		return clean
	}
	if width == 1 {
		r, _ := utf8.DecodeRuneInString(clean)
		if lipgloss.Width(string(r)) <= 1 {
			return string(r)
		}
		return "\u2026"
	}
	target := width - 1
	var b strings.Builder
	cur := 0
	for _, r := range clean {
		rw := 1
		if r < 0x20 || r >= 0x7f {
			rw = lipgloss.Width(string(r))
		}
		if cur+rw > target {
			break
		}
		b.WriteRune(r)
		cur += rw
	}
	b.WriteRune('\u2026')
	return b.String()
}

func padRightASCII(s string, width int) string {
	clean := truncateDisplay(s, width)
	dw := lipgloss.Width(clean)
	if dw >= width {
		return clean
	}
	return clean + strings.Repeat(" ", width-dw)
}

func padLeftASCII(s string, width int) string {
	clean := truncateDisplay(s, width)
	dw := lipgloss.Width(clean)
	if dw >= width {
		return clean
	}
	return strings.Repeat(" ", width-dw) + clean
}

func displayTitle(dl *core.Download, fallback string) string {
	if dl == nil {
		return fallback
	}
	if title := core.SanitizeText(dl.Title); title != "" {
		return title
	}
	if src := core.SanitizeText(dl.Source); src != "" {
		return src
	}
	return fallback
}

func sanitizeViewOutput(s string) string {
	var b strings.Builder
	b.Grow(len(s))

	for i := 0; i < len(s); {
		if s[i] == 0x1b {
			if i+1 >= len(s) {
				break
			}
			next := s[i+1]
			if next == '[' {
				end := i + 2
				isSGR := true
				for end < len(s) {
					ch := s[end]
					if ch >= 0x40 && ch <= 0x7e {
						if ch != 'm' {
							isSGR = false
						}
						end++
						break
					}
					if (ch < '0' || ch > '9') && ch != ';' {
						isSGR = false
					}
					end++
				}
				if isSGR && end <= len(s) && s[end-1] == 'm' {
					b.WriteString(s[i:end])
				}
				i = end
				continue
			}
			if next == ']' {
				i += 2
				for i < len(s) {
					if s[i] == 0x07 {
						i++
						break
					}
					if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '\\' {
						i += 2
						break
					}
					i++
				}
				continue
			}
			i++
			continue
		}

		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			i++
			continue
		}
		if r == '\n' || r == '\t' {
			b.WriteByte(byte(r))
			i += size
			continue
		}
		if r == '\r' {
			i += size
			continue
		}
		if r == '\u2014' || r == '\u2013' {
			b.WriteByte('-')
			i += size
			continue
		}
		if core.IsControlRune(r) {
			i += size
			continue
		}
		b.WriteRune(r)
		i += size
	}

	return b.String()
}

func shortID(id string) string {
	return core.ShortID(core.SanitizeText(id))
}
