package core

import (
	"math"
	"strings"
	"testing"
	"time"
)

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
	if got := FormatETA(100 * time.Hour); got != "4d04h" {
		t.Fatalf("FormatETA(100h) = %q, want 4d04h", got)
	}

	badges := map[Status]string{
		StatusActive:    "\u25cf DL",
		StatusQueued:    "\u25cb WAIT",
		StatusPaused:    "\u23f8 PAUSE",
		StatusCompleted: "\u2713 DONE",
		StatusFailed:    "\u2717 ERR",
		StatusProbing:   "\u25cc PROBE",
		StatusCanceled:  "\u2298 STOP",
	}
	for status, want := range badges {
		if got := FormatStatusBadge(status); got != want {
			t.Errorf("FormatStatusBadge(%q) = %q, want %q", status, got, want)
		}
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
}

func TestCapLogTail(t *testing.T) {
	short := []string{"a", "b"}
	if got := CapLogTail(short); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("expected short slice unchanged, got %v", got)
	}
	long := make([]string, MaxLogTailLines+5)
	for i := range long {
		long[i] = string(rune('a' + (i % 26)))
	}
	got := CapLogTail(long)
	if len(got) != MaxLogTailLines {
		t.Fatalf("CapLogTail len = %d, want %d", len(got), MaxLogTailLines)
	}
	if got[0] != long[5] || got[len(got)-1] != long[len(long)-1] {
		t.Fatalf("CapLogTail kept wrong tail window")
	}
}
