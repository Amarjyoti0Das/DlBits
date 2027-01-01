package core

import (
	"mime"
	"net/url"
	"path"
	"strings"
)

const maxOutputNameRunes = 120

var windowsReservedNames = map[string]struct{}{
	"CON": {}, "PRN": {}, "AUX": {}, "NUL": {},
	"COM1": {}, "COM2": {}, "COM3": {}, "COM4": {}, "COM5": {},
	"COM6": {}, "COM7": {}, "COM8": {}, "COM9": {},
	"LPT1": {}, "LPT2": {}, "LPT3": {}, "LPT4": {}, "LPT5": {},
	"LPT6": {}, "LPT7": {}, "LPT8": {}, "LPT9": {},
}

func SanitizeFileName(name string) string {
	clean := SanitizeText(name)
	var b strings.Builder
	b.Grow(len(clean))
	for _, r := range clean {
		switch r {
		case '/', '\\', ':', '%', '*', '?', '"', '<', '>', '|':
			b.WriteByte('_')
		default:
			b.WriteRune(r)
		}
	}

	out := strings.TrimLeft(strings.Trim(b.String(), " ._"), "-")
	var collapsed strings.Builder
	collapsed.Grow(len(out))
	prevUnderscore := false
	for _, r := range out {
		if r == '_' {
			if prevUnderscore {
				continue
			}
			prevUnderscore = true
		} else {
			prevUnderscore = false
		}
		collapsed.WriteRune(r)
	}
	normalized := strings.TrimLeft(strings.TrimRight(collapsed.String(), " ._"), "-")
	if normalized == "" {
		return ""
	}
	stem, ext := splitRawExt(normalized)
	if _, reserved := windowsReservedNames[strings.ToUpper(stem)]; reserved {
		stem = "_" + stem
	}
	runes := []rune(stem)
	if ext != "" {
		extSuffix := "." + ext
		maxStem := maxOutputNameRunes - len([]rune(extSuffix))
		if maxStem < 1 {
			maxStem = 1
		}
		if len(runes) > maxStem {
			stem = strings.TrimRight(string(runes[:maxStem]), " ._")
		}
		if stem == "" {
			stem = "file"
		}
		return stem + extSuffix
	}
	if len(runes) > maxOutputNameRunes {
		stem = strings.TrimRight(string(runes[:maxOutputNameRunes]), " ._")
	}
	return stem
}

func splitRawExt(name string) (string, string) {
	idx := strings.LastIndexByte(name, '.')
	if idx <= 0 {
		return name, ""
	}
	ext := strings.ToLower(name[idx+1:])
	if !isValidExt(ext) {
		return name, ""
	}
	return name[:idx], ext
}

const (
	asciiLower = "abcdefghijklmnopqrstuvwxyz"
	asciiUpper = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	asciiDigit = "0123456789"
)

func SplitOutputName(name string) (string, string) {
	return splitRawExt(SanitizeFileName(name))
}

func FileNameFromURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return ""
	}
	base := path.Base(u.Path)
	if base == "" || base == "." || base == "/" {
		return ""
	}
	if decoded, decErr := url.PathUnescape(base); decErr == nil {
		base = decoded
	}
	base = strings.TrimSpace(base)
	switch strings.ToLower(base) {
	case "watch", "playlist", "video", "index.html", "index.php":
		return ""
	}
	return SanitizeFileName(base)
}

func FileNameFromProbe(res ProbeResult) string {
	title := SanitizeFileName(res.Title)
	if title == "" {
		return ""
	}
	ext := strings.ToLower(SanitizeFileName(res.Ext))
	if !isValidExt(ext) {
		return title
	}
	base, curExt := SplitOutputName(title)
	if curExt == ext {
		return base + "." + ext
	}
	return SanitizeFileName(title + "." + ext)
}

func ParseContentDispositionFileName(header string) string {
	if strings.TrimSpace(header) == "" {
		return ""
	}
	_, params, err := mime.ParseMediaType(header)
	if err != nil {
		return ""
	}
	if name, ok := params["filename"]; ok {
		return SanitizeFileName(name)
	}
	return ""
}

func isValidExt(ext string) bool {
	if len(ext) == 0 || len(ext) > 8 || !strings.ContainsRune(asciiLower, rune(ext[0])) {
		return false
	}
	for i := 1; i < len(ext); i++ {
		if !strings.ContainsRune(asciiLower+asciiDigit, rune(ext[i])) {
			return false
		}
	}
	return true
}
