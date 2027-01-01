package ytdlp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/procutil"
)

const (
	probeRetryDelay     = 500 * time.Millisecond
	probeMinRetryBudget = 10 * time.Second
)

var transientProbeErrorMarkers = []string{
	"deadline exceeded",
	"timed out",
	"timeout",
	"temporary failure",
	"connection reset",
	"connection refused",
	"broken pipe",
	"unexpected eof",
	"tls handshake",
	"unable to download webpage",
	"http error 429",
	"http error 500",
	"http error 502",
	"http error 503",
	"http error 504",
	"remote end closed connection",
}

func isTransientProbeError(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) {
		return false
	}
	msg := strings.ToLower(err.Error())
	for _, marker := range transientProbeErrorMarkers {
		if strings.Contains(msg, marker) {
			return true
		}
	}
	return false
}

func (r *Runner) runProbeCommand(ctx context.Context, rawURL, label, kind string, baseFlags []string, cfg core.Config) (string, []byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	target, err := normalizeAndValidateSource(rawURL, label)
	if err != nil {
		return "", nil, err
	}
	raw, err := r.runProbeCommandWithInput(ctx, label, kind, baseFlags, cfg, "--", target)
	if err != nil {
		return "", nil, err
	}
	return target, raw, nil
}

func (r *Runner) runProbeInfoJSON(ctx context.Context, infoPath, label, kind string, baseFlags []string, cfg core.Config) ([]byte, error) {
	if strings.TrimSpace(infoPath) == "" {
		return nil, errors.New("info json path cannot be empty")
	}
	return r.runProbeCommandWithInput(ctx, label, kind, baseFlags, cfg, "--load-info-json", infoPath)
}

func (r *Runner) runProbeCommandWithInput(ctx context.Context, label, kind string, baseFlags []string, cfg core.Config, inputArgs ...string) ([]byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	binPath, prefixArgs, err := r.resolveYtDlp()
	if err != nil {
		return nil, fmt.Errorf("yt-dlp binary not found: %w", err)
	}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, probeTimeout)
		defer cancel()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	args, err := appendProbeOptions(baseFlags, cfg.YtDlpCookiesFile, cfg.ProxyURL, cfg.UserAgent)
	if err != nil {
		return nil, err
	}
	if arg := r.cachedJSRuntimeArg(); arg != "" {
		args = append(args, arg)
	}
	args = append(args, inputArgs...)

	stdout := procutil.NewLimitedBuffer(maxProbeStdoutBytes)
	stderr := procutil.NewTailBuffer(maxProbeStderrBytes)
	cmd := exec.Command(binPath, slices.Concat(prefixArgs, args)...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	procutil.ConfigureGroup(cmd)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start yt-dlp %s: %w", kind, err)
	}
	waitErr := waitWithContextCancel(ctx, cmd)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, fmt.Errorf("yt-dlp %s canceled: %w", kind, ctxErr)
	}
	if waitErr != nil {
		if tail := stderr.String(); tail != "" {
			return nil, fmt.Errorf("yt-dlp %s failed: %w: %s", kind, waitErr, tail)
		}
		return nil, fmt.Errorf("yt-dlp %s failed: %w", kind, waitErr)
	}
	if stdout.Overflowed() {
		return nil, fmt.Errorf("yt-dlp %s output exceeded %d byte limit", kind, maxProbeStdoutBytes)
	}
	return stdout.Bytes(), nil
}

func (r *Runner) Probe(ctx context.Context, rawURL string, cfg core.Config) (core.ProbeResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	target, err := normalizeAndValidateSource(rawURL, "probe URL")
	if err != nil {
		return core.ProbeResult{}, err
	}
	if err := ctx.Err(); err != nil {
		return core.ProbeResult{}, err
	}
	if cached, ok := r.cachedProbeJSON(target, cfg.YtDlpCookiesFile, cfg.ProxyURL, cfg.UserAgent); ok {
		if res, err := core.ParseYtDlpProbeJSON(cached); err == nil {
			return res, nil
		}
	}
	key := probeCacheKey(target, cfg.YtDlpCookiesFile, cfg.ProxyURL, cfg.UserAgent)
	r.probeFlightMu.Lock()
	if r.probeFlights == nil {
		r.probeFlights = make(map[string]*probeFlight)
	}
	if existing, ok := r.probeFlights[key]; ok {
		r.probeFlightMu.Unlock()
		select {
		case <-existing.done:
			return existing.res, existing.err
		case <-ctx.Done():
			return core.ProbeResult{}, ctx.Err()
		}
	}
	flight := &probeFlight{done: make(chan struct{})}
	r.probeFlights[key] = flight
	r.probeFlightMu.Unlock()

	defer func() {
		r.probeFlightMu.Lock()
		delete(r.probeFlights, key)
		r.probeFlightMu.Unlock()
		close(flight.done)
	}()

	probeCtx, probeCancel := context.WithTimeout(context.Background(), probeTimeout)
	defer probeCancel()

	playlistFlag := "--no-playlist"
	if core.IsPlaylistURL(target) {
		playlistFlag = "--flat-playlist"
	}
	var raw []byte
	for attempt := 0; attempt < 2; attempt++ {
		var probedTarget string
		probedTarget, raw, err = r.runProbeCommand(
			probeCtx,
			target,
			"probe URL",
			"probe",
			[]string{"--dump-single-json", "--no-warnings", playlistFlag, "--skip-download"},
			cfg,
		)
		if err == nil {
			target = probedTarget
			break
		}
		if attempt == 0 && isTransientProbeError(err) {
			if deadline, ok := probeCtx.Deadline(); ok && time.Until(deadline) >= probeMinRetryBudget {
				timer := time.NewTimer(probeRetryDelay)
				select {
				case <-timer.C:
				case <-probeCtx.Done():
					if !timer.Stop() {
						select {
						case <-timer.C:
						default:
						}
					}
					flight.err = err
					return core.ProbeResult{}, err
				}
				if probeCtx.Err() == nil {
					continue
				}
			}
		}
		break
	}
	if err != nil {
		flight.err = err
		return core.ProbeResult{}, err
	}
	res, err := core.ParseYtDlpProbeJSON(raw)
	if err == nil && !res.IsPlaylist && len(res.Formats) > 0 {
		r.cacheProbeJSON(target, cfg.YtDlpCookiesFile, cfg.ProxyURL, cfg.UserAgent, raw)
	}
	flight.res = res
	flight.err = err
	return res, err
}

func (r *Runner) ProbePlaylist(ctx context.Context, rawURL string, cfg core.Config) (core.PlaylistProbeResult, error) {
	_, raw, err := r.runProbeCommand(
		ctx,
		rawURL,
		"playlist URL",
		"playlist probe",
		[]string{"--flat-playlist", "--dump-single-json", "--no-warnings", "--skip-download"},
		cfg,
	)
	if err != nil {
		return core.PlaylistProbeResult{}, err
	}
	return parsePlaylistProbeJSON(raw)
}

func parsePlaylistProbeJSON(raw []byte) (core.PlaylistProbeResult, error) {
	var payload struct {
		Title      string `json:"title"`
		WebpageURL string `json:"webpage_url"`
		Entries    []struct {
			ID           string  `json:"id"`
			Title        string  `json:"title"`
			URL          string  `json:"url"`
			WebpageURL   string  `json:"webpage_url"`
			ExtractorKey string  `json:"ie_key"`
			Duration     float64 `json:"duration"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return core.PlaylistProbeResult{}, fmt.Errorf("parse playlist probe json: %w", err)
	}
	out := core.PlaylistProbeResult{
		Title:   core.SanitizeText(payload.Title),
		URL:     core.SanitizeText(payload.WebpageURL),
		Entries: make([]core.PlaylistEntry, 0, len(payload.Entries)),
	}
	for i, e := range payload.Entries {
		entryURL := strings.TrimSpace(e.WebpageURL)
		if entryURL == "" {
			entryURL = strings.TrimSpace(e.URL)
		}
		out.Entries = append(out.Entries, core.PlaylistEntry{
			Index:        i + 1,
			ID:           core.SanitizeText(e.ID),
			Title:        core.SanitizeText(e.Title),
			URL:          core.SanitizeText(entryURL),
			ExtractorKey: core.SanitizeText(e.ExtractorKey),
			Duration:     e.Duration,
		})
	}
	return out, nil
}

func validateControlFree(label, value string) error {
	if core.HasControlRune(value) {
		return fmt.Errorf("%s contains invalid control characters", label)
	}
	return nil
}
