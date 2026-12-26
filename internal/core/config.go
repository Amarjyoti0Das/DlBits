package core

import (
	"fmt"
	"net/url"
	"strings"
)

const MaxConcurrentDownloadsLimit = 32

// ConfigValidationError identifies the configuration field that failed validation.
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

// GeneralConfig stores global downloader paths, concurrency, limits, and UI defaults.
type GeneralConfig struct {
	DownloadDir            string `json:"download_dir" toml:"download_dir"`
	MaxConcurrentDownloads int    `json:"max_concurrent_downloads" toml:"max_concurrent_downloads"`
	GlobalDownloadLimit    string `json:"global_download_limit" toml:"global_download_limit"`
	GlobalUploadLimit      string `json:"global_upload_limit" toml:"global_upload_limit"`
	UserAgent              string `json:"user_agent" toml:"user_agent"`
	ProxyURL               string `json:"proxy_url" toml:"proxy_url"`
	Theme                  string `json:"theme" toml:"theme"`
	IdleExitSeconds        int    `json:"idle_exit_seconds" toml:"idle_exit_seconds"`
	HistoryRetentionDays   int    `json:"history_retention_days" toml:"history_retention_days"`
	MaxHistoryItems        int    `json:"max_history_items" toml:"max_history_items"`
}

// Aria2Config stores aria2c tuning and optional external RPC attachment settings.
type Aria2Config struct {
	Split             int    `json:"split" toml:"split"`
	MaxConnPerServer  int    `json:"max_conn_per_server" toml:"max_conn_per_server"`
	SeedTime          int    `json:"seed_time" toml:"seed_time"`
	ExternalRPCURL    string `json:"external_rpc_url" toml:"external_rpc_url"`
	ExternalRPCSecret string `json:"external_rpc_secret,omitempty" toml:"external_rpc_secret"`
}

// YtDlpConfig stores default yt-dlp flags applied when adding media jobs.
type YtDlpConfig struct {
	UseAria2    bool   `json:"use_aria2" toml:"use_aria2"`
	AudioFormat string `json:"audio_format" toml:"audio_format"`
	Subtitles   bool   `json:"subtitles" toml:"subtitles"`
	CookiesFile string `json:"cookies_file" toml:"cookies_file"`
}

// ServerConfig stores HTTP/CORS settings for the daemon API server.
type ServerConfig struct {
	CORSOrigins []string `json:"cors_origins" toml:"cors_origins"`
}

// NotificationsConfig stores desktop notification and post-download hook settings.
type NotificationsConfig struct {
	DesktopEnabled   bool   `json:"desktop_enabled" toml:"desktop_enabled"`
	PostDownloadHook string `json:"post_download_hook" toml:"post_download_hook"`
}

// Config is the versioned configuration stored in config.toml.
type Config struct {
	SchemaVersion int                 `json:"schema_version" toml:"schema_version"`
	General       GeneralConfig       `json:"general" toml:"general"`
	Aria2         Aria2Config         `json:"aria2" toml:"aria2"`
	YtDlp         YtDlpConfig         `json:"ytdlp" toml:"ytdlp"`
	Server        ServerConfig        `json:"server" toml:"server"`
	Notifications NotificationsConfig `json:"notifications" toml:"notifications"`
}

// ConfigPatch expresses partial updates for PATCH /api/v1/config.
type ConfigPatch struct {
	DownloadDir            *string  `json:"download_dir,omitempty"`
	MaxConcurrentDownloads *int     `json:"max_concurrent_downloads,omitempty"`
	GlobalDownloadLimit    *string  `json:"global_download_limit,omitempty"`
	GlobalUploadLimit      *string  `json:"global_upload_limit,omitempty"`
	UserAgent              *string  `json:"user_agent,omitempty"`
	ProxyURL               *string  `json:"proxy_url,omitempty"`
	Theme                  *string  `json:"theme,omitempty"`
	IdleExitSeconds        *int     `json:"idle_exit_seconds,omitempty"`
	HistoryRetentionDays   *int     `json:"history_retention_days,omitempty"`
	MaxHistoryItems        *int     `json:"max_history_items,omitempty"`
	Aria2Split             *int     `json:"aria2_split,omitempty"`
	Aria2MaxConnPerServer  *int     `json:"aria2_max_conn_per_server,omitempty"`
	Aria2SeedTime          *int     `json:"aria2_seed_time,omitempty"`
	ExternalRPCURL         *string  `json:"external_rpc_url,omitempty"`
	ExternalRPCSecret      *string  `json:"external_rpc_secret,omitempty"`
	ClearExternalRPCSecret bool     `json:"clear_external_rpc_secret,omitempty"`
	YtDlpUseAria2          *bool    `json:"ytdlp_use_aria2,omitempty"`
	YtDlpAudioFormat       *string  `json:"ytdlp_audio_format,omitempty"`
	YtDlpSubtitles         *bool    `json:"ytdlp_subtitles,omitempty"`
	YtDlpCookiesFile       *string  `json:"ytdlp_cookies_file,omitempty"`
	CORSOrigins            []string `json:"cors_origins,omitempty"`
	CORSOriginsSet         bool     `json:"-"`
	DesktopNotifications   *bool    `json:"desktop_notifications,omitempty"`
	PostDownloadHook       *string  `json:"post_download_hook,omitempty"`
}

// DefaultConfig returns a valid Config seeded with the given download directory.
func DefaultConfig(downloadDir string) Config {
	return Config{
		SchemaVersion: ConfigSchemaVersion,
		General: GeneralConfig{
			DownloadDir:            strings.TrimSpace(downloadDir),
			MaxConcurrentDownloads: 3,
			GlobalDownloadLimit:    "0",
			GlobalUploadLimit:      "0",
			Theme:                  ThemeAuto,
			IdleExitSeconds:        DefaultIdleExitSeconds,
			HistoryRetentionDays:   DefaultRetentionDays,
			MaxHistoryItems:        DefaultMaxHistoryItems,
		},
		Aria2: Aria2Config{
			Split:            DefaultAria2Connection,
			MaxConnPerServer: DefaultAria2Connection,
			SeedTime:         0,
		},
		YtDlp: YtDlpConfig{
			UseAria2:    true,
			AudioFormat: DefaultAudioFormat,
		},
		Server: ServerConfig{
			CORSOrigins: []string{},
		},
		Notifications: NotificationsConfig{
			DesktopEnabled: true,
		},
	}
}

// NormalizeConfig trims strings, fills defaults for zeroed optional fields, and normalizes enums.
func NormalizeConfig(cfg Config, defaultDownloadDir string) Config {
	if cfg.SchemaVersion == 0 {
		cfg.SchemaVersion = ConfigSchemaVersion
	}
	cfg.General.DownloadDir = strings.TrimSpace(cfg.General.DownloadDir)
	if cfg.General.DownloadDir == "" {
		cfg.General.DownloadDir = strings.TrimSpace(defaultDownloadDir)
	}
	cfg.General.GlobalDownloadLimit = normalizeLimit(cfg.General.GlobalDownloadLimit)
	cfg.General.GlobalUploadLimit = normalizeLimit(cfg.General.GlobalUploadLimit)
	cfg.General.UserAgent = strings.TrimSpace(cfg.General.UserAgent)
	cfg.General.ProxyURL = strings.TrimSpace(cfg.General.ProxyURL)
	cfg.General.Theme = NormalizeTheme(cfg.General.Theme)
	if cfg.General.IdleExitSeconds < 0 {
		cfg.General.IdleExitSeconds = 0
	}
	if cfg.General.HistoryRetentionDays <= 0 {
		cfg.General.HistoryRetentionDays = DefaultRetentionDays
	}
	if cfg.General.MaxHistoryItems <= 0 {
		cfg.General.MaxHistoryItems = DefaultMaxHistoryItems
	}
	cfg.Aria2.ExternalRPCURL = strings.TrimSpace(cfg.Aria2.ExternalRPCURL)
	cfg.Aria2.ExternalRPCSecret = strings.TrimSpace(cfg.Aria2.ExternalRPCSecret)
	if cfg.Aria2.SeedTime < 0 {
		cfg.Aria2.SeedTime = 0
	}
	cfg.YtDlp.AudioFormat = NormalizeAudioFormat(cfg.YtDlp.AudioFormat)
	cfg.YtDlp.CookiesFile = strings.TrimSpace(cfg.YtDlp.CookiesFile)
	if cfg.Server.CORSOrigins == nil {
		cfg.Server.CORSOrigins = []string{}
	} else {
		cleaned := make([]string, 0, len(cfg.Server.CORSOrigins))
		for _, o := range cfg.Server.CORSOrigins {
			if s := strings.TrimSpace(o); s != "" {
				cleaned = append(cleaned, s)
			}
		}
		cfg.Server.CORSOrigins = cleaned
	}
	cfg.Notifications.PostDownloadHook = strings.TrimSpace(cfg.Notifications.PostDownloadHook)
	return cfg
}

// ApplyConfigPatch applies non-nil patch fields onto a copy of cfg.
func ApplyConfigPatch(cfg Config, patch ConfigPatch) Config {
	out := cfg
	if patch.DownloadDir != nil {
		out.General.DownloadDir = strings.TrimSpace(*patch.DownloadDir)
	}
	if patch.MaxConcurrentDownloads != nil {
		out.General.MaxConcurrentDownloads = *patch.MaxConcurrentDownloads
	}
	if patch.GlobalDownloadLimit != nil {
		out.General.GlobalDownloadLimit = normalizeLimit(*patch.GlobalDownloadLimit)
	}
	if patch.GlobalUploadLimit != nil {
		out.General.GlobalUploadLimit = normalizeLimit(*patch.GlobalUploadLimit)
	}
	if patch.UserAgent != nil {
		out.General.UserAgent = strings.TrimSpace(*patch.UserAgent)
	}
	if patch.ProxyURL != nil {
		out.General.ProxyURL = strings.TrimSpace(*patch.ProxyURL)
	}
	if patch.Theme != nil {
		out.General.Theme = strings.ToLower(strings.TrimSpace(*patch.Theme))
	}
	if patch.IdleExitSeconds != nil {
		out.General.IdleExitSeconds = *patch.IdleExitSeconds
	}
	if patch.HistoryRetentionDays != nil {
		out.General.HistoryRetentionDays = *patch.HistoryRetentionDays
	}
	if patch.MaxHistoryItems != nil {
		out.General.MaxHistoryItems = *patch.MaxHistoryItems
	}
	if patch.Aria2Split != nil {
		out.Aria2.Split = *patch.Aria2Split
	}
	if patch.Aria2MaxConnPerServer != nil {
		out.Aria2.MaxConnPerServer = *patch.Aria2MaxConnPerServer
	}
	if patch.Aria2SeedTime != nil {
		out.Aria2.SeedTime = *patch.Aria2SeedTime
	}
	if patch.ExternalRPCURL != nil {
		out.Aria2.ExternalRPCURL = strings.TrimSpace(*patch.ExternalRPCURL)
	}
	if patch.ClearExternalRPCSecret {
		out.Aria2.ExternalRPCSecret = ""
	} else if patch.ExternalRPCSecret != nil {
		out.Aria2.ExternalRPCSecret = strings.TrimSpace(*patch.ExternalRPCSecret)
	}
	if patch.YtDlpUseAria2 != nil {
		out.YtDlp.UseAria2 = *patch.YtDlpUseAria2
	}
	if patch.YtDlpAudioFormat != nil {
		out.YtDlp.AudioFormat = strings.ToLower(strings.TrimSpace(*patch.YtDlpAudioFormat))
	}
	if patch.YtDlpSubtitles != nil {
		out.YtDlp.Subtitles = *patch.YtDlpSubtitles
	}
	if patch.YtDlpCookiesFile != nil {
		out.YtDlp.CookiesFile = strings.TrimSpace(*patch.YtDlpCookiesFile)
	}
	if patch.CORSOriginsSet || patch.CORSOrigins != nil {
		out.Server.CORSOrigins = append([]string(nil), patch.CORSOrigins...)
	}
	if patch.DesktopNotifications != nil {
		out.Notifications.DesktopEnabled = *patch.DesktopNotifications
	}
	if patch.PostDownloadHook != nil {
		out.Notifications.PostDownloadHook = strings.TrimSpace(*patch.PostDownloadHook)
	}
	return out
}

// MaskSecrets returns a copy of cfg with external RPC credentials redacted for API responses.
func (c Config) MaskSecrets() (Config, bool) {
	hasSecret := strings.TrimSpace(c.Aria2.ExternalRPCSecret) != ""
	c.Aria2.ExternalRPCSecret = ""
	return c, hasSecret
}

func normalizeLimit(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "0"
	}
	return s
}

var (
	validAudioFormats = toStringSet(AudioFormats)
	validProxySchemes = map[string]struct{}{
		"http":    {},
		"https":   {},
		"socks5":  {},
		"socks5h": {},
		"socks4":  {},
		"socks4a": {},
	}
)

func toStringSet(items []string) map[string]struct{} {
	out := make(map[string]struct{}, len(items))
	for _, item := range items {
		out[item] = struct{}{}
	}
	return out
}

// NormalizeAudioFormat lowercases and falls back to DefaultAudioFormat when unrecognized.
func NormalizeAudioFormat(raw string) string {
	norm := strings.ToLower(strings.TrimSpace(raw))
	if _, ok := validAudioFormats[norm]; ok {
		return norm
	}
	return DefaultAudioFormat
}

// ValidateAudioFormat returns an error if raw is not one of AudioFormats.
func ValidateAudioFormat(raw string) error {
	norm := strings.ToLower(strings.TrimSpace(raw))
	if _, ok := validAudioFormats[norm]; !ok {
		return fmt.Errorf("invalid audio format %q (expected %s)", raw, strings.Join(AudioFormats, ", "))
	}
	return nil
}

// ValidateConfig checks all bounds, formats, URLs, and control-character invariants on cfg.
func ValidateConfig(cfg Config) error {
	if strings.TrimSpace(cfg.General.DownloadDir) == "" {
		return configFieldErr("download_dir", "download directory cannot be empty")
	}
	if cfg.General.MaxConcurrentDownloads < 1 || cfg.General.MaxConcurrentDownloads > MaxConcurrentDownloadsLimit {
		return configFieldErr("max_concurrent_downloads", "max concurrent downloads must be between 1 and 32")
	}
	if cfg.General.IdleExitSeconds < 0 {
		return configFieldErr("idle_exit_seconds", "idle exit seconds cannot be negative")
	}
	if cfg.General.HistoryRetentionDays < 1 {
		return configFieldErr("history_retention_days", "history retention days must be at least 1")
	}
	if cfg.General.MaxHistoryItems < 10 {
		return configFieldErr("max_history_items", "max history items must be at least 10")
	}
	if cfg.Aria2.Split < 1 || cfg.Aria2.Split > 64 {
		return configFieldErr("aria2_split", "aria2 split must be between 1 and 64")
	}
	if cfg.Aria2.MaxConnPerServer < 1 || cfg.Aria2.MaxConnPerServer > 16 {
		return configFieldErr("aria2_max_conn_per_server", "aria2 max connections per server must be between 1 and 16")
	}
	if cfg.Aria2.SeedTime < 0 {
		return configFieldErr("aria2_seed_time", "aria2 seed time cannot be negative")
	}
	if err := ValidateRateLimit(cfg.General.GlobalDownloadLimit); err != nil {
		return configFieldErrorf("global_download_limit", "global download limit: %w", err)
	}
	if err := ValidateRateLimit(cfg.General.GlobalUploadLimit); err != nil {
		return configFieldErrorf("global_upload_limit", "global upload limit: %w", err)
	}
	if err := ValidateAudioFormat(cfg.YtDlp.AudioFormat); err != nil {
		return configFieldErrorf("ytdlp_audio_format", "invalid yt-dlp audio format: %w", err)
	}
	if themeName := strings.ToLower(strings.TrimSpace(cfg.General.Theme)); themeName != "" {
		if !isValidTheme(themeName) {
			return configFieldErrorf("theme", "invalid theme %q (expected %s)", cfg.General.Theme, strings.Join(ThemeNames(), ", "))
		}
	}
	if rawRPC := strings.TrimSpace(cfg.Aria2.ExternalRPCURL); rawRPC != "" {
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
	for _, check := range []struct{ field, label, val string }{
		{"download_dir", "download directory", cfg.General.DownloadDir},
		{"user_agent", "user agent", cfg.General.UserAgent},
		{"external_rpc_secret", "external RPC secret", cfg.Aria2.ExternalRPCSecret},
		{"ytdlp_cookies_file", "yt-dlp cookies file", cfg.YtDlp.CookiesFile},
		{"proxy_url", "proxy URL", cfg.General.ProxyURL},
		{"post_download_hook", "post-download hook", cfg.Notifications.PostDownloadHook},
	} {
		if err := rejectControlChars(check.field, check.label, check.val); err != nil {
			return err
		}
	}
	if rawProxy := strings.TrimSpace(cfg.General.ProxyURL); rawProxy != "" {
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
	for _, origin := range cfg.Server.CORSOrigins {
		if err := rejectControlChars("cors_origins", "CORS origin", origin); err != nil {
			return err
		}
	}
	return nil
}

// MediaOptionsFromConfig builds default per-job yt-dlp options from cfg.
func MediaOptionsFromConfig(cfg Config) MediaOptions {
	return MediaOptions{
		Preset:             PresetBest,
		AudioFormat:        NormalizeAudioFormat(cfg.YtDlp.AudioFormat),
		Subtitles:          cfg.YtDlp.Subtitles,
		UseAria2Downloader: cfg.YtDlp.UseAria2,
		CookiesFile:        strings.TrimSpace(cfg.YtDlp.CookiesFile),
	}
}

func rejectControlChars(field, label, value string) error {
	if hasControlRune(value) {
		return configFieldErrorf(field, "%s cannot contain control characters", label)
	}
	return nil
}
