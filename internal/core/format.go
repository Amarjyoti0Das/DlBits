package core

import (
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"
)

var statusBadgeMap = map[Status]string{
	StatusActive:    "\u25cf DL",
	StatusQueued:    "\u25cb WAIT",
	StatusPaused:    "\u23f8 PAUSE",
	StatusCompleted: "\u2713 DONE",
	StatusFailed:    "\u2717 ERR",
	StatusProbing:   "\u25cc PROBE",
	StatusCanceled:  "\u2298 STOP",
}

var byteUnits = [...]string{"B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"}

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
		if r == '\u2014' || r == '\u2013' {
			b.WriteByte('-')
			i += size
			continue
		}
		if IsControlRune(r) {
			i += size
			continue
		}
		b.WriteRune(r)
		i += size
	}

	return b.String()
}

func ClampProgress(pct float64) float64 {
	if math.IsNaN(pct) || pct < 0 {
		return 0
	}
	if pct > 100 {
		return 100
	}
	return pct
}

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

func FormatSpeed(bps int64) string {
	return FormatBytes(bps) + "/s"
}

func CalcETA(total, completed, speed int64) time.Duration {
	if speed <= 0 || total <= completed {
		return 0
	}
	remaining := total - completed
	secs := float64(remaining) / float64(speed)
	const maxSeconds = float64(math.MaxInt64/int64(time.Second) - 1)
	if secs >= maxSeconds {
		return time.Duration(math.MaxInt64)
	}
	return time.Duration(math.Round(secs * float64(time.Second)))
}

func FormatETA(d time.Duration) string {
	if d <= 0 {
		return "--"
	}
	totalSecs := int64(d / time.Second)
	if totalSecs == 0 {
		totalSecs = 1
	}
	if totalSecs < 60 {
		return fmt.Sprintf("%ds", totalSecs)
	}
	if totalSecs < 3600 {
		return fmt.Sprintf("%dm%02ds", totalSecs/60, totalSecs%60)
	}
	if totalSecs < 86400 {
		hours := totalSecs / 3600
		mins := (totalSecs % 3600) / 60
		return fmt.Sprintf("%dh%02dm", hours, mins)
	}
	days := totalSecs / 86400
	hours := (totalSecs % 86400) / 3600
	return fmt.Sprintf("%dd%02dh", days, hours)
}

func FormatStatusBadge(status Status) string {
	if badge, ok := statusBadgeMap[status]; ok {
		return badge
	}
	return "? UNK"
}

func ShortID(id string) string {
	clean := strings.TrimPrefix(id, Aria2IDPrefix)
	if len(clean) > 10 {
		return clean[:10]
	}
	return clean
}

func CapLogTail(lines []string) []string {
	if len(lines) <= MaxLogTailLines {
		return lines
	}
	trimmed := make([]string, MaxLogTailLines)
	copy(trimmed, lines[len(lines)-MaxLogTailLines:])
	return trimmed
}
