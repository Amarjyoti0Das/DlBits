package ytdlp

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func writeFakeScript(t *testing.T, dir, name, body string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("requires unix shell script")
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatalf("write fake script %s: %v", name, err)
	}
	return path
}

func TestCheckHealthMissingAndPresent(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "does-not-exist-bin")
	rMissing := NewRunner(missing, missing, missing)

	ytOK, ytMsg, ffOK, ffMsg, a2OK := rMissing.CheckHealth()
	if ytOK || ffOK || a2OK {
		t.Fatalf("expected all missing binaries false, got yt=%v ff=%v a2=%v", ytOK, ffOK, a2OK)
	}
	if ytMsg == "" || !strings.Contains(ytMsg, "not found") {
		t.Fatalf("unexpected yt-dlp missing message: %q", ytMsg)
	}
	if ffMsg == "" || !strings.Contains(ffMsg, "not found") {
		t.Fatalf("unexpected ffmpeg missing message: %q", ffMsg)
	}

	fakeBin := writeFakeScript(t, dir, "fake-bin", "#!/bin/sh\nexit 0\n")
	rPresent := NewRunner(fakeBin, fakeBin, fakeBin)

	ytOK, ytMsg, ffOK, ffMsg, a2OK = rPresent.CheckHealth()
	if !ytOK || !ffOK || !a2OK {
		t.Fatalf("expected all present binaries true, got yt=%v ff=%v a2=%v", ytOK, ffOK, a2OK)
	}
	if ytMsg != "ok" || ffMsg != "ok" {
		t.Fatalf("expected ok messages, got yt=%q ff=%q", ytMsg, ffMsg)
	}
}

func TestCheckHealthFastSkipsSubprocessProbe(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "invoked")
	script := "#!/bin/sh\necho ran >> " + marker + "\necho 2025.01.01\n"
	fakeBin := writeFakeScript(t, dir, "slow-bin", script)
	r := NewRunner(fakeBin, fakeBin, fakeBin)

	ytOK, ytMsg, ffOK, ffMsg, a2OK := r.CheckHealthFast()
	if !ytOK || !ffOK || !a2OK {
		t.Fatalf("expected all present binaries true, got yt=%v ff=%v a2=%v", ytOK, ffOK, a2OK)
	}

	if ytMsg != "ok" || ffMsg != "ok" {
		t.Fatalf("expected ok messages before probing, got yt=%q ff=%q", ytMsg, ffMsg)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("expected CheckHealthFast not to execute binary, stat err=%v", err)
	}

	ytOK, ytMsg, ffOK, ffMsg, a2OK = r.CheckHealth()
	if !ytOK || !ffOK || !a2OK {
		t.Fatalf("expected CheckHealth true, got yt=%v ff=%v a2=%v", ytOK, ffOK, a2OK)
	}
	if ytMsg != "2025.01.01" || ffMsg != "2025.01.01" {
		t.Fatalf("expected probed versions, got yt=%q ff=%q", ytMsg, ffMsg)
	}
	if err := os.Remove(marker); err != nil {
		t.Fatalf("remove marker: %v", err)
	}
	ytOK, ytMsg, ffOK, ffMsg, a2OK = r.CheckHealthFast()
	if !ytOK || !ffOK || !a2OK || ytMsg != "2025.01.01" || ffMsg != "2025.01.01" {
		t.Fatalf("expected cached versions from CheckHealthFast, got yt=%v/%q ff=%v/%q a2=%v", ytOK, ytMsg, ffOK, ffMsg, a2OK)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("expected cached CheckHealthFast not to execute binary, stat err=%v", err)
	}
}

func TestResolveYtDlpUsesUnbufferedPython(t *testing.T) {
	dir := t.TempDir()
	pyBin := filepath.Join(dir, "python3")
	script := filepath.Join(dir, "yt-dlp")
	if err := os.WriteFile(pyBin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatalf("write py: %v", err)
	}
	if err := os.WriteFile(script, []byte("#!/bin/sh\n"), 0o644); err != nil {
		t.Fatalf("write script: %v", err)
	}
	t.Setenv(core.EnvPythonBin, pyBin)
	t.Setenv(core.EnvYtDlpScript, script)

	r := NewRunner("missing-ytdlp", "missing-ffmpeg", "missing-aria2")
	bin, args, err := r.resolveYtDlp()
	if err != nil {
		t.Fatalf("resolveYtDlp: %v", err)
	}
	if bin != pyBin || len(args) != 2 || args[0] != "-u" || args[1] != script {
		t.Fatalf("unexpected resolveYtDlp result: bin=%q args=%q", bin, args)
	}
}

func TestProbeSingleVideo(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\ncat <<'EOF'\n{\"title\":\"Demo\",\"duration\":12,\"formats\":[{\"format_id\":\"18\",\"ext\":\"mp4\",\"vcodec\":\"avc1\",\"acodec\":\"mp4a\",\"height\":360}]}\nEOF\n"
	fakeBin := writeFakeScript(t, dir, "yt-dlp", script)
	r := NewRunner(fakeBin, "missing", "missing")
	res, err := r.Probe(context.Background(), "https://example.com/watch?v=1", core.Config{})
	if err != nil {
		t.Fatalf("Probe: %v", err)
	}
	if res.Title != "Demo" || len(res.Formats) != 1 || res.Formats[0].FormatID != "18" {
		t.Fatalf("unexpected probe result: %+v", res)
	}
}

func TestMergedOutputPath(t *testing.T) {
	cases := []struct {
		name      string
		videoFile string
		audioFile string
		outputExt string
		want      string
	}{
		{name: "mp4", videoFile: "/dl/clip.fvideo.mp4", audioFile: "/dl/clip.faudio.m4a", outputExt: "mp4", want: "/dl/clip.mp4"},
		{name: "mkv", videoFile: "/dl/clip.fvideo.mp4", audioFile: "/dl/clip.faudio.m4a", outputExt: "mkv", want: "/dl/clip.mkv"},
		{name: "webm", videoFile: "/dl/clip.fvideo.webm", audioFile: "/dl/clip.faudio.opus", outputExt: "webm", want: "/dl/clip.webm"},
		{name: "default", videoFile: "/dl/clip.fvideo.mp4", audioFile: "/dl/clip.faudio.m4a", outputExt: "", want: "/dl/clip.mp4"},
		{name: "collision", videoFile: "/dl/clip.mp4", audioFile: "/dl/clip.faudio.m4a", outputExt: "mp4", want: "/dl/clip.merged.mp4"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := MergedOutputPath(tc.videoFile, tc.audioFile, tc.outputExt)
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFFmpegMergeArgs(t *testing.T) {
	copyMP4 := strings.Join(ffmpegMergeArgs("/dl/v.fvideo", "/dl/a.faudio", "/dl/out.mp4", false), " ")
	if !strings.Contains(copyMP4, "-c copy -movflags +faststart /dl/out.mp4") {
		t.Fatalf("unexpected mp4 copy args: %s", copyMP4)
	}
	copyMKV := strings.Join(ffmpegMergeArgs("/dl/v.fvideo", "/dl/a.faudio", "/dl/out.mkv", false), " ")
	if !strings.Contains(copyMKV, "-c copy /dl/out.mkv") || strings.Contains(copyMKV, "faststart") {
		t.Fatalf("unexpected mkv copy args: %s", copyMKV)
	}
	transMP4 := strings.Join(ffmpegMergeArgs("/dl/v.fvideo", "/dl/a.faudio", "/dl/out.mp4", true), " ")
	if !strings.Contains(transMP4, "-c:v libx264") || !strings.Contains(transMP4, "-c:a aac") || !strings.Contains(transMP4, "-movflags +faststart") {
		t.Fatalf("unexpected mp4 transcode args: %s", transMP4)
	}
	transWebM := strings.Join(ffmpegMergeArgs("/dl/v.fvideo", "/dl/a.faudio", "/dl/out.webm", true), " ")
	if !strings.Contains(transWebM, "-c:v libvpx-vp9") || !strings.Contains(transWebM, "-c:a libopus") {
		t.Fatalf("unexpected webm transcode args: %s", transWebM)
	}
}

func TestScanLinesOrCR(t *testing.T) {
	var lines []string
	scanLines(strings.NewReader("a\rb\nc\r\nd"), func(line string) {
		lines = append(lines, line)
	}, nil)
	if strings.Join(lines, ",") != "a,b,c,d" {
		t.Fatalf("unexpected lines: %q", lines)
	}
}

func TestParseFFmpegMergeProgress(t *testing.T) {
	dur, ok := parseFFmpegDurationMicros("  Duration: 00:01:40.00, start: 0.000000")
	if !ok || dur != 100_000_000 {
		t.Fatalf("unexpected duration: %d ok=%v", dur, ok)
	}

	out, ok := parseFFmpegOutTimeMicros("out_time_us=50000000")
	if !ok || out != 50_000_000 {
		t.Fatalf("unexpected out time: %d ok=%v", out, ok)
	}
	pct, ok := calcMergePercent(out, dur)
	if !ok || pct != 50 {
		t.Fatalf("unexpected pct: %d ok=%v", pct, ok)
	}
}

func TestParsePlaylistProbeJSONPreservesWebpageURLAndExtractor(t *testing.T) {
	result, err := parsePlaylistProbeJSON([]byte(`{"title":"List","entries":[{"id":"abc","title":"Clip","url":"abc","ie_key":"Youtube","webpage_url":"https://www.youtube.com/watch?v=abc"}]}`))
	if err != nil {
		t.Fatalf("parse playlist: %v", err)
	}
	if len(result.Entries) != 1 || result.Entries[0].URL != "https://www.youtube.com/watch?v=abc" || result.Entries[0].ExtractorKey != "Youtube" {
		t.Fatalf("unexpected playlist entry: %+v", result.Entries)
	}
}
