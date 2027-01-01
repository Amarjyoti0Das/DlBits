package core

import (
	"strings"
	"testing"
)

func TestSanitizeFileName(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"traversal and separators", "../../etc/passwd", "etc_passwd"},
		{"windows reserved", "CON.txt", "_CON.txt"},
		{"windows reserved bare", "nul", "_nul"},
		{"control chars and punctuation", "my\x00file:*?\"<>|.mp4", "myfile_.mp4"},
		{"leading dashes and dots", "---report.pdf", "report.pdf"},
		{"empty after sanitize", "///...", ""},
		{"long stem preserves ext", strings.Repeat("a", 150) + ".tar", strings.Repeat("a", maxOutputNameRunes-4) + ".tar"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SanitizeFileName(tc.in); got != tc.want {
				t.Fatalf("SanitizeFileName(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestFileNameFromURLAndProbeAndDisposition(t *testing.T) {
	if got := FileNameFromURL("https://example.com/dl/My%20File.iso"); got != "My File.iso" {
		t.Fatalf("FileNameFromURL = %q, want %q", got, "My File.iso")
	}
	for _, skip := range []string{
		"https://example.com/watch",
		"https://example.com/index.html",
		"https://example.com/",
		"not-a-url",
	} {
		if got := FileNameFromURL(skip); got != "" {
			t.Fatalf("FileNameFromURL(%q) = %q, want empty", skip, got)
		}
	}

	if got := FileNameFromProbe(ProbeResult{Title: "Talk.mp4", Ext: "mp4"}); got != "Talk.mp4" {
		t.Fatalf("FileNameFromProbe dedup = %q, want Talk.mp4", got)
	}
	if got := FileNameFromProbe(ProbeResult{Title: "Talk", Ext: "mkv"}); got != "Talk.mkv" {
		t.Fatalf("FileNameFromProbe append = %q, want Talk.mkv", got)
	}

	if got := ParseContentDispositionFileName(`attachment; filename="../secret.zip"`); got != "secret.zip" {
		t.Fatalf("ParseContentDispositionFileName = %q, want secret.zip", got)
	}
	if got := ParseContentDispositionFileName("invalid header"); got != "" {
		t.Fatalf("ParseContentDispositionFileName invalid = %q, want empty", got)
	}
}
