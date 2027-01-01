package core

import (
	"math"
	"strconv"
	"strings"
	"time"
)

const (
	Aria2StatusActive   = "active"
	Aria2StatusWaiting  = "waiting"
	Aria2StatusPaused   = "paused"
	Aria2StatusComplete = "complete"
	Aria2StatusError    = "error"
	Aria2StatusRemoved  = "removed"
)

var aria2StatusMap = map[string]Status{
	Aria2StatusActive:   StatusActive,
	Aria2StatusWaiting:  StatusQueued,
	Aria2StatusPaused:   StatusPaused,
	Aria2StatusComplete: StatusCompleted,
	Aria2StatusError:    StatusFailed,
	Aria2StatusRemoved:  StatusCanceled,
}

var humanByteUnits = map[string]float64{
	"":    1,
	"B":   1,
	"KiB": 1024,
	"MiB": 1024 * 1024,
	"GiB": 1024 * 1024 * 1024,
	"TiB": 1024 * 1024 * 1024 * 1024,
	"KB":  1000,
	"MB":  1000 * 1000,
	"GB":  1000 * 1000 * 1000,
	"TB":  1000 * 1000 * 1000 * 1000,
}

func parseAria2ProgressLine(cleaned string) (YtDlpProgress, bool) {
	trimmed := strings.TrimSpace(cleaned)
	if !strings.HasPrefix(trimmed, "[#") || !strings.HasSuffix(trimmed, "]") {
		return YtDlpProgress{}, false
	}
	inner := trimmed[1 : len(trimmed)-1]
	fields := strings.Fields(inner)
	if len(fields) < 2 || !strings.Contains(fields[1], "/") {
		return YtDlpProgress{}, false
	}

	dlPart, rest, _ := strings.Cut(fields[1], "/")
	totalPart := rest
	var parsedPct float64
	hasPct := false
	if before, after, ok := strings.Cut(rest, "("); ok {
		totalPart = before
		if pctStr, found := strings.CutSuffix(after, "%)"); found {
			if pct, ok := parseOptionalFloat(pctStr); ok {
				parsedPct = pct
				hasPct = true
			}
		}
	}

	downloaded := parseHumanBytes(dlPart)
	total := parseHumanBytes(totalPart)

	var progress float64
	if total > 0 {
		progress = (float64(downloaded) / float64(total)) * 100.0
	} else if hasPct {
		progress = parsedPct
	}
	progress = ClampProgress(progress)

	var speed int64
	var eta time.Duration
	for _, f := range fields[2:] {
		if v, ok := strings.CutPrefix(f, "DL:"); ok {
			speed = parseHumanBytes(v)
		} else if v, ok := strings.CutPrefix(f, "ETA:"); ok {
			eta = parseAria2ETA(v)
		}
	}

	return YtDlpProgress{
		Status:          "downloading",
		DownloadedBytes: downloaded,
		TotalBytes:      total,
		Speed:           speed,
		ETA:             eta,
		Progress:        progress,
	}, true
}

func parseHumanBytes(s string) int64 {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return 0
	}
	idx := 0
	for idx < len(trimmed) && ((trimmed[idx] >= '0' && trimmed[idx] <= '9') || trimmed[idx] == '.') {
		idx++
	}
	if idx == 0 {
		return 0
	}
	val, err := strconv.ParseFloat(trimmed[:idx], 64)
	if err != nil || math.IsNaN(val) || math.IsInf(val, 0) || val <= 0 {
		return 0
	}
	unit := strings.TrimSpace(trimmed[idx:])
	mult, ok := humanByteUnits[unit]
	if !ok {
		return 0
	}
	scaled := val * mult
	if math.IsNaN(scaled) || math.IsInf(scaled, 0) || scaled <= 0 {
		return 0
	}
	if scaled >= float64(math.MaxInt64) {
		return math.MaxInt64
	}
	return int64(math.Round(scaled))
}

func parseAria2ETA(s string) time.Duration {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return 0
	}
	var totalSeconds float64
	i := 0
	for i < len(trimmed) {
		start := i
		for i < len(trimmed) && trimmed[i] >= '0' && trimmed[i] <= '9' {
			i++
		}
		if i == start || i >= len(trimmed) {
			return 0
		}
		n, err := strconv.ParseFloat(trimmed[start:i], 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 {
			return 0
		}
		switch trimmed[i] {
		case 'd':
			totalSeconds += n * 86400
		case 'h':
			totalSeconds += n * 3600
		case 'm':
			totalSeconds += n * 60
		case 's':
			totalSeconds += n
		default:
			return 0
		}
		i++
	}
	if totalSeconds <= 0 {
		return 0
	}
	maxSeconds := float64(math.MaxInt64 / int64(time.Second))
	if totalSeconds > maxSeconds {
		totalSeconds = maxSeconds
	}
	return time.Duration(math.Round(totalSeconds * float64(time.Second)))
}

func MapAria2Status(status string, errorMsg string) Status {
	key := strings.ToLower(strings.TrimSpace(status))
	if mapped, ok := aria2StatusMap[key]; ok {
		return mapped
	}
	if strings.TrimSpace(errorMsg) != "" {
		return StatusFailed
	}
	return StatusQueued
}
