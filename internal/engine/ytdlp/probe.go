package ytdlp

import (
	"context"
	"fmt"
	"os/exec"
	"slices"
	"unicode"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
	"github.com/Amarjyoti0Dev/DlBits/internal/engine/procutil"
)

func (r *Runner) Probe(ctx context.Context, rawURL string, cfg core.Config) (core.ProbeResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	target, err := normalizeAndValidateSource(rawURL, "probe URL")
	if err != nil {
		return core.ProbeResult{}, err
	}

	binPath, prefixArgs, err := r.resolveYtDlp()
	if err != nil {
		return core.ProbeResult{}, fmt.Errorf("yt-dlp binary not found: %w", err)
	}

	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, probeTimeout)
		defer cancel()
	}

	if err := ctx.Err(); err != nil {
		return core.ProbeResult{}, err
	}

	playlistFlag := "--no-playlist"
	if core.IsPlaylistURL(target) {
		playlistFlag = "--flat-playlist"
	}
	args, err := appendCommonOptions(
		[]string{"--dump-single-json", "--no-warnings", playlistFlag},
		cfg.YtDlpCookiesFile,
		cfg.ProxyURL,
		cfg.UserAgent,
	)
	if err != nil {
		return core.ProbeResult{}, err
	}
	if rt := r.cachedJSRuntime(); rt != "" {
		args = append(args, "--js-runtimes="+rt)
	}
	args = append(args, "--", target)

	stdout := procutil.NewLimitedBuffer(maxProbeStdoutBytes)
	stderr := procutil.NewTailBuffer(maxProbeStderrBytes)

	cmdArgs := slices.Concat(prefixArgs, args)
	cmd := exec.Command(binPath, cmdArgs...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	procutil.ConfigureGroup(cmd)

	if err := cmd.Start(); err != nil {
		return core.ProbeResult{}, fmt.Errorf("start yt-dlp probe: %w", err)
	}

	waitErr := waitWithContextCancel(ctx, cmd)

	if ctxErr := ctx.Err(); ctxErr != nil {
		return core.ProbeResult{}, fmt.Errorf("yt-dlp probe canceled: %w", ctxErr)
	}
	if waitErr != nil {
		errTail := stderr.String()
		if errTail != "" {
			return core.ProbeResult{}, fmt.Errorf("yt-dlp probe failed: %w: %s", waitErr, errTail)
		}
		return core.ProbeResult{}, fmt.Errorf("yt-dlp probe failed: %w", waitErr)
	}
	if stdout.Overflowed() {
		return core.ProbeResult{}, fmt.Errorf("yt-dlp probe output exceeded %d byte limit", maxProbeStdoutBytes)
	}

	return core.ParseYtDlpProbeJSON(stdout.Bytes())
}

func validateControlFree(label, value string) error {
	for _, r := range value {
		if unicode.IsControl(r) {
			return fmt.Errorf("%s contains invalid control characters", label)
		}
	}
	return nil
}
