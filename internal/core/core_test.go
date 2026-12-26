package core

import (
	"strings"
	"testing"
	"time"
)

func TestClassifyInput(t *testing.T) {
	t.Run("http direct file", func(t *testing.T) {
		c := ClassifyInput("https://example.com/archive.tar.gz", EngineAuto)
		if !c.Valid || c.SourceKind != SourceHTTP || c.Engine != EngineAria2 || c.SuggestedName != "archive.tar.gz" {
			t.Fatalf("unexpected classification: %+v", c)
		}
	})

	t.Run("remote torrent url classified as torrent", func(t *testing.T) {
		c := ClassifyInput("https://example.com/ubuntu.torrent", EngineAuto)
		if !c.Valid || c.SourceKind != SourceTorrentFile || c.Engine != EngineAria2 {
			t.Fatalf("unexpected classification: %+v", c)
		}
	})

	t.Run("remote torrent rejects builtin and ytdlp", func(t *testing.T) {
		for _, eng := range []Engine{EngineBuiltin, EngineYtDlp} {
			c := ClassifyInput("https://example.com/ubuntu.torrent", eng)
			if c.Valid {
				t.Fatalf("expected %s to reject remote torrent", eng)
			}
		}
	})

	t.Run("ftp skips media host check", func(t *testing.T) {
		c := ClassifyInput("ftp://youtube.com/file.bin", EngineAuto)
		if !c.Valid || c.SourceKind != SourceHTTP || c.Engine != EngineAria2 {
			t.Fatalf("unexpected classification: %+v", c)
		}
	})

	t.Run("media host routes to ytdlp", func(t *testing.T) {
		c := ClassifyInput("https://www.youtube.com/watch?v=abc123", EngineAuto)
		if !c.Valid || c.SourceKind != SourceMediaURL || c.Engine != EngineYtDlp {
			t.Fatalf("unexpected classification: %+v", c)
		}
	})

	t.Run("explicit builtin override", func(t *testing.T) {
		c := ClassifyInput("https://example.com/file.bin", EngineBuiltin)
		if !c.Valid || c.Engine != EngineBuiltin {
			t.Fatalf("unexpected classification: %+v", c)
		}
	})

	t.Run("magnet link", func(t *testing.T) {
		c := ClassifyInput("magnet:?xt=urn:btih:0123456789abcdef&dn=Linux+ISO", EngineAuto)
		if !c.Valid || c.SourceKind != SourceMagnet || c.Engine != EngineAria2 || c.SuggestedName != "Linux ISO" {
			t.Fatalf("unexpected classification: %+v", c)
		}
	})

	t.Run("batch txt file", func(t *testing.T) {
		c := ClassifyInput("/home/user/urls.txt", EngineAuto)
		if !c.Valid || !c.IsBatch || !c.IsBatchFile || c.SourceKind != SourceBatchFile {
			t.Fatalf("unexpected classification: %+v", c)
		}
	})

	t.Run("multi-line batch strips comments and deduplicates", func(t *testing.T) {
		raw := "# comment\nhttps://example.com/a.zip\n\nhttps://example.com/a.zip\nhttps://example.com/b.zip\n"
		c := ClassifyInput(raw, EngineAuto)
		if !c.Valid || !c.IsBatch || len(c.Items) != 2 {
			t.Fatalf("unexpected classification: %+v", c)
		}
	})

	t.Run("multi-line batch rejects invalid entry", func(t *testing.T) {
		raw := "https://example.com/a.zip\njavascript:alert(1)\n"
		c := ClassifyInput(raw, EngineAuto)
		if c.Valid || !c.IsBatch {
			t.Fatalf("expected invalid batch, got %+v", c)
		}
	})
}

func TestConfigNormalizeValidatePatch(t *testing.T) {
	cfg := DefaultConfig("/tmp/dl")
	if err := ValidateConfig(cfg); err != nil {
		t.Fatalf("default config should be valid: %v", err)
	}

	dir := "/data/downloads"
	maxC := 6
	limit := "5M"
	theme := "CATPPUCCIN"
	secret := "s3cr3t"
	useAria2 := false
	patched := ApplyConfigPatch(cfg, ConfigPatch{
		DownloadDir:            &dir,
		MaxConcurrentDownloads: &maxC,
		GlobalDownloadLimit:    &limit,
		Theme:                  &theme,
		ExternalRPCSecret:      &secret,
		YtDlpUseAria2:          &useAria2,
	})
	patched = NormalizeConfig(patched, "/fallback")
	if err := ValidateConfig(patched); err != nil {
		t.Fatalf("patched config should be valid: %v", err)
	}
	if patched.General.DownloadDir != dir || patched.General.MaxConcurrentDownloads != 6 || patched.General.Theme != "catppuccin" || patched.YtDlp.UseAria2 {
		t.Fatalf("unexpected patched config: %+v", patched)
	}

	masked, hasSecret := patched.MaskSecrets()
	if !hasSecret || masked.Aria2.ExternalRPCSecret != "" {
		t.Fatalf("secret masking failed: hasSecret=%v secret=%q", hasSecret, masked.Aria2.ExternalRPCSecret)
	}

	cleared := ApplyConfigPatch(patched, ConfigPatch{ClearExternalRPCSecret: true})
	if cleared.Aria2.ExternalRPCSecret != "" {
		t.Fatalf("expected secret cleared, got %q", cleared.Aria2.ExternalRPCSecret)
	}

	bad := cfg
	bad.General.ProxyURL = "ftp://bad-proxy:21"
	if err := ValidateConfig(bad); err == nil {
		t.Fatal("expected invalid proxy scheme error")
	}

	bad = cfg
	bad.General.MaxConcurrentDownloads = 99
	if err := ValidateConfig(bad); err == nil {
		t.Fatal("expected invalid concurrency error")
	}
}

func TestParseRateLimitBytes(t *testing.T) {
	cases := map[string]int64{
		"":    0,
		"0":   0,
		"512": 512,
		"2K":  2048,
		"5m":  5 * 1024 * 1024,
		"1G":  1024 * 1024 * 1024,
	}
	for input, want := range cases {
		got, err := ParseRateLimitBytes(input)
		if err != nil || got != want {
			t.Fatalf("ParseRateLimitBytes(%q) = (%d, %v), want (%d, nil)", input, got, err, want)
		}
	}
	for _, bad := range []string{"-1", "abc", "0K", "M"} {
		if _, err := ParseRateLimitBytes(bad); err == nil {
			t.Fatalf("expected error for rate limit %q", bad)
		}
	}
}

func TestFormatAndSanitize(t *testing.T) {
	if got := SanitizeText("hello\x1b[31m world\x1b[0m\t!"); got != "hello world !" {
		t.Fatalf("unexpected sanitized text: %q", got)
	}
	if got := FormatBytes(1536); got != "1.5 KiB" {
		t.Fatalf("unexpected bytes: %q", got)
	}
	if got := FormatETA(0); got != "--" {
		t.Fatalf("unexpected zero eta: %q", got)
	}
	if got := FormatETA(3665); got != "1h01m" {
		t.Fatalf("unexpected eta: %q", got)
	}
	if got := ShortID("01ARZ3NDEKTSV4RRFFQ69G5FAV"); got != "01ARZ3NDEK" {
		t.Fatalf("unexpected short id: %q", got)
	}
	if !IsLoopbackHost("127.0.0.1") || !IsLoopbackHost("localhost") || !IsLoopbackHost("::1") || IsLoopbackHost("192.168.1.5") {
		t.Fatal("unexpected loopback host detection")
	}
}

func TestYtDlpParsing(t *testing.T) {
	p, ok := ParseYtDlpProgressLine("DLBITS|downloading|1024|2048|NA|512|2.0|1|3|Sample Video")
	if !ok || p.DownloadedBytes != 1024 || p.TotalBytes != 2048 || p.Speed != 512 || p.ETASeconds != 2 || p.PlaylistIndex != 1 || p.PlaylistCount != 3 {
		t.Fatalf("unexpected progress parse: ok=%v %+v", ok, p)
	}
	fp, ok := ParseYtDlpFileLine("DLBITS_FILE|/tmp/video.mp4")
	if !ok || fp != "/tmp/video.mp4" {
		t.Fatalf("unexpected file parse: ok=%v %q", ok, fp)
	}
	merging, ok := ParseYtDlpPostProcessLine("DLBITS_PP|start")
	if !ok || !merging {
		t.Fatalf("expected merging start, got ok=%v merging=%v", ok, merging)
	}
	merging, ok = ParseYtDlpPostProcessLine("DLBITS_PP|done")
	if !ok || merging {
		t.Fatalf("expected merging done, got ok=%v merging=%v", ok, merging)
	}
	probe, err := ParseYtDlpProbeJSON([]byte(`{"title":"Demo","ext":"mp4","formats":[{"format_id":"18","ext":"mp4","height":360,"vcodec":"avc1","acodec":"mp4a"},{"format_id":"140","ext":"m4a","vcodec":"none","acodec":"mp4a","tbr":128}]}`))
	if err != nil || len(probe.Formats) != 2 || probe.Formats[0].FormatID != "18" {
		t.Fatalf("unexpected probe parse: err=%v %+v", err, probe)
	}
}

func TestThemesAndOutdated(t *testing.T) {
	reg := Themes()
	if len(reg.Order) == 0 {
		t.Fatal("expected embedded themes")
	}
	if _, ok := reg.Palettes[ThemeAuto]; !ok {
		t.Fatal("missing auto theme palette")
	}
	if NormalizeTheme("nonexistent") != ThemeAuto {
		t.Fatal("expected fallback to auto theme")
	}
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	if !IsYtDlpOutdated("2026.01.01", now, 45) {
		t.Fatal("expected old yt-dlp version to be outdated")
	}
	if IsYtDlpOutdated("2026.05.20", now, 45) {
		t.Fatal("expected recent yt-dlp version to be fresh")
	}
	if !strings.HasSuffix(SanitizeFileName("CON.txt"), ".txt") {
		t.Fatal("expected sanitized reserved name")
	}
}
