package ytdlp

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
	"github.com/Amarjyoti0Dev/DlBits/internal/engine/procutil"
)

func isRegularFile(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func resolveEnvOrLookPath(envKey, fallback string) (string, error) {
	candidate := strings.TrimSpace(os.Getenv(envKey))
	if isRegularFile(candidate) {
		return candidate, nil
	}
	return procutil.LookPath(fallback)
}

func (r *Runner) resolveYtDlp() (string, []string, error) {
	pyBin := strings.TrimSpace(os.Getenv("DLBITS_PYTHON_BIN"))
	script := strings.TrimSpace(os.Getenv("DLBITS_YTDLP_SCRIPT"))
	if isRegularFile(pyBin) && isRegularFile(script) {
		return pyBin, []string{script}, nil
	}
	binPath, err := procutil.LookPath(r.ytdlpBin)
	if err != nil {
		return "", nil, err
	}
	return binPath, nil, nil
}

func (r *Runner) resolveFFmpeg() (string, error) {
	return resolveEnvOrLookPath("DLBITS_FFMPEG_BIN", r.ffmpegBin)
}

func (r *Runner) resolveAria2() (string, error) {
	return resolveEnvOrLookPath("DLBITS_ARIA2_BIN", r.aria2Bin)
}

func probeVersion(bin string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	line, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	return core.SanitizeText(strings.TrimSpace(line))
}

func parseFFmpegVersion(line string) string {
	const prefix = "ffmpeg version "
	if strings.HasPrefix(line, prefix) {
		rest := strings.TrimPrefix(line, prefix)
		ver, _, _ := strings.Cut(rest, " ")
		if ver != "" {
			return core.SanitizeText(ver)
		}
	}
	return core.SanitizeText(line)
}

func (r *Runner) cachedProbeVersion(key, bin string, args ...string) string {
	r.verMu.Lock()
	if ver, ok := r.verCache[key]; ok {
		r.verMu.Unlock()
		return ver
	}
	r.verMu.Unlock()
	ver := probeVersion(bin, args...)
	if ver != "" {
		r.verMu.Lock()
		if r.verCache == nil {
			r.verCache = make(map[string]string)
		}
		r.verCache[key] = ver
		r.verMu.Unlock()
	}
	return ver
}

func (r *Runner) CheckHealth() (ytdlpOK bool, ytdlpMsg string, ffmpegOK bool, ffmpegMsg string, aria2BinOK bool) {
	if bin, prefixArgs, err := r.resolveYtDlp(); err != nil {
		if reason := strings.TrimSpace(os.Getenv("DLBITS_YTDLP_ERROR")); reason != "" {
			ytdlpMsg = reason
		} else {
			ytdlpMsg = "yt-dlp binary not found"
		}
	} else {
		ytdlpOK = true
		verArgs := slices.Concat(prefixArgs, []string{"--version"})
		cacheKey := "ytdlp:" + bin + ":" + strings.Join(prefixArgs, ":")
		target := bin
		if len(prefixArgs) > 0 {
			target = prefixArgs[0]
		}
		if info, statErr := os.Stat(target); statErr == nil {
			cacheKey = fmt.Sprintf("%s:%d:%d", cacheKey, info.Size(), info.ModTime().UnixNano())
		}
		if ver := r.cachedProbeVersion(cacheKey, bin, verArgs...); ver != "" {
			ytdlpMsg = ver
		} else {
			ytdlpMsg = "ok"
		}
	}
	if bin, err := r.resolveFFmpeg(); err != nil {
		ffmpegMsg = "ffmpeg binary not found (merging/audio extraction limited)"
	} else {
		ffmpegOK = true
		if info, statErr := os.Stat(bin); statErr == nil {
			cacheKey := fmt.Sprintf("ffmpeg:%s:%d:%d", bin, info.Size(), info.ModTime().UnixNano())
			if line := r.cachedProbeVersion(cacheKey, bin, "-version"); line != "" {
				ffmpegMsg = parseFFmpegVersion(line)
			} else {
				ffmpegMsg = "ok"
			}
		} else if line := r.cachedProbeVersion("ffmpeg:"+bin, bin, "-version"); line != "" {
			ffmpegMsg = parseFFmpegVersion(line)
		} else {
			ffmpegMsg = "ok"
		}
	}
	if _, err := r.resolveAria2(); err == nil {
		aria2BinOK = true
	}
	return ytdlpOK, ytdlpMsg, ffmpegOK, ffmpegMsg, aria2BinOK
}
