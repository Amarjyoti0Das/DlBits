package ytdlp

import (
	"bytes"
	"strings"
	"testing"
)

func TestValidateMediaURL(t *testing.T) {
	valid := []string{
		"https://example.com/watch?v=1",
		"http://localhost:8080/video",
	}
	for _, raw := range valid {
		if err := validateMediaURL(raw); err != nil {
			t.Errorf("expected %q valid, got %v", raw, err)
		}
	}
	invalid := []string{
		"file:///etc/passwd",
		"ftp://example.com/a",
		"https:///missing-host",
		"https://example.com/a\nb",
		"https://example.com/a\x00b",
	}
	for _, raw := range invalid {
		if err := validateMediaURL(raw); err == nil {
			t.Errorf("expected %q invalid", raw)
		}
	}
}

func TestScanLinesPreservesLinesAfterOversizedLine(t *testing.T) {
	payload := strings.Repeat("x", scannerMaxBufSize+4096) + "\nnext\rafter\n"
	var got []string
	var gotErr error
	scanLines(bytes.NewBufferString(payload), func(line string) {
		got = append(got, line)
	}, func(err error) {
		gotErr = err
	})
	if gotErr != nil {
		t.Fatalf("unexpected scan error: %v", gotErr)
	}
	if len(got) != 2 || got[0] != "next" || got[1] != "after" {
		t.Fatalf("got %q, want [next after]", got)
	}
}
