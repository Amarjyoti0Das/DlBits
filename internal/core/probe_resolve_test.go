package core

import "testing"

func TestResolvePresetQuality(t *testing.T) {
	probe := ProbeResult{
		Title: "Sample Video",
		Ext:   "webm",
		Formats: []MediaFormat{
			{FormatID: "313", Ext: "webm", Height: 2160, VCodec: "vp9", ACodec: "none", Filesize: 4000, TBR: 8000},
			{FormatID: "137", Ext: "mp4", Height: 1080, VCodec: "avc1", ACodec: "none", Filesize: 2000, TBR: 4000},
			{FormatID: "248", Ext: "webm", Height: 1080, VCodec: "vp9", ACodec: "none", Filesize: 1800, TBR: 3000},
			{FormatID: "22", Ext: "mp4", Height: 720, VCodec: "avc1", ACodec: "mp4a", Filesize: 1200, TBR: 1500},
			{FormatID: "251", Ext: "webm", VCodec: "none", ACodec: "opus", Filesize: 300, TBR: 160},
			{FormatID: "140", Ext: "m4a", VCodec: "none", ACodec: "mp4a", Filesize: 250, TBR: 128},
		},
	}

	t.Run("best split webm+opus", func(t *testing.T) {
		got := ResolvePresetQuality(probe, PresetBest, "", "mp3")
		if got.Format != "WEBM" || got.Resolution != "2160p" || got.TotalBytes != 4300 || got.Label != "2160p \u00b7 WEBM" {
			t.Fatalf("unexpected best resolution: %+v", got)
		}
	})

	t.Run("1080p prefers vp9 over higher-tbr avc1 matching yt-dlp default sort", func(t *testing.T) {
		got := ResolvePresetQuality(probe, Preset1080p, "", "mp3")
		if got.Format != "WEBM" || got.Resolution != "1080p" || got.TotalBytes != 2100 || got.Label != "1080p \u00b7 WEBM" {
			t.Fatalf("unexpected 1080p resolution: %+v", got)
		}
	})

	t.Run("720p combined does not double count audio", func(t *testing.T) {
		got := ResolvePresetQuality(probe, Preset720p, "", "mp3")
		if got.Format != "MP4" || got.Resolution != "720p" || got.TotalBytes != 1200 || got.Label != "720p \u00b7 MP4" {
			t.Fatalf("unexpected 720p resolution: %+v", got)
		}
	})

	t.Run("audio preset uses target audio format", func(t *testing.T) {
		gotDefault := ResolvePresetQuality(probe, PresetAudio, "", "")
		if gotDefault.Format != "MP3" || gotDefault.TotalBytes != 300 || gotDefault.Label != "MP3" || !gotDefault.IsApprox {
			t.Fatalf("unexpected default audio resolution: %+v", gotDefault)
		}
		gotOpus := ResolvePresetQuality(probe, PresetAudio, "", "opus")
		if gotOpus.Format != "OPUS" || gotOpus.TotalBytes != 300 || gotOpus.Label != "OPUS" || gotOpus.IsApprox {
			t.Fatalf("unexpected opus audio resolution: %+v", gotOpus)
		}
	})

	t.Run("custom mp4+m4a becomes MP4", func(t *testing.T) {
		got := ResolvePresetQuality(probe, PresetCustom, "137+140", "mp3")
		if got.Format != "MP4" || got.Resolution != "1080p" || got.TotalBytes != 2250 || got.Label != "1080p \u00b7 MP4" {
			t.Fatalf("unexpected custom mp4+m4a: %+v", got)
		}
	})

	t.Run("custom video only and audio only", func(t *testing.T) {
		gotV := ResolvePresetQuality(probe, PresetCustom, "137", "mp3")
		if gotV.Format != "MP4" || gotV.Resolution != "1080p" || gotV.TotalBytes != 2000 || gotV.Label != "1080p \u00b7 MP4" {
			t.Fatalf("unexpected custom video only: %+v", gotV)
		}
		gotA := ResolvePresetQuality(probe, PresetCustom, "140", "mp3")
		if gotA.Format != "M4A" || gotA.Resolution != "" || gotA.TotalBytes != 250 || gotA.Label != "M4A" {
			t.Fatalf("unexpected custom audio only: %+v", gotA)
		}
	})

	t.Run("missing filesizes", func(t *testing.T) {
		p := ProbeResult{
			Formats: []MediaFormat{
				{FormatID: "137", Ext: "mp4", Height: 1080, VCodec: "avc1", ACodec: "none"},
				{FormatID: "140", Ext: "m4a", VCodec: "none", ACodec: "mp4a"},
			},
		}
		got := ResolvePresetQuality(p, Preset1080p, "", "mp3")
		if got.Format != "MP4" || got.Resolution != "1080p" || got.TotalBytes != 0 || got.Label != "1080p \u00b7 MP4" {
			t.Fatalf("unexpected zero-size resolution: %+v", got)
		}
	})

	t.Run("higher bitrate wins for duplicate height", func(t *testing.T) {
		p := ProbeResult{
			Formats: []MediaFormat{
				{FormatID: "299", Ext: "mp4", Height: 1080, VCodec: "avc1", ACodec: "none", Filesize: 3000, TBR: 3500},
				{FormatID: "137", Ext: "mp4", Height: 1080, VCodec: "avc1", ACodec: "none", Filesize: 2000, TBR: 2000},
				{FormatID: "140", Ext: "m4a", VCodec: "none", ACodec: "mp4a", Filesize: 250, TBR: 128},
			},
		}
		got := ResolvePresetQuality(p, Preset1080p, "", "mp3")
		if got.Format != "MP4" || got.Resolution != "1080p" || got.TotalBytes != 3250 {
			t.Fatalf("unexpected duplicate-height resolution: %+v", got)
		}
	})

	t.Run("unknown component size does not report a partial total", func(t *testing.T) {
		p := ProbeResult{
			Formats: []MediaFormat{
				{FormatID: "137", Ext: "mp4", Height: 1080, VCodec: "avc1", ACodec: "none", Filesize: 2000},
				{FormatID: "140", Ext: "m4a", VCodec: "none", ACodec: "mp4a"},
			},
		}
		got := ResolvePresetQuality(p, Preset1080p, "", "")
		if got.TotalBytes != 0 {
			t.Fatalf("expected unknown combined size, got %d", got.TotalBytes)
		}
		custom := ResolvePresetQuality(p, PresetCustom, "137+140", "")
		if custom.TotalBytes != 0 {
			t.Fatalf("expected unknown custom size, got %d", custom.TotalBytes)
		}
		missing := ResolvePresetQuality(p, PresetCustom, "137+missing", "")
		if missing.TotalBytes != 0 {
			t.Fatalf("expected unknown size for unmatched custom format, got %d", missing.TotalBytes)
		}
	})

	t.Run("yt-dlp sort order prefers av01 and language pref over tbr and skips drm", func(t *testing.T) {
		p := ProbeResult{
			Formats: []MediaFormat{
				{FormatID: "drm", Ext: "mp4", Height: 1080, VCodec: "av01", ACodec: "none", Filesize: 9000, TBR: 9000, HasDRM: true},
				{FormatID: "137", Ext: "mp4", Height: 1080, VCodec: "avc1", ACodec: "none", Filesize: 4000, TBR: 4500},
				{FormatID: "248", Ext: "webm", Height: 1080, VCodec: "vp9", ACodec: "none", Filesize: 2500, TBR: 2800},
				{FormatID: "399", Ext: "mp4", Height: 1080, VCodec: "av01.0.08M.08", ACodec: "none", Filesize: 1500, FilesizeApprox: true, TBR: 1600},
				{FormatID: "dub", Ext: "webm", VCodec: "none", ACodec: "opus", Filesize: 500, TBR: 200, LanguagePref: -1},
				{FormatID: "orig", Ext: "m4a", VCodec: "none", ACodec: "mp4a", Filesize: 200, TBR: 128, LanguagePref: 10},
			},
		}
		got := ResolvePresetQuality(p, Preset1080p, "", "")
		if got.Format != "MP4" || got.Resolution != "1080p" || got.TotalBytes != 1700 || !got.IsApprox {
			t.Fatalf("expected av01+orig approx 1700, got %+v", got)
		}
	})

	t.Run("hdr and fps beat lower-rank codecs", func(t *testing.T) {
		p := ProbeResult{
			Formats: []MediaFormat{
				{FormatID: "av1-sdr-30", Ext: "mp4", Height: 1080, FPS: 30, DynamicRange: "SDR", VCodec: "av01", ACodec: "none", Filesize: 1000},
				{FormatID: "vp9-hdr-60", Ext: "webm", Height: 1080, FPS: 60, DynamicRange: "HDR10", VCodec: "vp9", ACodec: "none", Filesize: 2200},
				{FormatID: "251", Ext: "webm", VCodec: "none", ACodec: "opus", Filesize: 300},
			},
		}
		got := ResolvePresetQuality(p, Preset1080p, "", "")
		if got.Format != "WEBM" || got.TotalBytes != 2500 || got.IsApprox {
			t.Fatalf("expected hdr 60fps vp9+opus exact 2500, got %+v", got)
		}
	})
}
