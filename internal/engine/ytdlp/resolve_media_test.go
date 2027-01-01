package ytdlp

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestResolveUsesPrefetchedInfoWithoutAnotherSourceFetch(t *testing.T) {
	dir := t.TempDir()
	countFile := filepath.Join(dir, "calls")
	argsFile := filepath.Join(dir, "args")
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> " + argsFile + "\nfor arg in \"$@\"; do\n" +
		"if [ \"$arg\" = \"--load-info-json\" ]; then\ncase \"$*\" in\n" +
		"*137+140*) printf '%s\\n' '{\"title\":\"Sample Video\",\"requested_formats\":[{\"format_id\":\"137\",\"url\":\"https://cdn.example.com/1080.mp4\",\"ext\":\"mp4\",\"protocol\":\"https\",\"filesize\":5000},{\"format_id\":\"140\",\"url\":\"https://cdn.example.com/audio.m4a\",\"ext\":\"m4a\",\"protocol\":\"https\",\"filesize\":128}]}' ;;\n" +
		"*) printf '%s\\n' '{\"title\":\"Sample Video\",\"requested_formats\":[{\"format_id\":\"136\",\"url\":\"https://cdn.example.com/720.mp4\",\"ext\":\"mp4\",\"protocol\":\"https\",\"filesize\":2500},{\"format_id\":\"140\",\"url\":\"https://cdn.example.com/audio.m4a\",\"ext\":\"m4a\",\"protocol\":\"https\",\"filesize\":128}]}' ;;\nesac\nexit 0\nfi\ndone\n" +
		"printf x >> " + countFile + "\ncat <<'EOF'\n" + `{
		"title": "Sample Video",
		"formats": [
			{"format_id":"137","url":"https://cdn.example.com/1080.mp4","ext":"mp4","protocol":"https","vcodec":"avc1","acodec":"none","height":1080,"tbr":5000},
			{"format_id":"136","url":"https://cdn.example.com/720.mp4","ext":"mp4","protocol":"https","vcodec":"avc1","acodec":"none","height":720,"tbr":2500},
			{"format_id":"140","url":"https://cdn.example.com/audio.m4a","ext":"m4a","protocol":"https","vcodec":"none","acodec":"mp4a","tbr":128}
		]
	}` + "\nEOF\n"
	runner := NewRunner(writeFakeScript(t, dir, "yt-dlp", script), "", "")
	rawURL := "https://example.com/watch?v=prefetch"

	if _, err := runner.Probe(context.Background(), rawURL, core.Config{}); err != nil {
		t.Fatalf("Probe: %v", err)
	}
	resolved, err := runner.Resolve(context.Background(), rawURL, core.MediaOptions{Preset: core.Preset720p}, core.Config{})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if !resolved.NeedsMerge || resolved.Video == nil || resolved.Audio == nil {
		t.Fatalf("expected cached dual-stream resolution, got %+v", resolved)
	}
	if resolved.Video.FormatID != "136" || resolved.Audio.FormatID != "140" {
		t.Fatalf("cached resolution ignored selected quality: video=%q audio=%q", resolved.Video.FormatID, resolved.Audio.FormatID)
	}
	custom, err := runner.Resolve(context.Background(), rawURL, core.MediaOptions{
		Preset:   core.PresetCustom,
		FormatID: "137+140",
	}, core.Config{})
	if err != nil {
		t.Fatalf("Resolve custom format: %v", err)
	}
	if custom.Video == nil || custom.Audio == nil ||
		custom.Video.FormatID != "137" || custom.Audio.FormatID != "140" {
		t.Fatalf("cached resolution ignored custom format selection: %+v", custom)
	}
	calls, err := os.ReadFile(countFile)
	if err != nil {
		t.Fatalf("read invocation count: %v", err)
	}
	if string(calls) != "x" {
		t.Fatalf("expected no source fetch after the initial probe, got %q", string(calls))
	}
	args, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatalf("read invocation arguments: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(args)), "\n")
	if len(lines) != 3 || !strings.Contains(lines[1], "--load-info-json") ||
		!strings.Contains(lines[2], "--load-info-json") ||
		strings.Contains(lines[1], rawURL) || strings.Contains(lines[2], rawURL) ||
		!strings.Contains(lines[2], "137+140") {
		t.Fatalf("expected cached local format selection after one source probe, args=%q", string(args))
	}
}

func TestParseResolvedMediaSingleStream(t *testing.T) {
	raw := []byte(`{
		"title": "Sample Video",
		"url": "https://cdn.example.com/video.mp4",
		"ext": "mp4",
		"protocol": "https",
		"format_id": "18",
		"filesize": 12345,
		"http_headers": {
			"User-Agent": "TestAgent/1.0",
			"Referer": "https://example.com/",
			"X-Token": "abc"
		}
	}`)
	res, err := parseResolvedMediaJSON(raw, core.MediaOptions{Preset: core.PresetBest}, core.Config{})
	if err != nil {
		t.Fatalf("parseResolvedMediaJSON: %v", err)
	}
	if res.NeedsMerge || res.Video == nil || res.Audio != nil {
		t.Fatalf("unexpected result: %+v", res)
	}
	if res.Video.URL != "https://cdn.example.com/video.mp4" || res.Video.Filesize != 12345 {
		t.Fatalf("unexpected stream: %+v", res.Video)
	}
	opts := Aria2OptionsForStream(*res.Video, "/tmp/out")
	if opts["dir"] != "/tmp/out" || opts["user-agent"] != "TestAgent/1.0" || opts["referer"] != "https://example.com/" || opts["header"] != "X-Token: abc" {
		t.Fatalf("unexpected aria2 options: %+v", opts)
	}
}

func TestParseResolvedMediaDualStream(t *testing.T) {
	raw := []byte(`{
		"title": "HD Clip",
		"requested_formats": [
			{"format_id": "137", "url": "https://cdn.example.com/v.mp4", "ext": "mp4", "protocol": "https", "filesize": 1000},
			{"format_id": "140", "url": "https://cdn.example.com/a.m4a", "ext": "m4a", "protocol": "https", "filesize": 200}
		]
	}`)
	res, err := parseResolvedMediaJSON(raw, core.MediaOptions{Preset: core.Preset1080p}, core.Config{})
	if err != nil {
		t.Fatalf("parseResolvedMediaJSON: %v", err)
	}
	if !res.NeedsMerge || res.Video == nil || res.Audio == nil {
		t.Fatalf("expected dual-stream merge result, got %+v", res)
	}
	if !strings.HasSuffix(res.Video.Filename, ".fvideo.mp4") || !strings.HasSuffix(res.Audio.Filename, ".faudio.m4a") {
		t.Fatalf("unexpected filenames: v=%q a=%q", res.Video.Filename, res.Audio.Filename)
	}
}

func TestParseResolvedMediaManifestRejected(t *testing.T) {
	raw := []byte(`{
		"title": "DASH Stream",
		"url": "https://cdn.example.com/manifest.mpd",
		"ext": "mp4",
		"protocol": "http_dash_segments",
		"formats": [
			{"format_id": "dash-1", "url": "https://cdn.example.com/1.mpd", "protocol": "http_dash_segments", "vcodec": "h264", "acodec": "aac"}
		]
	}`)
	_, err := parseResolvedMediaJSON(raw, core.MediaOptions{Preset: core.PresetBest}, core.Config{})
	if err == nil || !strings.Contains(err.Error(), "unsupported by aria2c") {
		t.Fatalf("expected manifest unsupported error, got %v", err)
	}
}

func TestParseResolvedMediaHLSReturnsManifest(t *testing.T) {
	raw := []byte(`{
		"title": "HLS Stream",
		"url": "https://cdn.example.com/playlist.m3u8",
		"ext": "mp4",
		"protocol": "m3u8_native",
		"http_headers": {"User-Agent": "TestUA"},
		"formats": [
			{"format_id": "hls-1", "url": "https://cdn.example.com/1.m3u8", "protocol": "m3u8_native", "vcodec": "h264", "acodec": "aac"}
		]
	}`)
	res, err := parseResolvedMediaJSON(raw, core.MediaOptions{Preset: core.PresetBest}, core.Config{})
	if err != nil {
		t.Fatalf("expected HLS manifest metadata, got %v", err)
	}
	if !res.IsManifest || res.ManifestURL != "https://cdn.example.com/playlist.m3u8" {
		t.Fatalf("unexpected manifest result: %+v", res)
	}
	if res.Headers["User-Agent"] != "TestUA" {
		t.Fatalf("expected preserved User-Agent header, got %+v", res.Headers)
	}
}

func TestParseResolvedMediaManifestFallsBackToSplitDirectHTTP(t *testing.T) {
	raw := []byte(`{
		"title": "Mixed Split Formats",
		"requested_formats": [
			{"format_id": "hls-v", "url": "https://cdn.example.com/v.m3u8", "protocol": "m3u8_native", "vcodec": "h264", "acodec": "none", "height": 1080},
			{"format_id": "140", "url": "https://cdn.example.com/a.m4a", "ext": "m4a", "protocol": "https", "vcodec": "none", "acodec": "aac", "tbr": 128}
		],
		"formats": [
			{"format_id": "137", "url": "https://cdn.example.com/v.mp4", "ext": "mp4", "protocol": "https", "vcodec": "h264", "acodec": "none", "height": 1080, "tbr": 4000},
			{"format_id": "140", "url": "https://cdn.example.com/a.m4a", "ext": "m4a", "protocol": "https", "vcodec": "none", "acodec": "aac", "tbr": 128},
			{"format_id": "18", "url": "https://cdn.example.com/p.mp4", "ext": "mp4", "protocol": "https", "vcodec": "h264", "acodec": "aac", "height": 360}
		]
	}`)
	res, err := parseResolvedMediaJSON(raw, core.MediaOptions{Preset: core.PresetBest}, core.Config{})
	if err != nil {
		t.Fatalf("expected split direct fallback, got %v", err)
	}
	if !res.NeedsMerge || res.Video == nil || res.Audio == nil {
		t.Fatalf("expected NeedsMerge split result, got %+v", res)
	}
	if res.Video.FormatID != "137" || res.Audio.FormatID != "140" {
		t.Fatalf("unexpected split formats: v=%q a=%q", res.Video.FormatID, res.Audio.FormatID)
	}
}

func TestParseResolvedMediaAudioManifestFallbackSetsAudio(t *testing.T) {
	raw := []byte(`{
		"title": "Audio Fallback",
		"url": "https://cdn.example.com/playlist.m3u8",
		"protocol": "m3u8_native",
		"formats": [
			{"format_id": "140", "url": "https://cdn.example.com/a.m4a", "ext": "m4a", "protocol": "https", "vcodec": "none", "acodec": "aac", "tbr": 128}
		]
	}`)
	res, err := parseResolvedMediaJSON(raw, core.MediaOptions{Preset: core.PresetAudio}, core.Config{})
	if err != nil {
		t.Fatalf("expected audio fallback, got %v", err)
	}
	if res.Audio == nil || res.Audio.FormatID != "140" || res.Video != nil {
		t.Fatalf("expected Audio stream only, got video=%+v audio=%+v", res.Video, res.Audio)
	}
}

func TestAria2OptionsForStreamWithConfig(t *testing.T) {
	opts := Aria2OptionsForStreamWithConfig(ResolvedStream{
		URL:      "https://cdn.example.com/v.mp4",
		Filename: "video.fvideo.mp4",
		Headers: map[string]string{
			"user-agent": "LowerUA",
			"User-Agent": "ProperUA",
			"Referer":    "https://example.com/",
		},
	}, "/tmp/dl", core.Config{ProxyURL: "http://127.0.0.1:8080"}, true)
	if opts["auto-file-renaming"] != "false" || opts["allow-overwrite"] != "true" {
		t.Fatalf("expected fixed name flags, got %+v", opts)
	}
	if opts["all-proxy"] != "http://127.0.0.1:8080" {
		t.Fatalf("expected proxy option, got %+v", opts)
	}
	if opts["referer"] != "https://example.com/" {
		t.Fatalf("expected referer option, got %+v", opts)
	}
	if opts["continue"] != "true" {
		t.Fatalf("expected continue=true, got %+v", opts)
	}
}

func TestParseResolvedMediaManifestFallsBackToDirectHTTP(t *testing.T) {
	raw := []byte(`{
		"title": "Mixed Formats",
		"url": "https://cdn.example.com/playlist.m3u8",
		"protocol": "m3u8_native",
		"formats": [
			{"format_id": "hls-1", "url": "https://cdn.example.com/1.m3u8", "protocol": "m3u8_native", "vcodec": "h264", "acodec": "aac", "height": 1080},
			{"format_id": "18", "url": "https://cdn.example.com/p.mp4", "ext": "mp4", "protocol": "https", "vcodec": "h264", "acodec": "aac", "height": 360}
		]
	}`)
	res, err := parseResolvedMediaJSON(raw, core.MediaOptions{Preset: core.PresetBest}, core.Config{})
	if err != nil {
		t.Fatalf("expected fallback to direct https format, got %v", err)
	}
	if res.Video == nil || res.Video.FormatID != "18" {
		t.Fatalf("unexpected fallback stream: %+v", res.Video)
	}
}
