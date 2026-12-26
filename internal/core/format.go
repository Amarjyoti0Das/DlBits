package core

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

var byteUnits = [...]string{"B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"}

// SanitizeText strips ANSI escape sequences and control characters from untrusted text.
func SanitizeText(s string) string {
	var b strings.Builder
	b.Grow(len(s))

	for i := 0; i < len(s); {
		if s[i] == 0x1b {
			if i+1 >= len(s) {
				break
			}
			next := s[i+1]
			if next == '[' {
				i += 2
				for i < len(s) {
					ch := s[i]
					i++
					if ch >= 0x40 && ch <= 0x7e {
						break
					}
				}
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
			if i+1 < len(s) && s[i+1] >= 0x20 && s[i+1] <= 0x7e {
				i += 2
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
		if r == '\r' {
			if i+size < len(s) && s[i+size] == '\n' {
				i += size
				continue
			}
			b.WriteByte(' ')
			i += size
			continue
		}
		if r == '\n' || r == '\t' {
			b.WriteByte(' ')
			i += size
			continue
		}
		if isControlRune(r) {
			i += size
			continue
		}
		b.WriteRune(r)
		i += size
	}

	return b.String()
}

// ClampProgress clamps pct to [0, 100], turning NaN into 0.
func ClampProgress(pct float64) float64 {
	if math.IsNaN(pct) || pct < 0 {
		return 0
	}
	if pct > 100 {
		return 100
	}
	return pct
}

// FormatBytes renders n as a human-readable binary size string.
func FormatBytes(n int64) string {
	if n <= 0 {
		return "0 B"
	}
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	val := float64(n)
	idx := 0
	for val >= 1024 && idx < len(byteUnits)-1 {
		val /= 1024
		idx++
	}
	return fmt.Sprintf("%.1f %s", val, byteUnits[idx])
}

// FormatSpeed renders bytes-per-second as a human-readable transfer rate.
func FormatSpeed(bps int64) string {
	return FormatBytes(bps) + "/s"
}

// FormatETA renders remaining seconds as a compact duration string.
func FormatETA(seconds int64) string {
	if seconds <= 0 {
		return "--"
	}
	if seconds < 60 {
		return fmt.Sprintf("%ds", seconds)
	}
	if seconds < 3600 {
		return fmt.Sprintf("%dm%02ds", seconds/60, seconds%60)
	}
	hours := seconds / 3600
	mins := (seconds % 3600) / 60
	return fmt.Sprintf("%dh%02dm", hours, mins)
}

// ShortID returns a compact display prefix of a job ID.
func ShortID(id string) string {
	if len(id) > 10 {
		return id[:10]
	}
	return id
}
