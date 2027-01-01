package core

import (
	"encoding/json"
	"strings"
	"testing"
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
