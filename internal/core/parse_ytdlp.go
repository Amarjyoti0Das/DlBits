package core

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const ytDlpDestinationPrefix = "[download] Destination:"

type rawProbePayload struct {
	Title         string            `json:"title"`
	Ext           string            `json:"ext"`
	WebpageURL    string            `json:"webpage_url"`
	Type          string            `json:"_type"`
	Duration      float64           `json:"duration"`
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
	VBR            float64 `json:"vbr"`
	ABR            float64 `json:"abr"`
	VCodec         string  `json:"vcodec"`
	ACodec         string  `json:"acodec"`
	FormatNote     string  `json:"format_note"`
	Language       string  `json:"language"`
	LanguagePref   *int    `json:"language_preference"`
	Quality        float64 `json:"quality"`
	DynamicRange   string  `json:"dynamic_range"`
	AudioChannels  float64 `json:"audio_channels"`
	ASR            int     `json:"asr"`
	Protocol       string  `json:"protocol"`
	SourcePref     int     `json:"source_preference"`
	Preference     int     `json:"preference"`
	HasDRM         bool    `json:"has_drm"`
}

func ParseYtDlpProgressLine(line string) (YtDlpProgress, bool) {
	cleaned := strings.TrimRight(line, "\r\n")
	if !strings.HasPrefix(cleaned, ProgressPrefix) {
		return parseAria2ProgressLine(cleaned)
	}
	rest := strings.TrimPrefix(cleaned, ProgressPrefix)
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

	var eta time.Duration
	if etaSeconds, ok := parseOptionalFloat(parts[5]); ok && etaSeconds > 0 {
		maxSeconds := float64(math.MaxInt64 / int64(time.Second))
		if etaSeconds > maxSeconds {
			etaSeconds = maxSeconds
		}
		eta = time.Duration(math.Round(etaSeconds * float64(time.Second)))
	}

	status := SanitizeText(strings.TrimSpace(parts[0]))
	var progress float64
	if total > 0 {
		progress = ClampProgress((float64(downloaded) / float64(total)) * 100.0)
	}
	if status == "downloading" && progress >= 100 {
		progress = 99.9
	}

	return YtDlpProgress{
		Status:          status,
		DownloadedBytes: downloaded,
		TotalBytes:      total,
		Speed:           speed,
		ETA:             eta,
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

func ParseYtDlpFileLine(line string) (string, bool) {
	cleaned := strings.TrimRight(line, "\r\n")
	if !strings.HasPrefix(cleaned, FilePrefix) {
		return "", false
	}
	fp := strings.TrimSpace(strings.TrimPrefix(cleaned, FilePrefix))
	if fp == "" {
		return "", false
	}
	return fp, true
}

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
		isApprox := false
		if size <= 0 && f.FilesizeApprox > 0 {
			size = f.FilesizeApprox
			isApprox = true
		}
		if size <= 0 && raw.Duration > 0 {
			if est := estimateFormatBytes(f, raw.Duration); est > 0 {
				size = est
				isApprox = true
			}
		}
		resolution := SanitizeText(strings.TrimSpace(f.Resolution))
		if resolution == "" && f.Width > 0 && f.Height > 0 {
			resolution = fmt.Sprintf("%dx%d", f.Width, f.Height)
		}
		langPref := -1
		if f.LanguagePref != nil {
			langPref = *f.LanguagePref
		}
		formats = append(formats, MediaFormat{
			FormatID:       SanitizeText(strings.TrimSpace(f.FormatID)),
			Ext:            SanitizeText(ext),
			Resolution:     resolution,
			Width:          f.Width,
			Height:         f.Height,
			FPS:            f.FPS,
			Filesize:       size,
			FilesizeApprox: isApprox && size > 0,
			TBR:            f.TBR,
			VCodec:         SanitizeText(vcodec),
			ACodec:         SanitizeText(acodec),
			FormatNote:     SanitizeText(strings.TrimSpace(f.FormatNote)),
			Language:       SanitizeText(strings.TrimSpace(f.Language)),
			LanguagePref:   langPref,
			Quality:        f.Quality,
			DynamicRange:   SanitizeText(strings.TrimSpace(f.DynamicRange)),
			AudioChannels:  f.AudioChannels,
			ASR:            f.ASR,
			Protocol:       SanitizeText(strings.ToLower(strings.TrimSpace(f.Protocol))),
			SourcePref:     f.SourcePref,
			Preference:     f.Preference,
			HasDRM:         f.HasDRM,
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

func estimateFormatBytes(f rawMediaFormat, durationSec float64) int64 {
	if durationSec <= 0 {
		return 0
	}
	kbps := f.TBR
	if kbps <= 0 {
		if f.VBR > 0 {
			kbps += f.VBR
		}
		if f.ABR > 0 {
			kbps += f.ABR
		}
	}
	if kbps <= 0 {
		return 0
	}
	bytes := (kbps * 1000.0 / 8.0) * durationSec
	if bytes <= 0 || math.IsNaN(bytes) || math.IsInf(bytes, 0) {
		return 0
	}
	if bytes >= float64(math.MaxInt64) {
		return math.MaxInt64
	}
	return int64(math.Round(bytes))
}

func isAudioOnlyFormat(f MediaFormat) bool {
	noVideo := f.VCodec == "" || strings.EqualFold(f.VCodec, "none")
	hasAudio := f.ACodec != "" && !strings.EqualFold(f.ACodec, "none")
	return noVideo && f.Height == 0 && hasAudio
}

func ParseYtDlpMergeStatus(line string) (isMerging bool, mergeProgress *float64, matched bool) {
	cleaned := strings.TrimSpace(line)
	if cleaned == "" {
		return false, nil, false
	}
	if strings.Contains(cleaned, "Merge complete") || strings.Contains(cleaned, "Retrying download as a single stream") {
		return false, nil, true
	}
	if strings.Contains(cleaned, "[Merger] Merging formats") {
		return true, nil, true
	}
	if idx := strings.Index(cleaned, StatusMergingProgress); idx >= 0 {
		rest := strings.TrimSpace(cleaned[idx+len(StatusMergingProgress):])
		if pctStr, ok := strings.CutSuffix(rest, "%"); ok {
			if val, err := strconv.ParseFloat(strings.TrimSpace(pctStr), 64); err == nil {
				clamped := ClampProgress(val)
				return true, &clamped, true
			}
		}
		return true, nil, true
	}
	return false, nil, false
}
