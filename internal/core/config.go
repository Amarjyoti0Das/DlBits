package core

import (
	"fmt"
	"net/url"
	"strings"
)

const MaxConcurrentDownloadsLimit = 32

type ConfigValidationError struct {
	Field   string
	Message string
	Err     error
}

func (e *ConfigValidationError) Error() string {
	return e.Message
}

func (e *ConfigValidationError) Unwrap() error {
	return e.Err
}

func configFieldErr(field, msg string) error {
	return &ConfigValidationError{Field: field, Message: msg}
}

func configFieldErrorf(field, format string, args ...any) error {
	err := fmt.Errorf(format, args...)
	return &ConfigValidationError{Field: field, Message: err.Error(), Err: err}
}

type Config struct {
	DownloadDir            string `json:"download_dir"`
	MaxConcurrentDownloads int    `json:"max_concurrent_downloads"`
	Aria2Split             int    `json:"aria2_split"`
	Aria2MaxConnPerServer  int    `json:"aria2_max_conn_per_server"`
	GlobalDownloadLimit    string `json:"global_download_limit"`
	GlobalUploadLimit      string `json:"global_upload_limit"`
	UserAgent              string `json:"user_agent"`
	ProxyURL               string `json:"proxy_url"`
	ExternalRPCURL         string `json:"external_rpc_url"`
	ExternalRPCSecret      string `json:"external_rpc_secret"`
	YtDlpUseAria2          bool   `json:"yt_dlp_use_aria2"`
	YtDlpAudioFormat       string `json:"yt_dlp_audio_format"`
	YtDlpSubtitles         bool   `json:"yt_dlp_subtitles"`
	YtDlpCookiesFile       string `json:"yt_dlp_cookies_file"`
	Theme                  string `json:"theme,omitempty"`
}

func DefaultConfig(downloadDir string) Config {
	return Config{
		DownloadDir:            downloadDir,
		MaxConcurrentDownloads: 3,
		Aria2Split:             DefaultAria2Connection,
		Aria2MaxConnPerServer:  DefaultAria2Connection,
		GlobalDownloadLimit:    "0",
		GlobalUploadLimit:      "0",
		YtDlpUseAria2:          true,
		YtDlpAudioFormat:       DefaultAudioFormat,
		Theme:                  ThemeAuto,
	}
}

var (
	validAudioFormats = toStringSet(AudioFormats)
)

func toStringSet(items []string) map[string]struct{} {
	out := make(map[string]struct{}, len(items))
	for _, item := range items {
		out[item] = struct{}{}
	}
	return out
}

func NormalizeAudioFormat(raw string) string {
	norm := strings.ToLower(strings.TrimSpace(raw))
	if _, ok := validAudioFormats[norm]; ok {
		return norm
	}
	return DefaultAudioFormat
}

func ValidateAudioFormat(raw string) error {
	norm := strings.ToLower(strings.TrimSpace(raw))
	if _, ok := validAudioFormats[norm]; !ok {
		return fmt.Errorf("invalid audio format %q (expected mp3, opus, or m4a)", raw)
	}
	return nil
}

var validProxySchemes = map[string]struct{}{
	"http":    {},
	"https":   {},
	"socks5":  {},
	"socks5h": {},
	"socks4":  {},
	"socks4a": {},
}

func ValidateConfig(cfg Config) error {
	if strings.TrimSpace(cfg.DownloadDir) == "" {
		return configFieldErr("download_dir", "download directory cannot be empty")
	}
	if cfg.MaxConcurrentDownloads < 1 || cfg.MaxConcurrentDownloads > MaxConcurrentDownloadsLimit {
		return configFieldErr("max_concurrent_downloads", "max concurrent downloads must be between 1 and 32")
	}
	if cfg.Aria2Split < 1 || cfg.Aria2Split > 64 {
		return configFieldErr("aria2_split", "aria2 split must be between 1 and 64")
	}
	if cfg.Aria2MaxConnPerServer < 1 || cfg.Aria2MaxConnPerServer > 16 {
		return configFieldErr("aria2_max_conn_per_server", "aria2 max connections per server must be between 1 and 16")
	}
	if err := ValidateRateLimit(cfg.GlobalDownloadLimit); err != nil {
		return configFieldErrorf("global_download_limit", "global download limit: %w", err)
	}
	if err := ValidateRateLimit(cfg.GlobalUploadLimit); err != nil {
		return configFieldErrorf("global_upload_limit", "global upload limit: %w", err)
	}

	if err := ValidateAudioFormat(cfg.YtDlpAudioFormat); err != nil {
		return configFieldErrorf("yt_dlp_audio_format", "invalid yt-dlp audio format: %w", err)
	}

	if themeName := strings.ToLower(strings.TrimSpace(cfg.Theme)); themeName != "" {
		if !isValidTheme(themeName) {
			return configFieldErrorf("theme", "invalid theme %q (expected %s)", cfg.Theme, strings.Join(ThemeNames(), ", "))
		}
	}

	if rawRPC := strings.TrimSpace(cfg.ExternalRPCURL); rawRPC != "" {
		if err := rejectControlChars("external_rpc_url", "external RPC URL", rawRPC); err != nil {
			return err
		}
		u, err := url.Parse(rawRPC)
		if err != nil {
			return configFieldErrorf("external_rpc_url", "invalid external RPC URL: %w", err)
		}
		scheme := strings.ToLower(u.Scheme)
		if scheme != "http" && scheme != "https" {
			return configFieldErr("external_rpc_url", "external RPC URL must use http or https scheme")
		}
		if u.Host == "" || u.Hostname() == "" {
			return configFieldErr("external_rpc_url", "external RPC URL must include a host")
		}
	}

	if err := rejectControlChars("download_dir", "download directory", cfg.DownloadDir); err != nil {
		return err
	}
	if err := rejectControlChars("user_agent", "user agent", cfg.UserAgent); err != nil {
		return err
	}
	if err := rejectControlChars("external_rpc_secret", "external RPC secret", cfg.ExternalRPCSecret); err != nil {
		return err
	}
	if err := rejectControlChars("yt_dlp_cookies_file", "yt-dlp cookies file", cfg.YtDlpCookiesFile); err != nil {
		return err
	}
	if err := rejectControlChars("proxy_url", "proxy URL", cfg.ProxyURL); err != nil {
		return err
	}

	if rawProxy := strings.TrimSpace(cfg.ProxyURL); rawProxy != "" {
		u, err := url.Parse(rawProxy)
		if err != nil {
			return configFieldErrorf("proxy_url", "invalid proxy URL: %w", err)
		}
		scheme := strings.ToLower(u.Scheme)
		if _, ok := validProxySchemes[scheme]; !ok {
			return configFieldErr("proxy_url", "proxy URL must use http, https, socks4, socks4a, socks5, or socks5h scheme")
		}
		if u.Host == "" || u.Hostname() == "" {
			return configFieldErr("proxy_url", "proxy URL must include scheme and host")
		}
	}

	return nil
}

func MediaOptionsFromConfig(cfg Config) MediaOptions {
	return MediaOptions{
		Preset:             PresetBest,
		AudioFormat:        NormalizeAudioFormat(cfg.YtDlpAudioFormat),
		Subtitles:          cfg.YtDlpSubtitles,
		UseAria2Downloader: cfg.YtDlpUseAria2,
		CookiesFile:        strings.TrimSpace(cfg.YtDlpCookiesFile),
	}
}

func rejectControlChars(field, label, value string) error {
	if hasControlRune(value) {
		return configFieldErrorf(field, "%s cannot contain control characters", label)
	}
	return nil
}
