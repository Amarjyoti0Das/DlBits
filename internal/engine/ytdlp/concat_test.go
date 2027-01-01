package ytdlp

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFormatConcatListEscapesQuotesAndAbsolutePaths(t *testing.T) {
	dir := t.TempDir()
	seg1 := filepath.Join(dir, "seg 01.ts")
	seg2 := filepath.Join(dir, "it's-02.ts")

	got, err := formatConcatList([]string{seg1, "", seg2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(got), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d: %q", len(lines), got)
	}
	want1 := "file '" + filepath.ToSlash(seg1) + "'"
	want2 := "file '" + strings.ReplaceAll(filepath.ToSlash(seg2), "'", `'\''`) + "'"
	if lines[0] != want1 || lines[1] != want2 {
		t.Fatalf("unexpected concat list:\n%s", got)
	}
}

func TestFormatConcatListRejectsEmpty(t *testing.T) {
	if _, err := formatConcatList([]string{"", "  "}); err == nil {
		t.Fatal("expected error for empty segment list")
	}
}

func TestFFmpegConcatArgs(t *testing.T) {
	mp4Args := strings.Join(ffmpegConcatArgs("/tmp/list.txt", "/tmp/out.mp4"), " ")
	if !strings.Contains(mp4Args, "-f concat -safe 0") || !strings.Contains(mp4Args, "-movflags +faststart") {
		t.Fatalf("unexpected mp4 concat args: %s", mp4Args)
	}
	mkvArgs := strings.Join(ffmpegConcatArgs("/tmp/list.txt", "/tmp/out.mkv"), " ")
	if strings.Contains(mkvArgs, "+faststart") {
		t.Fatalf("did not expect +faststart for mkv: %s", mkvArgs)
	}
}
