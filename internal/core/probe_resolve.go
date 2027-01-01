package core

import (
	"fmt"
	"strings"
)

type ResolvedQuality struct {
	Format     string
	Resolution string
	TotalBytes int64
	IsApprox   bool
	Label      string
}

func presetMaxHeight(p MediaPreset) int {
	switch p {
	case PresetBest, Preset2160p:
		return BestPresetMaxHeight
	case Preset1440p:
		return 1440
	case Preset1080p:
		return 1080
	case Preset720p:
		return 720
	case Preset480p:
		return 480
	case Preset360p:
		return 360
	case Preset240p:
		return 240
	case Preset144p:
		return 144
	default:
		return BestPresetMaxHeight
	}
}

func formatHasVideo(f MediaFormat) bool {
	return (f.VCodec != "" && !strings.EqualFold(f.VCodec, "none")) || f.Height > 0
}

func formatHasAudio(f MediaFormat) bool {
	return f.ACodec != "" && !strings.EqualFold(f.ACodec, "none")
}

func bestAudioFormat(formats []MediaFormat) (MediaFormat, bool) {
	var best MediaFormat
	found := false
	for _, f := range formats {
		if f.HasDRM {
			continue
		}
		if isAudioOnlyFormat(f) && (!found || betterAudioFormat(f, best)) {
			best = f
			found = true
		}
	}
	if found {
		return best, true
	}
	for _, f := range formats {
		if f.HasDRM {
			continue
		}
		if formatHasAudio(f) && (!found || betterAudioFormat(f, best)) {
			best = f
			found = true
		}
	}
	return best, found
}

func betterAudioFormat(candidate, current MediaFormat) bool {
	return compareFormatByYtDlpDefault(candidate, current, false) > 0
}

func betterVideoFormat(candidate, current MediaFormat) bool {
	return compareFormatByYtDlpDefault(candidate, current, true) > 0
}

func mergedContainerExt(videoExt, audioExt string) string {
	v := strings.ToLower(strings.TrimSpace(videoExt))
	a := strings.ToLower(strings.TrimSpace(audioExt))
	if v == "" && a == "" {
		return ""
	}
	if v == "" {
		return strings.ToUpper(a)
	}
	if a == "" {
		return strings.ToUpper(v)
	}
	if v == "mp4" && (a == "m4a" || a == "mp4") {
		return "MP4"
	}
	if v == "webm" && (a == "webm" || a == "opus") {
		return "WEBM"
	}
	return "MKV"
}

func buildQualityLabel(resolution, format string) string {
	if resolution != "" && format != "" {
		return resolution + " \u00b7 " + format
	}
	if resolution != "" {
		return resolution
	}
	return format
}

func ResolvePresetQuality(probe ProbeResult, preset MediaPreset, formatID string, audioFormat string) ResolvedQuality {
	if preset == "" {
		preset = PresetBest
	}
	switch preset {
	case PresetAudio:
		return resolveAudioPreset(probe, audioFormat)
	case PresetCustom:
		return resolveCustomPreset(probe, formatID)
	default:
		return resolveVideoPreset(probe, preset)
	}
}

func audioMatchesTarget(ext, acodec, target string) bool {
	t := strings.ToLower(strings.TrimSpace(target))
	e := strings.ToLower(strings.TrimSpace(ext))
	a := strings.ToLower(strings.TrimSpace(acodec))
	if t == "" {
		return true
	}
	if e == t {
		return true
	}
	return strings.HasPrefix(a, t)
}

func resolveAudioPreset(probe ProbeResult, audioFormat string) ResolvedQuality {
	target := strings.ToLower(strings.TrimSpace(audioFormat))
	if target == "" {
		target = DefaultAudioFormat
	}
	fmtLabel := strings.ToUpper(target)
	var size int64
	var isApprox bool
	if audio, ok := bestAudioFormat(probe.Formats); ok && audio.Filesize > 0 {
		size = audio.Filesize
		isApprox = audio.FilesizeApprox || !audioMatchesTarget(audio.Ext, audio.ACodec, target)
	}
	return ResolvedQuality{
		Format:     fmtLabel,
		TotalBytes: size,
		IsApprox:   isApprox,
		Label:      fmtLabel,
	}
}

func resolveCustomPreset(probe ProbeResult, formatID string) ResolvedQuality {
	rawID := strings.TrimSpace(formatID)
	if rawID == "" {
		return ResolvedQuality{}
	}
	var (
		totalBytes int64
		isApprox   bool
		videoExt   string
		audioExt   string
		res        string
		matched    bool
		parts      int
		sizeKnown  = true
	)
	for _, part := range strings.Split(rawID, "+") {
		id := strings.TrimSpace(part)
		if id == "" {
			continue
		}
		parts++
		found := false
		for _, f := range probe.Formats {
			if f.FormatID != id {
				continue
			}
			found = true
			matched = true
			if f.Filesize > 0 {
				totalBytes += f.Filesize
				if f.FilesizeApprox {
					isApprox = true
				}
			} else {
				sizeKnown = false
			}
			if formatHasVideo(f) {
				if videoExt == "" {
					videoExt = f.Ext
				}
				if res == "" && f.Height > 0 {
					res = fmt.Sprintf("%dp", f.Height)
				}
			}
			if formatHasAudio(f) && audioExt == "" {
				audioExt = f.Ext
			}
			break
		}
		if !found {
			sizeKnown = false
		}
	}
	if !matched || parts == 0 {
		return ResolvedQuality{}
	}
	if !sizeKnown {
		totalBytes = 0
		isApprox = false
	}
	outFmt := mergedContainerExt(videoExt, audioExt)
	return ResolvedQuality{
		Format:     outFmt,
		Resolution: res,
		TotalBytes: totalBytes,
		IsApprox:   isApprox,
		Label:      buildQualityLabel(res, outFmt),
	}
}

func resolveVideoPreset(probe ProbeResult, preset MediaPreset) ResolvedQuality {
	maxH := presetMaxHeight(preset)
	var (
		video    MediaFormat
		hasVideo bool
		fallback MediaFormat
		hasFB    bool
	)
	for _, f := range probe.Formats {
		if f.HasDRM || !formatHasVideo(f) {
			continue
		}
		if !hasFB || betterVideoFormat(f, fallback) {
			fallback = f
			hasFB = true
		}
		if f.Height <= 0 || f.Height > maxH {
			continue
		}
		if !hasVideo || betterVideoFormat(f, video) {
			video = f
			hasVideo = true
		}
	}
	if !hasVideo {
		if hasFB {
			video = fallback
		} else if audio, ok := bestAudioFormat(probe.Formats); ok && len(probe.Formats) > 0 {
			outFmt := strings.ToUpper(strings.TrimSpace(audio.Ext))
			return ResolvedQuality{
				Format:     outFmt,
				TotalBytes: audio.Filesize,
				IsApprox:   audio.Filesize > 0 && audio.FilesizeApprox,
				Label:      outFmt,
			}
		} else {
			return ResolvedQuality{}
		}
	}

	totalBytes := max(int64(0), video.Filesize)
	isApprox := video.Filesize > 0 && video.FilesizeApprox
	audioExt := ""
	if formatHasAudio(video) {
		audioExt = video.Ext
	} else if audio, ok := bestAudioFormat(probe.Formats); ok {
		audioExt = audio.Ext
		if video.Filesize <= 0 || audio.Filesize <= 0 {
			totalBytes = 0
			isApprox = false
		} else {
			totalBytes += audio.Filesize
			if audio.FilesizeApprox {
				isApprox = true
			}
		}
	}
	if video.Filesize <= 0 {
		totalBytes = 0
		isApprox = false
	}

	res := ""
	if video.Height > 0 {
		res = fmt.Sprintf("%dp", video.Height)
	}
	outFmt := mergedContainerExt(video.Ext, audioExt)
	return ResolvedQuality{
		Format:     outFmt,
		Resolution: res,
		TotalBytes: totalBytes,
		IsApprox:   isApprox,
		Label:      buildQualityLabel(res, outFmt),
	}
}
