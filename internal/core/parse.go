package core

import (
	"math"
	"strconv"
	"strings"
)

func ParseBatchLines(raw string) []string {
	parts := strings.Split(raw, "\n")
	seen := make(map[string]struct{}, len(parts))
	out := make([]string, 0, len(parts))

	for _, part := range parts {
		line := strings.TrimSpace(strings.TrimRight(part, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if _, exists := seen[line]; exists {
			continue
		}
		seen[line] = struct{}{}
		out = append(out, line)
	}
	return out
}

func parseOptionalFloat(s string) (float64, bool) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" || trimmed == "NA" || trimmed == "None" || trimmed == "null" || trimmed == "N/A" {
		return 0, false
	}
	val, err := strconv.ParseFloat(trimmed, 64)
	if err != nil || math.IsNaN(val) || math.IsInf(val, 0) {
		return 0, false
	}
	return val, true
}

func ParseContentRangeTotal(header string) (int64, bool) {
	trimmed := strings.TrimSpace(header)
	if !strings.HasPrefix(strings.ToLower(trimmed), "bytes ") {
		return 0, false
	}
	slash := strings.LastIndexByte(trimmed, '/')
	if slash < 0 || slash+1 >= len(trimmed) {
		return 0, false
	}
	rawTotal := strings.TrimSpace(trimmed[slash+1:])
	if rawTotal == "" || rawTotal == "*" {
		return 0, false
	}
	total, err := strconv.ParseInt(rawTotal, 10, 64)
	if err != nil || total < 0 {
		return 0, false
	}
	return total, true
}
