package core

import (
	"strconv"
	"strings"
	"time"
)

func parseYtDlpVersionParts(v string) ([]int, bool) {
	s := strings.TrimSpace(v)
	s = strings.TrimPrefix(s, "v")
	s = strings.TrimPrefix(s, "V")
	if s == "" {
		return nil, false
	}
	if cut := strings.IndexAny(s, " -+"); cut >= 0 {
		s = s[:cut]
	}
	rawParts := strings.Split(s, ".")
	parts := make([]int, 0, len(rawParts))
	for _, p := range rawParts {
		if p == "" {
			return nil, false
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			if len(parts) >= 3 {
				break
			}
			return nil, false
		}
		parts = append(parts, n)
	}
	if len(parts) < 3 {
		return nil, false
	}
	return parts, true
}

func IsYtDlpVersionNewer(current, latest string) bool {
	curParts, curOK := parseYtDlpVersionParts(current)
	latParts, latOK := parseYtDlpVersionParts(latest)
	if !curOK || !latOK {
		return false
	}
	maxLen := max(len(curParts), len(latParts))
	for i := range maxLen {
		c := 0
		if i < len(curParts) {
			c = curParts[i]
		}
		l := 0
		if i < len(latParts) {
			l = latParts[i]
		}
		if l > c {
			return true
		}
		if l < c {
			return false
		}
	}
	return false
}

func IsYtDlpOutdated(version string, now time.Time, maxAgeDays int) bool {
	v := strings.TrimSpace(version)
	if len(v) < 10 {
		return false
	}
	t, err := time.Parse("2006.01.02", v[:10])
	if err != nil {
		return false
	}
	if maxAgeDays <= 0 {
		maxAgeDays = YtDlpMaxAgeDays
	}
	return now.UTC().Sub(t) > time.Duration(maxAgeDays)*24*time.Hour
}
