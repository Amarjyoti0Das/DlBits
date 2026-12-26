package core

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"
)

const (
	// YtDlpProgressPrefix marks structured progress lines emitted by yt-dlp.
	YtDlpProgressPrefix = "DLBITS|"
	// YtDlpFilePrefix marks final file output lines emitted by yt-dlp after_move.
	YtDlpFilePrefix = "DLBITS_FILE|"
	// YtDlpPostProcessPrefix marks structured post-processing start/end events.
	YtDlpPostProcessPrefix = "DLBITS_PP|"

	ytDlpDestinationPrefix = "[download] Destination:"
)

type rawProbePayload struct {
	Title         string            `json:"title"`
	Ext           string            `json:"ext"`
	WebpageURL    string            `json:"webpage_url"`
	Type          string            `json:"_type"`
	PlaylistCount int               `json:"playlist_count"`
	Entries       []json.RawMessage `json:"entries"`
	Formats       []rawMediaFormat  `json:"formats"`
}

type rawMediaFormat struct {
	FormatID       string  `json:"format_id"`
	Ext            string  `json:"ext"`
	Resolution     string  `json:"resolution"`
	Width          int     `json:"width"`
	Height         int     `json:"height"`
	FPS            float64 `json:"fps"`
	Filesize       int64   `json:"filesize"`
	FilesizeApprox int64   `json:"filesize_approx"`
	TBR            float64 `json:"tbr"`
	VCodec         string  `json:"vcodec"`
	ACodec         string  `json:"acodec"`
	FormatNote     string  `json:"format_note"`
}

// ParseYtDlpProgressLine parses a structured DLBITS|... progress line.
func ParseYtDlpProgressLine(line string) (YtDlpProgress, bool) {
	cleaned := strings.TrimRight(line, "\r\n")
	if !strings.HasPrefix(cleaned, YtDlpProgressPrefix) {
		return YtDlpProgress{}, false
	}
	rest := strings.TrimPrefix(cleaned, YtDlpProgressPrefix)
	parts := strings.SplitN(rest, "|", 9)
	if len(parts) != 9 {
		return YtDlpProgress{}, false
	}

	downloaded := parseYtDlpBytes(parts[1])
	total := parseYtDlpBytes(parts[2])
	estimate := parseYtDlpBytes(parts[3])
	if total <= 0 {
		total = estimate
	}
	speed := parseYtDlpBytes(parts[4])

	var etaSeconds int64
	if sec, ok := parseOptionalFloat(parts[5]); ok && sec > 0 {
		etaSeconds = int64(math.Round(sec))
	}

	var progress float64
	if total > 0 {
		progress = ClampProgress((float64(downloaded) / float64(total)) * 100.0)
	}

	return YtDlpProgress{
		Status:          SanitizeText(strings.TrimSpace(parts[0])),
		DownloadedBytes: downloaded,
		TotalBytes:      total,
		Speed:           speed,
		ETASeconds:      etaSeconds,
		PlaylistIndex:   parseYtDlpInt(parts[6]),
		PlaylistCount:   parseYtDlpInt(parts[7]),
		Title:           SanitizeText(parts[8]),
		Progress:        progress,
	}, true
}

func parseYtDlpBytes(s string) int64 {
	val, ok := parseOptionalFloat(s)
	if !ok || val <= 0 {
		return 0
	}
	if val >= float64(math.MaxInt64) {
		return math.MaxInt64
	}
	return int64(math.Round(val))
}

func parseYtDlpInt(s string) int {
	val, ok := parseOptionalFloat(s)
	if !ok || val <= 0 {
		return 0
	}
	if val >= float64(math.MaxInt) {
		return math.MaxInt
	}
	return int(math.Round(val))
}

// ParseYtDlpFileLine parses a DLBITS_FILE|... line emitted after yt-dlp moves the final file.
func ParseYtDlpFileLine(line string) (string, bool) {
	cleaned := strings.TrimRight(line, "\r\n")
	if !strings.HasPrefix(cleaned, YtDlpFilePrefix) {
		return "", false
	}
	fp := strings.TrimSpace(strings.TrimPrefix(cleaned, YtDlpFilePrefix))
	if fp == "" {
		return "", false
	}
	return fp, true
}

// ParseYtDlpPostProcessLine parses a structured DLBITS_PP|<state> event.
func ParseYtDlpPostProcessLine(line string) (isMerging bool, ok bool) {
	cleaned := strings.TrimSpace(strings.TrimRight(line, "\r\n"))
	if rest, matched := strings.CutPrefix(cleaned, YtDlpPostProcessPrefix); matched {
		switch strings.ToLower(strings.TrimSpace(rest)) {
		case "start", "merging":
			return true, true
		case "done", "end":
			return false, true
		}
	}
	if strings.Contains(cleaned, "[Merger] Merging formats") {
		return true, true
	}
	return false, false
}

// ParseYtDlpDestinationTitle extracts a clean display title from a yt-dlp Destination line.
func ParseYtDlpDestinationTitle(line string) (string, bool) {
	cleaned := strings.TrimSpace(strings.TrimRight(line, "\r\n"))
	rest, ok := strings.CutPrefix(cleaned, ytDlpDestinationPrefix)
	if !ok {
		return "", false
	}
	destPath := strings.TrimSpace(rest)
	if destPath == "" {
		return "", false
	}
	base := filepath.Base(destPath)
	if base == "" || base == "." || base == string(filepath.Separator) {
		return "", false
	}
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)
	if idx := strings.LastIndex(name, ".f"); idx > 0 {
		suffix := name[idx+2:]
		if suffix != "" && !strings.ContainsAny(suffix, " \t") && isFormatToken(suffix) {
			name = name[:idx]
		}
	}
	if strings.HasSuffix(name, "]") {
		if openIdx := strings.LastIndex(name, " ["); openIdx > 0 {
			name = name[:openIdx]
		}
	}
	title := SanitizeText(strings.TrimSpace(name))
	if title == "" {
		return "", false
	}
	return title, true
}

func isFormatToken(s string) bool {
	allowed := asciiDigit + asciiLower + asciiUpper + "-_"
	for i := 0; i < len(s); i++ {
		if !strings.ContainsRune(allowed, rune(s[i])) {
			return false
		}
	}
	return true
}

// ParseYtDlpProbeJSON parses output from `yt-dlp --dump-single-json`.
func ParseYtDlpProbeJSON(data []byte) (ProbeResult, error) {
	var raw rawProbePayload
	if err := json.Unmarshal(data, &raw); err != nil {
		return ProbeResult{}, fmt.Errorf("parse yt-dlp probe JSON: %w", err)
	}

	isPlaylist := raw.Type == "playlist" || len(raw.Entries) > 0
	entryCount := raw.PlaylistCount
	if entryCount <= 0 {
		entryCount = len(raw.Entries)
	}

	formats := make([]MediaFormat, 0, len(raw.Formats))
	for _, f := range raw.Formats {
		ext := strings.ToLower(strings.TrimSpace(f.Ext))
		vcodec := strings.TrimSpace(f.VCodec)
		acodec := strings.TrimSpace(f.ACodec)
		if ext == "mhtml" || (strings.EqualFold(vcodec, "none") && strings.EqualFold(acodec, "none")) {
			continue
		}
		size := f.Filesize
		if size <= 0 && f.FilesizeApprox > 0 {
			size = f.FilesizeApprox
		}
		resolution := SanitizeText(strings.TrimSpace(f.Resolution))
		if resolution == "" && f.Width > 0 && f.Height > 0 {
			resolution = fmt.Sprintf("%dx%d", f.Width, f.Height)
		}
		formats = append(formats, MediaFormat{
			FormatID:   SanitizeText(strings.TrimSpace(f.FormatID)),
			Ext:        SanitizeText(ext),
			Resolution: resolution,
			Width:      f.Width,
			Height:     f.Height,
			FPS:        f.FPS,
			Filesize:   size,
			TBR:        f.TBR,
			VCodec:     SanitizeText(vcodec),
			ACodec:     SanitizeText(acodec),
			FormatNote: SanitizeText(strings.TrimSpace(f.FormatNote)),
		})
	}

	slices.SortStableFunc(formats, func(a, b MediaFormat) int {
		ai := isAudioOnlyFormat(a)
		aj := isAudioOnlyFormat(b)
		if ai != aj {
			if ai {
				return 1
			}
			return -1
		}
		if !ai {
			if c := cmp.Compare(b.Height, a.Height); c != 0 {
				return c
			}
			if c := cmp.Compare(b.TBR, a.TBR); c != 0 {
				return c
			}
			if c := cmp.Compare(b.FPS, a.FPS); c != 0 {
				return c
			}
			return cmp.Compare(a.FormatID, b.FormatID)
		}
		if c := cmp.Compare(b.TBR, a.TBR); c != 0 {
			return c
		}
		return cmp.Compare(a.FormatID, b.FormatID)
	})

	return ProbeResult{
		Title:      SanitizeText(strings.TrimSpace(raw.Title)),
		Ext:        SanitizeText(strings.ToLower(strings.TrimSpace(raw.Ext))),
		WebpageURL: SanitizeText(strings.TrimSpace(raw.WebpageURL)),
		IsPlaylist: isPlaylist,
		EntryCount: entryCount,
		Formats:    formats,
	}, nil
}

func isAudioOnlyFormat(f MediaFormat) bool {
	noVideo := f.VCodec == "" || strings.EqualFold(f.VCodec, "none")
	hasAudio := f.ACodec != "" && !strings.EqualFold(f.ACodec, "none")
	return noVideo && f.Height == 0 && hasAudio
}
