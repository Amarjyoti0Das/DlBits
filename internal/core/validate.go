package core

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

func IsControlRune(r rune) bool {
	return r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f)
}

func HasControlRune(s string) bool {
	for _, r := range s {
		if IsControlRune(r) {
			return true
		}
	}
	return false
}

func IsBatchFilePath(input string) bool {
	lower := strings.ToLower(strings.TrimSpace(input))
	if lower == "" || strings.Contains(lower, "://") || strings.HasPrefix(lower, "magnet:") {
		return false
	}
	return strings.HasSuffix(lower, ".txt")
}

func ValidateFormatID(id string) error {
	if id == "" {
		return errors.New("format ID cannot be empty")
	}
	if len(id) > 64 {
		return errors.New("format ID cannot exceed 64 characters")
	}
	if id[0] == '-' {
		return errors.New("format ID cannot start with '-'")
	}
	for i := 0; i < len(id); i++ {
		ch := id[i]
		isAlphaNum := (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9')
		isAllowedPunct := ch == '+' || ch == '/' || ch == '_' || ch == '.' || ch == '-'
		if !isAlphaNum && !isAllowedPunct {
			return fmt.Errorf("format ID contains invalid character %q", ch)
		}
	}
	return nil
}

func ValidateRateLimit(limit string) error {
	_, err := ParseRateLimitBytes(limit)
	return err
}

func ParseRateLimitBytes(limit string) (int64, error) {
	s := strings.TrimSpace(limit)
	if s == "" || s == "0" {
		return 0, nil
	}
	var mult uint64 = 1
	last := s[len(s)-1]
	switch last {
	case 'K', 'k':
		mult = 1024
		s = s[:len(s)-1]
	case 'M', 'm':
		mult = 1024 * 1024
		s = s[:len(s)-1]
	case 'G', 'g':
		mult = 1024 * 1024 * 1024
		s = s[:len(s)-1]
	}
	if s == "" {
		return 0, errors.New("rate limit must include a positive integer")
	}
	hasNonZero := false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch < '0' || ch > '9' {
			return 0, fmt.Errorf("invalid rate limit %q", limit)
		}
		if ch != '0' {
			hasNonZero = true
		}
	}
	if !hasNonZero {
		return 0, fmt.Errorf("invalid rate limit %q", limit)
	}
	val, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid rate limit %q: value overflows", limit)
	}
	if val > uint64(1<<62)/mult {
		return 0, fmt.Errorf("invalid rate limit %q: value overflows", limit)
	}
	return int64(val * mult), nil
}

func IsLoopbackHost(host string) bool {
	trimmed := strings.ToLower(strings.Trim(strings.TrimSpace(host), "[]"))
	if trimmed == "" {
		return false
	}
	if strings.TrimSuffix(trimmed, ".") == LoopbackLocalhost {
		return true
	}
	addr, err := netip.ParseAddr(trimmed)
	if err != nil {
		return false
	}
	return addr.IsLoopback() || addr.Unmap().IsLoopback()
}

func IsLoopbackURL(rawURL string) bool {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return false
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return false
	}
	return IsLoopbackHost(u.Hostname())
}

func IsPathWithinDir(baseDir, targetPath string) bool {
	if strings.TrimSpace(baseDir) == "" || strings.TrimSpace(targetPath) == "" {
		return false
	}
	cleanBase := filepath.Clean(baseDir)
	cleanTarget := filepath.Clean(targetPath)
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		cleanBase = strings.ToLower(cleanBase)
		cleanTarget = strings.ToLower(cleanTarget)
	}
	rel, err := filepath.Rel(cleanBase, cleanTarget)
	if err != nil {
		return false
	}
	if rel == "." || rel == ".." {
		return false
	}
	if strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	if filepath.IsAbs(rel) {
		return false
	}
	return true
}
