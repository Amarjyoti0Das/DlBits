package core

import (
	"fmt"
	"net/url"
	"strings"
)

const (
	ConfigSchemaVersion = 1

	ConfigFieldDownloadDir            = "download_dir"
	ConfigFieldMaxConcurrentDownloads = "max_concurrent_downloads"
	ConfigFieldAria2Split             = "aria2_split"
	ConfigFieldAria2MaxConnPerServer  = "aria2_max_conn_per_server"
	ConfigFieldGlobalDownloadLimit    = "global_download_limit"
	ConfigFieldGlobalUploadLimit      = "global_upload_limit"
	ConfigFieldUserAgent              = "user_agent"
	ConfigFieldProxyURL               = "proxy_url"
	ConfigFieldExternalRPCURL         = "external_rpc_url"
	ConfigFieldExternalRPCSecret      = "external_rpc_secret"
	ConfigFieldYtDlpUseAria2          = "yt_dlp_use_aria2"
	ConfigFieldYtDlpAudioFormat       = "yt_dlp_audio_format"
	ConfigFieldYtDlpVideoFormat       = "yt_dlp_video_format"
	ConfigFieldYtDlpSubtitles         = "yt_dlp_subtitles"
	ConfigFieldYtDlpCookiesFile       = "yt_dlp_cookies_file"
	ConfigFieldTheme                  = "theme"
)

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
	SchemaVersion          int    `json:"schema_version,omitempty"`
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
	YtDlpVideoFormat       string `json:"yt_dlp_video_format,omitempty"`
	YtDlpSubtitles         bool   `json:"yt_dlp_subtitles"`
	YtDlpCookiesFile       string `json:"yt_dlp_cookies_file"`
	Theme                  string `json:"theme,omitempty"`
}

func DefaultConfig(downloadDir string) Config {
	return Config{
		SchemaVersion:          ConfigSchemaVersion,
		DownloadDir:            downloadDir,
		MaxConcurrentDownloads: DefaultMaxConcurrentDownload,
		Aria2Split:             DefaultAria2Connection,
		Aria2MaxConnPerServer:  DefaultAria2Connection,
		GlobalDownloadLimit:    "0",
		GlobalUploadLimit:      "0",
		YtDlpUseAria2:          true,
		YtDlpAudioFormat:       DefaultAudioFormat,
		YtDlpVideoFormat:       DefaultVideoFormat,
		Theme:                  ThemeAuto,
	}
}

var (
	validAudioFormats = toStringSet(AudioFormats)
	validVideoFormats = toStringSet(VideoFormats)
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

func NormalizeVideoFormat(raw string) string {
	norm := strings.ToLower(strings.TrimSpace(raw))
	if _, ok := validVideoFormats[norm]; ok {
		return norm
	}
	return DefaultVideoFormat
}

func ValidateVideoFormat(raw string) error {
	norm := strings.ToLower(strings.TrimSpace(raw))
	if _, ok := validVideoFormats[norm]; !ok {
		return fmt.Errorf("invalid video format %q (expected mp4, mkv, or webm)", raw)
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

func ParseProxyURL(raw string) (*url.URL, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return nil, fmt.Errorf("invalid proxy URL: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	if _, ok := validProxySchemes[scheme]; !ok {
		return nil, fmt.Errorf("proxy URL must use http, https, socks4, socks4a, socks5, or socks5h scheme")
	}
	if u.Host == "" || u.Hostname() == "" {
		return nil, fmt.Errorf("proxy URL must include scheme and host")
	}
	return u, nil
}

func ValidateHTTPURL(raw, label string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return fmt.Errorf("%s cannot be empty", label)
	}
	if HasControlRune(trimmed) {
		return fmt.Errorf("%s cannot contain control characters", label)
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return fmt.Errorf("invalid %s: %w", label, err)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("%s must use http or https scheme", label)
	}
	if u.Host == "" || u.Hostname() == "" {
		return fmt.Errorf("%s must include a host", label)
	}
	return nil
}

func ValidateConfig(cfg Config) error {
	if strings.TrimSpace(cfg.DownloadDir) == "" {
		return configFieldErr(ConfigFieldDownloadDir, "download directory cannot be empty")
	}
	if cfg.MaxConcurrentDownloads < 1 || cfg.MaxConcurrentDownloads > MaxConcurrentDownloadsLimit {
		return configFieldErrorf(ConfigFieldMaxConcurrentDownloads, "max concurrent downloads must be between 1 and %d", MaxConcurrentDownloadsLimit)
	}
	if cfg.Aria2Split < 1 || cfg.Aria2Split > MaxAria2SplitLimit {
		return configFieldErrorf(ConfigFieldAria2Split, "aria2 split must be between 1 and %d", MaxAria2SplitLimit)
	}
	if cfg.Aria2MaxConnPerServer < 1 || cfg.Aria2MaxConnPerServer > MaxAria2ConnPerServerLimit {
		return configFieldErrorf(ConfigFieldAria2MaxConnPerServer, "aria2 max connections per server must be between 1 and %d", MaxAria2ConnPerServerLimit)
	}
	if err := ValidateRateLimit(cfg.GlobalDownloadLimit); err != nil {
		return configFieldErrorf(ConfigFieldGlobalDownloadLimit, "global download limit: %w", err)
	}
	if err := ValidateRateLimit(cfg.GlobalUploadLimit); err != nil {
		return configFieldErrorf(ConfigFieldGlobalUploadLimit, "global upload limit: %w", err)
	}

	if err := ValidateAudioFormat(cfg.YtDlpAudioFormat); err != nil {
		return configFieldErrorf(ConfigFieldYtDlpAudioFormat, "invalid yt-dlp audio format: %w", err)
	}
	if strings.TrimSpace(cfg.YtDlpVideoFormat) != "" {
		if err := ValidateVideoFormat(cfg.YtDlpVideoFormat); err != nil {
			return configFieldErrorf(ConfigFieldYtDlpVideoFormat, "invalid yt-dlp video format: %w", err)
		}
	}

	if themeName := strings.ToLower(strings.TrimSpace(cfg.Theme)); themeName != "" {
		if !isValidTheme(themeName) {
			return configFieldErrorf(ConfigFieldTheme, "invalid theme %q (expected %s)", cfg.Theme, strings.Join(ThemeNames(), ", "))
		}
	}

	if rawRPC := strings.TrimSpace(cfg.ExternalRPCURL); rawRPC != "" {
		if err := ValidateHTTPURL(rawRPC, "external RPC URL"); err != nil {
			return configFieldErr(ConfigFieldExternalRPCURL, err.Error())
		}
	}

	if err := rejectControlChars(ConfigFieldDownloadDir, "download directory", cfg.DownloadDir); err != nil {
		return err
	}
	if err := rejectControlChars(ConfigFieldUserAgent, "user agent", cfg.UserAgent); err != nil {
		return err
	}
	if err := rejectControlChars(ConfigFieldExternalRPCSecret, "external RPC secret", cfg.ExternalRPCSecret); err != nil {
		return err
	}
	if err := rejectControlChars(ConfigFieldYtDlpCookiesFile, "yt-dlp cookies file", cfg.YtDlpCookiesFile); err != nil {
		return err
	}
	if err := rejectControlChars(ConfigFieldProxyURL, "proxy URL", cfg.ProxyURL); err != nil {
		return err
	}

	if rawProxy := strings.TrimSpace(cfg.ProxyURL); rawProxy != "" {
		if _, err := ParseProxyURL(rawProxy); err != nil {
			return configFieldErr(ConfigFieldProxyURL, err.Error())
		}
	}

	return nil
}

func MediaOptionsFromConfig(cfg Config) MediaOptions {
	return MediaOptions{
		Preset:             PresetBest,
		AudioFormat:        NormalizeAudioFormat(cfg.YtDlpAudioFormat),
		VideoFormat:        NormalizeVideoFormat(cfg.YtDlpVideoFormat),
		Subtitles:          cfg.YtDlpSubtitles,
		UseAria2Downloader: cfg.YtDlpUseAria2,
		CookiesFile:        strings.TrimSpace(cfg.YtDlpCookiesFile),
	}
}

func rejectControlChars(field, label, value string) error {
	if HasControlRune(value) {
		return configFieldErrorf(field, "%s cannot contain control characters", label)
	}
	return nil
}
