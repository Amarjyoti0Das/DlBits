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
	"syscall"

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

func parseFFmpegDurationUs(line string) (int64, bool) {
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

func parseFFmpegOutTimeUs(line string) (int64, bool) {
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

func calcMergePercent(outTimeUs, totalDurationUs int64) (int, bool) {
	if totalDurationUs <= 0 || outTimeUs < 0 {
		return 0, false
	}
	pct := int((float64(outTimeUs) / float64(totalDurationUs)) * 100.0)
	if pct < 0 {
		pct = 0
	} else if pct > 100 {
		pct = 100
	}
	return pct, true
}

func runFFmpegMerge(ctx context.Context, ffmpegPath, videoFile, audioFile, mergedPath string, onLog func(string)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	outBuf := procutil.NewLimitedBuffer(maxMergeOutputBytes)
	cmd := exec.Command(ffmpegPath, "-y", "-nostats", "-progress", "pipe:1", "-i", videoFile, "-i", audioFile, "-c", "copy", mergedPath)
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
		stateMu    sync.Mutex
		durationUs int64
		lastPct    = -1
		wg         sync.WaitGroup
	)
	if stderrPipe != nil {
		wg.Add(1)
		go func(r io.Reader) {
			defer wg.Done()
			scanBoundedLines(r, func(line string) {
				_, _ = outBuf.Write([]byte(line + "\n"))
				if d, ok := parseFFmpegDurationUs(line); ok {
					stateMu.Lock()
					if d > durationUs {
						durationUs = d
					}
					stateMu.Unlock()
				}
			})
		}(stderrPipe)
	}
	if stdoutPipe != nil {
		wg.Add(1)
		go func(r io.Reader) {
			defer wg.Done()
			scanBoundedLines(r, func(line string) {
				if outUs, ok := parseFFmpegOutTimeUs(line); ok && onLog != nil {
					stateMu.Lock()
					d := durationUs
					prev := lastPct
					stateMu.Unlock()
					if pct, ok := calcMergePercent(outUs, d); ok && pct != prev {
						stateMu.Lock()
						lastPct = pct
						stateMu.Unlock()
						onLog(fmt.Sprintf("Merging audio and video... %d%%", pct))
					}
				}
			})
		}(stdoutPipe)
	}

	pgid := cmd.Process.Pid
	waitDone := make(chan struct{})
	watcherDone := make(chan struct{})
	go func() {
		defer close(watcherDone)
		select {
		case <-ctx.Done():
			procutil.TerminateGroup(pgid, waitDone, signalGracePeriod, syscall.SIGTERM, syscall.SIGKILL)
		case <-waitDone:
		}
	}()
	wg.Wait()
	waitErr := cmd.Wait()
	close(waitDone)
	<-watcherDone
	if waitErr != nil {
		tail := core.SanitizeText(strings.TrimSpace(string(outBuf.Bytes())))
		if tail != "" {
			return fmt.Errorf("ffmpeg merge failed: %w: %s", waitErr, tail)
		}
		return fmt.Errorf("ffmpeg merge failed: %w", waitErr)
	}
	return nil
}

func mergedOutputPath(videoFile, audioFile string) string {
	dir := filepath.Dir(videoFile)
	base := filepath.Base(videoFile)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	if idx := strings.LastIndex(stem, ".f"); idx > 0 {
		stem = stem[:idx]
	}
	out := filepath.Join(dir, stem+".mkv")
	if out == filepath.Clean(videoFile) || out == filepath.Clean(audioFile) {
		out = filepath.Join(dir, stem+".merged.mkv")
	}
	return out
}
