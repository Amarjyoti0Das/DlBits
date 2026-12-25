package ytdlp

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

func writeFakeScript(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatalf("write fake script %s: %v", name, err)
	}
	return path
}

func assertArgSequence(t *testing.T, args []string, seq ...string) {
	t.Helper()
	if len(seq) == 0 {
		return
	}
	for i := 0; i <= len(args)-len(seq); i++ {
		if reflect.DeepEqual(args[i:i+len(seq)], seq) {
			return
		}
	}
	t.Fatalf("expected arg sequence %q in %q", seq, args)
}

func assertArgMissing(t *testing.T, args []string, target string) {
	t.Helper()
	for _, a := range args {
		if a == target {
			t.Fatalf("did not expect arg %q in %q", target, args)
		}
	}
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

func TestProbeSingleVideo(t *testing.T) {
	dir := t.TempDir()
	argsFile := filepath.Join(dir, "probe.args")
	fakeYtDlp := writeFakeScript(t, dir, "yt-dlp", `#!/bin/sh
printf '%s\n' "$@" > "`+argsFile+`"
printf '{"title":"Sample Video","webpage_url":"https://example.com/v/1","formats":[{"format_id":"18","ext":"mp4","width":640,"height":360,"vcodec":"avc1","acodec":"mp4a"}]}\n'
`)

	r := NewRunner(fakeYtDlp, "", "")
	cfg := core.Config{
		YtDlpCookiesFile: "/tmp/cookies.txt",
		ProxyURL:         "http://127.0.0.1:9090",
		UserAgent:        "ProbeAgent/1.0",
	}

	res, err := r.Probe(context.Background(), "https://example.com/v/1", cfg)
	if err != nil {
		t.Fatalf("Probe returned error: %v", err)
	}
	if res.Title != "Sample Video" || res.IsPlaylist || len(res.Formats) != 1 || res.Formats[0].FormatID != "18" {
		t.Fatalf("unexpected ProbeResult: %+v", res)
	}

	rawArgs, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatalf("read args file: %v", err)
	}
	args := strings.Split(strings.TrimSuffix(string(rawArgs), "\n"), "\n")
	assertArgSequence(t, args, "--dump-single-json", "--no-warnings", "--no-playlist")
	assertArgSequence(t, args, "--cookies=/tmp/cookies.txt")
	assertArgSequence(t, args, "--proxy=http://127.0.0.1:9090")
	assertArgSequence(t, args, "--user-agent=ProbeAgent/1.0")
	assertArgSequence(t, args, "--", "https://example.com/v/1")

	if _, err := r.Probe(context.Background(), "--version", cfg); err == nil {
		t.Fatal("expected leading-dash URL to be rejected")
	}
	if _, err := r.Probe(context.Background(), "  ", cfg); err == nil {
		t.Fatal("expected empty URL to be rejected")
	}
}

func TestRunnerStreamsProgressPlaylistAndFiles(t *testing.T) {
	dir := t.TempDir()
	fakeYtDlp := writeFakeScript(t, dir, "yt-dlp", `#!/bin/sh
printf 'DLBITS|downloading|512|1024|NA|256|2|2|5|My Video\n'
printf 'DLBITS_FILE|/tmp/out.mp4\n'
printf 'caf\303\251 \342\200\224 \033[32mready\033[0m\n'
exit 0
`)

	r := NewRunner(fakeYtDlp, "/nonexistent/ffmpeg", "")
	var (
		mu       sync.Mutex
		progs    []core.YtDlpProgress
		files    []string
		logs     []string
		doneHit  bool
		doneErr  error
		donePaus bool
		doneCanc bool
	)

	handle, err := r.Start(context.Background(), core.Download{
		Source: "https://example.com/watch?v=99",
		Dir:    dir,
	}, core.Config{}, false, Callbacks{
		OnProgress: func(p core.YtDlpProgress) {
			mu.Lock()
			progs = append(progs, p)
			mu.Unlock()
		},
		OnFile: func(path string) {
			mu.Lock()
			files = append(files, path)
			mu.Unlock()
		},
		OnLog: func(line string) {
			mu.Lock()
			logs = append(logs, line)
			mu.Unlock()
		},
		OnDone: func(err error, paused bool, canceled bool) {
			mu.Lock()
			doneHit = true
			doneErr = err
			donePaus = paused
			doneCanc = canceled
			mu.Unlock()
		},
	})
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	if err := handle.Wait(); err != nil {
		t.Fatalf("Wait returned error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if !doneHit || doneErr != nil || donePaus || doneCanc {
		t.Fatalf("unexpected OnDone state: hit=%v err=%v paused=%v canceled=%v", doneHit, doneErr, donePaus, doneCanc)
	}
	if len(progs) != 1 {
		t.Fatalf("expected 1 progress update, got %d", len(progs))
	}
	if progs[0].PlaylistIndex != 2 || progs[0].PlaylistCount != 5 || progs[0].Title != "My Video" {
		t.Fatalf("unexpected progress payload: %+v", progs[0])
	}
	if len(files) != 1 || files[0] != "/tmp/out.mp4" {
		t.Fatalf("unexpected files: %q", files)
	}
	foundSanitized := false
	for _, line := range logs {
		for _, r := range line {
			if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
				t.Fatalf("log line contains control rune: %q", line)
			}
		}
		if strings.Contains(line, "café - ready") {
			foundSanitized = true
		}
	}
	if !foundSanitized {
		t.Fatalf("expected sanitized UTF-8 log line in %q", logs)
	}
}

func waitForPIDFile(t *testing.T, path string) int {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		data, err := os.ReadFile(path)
		if err == nil {
			s := strings.TrimSpace(string(data))
			if pid, convErr := strconv.Atoi(s); convErr == nil && pid > 0 {
				return pid
			}
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for pid file %s", path)
	return 0
}

func isProcessDeadOrZombie(pid int) bool {
	err := syscall.Kill(pid, 0)
	if errors.Is(err, syscall.ESRCH) {
		return true
	}
	statBytes, readErr := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if readErr != nil {
		return false
	}
	stat := string(statBytes)
	idx := strings.LastIndexByte(stat, ')')
	if idx >= 0 && idx+2 < len(stat) && stat[idx+2] == 'Z' {
		return true
	}
	return false
}

func assertProcessGone(t *testing.T, pid int) {
	t.Helper()
	deadline := time.Now().Add(1 * time.Second)
	for time.Now().Before(deadline) {
		if isProcessDeadOrZombie(pid) {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("child pid %d is still alive", pid)
}

func TestRunnerPauseAndCancelKillProcessGroup(t *testing.T) {
	cases := []struct {
		name        string
		action      func(h *Handle) error
		wantPaused  bool
		wantCanceld bool
		redirectOut bool
	}{
		{
			name:        "pause kills grandchild holding pipe",
			action:      func(h *Handle) error { return h.Pause() },
			wantPaused:  true,
			wantCanceld: false,
			redirectOut: false,
		},
		{
			name:        "pause kills grandchild with closed pipe",
			action:      func(h *Handle) error { return h.Pause() },
			wantPaused:  true,
			wantCanceld: false,
			redirectOut: true,
		},
		{
			name:        "cancel kills grandchild holding pipe",
			action:      func(h *Handle) error { return h.Cancel() },
			wantPaused:  false,
			wantCanceld: true,
			redirectOut: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			pidFile := filepath.Join(dir, "child.pid")
			redir := ""
			if tc.redirectOut {
				redir = " >/dev/null 2>&1"
			}
			fakeYtDlp := writeFakeScript(t, dir, "yt-dlp", `#!/bin/sh
sleep 30`+redir+` &
child_pid=$!
printf '%d\n' "$child_pid" > "`+pidFile+`"
wait "$child_pid"
`)

			r := NewRunner(fakeYtDlp, "/nonexistent/ffmpeg", "")
			var (
				mu       sync.Mutex
				doneHit  bool
				paused   bool
				canceled bool
			)

			h, err := r.Start(context.Background(), core.Download{
				Source: "https://example.com/watch?v=long",
				Dir:    dir,
			}, core.Config{}, false, Callbacks{
				OnDone: func(_ error, p bool, c bool) {
					mu.Lock()
					doneHit = true
					paused = p
					canceled = c
					mu.Unlock()
				},
			})
			if err != nil {
				t.Fatalf("Start failed: %v", err)
			}

			childPID := waitForPIDFile(t, pidFile)
			t.Cleanup(func() {
				if !isProcessDeadOrZombie(childPID) {
					_ = syscall.Kill(childPID, syscall.SIGKILL)
				}
			})

			if err := tc.action(h); err != nil {
				t.Fatalf("action returned error: %v", err)
			}
			if err := tc.action(h); err != nil {
				t.Fatalf("repeated action returned error: %v", err)
			}
			_ = h.Wait()

			assertProcessGone(t, childPID)

			mu.Lock()
			defer mu.Unlock()
			if !doneHit {
				t.Fatal("expected OnDone to be called")
			}
			if paused != tc.wantPaused || canceled != tc.wantCanceld {
				t.Fatalf("got paused=%v canceled=%v, want paused=%v canceled=%v", paused, canceled, tc.wantPaused, tc.wantCanceld)
			}
		})
	}
}

func TestSplitDualStreamFormats(t *testing.T) {
	v, a, ok := splitDualStreamFormats(core.MediaOptions{Preset: core.PresetBest})
	if !ok || v != "bv*[height<=2160]/bv*" || a != "ba" {
		t.Fatalf("PresetBest: got (%q, %q, %v)", v, a, ok)
	}
	v, a, ok = splitDualStreamFormats(core.MediaOptions{Preset: core.Preset1080p})
	if !ok || v != "bv*[height<=1080]/bv*" || a != "ba" {
		t.Fatalf("Preset1080p: got (%q, %q, %v)", v, a, ok)
	}
	v, a, ok = splitDualStreamFormats(core.MediaOptions{Preset: core.Preset720p})
	if !ok || v != "bv*[height<=720]/bv*" || a != "ba" {
		t.Fatalf("Preset720p: got (%q, %q, %v)", v, a, ok)
	}
	v, a, ok = splitDualStreamFormats(core.MediaOptions{Preset: core.PresetCustom, FormatID: "137+140"})
	if !ok || v != "137" || a != "140" {
		t.Fatalf("PresetCustom: got (%q, %q, %v)", v, a, ok)
	}
	if _, _, ok := splitDualStreamFormats(core.MediaOptions{Preset: core.PresetBest, Playlist: true}); ok {
		t.Fatal("expected playlist not to split")
	}
	if _, _, ok := splitDualStreamFormats(core.MediaOptions{Preset: core.PresetAudio}); ok {
		t.Fatal("expected audio preset not to split")
	}
}

func TestMergedOutputPath(t *testing.T) {
	got := mergedOutputPath("/tmp/Video [abc].fvideo.mp4", "/tmp/Video [abc].faudio.m4a")
	if got != "/tmp/Video [abc].mkv" {
		t.Fatalf("got %q, want /tmp/Video [abc].mkv", got)
	}
	gotSame := mergedOutputPath("/tmp/clip.mkv", "/tmp/clip.m4a")
	if gotSame != "/tmp/clip.merged.mkv" {
		t.Fatalf("got %q, want /tmp/clip.merged.mkv", gotSame)
	}
}

func TestScanLinesOrCR(t *testing.T) {
	var lines []string
	scanLines(strings.NewReader("line1\rline2\r\nline3\nline4"), func(line string) {
		lines = append(lines, line)
	}, nil)
	want := []string{"line1", "line2", "line3", "line4"}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("got %q, want %q", lines, want)
	}
}

func TestScanOutputRecoversAfterOversizedLine(t *testing.T) {
	var content strings.Builder
	content.WriteString(strings.Repeat("x", scannerMaxBufSize+4096))
	content.WriteString("\n")
	content.WriteString(core.ProgressPrefix + "downloading|10|100|0|0|0|0|1|Title\n")
	content.WriteString(core.FilePrefix + "/tmp/video.mp4\n")

	var progress []core.YtDlpProgress
	var files []string
	scanOutput(strings.NewReader(content.String()), Callbacks{
		OnProgress: func(p core.YtDlpProgress) { progress = append(progress, p) },
		OnFile:     func(path string) { files = append(files, path) },
	})

	if len(progress) != 1 || progress[0].Status != "downloading" || progress[0].Title != "Title" {
		t.Fatalf("expected progress line after oversized line, got %+v", progress)
	}
	if !reflect.DeepEqual(files, []string{"/tmp/video.mp4"}) {
		t.Fatalf("expected file line after oversized line, got %q", files)
	}
}

func TestRunnerCompletesWhenGrandchildHoldsPipe(t *testing.T) {
	dir := t.TempDir()
	fakeYtDlp := writeFakeScript(t, dir, "yt-dlp", `#!/bin/sh
sleep 30 &
exit 0
`)
	r := NewRunner(fakeYtDlp, "ffmpeg", "")
	start := time.Now()
	h, err := r.Start(context.Background(), core.Download{
		Source: "https://example.com/watch?v=pipe",
		Dir:    dir,
		Media:  core.MediaOptions{Preset: core.PresetBest},
	}, core.Config{}, false, Callbacks{})
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	_ = h.Wait()
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("completion blocked on grandchild-held pipe: %v", elapsed)
	}
}

func TestFinalizeStreamsRequiresBothOutputFiles(t *testing.T) {
	p := &parallelStreams{}
	_, _, err := p.finalizeStreams("/tmp/video.fvideo.mp4", "", nil, false, false)
	if err == nil || !strings.Contains(err.Error(), "stream output files") {
		t.Fatalf("expected missing output files error, got %v", err)
	}
}

func TestParallelStreamsCancelSiblingOnError(t *testing.T) {
	dir := t.TempDir()
	fakeYtDlp := writeFakeScript(t, dir, "yt-dlp", `#!/bin/sh
for arg in "$@"; do
  if [ "$arg" = "ba" ]; then
    echo "network error" >&2
    exit 1
  fi
done
sleep 30
`)
	fakeFFmpeg := writeFakeScript(t, dir, "ffmpeg", "#!/bin/sh\nexit 0\n")
	r := NewRunner(fakeYtDlp, fakeFFmpeg, "")

	start := time.Now()
	var (
		doneMu       sync.Mutex
		doneErr      error
		doneCanceled bool
	)
	h, err := r.Start(context.Background(), core.Download{
		Source: "https://example.com/watch?v=err",
		Dir:    dir,
		Media:  core.MediaOptions{Preset: core.PresetBest},
	}, core.Config{}, false, Callbacks{
		OnDone: func(err error, _ bool, canceled bool) {
			doneMu.Lock()
			doneErr = err
			doneCanceled = canceled
			doneMu.Unlock()
		},
	})
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	_ = h.Wait()
	if time.Since(start) > 5*time.Second {
		t.Fatalf("sibling stream was not canceled promptly: took %v", time.Since(start))
	}
	doneMu.Lock()
	defer doneMu.Unlock()
	if doneErr == nil {
		t.Fatal("expected non-nil error when audio stream fails")
	}
	if doneCanceled {
		t.Fatal("expected canceled=false when sibling aborted due to error")
	}
}

func TestParallelStreamsCancelDuringFFmpegMerge(t *testing.T) {
	dir := t.TempDir()
	vFile := filepath.Join(dir, "clip.fvideo.mp4")
	aFile := filepath.Join(dir, "clip.faudio.m4a")
	_ = os.WriteFile(vFile, []byte("v"), 0o600)
	_ = os.WriteFile(aFile, []byte("a"), 0o600)

	mergeStarted := filepath.Join(dir, "merge.started")
	fakeYtDlp := writeFakeScript(t, dir, "yt-dlp", `#!/bin/sh
for arg in "$@"; do
  if [ "$arg" = "ba" ]; then
    printf 'DLBITS_FILE|`+aFile+`\n'
    exit 0
  fi
done
printf 'DLBITS_FILE|`+vFile+`\n'
exit 0
`)
	fakeFFmpeg := writeFakeScript(t, dir, "ffmpeg", `#!/bin/sh
printf '1\n' > "`+mergeStarted+`"
sleep 30
`)
	r := NewRunner(fakeYtDlp, fakeFFmpeg, "")

	var (
		mu           sync.Mutex
		doneCanceled bool
	)
	h, err := r.Start(context.Background(), core.Download{
		Source: "https://example.com/watch?v=merge",
		Dir:    dir,
		Media:  core.MediaOptions{Preset: core.PresetBest},
	}, core.Config{}, false, Callbacks{
		OnDone: func(_ error, _ bool, canceled bool) {
			mu.Lock()
			doneCanceled = canceled
			mu.Unlock()
		},
	})
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if _, statErr := os.Stat(mergeStarted); statErr == nil {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if _, statErr := os.Stat(mergeStarted); statErr != nil {
		t.Fatal("timed out waiting for ffmpeg merge to start")
	}

	if err := h.Cancel(); err != nil {
		t.Fatalf("Cancel during merge: %v", err)
	}
	_ = h.Wait()

	mu.Lock()
	defer mu.Unlock()
	if !doneCanceled {
		t.Fatal("expected canceled=true when canceled during ffmpeg merge")
	}
}

func TestIsFormatUnavailableLine(t *testing.T) {
	cases := []struct {
		line string
		want bool
	}{
		{"ERROR: Requested format is not available", true},
		{"ERROR: no video formats found", true},
		{"ERROR: No audio formats found", true},
		{"ERROR: no formats found", true},
		{"ERROR: network error", false},
	}
	for _, tc := range cases {
		if got := isFormatUnavailableLine(tc.line); got != tc.want {
			t.Errorf("isFormatUnavailableLine(%q) = %v, want %v", tc.line, got, tc.want)
		}
	}
}

func TestParseFFmpegMergeProgress(t *testing.T) {
	dur, ok := parseFFmpegDurationUs("  Duration: 00:02:10.50, start: 0.000000, bitrate: 1200 kb/s")
	if !ok || dur != 130_500_000 {
		t.Fatalf("parseFFmpegDurationUs: got (%d, %v), want (130500000, true)", dur, ok)
	}
	if _, ok := parseFFmpegDurationUs("no duration here"); ok {
		t.Fatal("expected false when Duration missing")
	}

	outUs, ok := parseFFmpegOutTimeUs("out_time_us=65250000")
	if !ok || outUs != 65_250_000 {
		t.Fatalf("parseFFmpegOutTimeUs: got (%d, %v), want (65250000, true)", outUs, ok)
	}
	if pct, ok := calcMergePercent(outUs, dur); !ok || pct != 50 {
		t.Fatalf("calcMergePercent: got (%d, %v), want (50, true)", pct, ok)
	}
	if pct, ok := calcMergePercent(dur*2, dur); !ok || pct != 100 {
		t.Fatalf("calcMergePercent clamp: got (%d, %v), want (100, true)", pct, ok)
	}
}

func TestParallelStreamsFallbackOnFormatUnavailable(t *testing.T) {
	cases := []struct {
		name    string
		format  string
		message string
	}{
		{"video format unavailable", "bv*[height<=2160]/bv*", "Requested format is not available"},
		{"audio format unavailable", "ba", "No audio formats found"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			fallbackFile := filepath.Join(dir, "fallback.mp4")
			fakeYtDlp := writeFakeScript(t, dir, "yt-dlp", `#!/bin/sh
for arg in "$@"; do
  case "$arg" in
    "`+tc.format+`")
      echo "`+tc.message+`" >&2
      exit 1
      ;;
    "bv*[height<=2160]/bv*"|"ba")
      sleep 30
      ;;
  esac
done
printf 'DLBITS_FILE|`+fallbackFile+`\n'
exit 0
`)
			fakeFFmpeg := writeFakeScript(t, dir, "ffmpeg", "#!/bin/sh\nexit 0\n")
			r := NewRunner(fakeYtDlp, fakeFFmpeg, "")

			var (
				mu            sync.Mutex
				doneErr       error
				doneFile      string
				fallbackLog   bool
				subfilesReset bool
			)
			h, err := r.Start(context.Background(), core.Download{
				Source: "https://example.com/watch?v=fallback",
				Dir:    dir,
				Media:  core.MediaOptions{Preset: core.PresetBest},
			}, core.Config{}, false, Callbacks{
				OnFile: func(path string) {
					mu.Lock()
					doneFile = path
					mu.Unlock()
				},
				OnLog: func(line string) {
					if strings.Contains(line, "Retrying download as a single stream") {
						mu.Lock()
						fallbackLog = true
						mu.Unlock()
					}
				},
				OnSubfiles: func(subs []core.Subfile) {
					if len(subs) == 0 {
						mu.Lock()
						subfilesReset = true
						mu.Unlock()
					}
				},
				OnDone: func(err error, _ bool, _ bool) {
					mu.Lock()
					doneErr = err
					mu.Unlock()
				},
			})
			if err != nil {
				t.Fatalf("Start failed: %v", err)
			}
			_ = h.Wait()

			mu.Lock()
			defer mu.Unlock()
			if doneErr != nil {
				t.Fatalf("expected fallback to succeed, got %v", doneErr)
			}
			if doneFile != fallbackFile {
				t.Fatalf("expected fallback file %q, got %q", fallbackFile, doneFile)
			}
			if !fallbackLog || !subfilesReset {
				t.Fatalf("expected fallback log and subfiles reset, got log=%v reset=%v", fallbackLog, subfilesReset)
			}
		})
	}
}

func TestParallelStreamsDoesNotLatch100BeforeBothTotalsKnown(t *testing.T) {
	var snapshots []core.YtDlpProgress
	p := &parallelStreams{
		subs: []core.Subfile{
			{ID: "video", Kind: "video", Status: core.StatusActive},
			{ID: "audio", Kind: "audio", Status: core.StatusActive},
		},
		cb: Callbacks{
			OnProgress: func(progress core.YtDlpProgress) {
				snapshots = append(snapshots, progress)
			},
		},
	}

	p.onChildProgress(1, core.YtDlpProgress{
		Status:          "finished",
		DownloadedBytes: 2_000_000,
		TotalBytes:      2_000_000,
		Progress:        100,
	})
	if len(snapshots) != 1 {
		t.Fatalf("expected 1 snapshot, got %d", len(snapshots))
	}
	if snapshots[0].Progress != 0 || snapshots[0].TotalBytes != 0 {
		t.Fatalf("expected indeterminate snapshot before video total is known, got %+v", snapshots[0])
	}

	p.onChildProgress(0, core.YtDlpProgress{
		Status:          "downloading",
		DownloadedBytes: 1_000_000,
		TotalBytes:      98_000_000,
		Progress:        1.02,
	})
	if len(snapshots) != 2 {
		t.Fatalf("expected 2 snapshots, got %d", len(snapshots))
	}
	if snapshots[1].TotalBytes != 100_000_000 {
		t.Fatalf("expected combined total 100000000, got %d", snapshots[1].TotalBytes)
	}
	if snapshots[1].Progress < 2.9 || snapshots[1].Progress > 3.1 {
		t.Fatalf("expected combined progress ~3%%, got %f", snapshots[1].Progress)
	}
}
