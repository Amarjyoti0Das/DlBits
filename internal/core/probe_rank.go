package core

import (
	"cmp"
	"strings"
)

func dynamicRangeRank(raw string) int {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch {
	case s == "" || s == "sdr":
		return 1
	case s == "hlg":
		return 2
	case strings.HasPrefix(s, "hdr10+") || s == "hdr10plus":
		return 4
	case strings.HasPrefix(s, "hdr10"):
		return 3
	case strings.HasPrefix(s, "hdr12"):
		return 5
	case strings.HasPrefix(s, "dv") || strings.Contains(s, "dolby"):
		return 6
	case strings.Contains(s, "hdr"):
		return 3
	default:
		return 1
	}
}

func vcodecRank(raw string) int {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch {
	case s == "" || s == "none":
		return 0
	case strings.HasPrefix(s, "av01") || strings.HasPrefix(s, "av1"):
		return 8
	case strings.HasPrefix(s, "vp09.02") || strings.HasPrefix(s, "vp9.2"):
		return 7
	case strings.HasPrefix(s, "vp09") || strings.HasPrefix(s, "vp9"):
		return 6
	case strings.HasPrefix(s, "hev1") || strings.HasPrefix(s, "hvc1") || strings.HasPrefix(s, "hevc") || strings.HasPrefix(s, "h265"):
		return 5
	case strings.HasPrefix(s, "avc1") || strings.HasPrefix(s, "avc") || strings.HasPrefix(s, "h264"):
		return 4
	case strings.HasPrefix(s, "vp8") || strings.HasPrefix(s, "vp08"):
		return 3
	default:
		return 2
	}
}

func acodecRank(raw string) int {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch {
	case s == "" || s == "none":
		return 0
	case strings.HasPrefix(s, "flac") || strings.HasPrefix(s, "alac") || strings.HasPrefix(s, "wav") || strings.HasPrefix(s, "aiff"):
		return 10
	case strings.HasPrefix(s, "opus"):
		return 9
	case strings.HasPrefix(s, "vorbis"):
		return 8
	case strings.HasPrefix(s, "mp4a") || strings.HasPrefix(s, "aac"):
		return 7
	case strings.HasPrefix(s, "mp3"):
		return 6
	case strings.HasPrefix(s, "ac-4") || strings.HasPrefix(s, "ac4"):
		return 5
	case strings.HasPrefix(s, "ec-3") || strings.HasPrefix(s, "eac3"):
		return 4
	case strings.HasPrefix(s, "ac-3") || strings.HasPrefix(s, "ac3"):
		return 3
	case strings.HasPrefix(s, "dts"):
		return 2
	default:
		return 1
	}
}

func protocolRank(raw string) int {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch s {
	case "https":
		return 5
	case "http":
		return 4
	case "m3u8_native", "m3u8":
		return 3
	case "http_dash_segments", "dash":
		return 2
	default:
		return 1
	}
}

func videoExtRank(raw string) int {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "mp4":
		return 4
	case "webm":
		return 3
	case "flv", "3gp":
		return 1
	default:
		return 2
	}
}

func audioExtRank(raw string) int {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "m4a", "mp4":
		return 4
	case "webm", "opus":
		return 3
	case "mp3":
		return 2
	default:
		return 1
	}
}

func compareFormatByYtDlpDefault(a, b MediaFormat, isVideo bool) int {
	if c := cmp.Compare(a.LanguagePref, b.LanguagePref); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Quality, b.Quality); c != 0 {
		return c
	}
	if isVideo {
		if c := cmp.Compare(a.Height, b.Height); c != 0 {
			return c
		}
		if c := cmp.Compare(a.FPS, b.FPS); c != 0 {
			return c
		}
		if c := cmp.Compare(dynamicRangeRank(a.DynamicRange), dynamicRangeRank(b.DynamicRange)); c != 0 {
			return c
		}
		if c := cmp.Compare(vcodecRank(a.VCodec), vcodecRank(b.VCodec)); c != 0 {
			return c
		}
	}
	if c := cmp.Compare(a.AudioChannels, b.AudioChannels); c != 0 {
		return c
	}
	if c := cmp.Compare(acodecRank(a.ACodec), acodecRank(b.ACodec)); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Filesize, b.Filesize); c != 0 {
		return c
	}
	if c := cmp.Compare(a.TBR, b.TBR); c != 0 {
		return c
	}
	if c := cmp.Compare(a.ASR, b.ASR); c != 0 {
		return c
	}
	if c := cmp.Compare(protocolRank(a.Protocol), protocolRank(b.Protocol)); c != 0 {
		return c
	}
	if isVideo {
		if c := cmp.Compare(videoExtRank(a.Ext), videoExtRank(b.Ext)); c != 0 {
			return c
		}
	} else {
		if c := cmp.Compare(audioExtRank(a.Ext), audioExtRank(b.Ext)); c != 0 {
			return c
		}
	}
	if c := cmp.Compare(a.SourcePref, b.SourcePref); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Preference, b.Preference); c != 0 {
		return c
	}
	return cmp.Compare(a.FormatID, b.FormatID)
}
