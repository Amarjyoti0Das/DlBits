package core

import (
	"strings"
	"testing"
)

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
		{"bad video format", func(c *Config) { c.YtDlpVideoFormat = "avi" }},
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
	valid.YtDlpVideoFormat = "mkv"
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

func TestIsLoopbackHost(t *testing.T) {
	for _, host := range []string{"localhost", "127.0.0.1", "::1", "[::1]"} {
		if !IsLoopbackHost(host) {
			t.Fatalf("expected loopback host for %q", host)
		}
	}
	if IsLoopbackHost("example.com") {
		t.Fatalf("expected example.com not to be loopback")
	}
}
