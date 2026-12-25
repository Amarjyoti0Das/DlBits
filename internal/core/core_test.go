package core

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"
)

func TestDefaultConfigAndJSONTags(t *testing.T) {
	cfg := DefaultConfig("/downloads")
	if cfg.DownloadDir != "/downloads" {
		t.Fatalf("expected download dir /downloads, got %q", cfg.DownloadDir)
	}
	if cfg.MaxConcurrentDownloads != 3 {
		t.Fatalf("expected MaxConcurrentDownloads 3, got %d", cfg.MaxConcurrentDownloads)
	}
	if cfg.Aria2Split != 8 {
		t.Fatalf("expected Aria2Split 8, got %d", cfg.Aria2Split)
	}
	if cfg.Aria2MaxConnPerServer != 8 {
		t.Fatalf("expected Aria2MaxConnPerServer 8, got %d", cfg.Aria2MaxConnPerServer)
	}
	if cfg.GlobalDownloadLimit != "0" || cfg.GlobalUploadLimit != "0" {
		t.Fatalf("expected rate limits 0, got %q / %q", cfg.GlobalDownloadLimit, cfg.GlobalUploadLimit)
	}
	if !cfg.YtDlpUseAria2 {
		t.Fatalf("expected YtDlpUseAria2 true")
	}
	if cfg.YtDlpAudioFormat != "mp3" {
		t.Fatalf("expected YtDlpAudioFormat mp3, got %q", cfg.YtDlpAudioFormat)
	}
	if err := ValidateConfig(cfg); err != nil {
		t.Fatalf("default config should be valid: %v", err)
	}

	dl := Download{
		ID:           "dl-1",
		Source:       "https://example.com/file.iso",
		SourceKind:   SourceHTTP,
		Engine:       EngineAria2,
		Status:       StatusActive,
		ExternalOnly: true,
	}
	raw, err := json.Marshal(dl)
	if err != nil {
		t.Fatalf("marshal download failed: %v", err)
	}
	if strings.Contains(string(raw), "ExternalOnly") || strings.Contains(string(raw), "external_only") {
		t.Fatalf("ExternalOnly must be excluded from JSON: %s", string(raw))
	}
}

func TestClassifySource(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		override Engine
		kind     SourceKind
		engine   Engine
		wantErr  bool
	}{
		{name: "empty rejected", input: "   ", wantErr: true},
		{name: "control char rejected", input: "https://example.com/a\x00b", wantErr: true},
		{name: "del char rejected", input: "https://example.com/a\x7fb", wantErr: true},
		{name: "c1 control rune rejected", input: "https://example.com/a\u0085b", wantErr: true},
		{name: "newline char rejected", input: "https://example.com/a\nb", wantErr: true},
		{name: "invalid override rejected", input: "https://example.com/a.zip", override: Engine("bogus"), wantErr: true},
		{name: "magnet", input: "magnet:?xt=urn:btih:0123456789abcdef", kind: SourceMagnet, engine: EngineAria2},
		{name: "magnet uppercase", input: "MAGNET:?xt=urn:btih:0123456789abcdef", kind: SourceMagnet, engine: EngineAria2},
		{name: "magnet forced ytdlp rejected", input: "magnet:?xt=urn:btih:abc", override: EngineYtDlp, wantErr: true},
		{name: "magnet without query rejected", input: "magnet:foo", wantErr: true},
		{name: "torrent file", input: "/tmp/ubuntu.TORRENT", kind: SourceTorrentFile, engine: EngineAria2},
		{name: "torrent file forced ytdlp rejected", input: "/tmp/ubuntu.torrent", override: EngineYtDlp, wantErr: true},
		{name: "meta4 file", input: "/tmp/dist.meta4", kind: SourceMetalinkFile, engine: EngineAria2},
		{name: "metalink file", input: "/tmp/dist.METALINK", kind: SourceMetalinkFile, engine: EngineAria2},
		{name: "metalink forced ytdlp rejected", input: "/tmp/dist.metalink", override: EngineYtDlp, wantErr: true},
		{name: "direct iso url", input: "https://mirror.example.com/linux.iso", kind: SourceHTTP, engine: EngineAria2},
		{name: "direct tar.gz url", input: "https://mirror.example.com/app.tar.gz", kind: SourceHTTP, engine: EngineAria2},
		{name: "direct torrent url", input: "https://mirror.example.com/linux.torrent", kind: SourceHTTP, engine: EngineAria2},
		{name: "direct metalink url", input: "https://mirror.example.com/linux.meta4", kind: SourceHTTP, engine: EngineAria2},
		{name: "direct zip on media domain stays aria2", input: "https://www.youtube.com/files/tool.zip", kind: SourceHTTP, engine: EngineAria2},
		{name: "ftp url", input: "ftp://ftp.example.com/pub/archive.tar.xz", kind: SourceHTTP, engine: EngineAria2},
		{name: "ftp media domain stays aria2", input: "ftp://vimeo.com/12345", kind: SourceHTTP, engine: EngineAria2},
		{name: "ftp forced ytdlp rejected", input: "ftp://ftp.example.com/pub/video", override: EngineYtDlp, wantErr: true},
		{name: "youtube url", input: "https://www.youtube.com/watch?v=dQw4w9WgXcQ", kind: SourceMediaURL, engine: EngineYtDlp},
		{name: "youtu.be url", input: "https://youtu.be/dQw4w9WgXcQ", kind: SourceMediaURL, engine: EngineYtDlp},
		{name: "music youtube url", input: "https://music.youtube.com/watch?v=abc", kind: SourceMediaURL, engine: EngineYtDlp},
		{name: "vimeo subdomain", input: "https://player.vimeo.com/video/12345", kind: SourceMediaURL, engine: EngineYtDlp},
		{name: "reddit video", input: "https://v.redd.it/abcdef", kind: SourceMediaURL, engine: EngineYtDlp},
		{name: "lookalike domain not media", input: "https://notyoutube.com/watch?v=123", kind: SourceHTTP, engine: EngineAria2},
		{name: "generic http url", input: "https://example.com/download?id=42", kind: SourceHTTP, engine: EngineAria2},
		{name: "generic http forced ytdlp", input: "https://example.com/watch", override: EngineYtDlp, kind: SourceMediaURL, engine: EngineYtDlp},
		{name: "media url forced aria2", input: "https://www.youtube.com/watch?v=abc", override: EngineAria2, kind: SourceHTTP, engine: EngineAria2},
		{name: "http missing host rejected", input: "https://", wantErr: true},
		{name: "javascript scheme rejected", input: "javascript:alert(1)", wantErr: true},
		{name: "file scheme rejected", input: "file:///tmp/a.torrent", wantErr: true},
		{name: "data scheme rejected", input: "data:text/plain,hello", wantErr: true},
		{name: "plain text rejected", input: "not a url or torrent", wantErr: true},
		{name: "auto override works", input: "https://vimeo.com/123", override: EngineAuto, kind: SourceMediaURL, engine: EngineYtDlp},
		{name: "trimmed input works", input: "  https://twitch.tv/channel  ", kind: SourceMediaURL, engine: EngineYtDlp},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			kind, engine, err := ClassifySource(tc.input, tc.override)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q (override=%q), got kind=%q engine=%q", tc.input, tc.override, kind, engine)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.input, err)
			}
			if kind != tc.kind || engine != tc.engine {
				t.Fatalf("got (%q, %q), want (%q, %q)", kind, engine, tc.kind, tc.engine)
			}
		})
	}
}

func TestParseBatchLines(t *testing.T) {
	raw := strings.Join([]string{
		"",
		"   # comment line",
		"https://example.com/a.iso\r",
		"  https://example.com/b.iso  ",
		"#another comment",
		"https://example.com/a.iso",
		"   ",
		"magnet:?xt=urn:btih:123",
	}, "\n")

	got := ParseBatchLines(raw)
	want := []string{
		"https://example.com/a.iso",
		"https://example.com/b.iso",
		"magnet:?xt=urn:btih:123",
	}
	if len(got) != len(want) {
		t.Fatalf("got %d lines (%v), want %d (%v)", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("index %d: got %q, want %q", i, got[i], want[i])
		}
	}
}

func TestIsLoopbackURL(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"http://localhost/jsonrpc", true},
		{"http://localhost./jsonrpc", true},
		{"https://LOCALHOST/rpc", true},
		{"http://127.0.0.1/jsonrpc", true},
		{"http://127.255.0.42/jsonrpc", true},
		{"http://[::1]/jsonrpc", true},
		{"http://[0:0:0:0:0:0:0:1]/jsonrpc", true},
		{"http://[::ffff:127.0.0.1]/jsonrpc", true},
		{"http://127.256.0.1/jsonrpc", false},
		{"http://127.0.0/jsonrpc", false},
		{"http://0177.0.0.1/jsonrpc", false},
		{"http://localhost.evil.com/jsonrpc", false},
		{"http://192.168.1.10/jsonrpc", false},
		{"http://10.0.0.1/jsonrpc", false},
		{"not-a-url", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := IsLoopbackURL(tc.url); got != tc.want {
			t.Errorf("IsLoopbackURL(%q) = %v, want %v", tc.url, got, tc.want)
		}
	}
}

func TestParseAria2SizesAndETA(t *testing.T) {
	cases := []struct {
		in   string
		want int64
	}{
		{in: "1.5MiB", want: 1572864},
		{in: "0B", want: 0},
		{in: "2GiB", want: 2 << 30},
		{in: "10MB", want: 10000000},
		{in: "10Mb", want: 0},
		{in: "-1KiB", want: 0},
		{in: "999999999999999999999999TiB", want: math.MaxInt64},
		{in: "", want: 0},
	}
	for _, tc := range cases {
		if got := parseHumanBytes(tc.in); got != tc.want {
			t.Errorf("parseHumanBytes(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}

	etaCases := []struct {
		in   string
		want time.Duration
	}{
		{in: "1h2m3s", want: time.Hour + 2*time.Minute + 3*time.Second},
		{in: "2d", want: 48 * time.Hour},
		{in: "0s", want: 0},
		{in: "10x", want: 0},
		{in: "1m30", want: 0},
		{in: "999999999999999999999s", want: 9223372036 * time.Second},
	}
	for _, tc := range etaCases {
		if got := parseAria2ETA(tc.in); got != tc.want {
			t.Errorf("parseAria2ETA(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestParseYtDlpProgressLine(t *testing.T) {
	line := "DLBITS|downloading|524288|NA|1048576.4|262144.2|2.0|1|5|Song | Live \u2014 Mix \x1b[31mHD\x1b[0m"
	p, ok := ParseYtDlpProgressLine(line)
	if !ok {
		t.Fatalf("expected valid progress line")
	}
	if p.Status != "downloading" {
		t.Fatalf("status = %q, want downloading", p.Status)
	}
	if p.DownloadedBytes != 524288 {
		t.Fatalf("downloaded = %d, want 524288", p.DownloadedBytes)
	}
	if p.TotalBytes != 1048576 {
		t.Fatalf("total = %d, want 1048576", p.TotalBytes)
	}
	if p.Speed != 262144 {
		t.Fatalf("speed = %d, want 262144", p.Speed)
	}
	if p.ETA != 2*time.Second {
		t.Fatalf("eta = %v, want 2s", p.ETA)
	}
	if p.PlaylistIndex != 1 || p.PlaylistCount != 5 {
		t.Fatalf("playlist = %d/%d, want 1/5", p.PlaylistIndex, p.PlaylistCount)
	}
	if p.Title != "Song | Live - Mix HD" {
		t.Fatalf("title = %q, want %q", p.Title, "Song | Live - Mix HD")
	}
	if math.Abs(p.Progress-50.0) > 0.1 {
		t.Fatalf("progress = %f, want ~50.0", p.Progress)
	}

	overflow := "DLBITS|downloading|200|100|300|None|NA|NA|None|Clip"
	p2, ok := ParseYtDlpProgressLine(overflow)
	if !ok {
		t.Fatalf("expected valid progress line with total > 0")
	}
	if p2.TotalBytes != 100 {
		t.Fatalf("expected explicit total 100 to beat estimate 300, got %d", p2.TotalBytes)
	}
	if p2.Progress != 100 {
		t.Fatalf("expected progress clamped to 100, got %f", p2.Progress)
	}
	if p2.ETA != 0 || p2.Speed != 0 || p2.PlaylistIndex != 0 || p2.PlaylistCount != 0 {
		t.Fatalf("expected NA/None fields to parse as zero, got %+v", p2)
	}

	if _, ok := ParseYtDlpProgressLine("random log line"); ok {
		t.Fatalf("expected false for unrelated line")
	}
	if _, ok := ParseYtDlpProgressLine("DLBITS|downloading|1|2"); ok {
		t.Fatalf("expected false for short line")
	}

	aria1, ok := ParseYtDlpProgressLine("[#2fb0c5 16KiB/218KiB(7%) CN:1 DL:15KiB ETA:13s]")
	if !ok {
		t.Fatalf("expected valid aria2c progress line")
	}
	if aria1.Status != "downloading" {
		t.Fatalf("aria1 status = %q, want downloading", aria1.Status)
	}
	if aria1.DownloadedBytes != 16*1024 || aria1.TotalBytes != 218*1024 {
		t.Fatalf("aria1 bytes = %d/%d, want %d/%d", aria1.DownloadedBytes, aria1.TotalBytes, 16*1024, 218*1024)
	}
	if aria1.Speed != 15*1024 {
		t.Fatalf("aria1 speed = %d, want %d", aria1.Speed, 15*1024)
	}
	if aria1.ETA != 13*time.Second {
		t.Fatalf("aria1 eta = %v, want 13s", aria1.ETA)
	}
	wantAria1Pct := (float64(16*1024) / float64(218*1024)) * 100.0
	if math.Abs(aria1.Progress-wantAria1Pct) > 0.01 {
		t.Fatalf("aria1 progress = %f, want %f", aria1.Progress, wantAria1Pct)
	}

	aria2, ok := ParseYtDlpProgressLine("[#6f1e2c 240KiB/246KiB(97%) CN:1 DL:25KiB]")
	if !ok {
		t.Fatalf("expected valid aria2c progress line without ETA")
	}
	if aria2.DownloadedBytes != 240*1024 || aria2.TotalBytes != 246*1024 || aria2.Speed != 25*1024 || aria2.ETA != 0 {
		t.Fatalf("unexpected aria2 progress: %+v", aria2)
	}

	aria3, ok := ParseYtDlpProgressLine("[#abc123 1.5MiB/10MiB(15%) CN:8 DL:512KiB ETA:1m20s]")
	if !ok {
		t.Fatalf("expected valid aria2c MiB/duration progress line")
	}
	if aria3.DownloadedBytes != 1572864 || aria3.TotalBytes != 10*1024*1024 {
		t.Fatalf("aria3 bytes = %d/%d, want %d/%d", aria3.DownloadedBytes, aria3.TotalBytes, 1572864, 10*1024*1024)
	}
	if aria3.Speed != 512*1024 || aria3.ETA != 80*time.Second {
		t.Fatalf("aria3 speed/eta = %d/%v, want %d/1m20s", aria3.Speed, aria3.ETA, 512*1024)
	}
	if math.Abs(aria3.Progress-15.0) > 0.01 {
		t.Fatalf("aria3 progress = %f, want 15.0", aria3.Progress)
	}

	if _, ok := ParseYtDlpProgressLine("[download] Destination: video.mp4"); ok {
		t.Fatalf("expected false for download destination line")
	}
	if _, ok := ParseYtDlpProgressLine("[#abc123]"); ok {
		t.Fatalf("expected false for incomplete aria2c bracket line")
	}
}

func TestParseYtDlpFileLine(t *testing.T) {
	fp, ok := ParseYtDlpFileLine("DLBITS_FILE|  /downloads/video.mp4  \r")
	if !ok || fp != "/downloads/video.mp4" {
		t.Fatalf("got (%q, %v), want (/downloads/video.mp4, true)", fp, ok)
	}
	if _, ok := ParseYtDlpFileLine("DLBITS_FILE|   "); ok {
		t.Fatalf("expected false for empty filepath")
	}
	if _, ok := ParseYtDlpFileLine("OTHER|/downloads/video.mp4"); ok {
		t.Fatalf("expected false for wrong prefix")
	}
}

func TestParseYtDlpDestinationTitle(t *testing.T) {
	cases := []struct {
		line string
		want string
		ok   bool
	}{
		{"[download] Destination: /tmp/Me at the zoo [jNQXAC9IVRw].f395.mp4", "Me at the zoo", true},
		{"[download] Destination: /downloads/Clip [abc123].webm", "Clip", true},
		{"[download] Destination: /downloads/plain_file.mp4", "plain_file", true},
		{"[download] Destination:   ", "", false},
		{"[youtube] Extracting URL: https://www.youtube.com/watch?v=abc", "", false},
	}
	for _, tc := range cases {
		got, ok := ParseYtDlpDestinationTitle(tc.line)
		if ok != tc.ok || got != tc.want {
			t.Errorf("ParseYtDlpDestinationTitle(%q) = (%q, %v), want (%q, %v)", tc.line, got, ok, tc.want, tc.ok)
		}
	}
}

func TestParseYtDlpProbeJSON(t *testing.T) {
	payload := `{
		"title": "Demo \u2014 Video \u001b[32mOK\u001b[0m",
		"webpage_url": "https://www.youtube.com/watch?v=demo",
		"_type": "playlist",
		"entries": [{"id": "1"}, {"id": "2"}],
		"formats": [
			{"format_id": "sb0", "ext": "mhtml", "vcodec": "none", "acodec": "none"},
			{"format_id": "none0", "ext": "mp4", "vcodec": "none", "acodec": "none"},
			{"format_id": "140", "ext": "m4a", "vcodec": "none", "acodec": "mp4a", "tbr": 128, "resolution": "audio only"},
			{"format_id": "251", "ext": "webm", "vcodec": "none", "acodec": "opus", "tbr": 160, "resolution": "audio only"},
			{"format_id": "18", "ext": "mp4", "width": 640, "height": 360, "fps": 30, "tbr": 500, "vcodec": "avc1", "acodec": "mp4a"},
			{"format_id": "137", "ext": "mp4", "width": 1920, "height": 1080, "fps": 30, "tbr": 2000, "filesize_approx": 1048576, "vcodec": "avc1", "acodec": "none"},
			{"format_id": "248", "ext": "webm", "width": 1920, "height": 1080, "fps": 60, "tbr": 2000, "vcodec": "vp9", "acodec": "none"},
			{"format_id": "299", "ext": "mp4", "width": 1920, "height": 1080, "fps": 60, "tbr": 3500, "vcodec": "avc1", "acodec": "none", "format_note": "1080p60 \u4e2d\u6587"}
		]
	}`

	res, err := ParseYtDlpProbeJSON([]byte(payload))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Title != "Demo - Video OK" {
		t.Fatalf("title = %q, want %q", res.Title, "Demo - Video OK")
	}
	if !res.IsPlaylist || res.EntryCount != 2 {
		t.Fatalf("expected playlist with 2 entries, got isPlaylist=%v count=%d", res.IsPlaylist, res.EntryCount)
	}
	wantOrder := []string{"299", "248", "137", "18", "251", "140"}
	if len(res.Formats) != len(wantOrder) {
		t.Fatalf("got %d formats, want %d: %+v", len(res.Formats), len(wantOrder), res.Formats)
	}
	for i, id := range wantOrder {
		if res.Formats[i].FormatID != id {
			t.Fatalf("format[%d] = %q, want %q", i, res.Formats[i].FormatID, id)
		}
	}
	if res.Formats[0].FormatNote != "1080p60 中文" {
		t.Fatalf("format note = %q, want %q", res.Formats[0].FormatNote, "1080p60 中文")
	}
	if res.Formats[2].Filesize != 1048576 {
		t.Fatalf("expected filesize_approx fallback 1048576, got %d", res.Formats[2].Filesize)
	}
	if res.Formats[3].Resolution != "640x360" {
		t.Fatalf("expected synthesized resolution 640x360, got %q", res.Formats[3].Resolution)
	}
	if _, err := ParseYtDlpProbeJSON([]byte("{invalid")); err == nil {
		t.Fatalf("expected error on invalid json")
	}
}

func TestMapAria2Status(t *testing.T) {
	cases := []struct {
		raw    string
		errMsg string
		want   Status
	}{
		{"active", "", StatusActive},
		{"waiting", "", StatusQueued},
		{"paused", "", StatusPaused},
		{"complete", "", StatusCompleted},
		{"error", "network fail", StatusFailed},
		{"removed", "", StatusCanceled},
		{"ACTIVE", "", StatusActive},
		{"unknown", "boom", StatusFailed},
		{"unknown", "", StatusQueued},
	}
	for _, tc := range cases {
		if got := MapAria2Status(tc.raw, tc.errMsg); got != tc.want {
			t.Errorf("MapAria2Status(%q, %q) = %q, want %q", tc.raw, tc.errMsg, got, tc.want)
		}
	}
}

func TestValidateConfig(t *testing.T) {
	base := DefaultConfig("/downloads")
	if err := ValidateConfig(base); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	mutations := []struct {
		name   string
		mutate func(*Config)
	}{
		{"empty download dir", func(c *Config) { c.DownloadDir = "   " }},
		{"zero concurrent", func(c *Config) { c.MaxConcurrentDownloads = 0 }},
		{"too high concurrent", func(c *Config) { c.MaxConcurrentDownloads = 33 }},
		{"zero split", func(c *Config) { c.Aria2Split = 0 }},
		{"too high split", func(c *Config) { c.Aria2Split = 65 }},
		{"zero conn", func(c *Config) { c.Aria2MaxConnPerServer = 0 }},
		{"too high conn", func(c *Config) { c.Aria2MaxConnPerServer = 17 }},
		{"bad dl limit", func(c *Config) { c.GlobalDownloadLimit = "5B" }},
		{"bad ul limit", func(c *Config) { c.GlobalUploadLimit = "-1M" }},
		{"bad audio format", func(c *Config) { c.YtDlpAudioFormat = "flac" }},
		{"bad rpc scheme", func(c *Config) { c.ExternalRPCURL = "ftp://localhost/jsonrpc" }},
		{"rpc no host", func(c *Config) { c.ExternalRPCURL = "http:///jsonrpc" }},
		{"proxy no host", func(c *Config) { c.ProxyURL = "http://" }},
		{"proxy no scheme", func(c *Config) { c.ProxyURL = "127.0.0.1" }},
		{"proxy bad scheme", func(c *Config) { c.ProxyURL = "file://localhost/etc/passwd" }},
		{"user agent control char", func(c *Config) { c.UserAgent = "UA\r\nInjected: 1" }},
		{"user agent ascii bell", func(c *Config) { c.UserAgent = "UA\x07Bell" }},
		{"user agent c1 control", func(c *Config) { c.UserAgent = "UA\u009bCSI" }},
		{"cookies null byte", func(c *Config) { c.YtDlpCookiesFile = "/tmp/c\x00.txt" }},
	}

	for _, tc := range mutations {
		t.Run(tc.name, func(t *testing.T) {
			cfg := base
			tc.mutate(&cfg)
			if err := ValidateConfig(cfg); err == nil {
				t.Fatalf("expected validation error for %s", tc.name)
			}
		})
	}

	valid := base
	valid.ExternalRPCURL = "http://127.0.0.1/jsonrpc"
	valid.ProxyURL = "socks5://127.0.0.1:9050"
	valid.GlobalDownloadLimit = "10M"
	valid.GlobalUploadLimit = "512k"
	valid.YtDlpAudioFormat = "opus"
	if err := ValidateConfig(valid); err != nil {
		t.Fatalf("expected valid config with rpc/proxy/limits, got: %v", err)
	}
}

func TestValidateFormatID(t *testing.T) {
	valid := []string{"137", "bestvideo+bestaudio/best", "hls-1080_p.1", strings.Repeat("a", 64)}
	for _, id := range valid {
		if err := ValidateFormatID(id); err != nil {
			t.Errorf("expected valid format id %q, got error: %v", id, err)
		}
	}
	invalid := []string{"", "-137", "--exec", "137;rm", "137 140", strings.Repeat("a", 65), "fmt\u20141"}
	for _, id := range invalid {
		if err := ValidateFormatID(id); err == nil {
			t.Errorf("expected error for invalid format id %q", id)
		}
	}
}

func TestValidateRateLimit(t *testing.T) {
	valid := []string{"", "0", "1024", "512K", "512k", "10M", "2m", "1G", "100g"}
	for _, lim := range valid {
		if err := ValidateRateLimit(lim); err != nil {
			t.Errorf("expected valid rate limit %q, got error: %v", lim, err)
		}
	}
	invalid := []string{"0K", "00M", "-5M", "1.5M", "10B", "10KB", "M", "abc", "10 M", "99999999999999999999999M"}
	for _, lim := range invalid {
		if err := ValidateRateLimit(lim); err == nil {
			t.Errorf("expected error for invalid rate limit %q", lim)
		}
	}
}

func TestIsPathWithinDir(t *testing.T) {
	cases := []struct {
		base   string
		target string
		want   bool
	}{
		{"/downloads", "/downloads/file.iso", true},
		{"/downloads", "/downloads/sub/file.iso", true},
		{"/downloads", "/downloads/..hidden", true},
		{"/downloads", "/downloads", false},
		{"/downloads", "/downloads/.", false},
		{"/downloads", "/downloads/../etc/passwd", false},
		{"/downloads", "/downloads2/file.iso", false},
		{"/downloads", "/etc/passwd", false},
		{"", "/downloads/file.iso", false},
		{"/downloads", "", false},
		{"/downloads", "relative/file.iso", false},
	}
	for _, tc := range cases {
		if got := IsPathWithinDir(tc.base, tc.target); got != tc.want {
			t.Errorf("IsPathWithinDir(%q, %q) = %v, want %v", tc.base, tc.target, got, tc.want)
		}
	}
}

func TestSanitizeText(t *testing.T) {
	inputs := []struct {
		name string
		in   string
		want string
	}{
		{name: "plain ascii", in: "Hello, World! 123", want: "Hello, World! 123"},
		{name: "em and en dash", in: "A\u2014B\u2013C", want: "A-B-C"},
		{name: "emoji and cjk", in: "Go \U0001f680 \u4e2d\u6587!", want: "Go \U0001f680 \u4e2d\u6587!"},
		{name: "ansi csi color", in: "\x1b[1;31mError\x1b[0m text", want: "Error text"},
		{name: "ansi osc bel", in: "\x1b]0;Window Title\x07Done", want: "Done"},
		{name: "ansi osc st", in: "\x1b]8;;https://example.com\x1b\\Click\x1b]8;;\x1b\\", want: "Click"},
		{name: "truncated ansi csi", in: "prefix\x1b[31", want: "prefix"},
		{name: "truncated ansi osc", in: "prefix\x1b]0;unterminated", want: "prefix"},
		{name: "two byte esc sequence", in: "a\x1bcB\x1b7c", want: "aBc"},
		{name: "controls normalized", in: "line1\r\nline2\tend\x00\x7f", want: "line1 line2 end"},
		{name: "lone cr becomes space", in: "a\rb", want: "a b"},
		{name: "invalid utf8 dropped", in: "ok\xff\xfe!", want: "ok!"},
	}

	for _, tc := range inputs {
		t.Run(tc.name, func(t *testing.T) {
			got := SanitizeText(tc.in)
			if got != tc.want {
				t.Fatalf("SanitizeText(%q) = %q, want %q", tc.in, got, tc.want)
			}
			for _, r := range got {
				if r < 0x20 || r == 0x7F || (r >= 0x80 && r <= 0x9F) {
					t.Fatalf("control rune U+%04X in %q", r, got)
				}
			}
		})
	}
}

func TestClampProgress(t *testing.T) {
	cases := []struct {
		in   float64
		want float64
	}{
		{math.NaN(), 0},
		{-10, 0},
		{0, 0},
		{42.5, 42.5},
		{100, 100},
		{120, 100},
	}
	for _, tc := range cases {
		if got := ClampProgress(tc.in); got != tc.want {
			t.Errorf("ClampProgress(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestFormatBytesSpeedETAProgressBadge(t *testing.T) {
	if got := FormatBytes(-10); got != "0 B" {
		t.Fatalf("FormatBytes(-10) = %q", got)
	}
	if got := FormatBytes(0); got != "0 B" {
		t.Fatalf("FormatBytes(0) = %q", got)
	}
	if got := FormatBytes(512); got != "512 B" {
		t.Fatalf("FormatBytes(512) = %q", got)
	}
	if got := FormatBytes(1536); got != "1.5 KiB" {
		t.Fatalf("FormatBytes(1536) = %q", got)
	}
	if got := FormatBytes(1024 * 1024 * 1024); got != "1.0 GiB" {
		t.Fatalf("FormatBytes(1GiB) = %q", got)
	}
	if got := FormatSpeed(1536); got != "1.5 KiB/s" {
		t.Fatalf("FormatSpeed(1536) = %q", got)
	}

	if got := FormatETA(0); got != "--" {
		t.Fatalf("FormatETA(0) = %q", got)
	}
	if got := FormatETA(-time.Second); got != "--" {
		t.Fatalf("FormatETA(-1s) = %q", got)
	}
	if got := FormatETA(45 * time.Second); got != "45s" {
		t.Fatalf("FormatETA(45s) = %q", got)
	}
	if got := FormatETA(12*time.Minute + 5*time.Second); got != "12m05s" {
		t.Fatalf("FormatETA(12m5s) = %q", got)
	}
	if got := FormatETA(time.Hour + 5*time.Minute + 30*time.Second); got != "1h05m" {
		t.Fatalf("FormatETA(1h5m30s) = %q", got)
	}

	badges := map[Status]string{
		StatusActive:    "● DL",
		StatusQueued:    "○ WAIT",
		StatusPaused:    "⏸ PAUSE",
		StatusCompleted: "✓ DONE",
		StatusFailed:    "✗ ERR",
		StatusProbing:   "◌ PROBE",
		StatusCanceled:  "⊘ STOP",
	}
	for status, want := range badges {
		if got := FormatStatusBadge(status); got != want {
			t.Errorf("FormatStatusBadge(%q) = %q, want %q", status, got, want)
		}
	}
}

func TestClassifyBareExtensionsAndProbeWebpageSanitize(t *testing.T) {
	if _, _, err := ClassifySource(".torrent", EngineAuto); err == nil {
		t.Fatalf("expected bare .torrent to be rejected")
	}
	if _, _, err := ClassifySource("/tmp/.meta4", EngineAuto); err == nil {
		t.Fatalf("expected bare .meta4 to be rejected")
	}
	res, err := ParseYtDlpProbeJSON([]byte(`{"title":"ok","webpage_url":"https://example.com\r\n\u001b[31mbad"}`))
	if err != nil {
		t.Fatalf("unexpected probe error: %v", err)
	}
	if strings.ContainsAny(res.WebpageURL, "\r\n\x1b") {
		t.Fatalf("expected sanitized WebpageURL, got %q", res.WebpageURL)
	}
}

func TestThemeNormalizeAndValidateConfig(t *testing.T) {
	names := ThemeNames()
	want := []string{"auto", "tokyo", "catppuccin", "nord", "gruvbox", "dracula", "rosepine", "kanagawa", "everforest", "solarized", "onedark", "mono"}
	if len(names) != len(want) {
		t.Fatalf("got %d themes (%v), want %d", len(names), names, len(want))
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("theme[%d] = %q, want %q", i, names[i], want[i])
		}
	}
	if got := NormalizeTheme("  NORD  "); got != "nord" {
		t.Fatalf("NormalizeTheme(NORD) = %q, want nord", got)
	}
	if got := NormalizeTheme(""); got != "auto" {
		t.Fatalf("NormalizeTheme(empty) = %q, want auto", got)
	}
	if got := NormalizeTheme("unknown"); got != "auto" {
		t.Fatalf("NormalizeTheme(unknown) = %q, want auto", got)
	}

	cfg := DefaultConfig("/downloads")
	if cfg.Theme != "auto" {
		t.Fatalf("default theme = %q, want auto", cfg.Theme)
	}
	cfg.Theme = ""
	if err := ValidateConfig(cfg); err != nil {
		t.Fatalf("empty theme should be valid for backwards compatibility: %v", err)
	}
	for _, name := range want {
		cfg.Theme = name
		if err := ValidateConfig(cfg); err != nil {
			t.Fatalf("theme %q should be valid: %v", name, err)
		}
		if name != "auto" {
			pal := ThemeFor(name)
			if pal.Surface.Light == "" || pal.Surface.Dark == "" || pal.SurfaceHigh.Light == "" || pal.SurfaceHigh.Dark == "" {
				t.Fatalf("theme %q missing surface/surface_high tokens", name)
			}
		}
	}
	cfg.Theme = "invalid-theme"
	if err := ValidateConfig(cfg); err == nil {
		t.Fatalf("expected invalid theme to fail validation")
	}
	cfg.Theme = "tokyo"
	if err := ValidateConfig(cfg); err != nil {
		t.Fatalf("theme %q should be valid: %v", cfg.Theme, err)
	}
}

func TestSanitizeFileNameAndSplitOutputName(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"My Video [abc].mp4", "My Video [abc].mp4"},
		{"../../etc/passwd", "etc_passwd"},
		{"a/b\\c:d%e*(f)?\"<g>|h", "a_b_c_d_e_(f)_g_h"},
		{"  ...hidden...  ", "hidden"},
		{"%(title)s.%(ext)s", "(title)s._(ext)s"},
		{"\x1b[31mRed\x1b[0m", "Red"},
	}
	for _, tc := range cases {
		if got := SanitizeFileName(tc.in); got != tc.want {
			t.Errorf("SanitizeFileName(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if got := SanitizeFileName(strings.Repeat("x", 200)); len([]rune(got)) != maxOutputNameRunes {
		t.Errorf("expected truncation to %d runes, got %d", maxOutputNameRunes, len([]rune(got)))
	}
	if base, ext := SplitOutputName("My Video.MP4"); base != "My Video" || ext != "mp4" {
		t.Errorf("SplitOutputName = (%q, %q), want (%q, %q)", base, ext, "My Video", "mp4")
	}
	if base, ext := SplitOutputName("Episode 1.5"); base != "Episode 1.5" || ext != "" {
		t.Errorf("SplitOutputName = (%q, %q), want unchanged", base, ext)
	}
}

func TestFileNameFromURLAndProbe(t *testing.T) {
	cases := []struct {
		url  string
		want string
	}{
		{"https://example.com/media/flower%20clip.mp4?token=1", "flower clip.mp4"},
		{"https://www.youtube.com/watch?v=jNQXAC9IVRw", ""},
		{"magnet:?xt=urn:btih:abc", ""},
		{"", ""},
	}
	for _, tc := range cases {
		if got := FileNameFromURL(tc.url); got != tc.want {
			t.Errorf("FileNameFromURL(%q) = %q, want %q", tc.url, got, tc.want)
		}
	}
	res, err := ParseYtDlpProbeJSON([]byte(`{"title":"Me at the zoo","ext":"webm","formats":[{"format_id":"18","ext":"mp4"}]}`))
	if err != nil {
		t.Fatalf("unexpected probe error: %v", err)
	}
	if res.Ext != "webm" {
		t.Fatalf("expected probe ext webm, got %q", res.Ext)
	}
	if got := FileNameFromProbe(res); got != "Me at the zoo.webm" {
		t.Fatalf("FileNameFromProbe = %q, want %q", got, "Me at the zoo.webm")
	}
	if got := FileNameFromProbe(ProbeResult{Title: "Clip [abc].mp4", Ext: "mp4"}); got != "Clip [abc].mp4" {
		t.Fatalf("expected existing extension preserved, got %q", got)
	}
	if got := FileNameFromProbe(ProbeResult{}); got != "" {
		t.Fatalf("expected empty probe name, got %q", got)
	}
}

func TestThemesAndSharedHelpers(t *testing.T) {
	reg := Themes()
	if len(reg.Order) < 2 || reg.Order[0] != "auto" {
		t.Fatalf("unexpected theme order: %v", reg.Order)
	}
	for _, name := range reg.Order {
		if _, ok := reg.Palettes[name]; !ok {
			t.Fatalf("missing palette for theme %q", name)
		}
	}
	if NormalizeTheme("  TOKYO ") != "tokyo" {
		t.Fatalf("expected normalized theme tokyo")
	}
	if NormalizeTheme("unknown") != "auto" {
		t.Fatalf("expected fallback theme auto")
	}
	if ShortID("aria2:0123456789abcdef") != "0123456789" {
		t.Fatalf("unexpected short ID: %q", ShortID("aria2:0123456789abcdef"))
	}
	if ShortID("short") != "short" {
		t.Fatalf("expected short ID unchanged")
	}
	if !IsLoopbackHost("localhost") || !IsLoopbackHost("127.0.0.1") || !IsLoopbackHost("::1") || IsLoopbackHost("example.com") {
		t.Fatalf("unexpected IsLoopbackHost results")
	}
}

func TestParseYtDlpMergeStatus(t *testing.T) {
	merging, pct, matched := ParseYtDlpMergeStatus("Merging audio and video... 42%")
	if !matched || !merging || pct == nil || *pct != 42 {
		t.Fatalf("got (%v, %v, %v), want (true, 42, true)", merging, pct, matched)
	}
	merging, pct, matched = ParseYtDlpMergeStatus("[Merger] Merging formats into \"out.mp4\"")
	if !matched || !merging || pct != nil {
		t.Fatalf("expected indeterminate merge start, got (%v, %v, %v)", merging, pct, matched)
	}
	merging, _, matched = ParseYtDlpMergeStatus("Merge complete.")
	if !matched || merging {
		t.Fatalf("expected merge complete reset, got (%v, %v)", merging, matched)
	}
	if _, _, matched = ParseYtDlpMergeStatus("random line"); matched {
		t.Fatalf("expected non-merge line not to match")
	}
}

func TestClassifyInput(t *testing.T) {
	single := ClassifyInput("https://example.com/file.zip", EngineAuto)
	if !single.Valid || single.IsBatch || single.Engine != EngineAria2 || single.SuggestedName != "file.zip" {
		t.Fatalf("unexpected single classify result: %+v", single)
	}
	batch := ClassifyInput("https://example.com/a.zip\nhttps://example.com/b.zip", EngineAuto)
	if !batch.Valid || !batch.IsBatch || len(batch.Items) != 2 {
		t.Fatalf("unexpected batch classify result: %+v", batch)
	}
	if ClassifyInput("   \n  ", EngineAuto).Valid {
		t.Fatalf("expected empty input invalid")
	}
}
