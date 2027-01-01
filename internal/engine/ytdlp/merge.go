package ytdlp

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/procutil"
)

const maxMergeOutputBytes = 64 * 1024

func removeFiles(paths ...string) {
	for _, path := range paths {
		if path != "" {
			_ = os.Remove(path)
		}
	}
}

var ffmpegDurationRe = regexp.MustCompile(`Duration:\s*(\d+):(\d+):(\d+(?:\.\d+)?)`)

func parseFFmpegDurationMicros(line string) (int64, bool) {
	m := ffmpegDurationRe.FindStringSubmatch(line)
	if len(m) != 4 {
		return 0, false
	}
	h, err1 := strconv.ParseInt(m[1], 10, 64)
	min, err2 := strconv.ParseInt(m[2], 10, 64)
	sec, err3 := strconv.ParseFloat(m[3], 64)
	if err1 != nil || err2 != nil || err3 != nil {
		return 0, false
	}
	total := int64((float64(h*3600+min*60) + sec) * 1_000_000)
	if total <= 0 {
		return 0, false
	}
	return total, true
}

func parseFFmpegOutTimeMicros(line string) (int64, bool) {
	line = strings.TrimSpace(line)
	var raw string
	switch {
	case strings.HasPrefix(line, "out_time_us="):
		raw = strings.TrimPrefix(line, "out_time_us=")
	case strings.HasPrefix(line, "out_time_ms="):
		raw = strings.TrimPrefix(line, "out_time_ms=")
	default:
		return 0, false
	}
	v, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || v < 0 {
		return 0, false
	}
	return v, true
}

func calcMergePercent(outTimeMicros, totalDurationMicros int64) (int, bool) {
	if totalDurationMicros <= 0 || outTimeMicros < 0 {
		return 0, false
	}
	pct := core.ClampProgress((float64(outTimeMicros) / float64(totalDurationMicros)) * 100.0)
	return int(pct), true
}

func safeFFmpegPath(p string) string {
	if p != "" && !filepath.IsAbs(p) && strings.HasPrefix(p, "-") {
		return "." + string(os.PathSeparator) + p
	}
	return p
}

func MergeStreams(ctx context.Context, ffmpegPath, videoFile, audioFile, mergedPath string, onLog func(string)) error {
	return runFFmpegMerge(ctx, ffmpegPath, videoFile, audioFile, mergedPath, onLog)
}

func MergedOutputPath(videoFile, audioFile, outputExt string) string {
	return mergedOutputPath(videoFile, audioFile, outputExt)
}

func targetVideoExt(mergedPath string) string {
	return strings.TrimPrefix(strings.ToLower(filepath.Ext(mergedPath)), ".")
}

func ffmpegMergeArgs(videoFile, audioFile, mergedPath string, transcode bool) []string {
	args := []string{
		"-y", "-nostats", "-progress", "pipe:1",
		"-i", safeFFmpegPath(videoFile),
		"-i", safeFFmpegPath(audioFile),
	}
	ext := targetVideoExt(mergedPath)
	if !transcode {
		args = append(args, "-c", "copy")
		if ext == "mp4" {
			args = append(args, "-movflags", "+faststart")
		}
		return append(args, safeFFmpegPath(mergedPath))
	}
	switch ext {
	case "mp4":
		args = append(args, "-c:v", "libx264", "-preset", "veryfast", "-crf", "23", "-c:a", "aac", "-b:a", "192k", "-movflags", "+faststart")
	case "webm":
		args = append(args, "-c:v", "libvpx-vp9", "-crf", "32", "-b:v", "0", "-c:a", "libopus", "-b:a", "128k")
	default:
		args = append(args, "-c", "copy")
	}
	return append(args, safeFFmpegPath(mergedPath))
}

func shouldFallbackToTranscode(mergedPath string) bool {
	ext := targetVideoExt(mergedPath)
	return ext == "mp4" || ext == "webm"
}

func runFFmpegMerge(ctx context.Context, ffmpegPath, videoFile, audioFile, mergedPath string, onLog func(string)) error {
	if err := runFFmpegAttempt(ctx, ffmpegPath, videoFile, audioFile, mergedPath, false, onLog); err != nil {
		if ctx.Err() != nil || !shouldFallbackToTranscode(mergedPath) {
			return err
		}
		removeFiles(mergedPath)
		if onLog != nil {
			onLog(core.StatusMergingProgress + " (converting to " + targetVideoExt(mergedPath) + ")")
		}
		if transErr := runFFmpegAttempt(ctx, ffmpegPath, videoFile, audioFile, mergedPath, true, onLog); transErr != nil {
			removeFiles(mergedPath)
			return transErr
		}
	}
	return nil
}

func runFFmpegAttempt(ctx context.Context, ffmpegPath, videoFile, audioFile, mergedPath string, transcode bool, onLog func(string)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	outBuf := procutil.NewLimitedBuffer(maxMergeOutputBytes)
	cmd := exec.Command(ffmpegPath, ffmpegMergeArgs(videoFile, audioFile, mergedPath, transcode)...)
	stdoutPipe, stdoutErr := cmd.StdoutPipe()
	stderrPipe, stderrErr := cmd.StderrPipe()
	if stderrErr != nil && stdoutPipe != nil {
		_ = stdoutPipe.Close()
	}
	if stdoutErr != nil && stderrPipe != nil {
		_ = stderrPipe.Close()
	}
	if stdoutErr != nil || stderrErr != nil {
		cmd.Stdout = outBuf
		cmd.Stderr = outBuf
		stdoutPipe = nil
		stderrPipe = nil
	}
	procutil.ConfigureGroup(cmd)

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("ffmpeg merge failed: %w", err)
	}

	var (
		stateMu        sync.Mutex
		durationMicros int64
		lastPct        = -1
		wg             sync.WaitGroup
	)
	if stderrPipe != nil {
		wg.Add(1)
		go func(r io.Reader) {
			defer wg.Done()
			scanLines(r, func(line string) {
				_, _ = outBuf.Write([]byte(line + "\n"))
				if d, ok := parseFFmpegDurationMicros(line); ok {
					stateMu.Lock()
					if d > durationMicros {
						durationMicros = d
					}
					stateMu.Unlock()
				}
			}, nil)
		}(stderrPipe)
	}
	if stdoutPipe != nil {
		wg.Add(1)
		go func(r io.Reader) {
			defer wg.Done()
			scanLines(r, func(line string) {
				if outMicros, ok := parseFFmpegOutTimeMicros(line); ok && onLog != nil {
					stateMu.Lock()
					d := durationMicros
					prev := lastPct
					stateMu.Unlock()
					if pct, ok := calcMergePercent(outMicros, d); ok && pct != prev {
						stateMu.Lock()
						lastPct = pct
						stateMu.Unlock()
						onLog(fmt.Sprintf("%s %d%%", core.StatusMergingProgress, pct))
					}
				}
			}, nil)
		}(stdoutPipe)
	}

	waitErr := waitWithContextCancel(ctx, cmd)
	wg.Wait()
	if waitErr != nil {
		tail := core.SanitizeText(strings.TrimSpace(string(outBuf.Bytes())))
		if tail != "" {
			return fmt.Errorf("ffmpeg merge failed: %w: %s", waitErr, tail)
		}
		return fmt.Errorf("ffmpeg merge failed: %w", waitErr)
	}
	return nil
}

func mergedOutputPath(videoFile, audioFile, outputExt string) string {
	dir := filepath.Dir(videoFile)
	base := filepath.Base(videoFile)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	if idx := strings.LastIndex(stem, ".f"); idx > 0 {
		stem = stem[:idx]
	}
	targetExt := core.NormalizeVideoFormat(outputExt)
	out := filepath.Join(dir, stem+"."+targetExt)
	if out == filepath.Clean(videoFile) || out == filepath.Clean(audioFile) {
		out = filepath.Join(dir, stem+".merged."+targetExt)
	}
	return out
}
