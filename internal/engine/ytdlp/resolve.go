package ytdlp

import (
	"context"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/procutil"
)

const versionProbeTimeout = core.DefaultRPCTimeout

func resolveEnvOrLookPath(envKey, fallback string) (string, error) {
	if candidate := procutil.ResolveEnvFile(envKey); candidate != "" {
		return candidate, nil
	}
	return procutil.LookPath(fallback)
}

func (r *Runner) resolveYtDlp() (string, []string, error) {
	pyBin := procutil.ResolveEnvFile(core.EnvPythonBin)
	script := procutil.ResolveEnvFile(core.EnvYtDlpScript)
	if pyBin != "" && script != "" {
		return pyBin, []string{"-u", script}, nil
	}
	binPath, err := procutil.LookPath(r.ytDlpBin)
	if err != nil {
		return "", nil, err
	}
	return binPath, nil, nil
}

func (r *Runner) FFmpegPath() (string, error) {
	return r.resolveFFmpeg()
}

func (r *Runner) resolveFFmpeg() (string, error) {
	return resolveEnvOrLookPath(core.EnvFFmpegBin, r.ffmpegBin)
}

func (r *Runner) resolveAria2() (string, error) {
	return procutil.ResolveAria2Bin(r.aria2Bin)
}

func probeVersion(bin string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), versionProbeTimeout)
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

func (r *Runner) ytdlpCacheKey(bin string, prefixArgs []string) string {
	cacheKey := "ytdlp:" + bin + ":" + strings.Join(prefixArgs, ":")
	target := bin
	if len(prefixArgs) > 0 {
		target = prefixArgs[len(prefixArgs)-1]
	}
	if sig := procutil.StatCacheKey(target); sig != "" {
		cacheKey = "ytdlp:" + strings.Join(prefixArgs, ":") + ":" + sig
	}
	return cacheKey
}

func (r *Runner) ffmpegCacheKey(bin string) string {
	cacheKey := "ffmpeg:" + bin
	if sig := procutil.StatCacheKey(bin); sig != "" {
		cacheKey = "ffmpeg:" + sig
	}
	return cacheKey
}

func (r *Runner) cachedVersion(key string) string {
	r.verMu.Lock()
	defer r.verMu.Unlock()
	return r.verCache[key]
}

func (r *Runner) checkHealth(probeVersions bool) (ytDlpOK bool, ytDlpMsg string, ffmpegOK bool, ffmpegMsg string, aria2BinOK bool) {
	if bin, prefixArgs, err := r.resolveYtDlp(); err != nil {
		if reason := strings.TrimSpace(os.Getenv(core.EnvYtDlpError)); reason != "" {
			ytDlpMsg = reason
		} else {
			ytDlpMsg = "yt-dlp binary not found"
		}
	} else {
		ytDlpOK = true
		cacheKey := r.ytdlpCacheKey(bin, prefixArgs)
		ver := r.cachedVersion(cacheKey)
		if ver == "" && probeVersions {
			verArgs := slices.Concat(prefixArgs, []string{"--version"})
			ver = r.cachedProbeVersion(cacheKey, bin, verArgs...)
		}
		if ver != "" {
			ytDlpMsg = ver
		} else {
			ytDlpMsg = "ok"
		}
	}
	if bin, err := r.resolveFFmpeg(); err != nil {
		ffmpegMsg = "ffmpeg binary not found (merging/audio extraction limited)"
	} else {
		ffmpegOK = true
		cacheKey := r.ffmpegCacheKey(bin)
		line := r.cachedVersion(cacheKey)
		if line == "" && probeVersions {
			line = r.cachedProbeVersion(cacheKey, bin, "-version")
		}
		if line != "" {
			ffmpegMsg = parseFFmpegVersion(line)
		} else {
			ffmpegMsg = "ok"
		}
	}
	if _, err := r.resolveAria2(); err == nil {
		aria2BinOK = true
	}
	return ytDlpOK, ytDlpMsg, ffmpegOK, ffmpegMsg, aria2BinOK
}

func (r *Runner) CheckHealthFast() (ytDlpOK bool, ytDlpMsg string, ffmpegOK bool, ffmpegMsg string, aria2BinOK bool) {
	return r.checkHealth(false)
}

func (r *Runner) CheckHealth() (ytDlpOK bool, ytDlpMsg string, ffmpegOK bool, ffmpegMsg string, aria2BinOK bool) {
	return r.checkHealth(true)
}
