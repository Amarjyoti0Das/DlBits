package ytdlp

import (
	"context"
	"fmt"
	"net/http"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/procutil"
)

const (
	ytDlpLatestReleaseURL  = "https://github.com/yt-dlp/yt-dlp/releases/latest"
	ytDlpCheckTimeout      = 10 * time.Second
	ytDlpUpdateTimeout     = 120 * time.Second
	maxUpdateOutputBytes   = 64 * 1024
	ytDlpReleaseTagMarker  = "/releases/tag/"
	ytDlpManagedByPkgMsg   = "yt-dlp is managed by your package manager; update it using your system package manager"
	ytDlpAlreadyUpToDate   = "yt-dlp is already up to date"
	ytDlpUpdateFailedLabel = "yt-dlp update failed"
)

func parseReleaseTagFromLocation(location string) (string, error) {
	idx := strings.Index(location, ytDlpReleaseTagMarker)
	if idx < 0 {
		return "", fmt.Errorf("unexpected release redirect location: %s", core.SanitizeText(location))
	}
	tag := location[idx+len(ytDlpReleaseTagMarker):]
	if cut := strings.IndexAny(tag, "?#/ "); cut >= 0 {
		tag = tag[:cut]
	}
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return "", fmt.Errorf("empty release tag in redirect location")
	}
	return core.SanitizeText(tag), nil
}

func checkLatestVersionFromURL(ctx context.Context, targetURL string) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	reqCtx, cancel := context.WithTimeout(ctx, ytDlpCheckTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodHead, targetURL, nil)
	if err != nil {
		return "", fmt.Errorf("build yt-dlp version check request: %w", err)
	}
	client := &http.Client{
		Timeout: ytDlpCheckTimeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("check latest yt-dlp version: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 300 || resp.StatusCode >= 400 {
		return "", fmt.Errorf("unexpected status %d checking latest yt-dlp release", resp.StatusCode)
	}
	loc := strings.TrimSpace(resp.Header.Get("Location"))
	if loc == "" {
		return "", fmt.Errorf("missing Location header checking latest yt-dlp release")
	}
	return parseReleaseTagFromLocation(loc)
}

func (r *Runner) CheckLatestVersion(ctx context.Context) (string, error) {
	return checkLatestVersionFromURL(ctx, ytDlpLatestReleaseURL)
}

func classifyUpdateOutput(output string, runErr error) (updated bool, message string, err error) {
	trimmed := strings.TrimSpace(output)
	lower := strings.ToLower(trimmed)

	managedMarkers := []string{
		"installed yt-dlp with",
		"package manager",
		"you installed yt-dlp with pip",
		"cannot update",
		"unable to update",
		"permission denied",
		"read-only file system",
		"read-only filesystem",
		"self-update",
		"disabled at compile time",
		"update through your package",
		"use your package manager",
		"brew upgrade",
		"pacman -syu",
		"apt upgrade",
		"dnf upgrade",
	}
	for _, marker := range managedMarkers {
		if strings.Contains(lower, marker) {
			return false, ytDlpManagedByPkgMsg, nil
		}
	}

	if strings.Contains(lower, "is up to date") || strings.Contains(lower, "already up-to-date") {
		return false, ytDlpAlreadyUpToDate, nil
	}

	if strings.Contains(lower, "updated yt-dlp to") {
		line := extractMatchingLine(trimmed, "updated yt-dlp to")
		if line == "" {
			line = "yt-dlp updated"
		}
		return true, line, nil
	}

	if runErr != nil {
		if trimmed != "" {
			return false, ytDlpUpdateFailedLabel + ": " + firstNonEmptyLine(trimmed), runErr
		}
		return false, ytDlpUpdateFailedLabel + ": " + core.SanitizeText(runErr.Error()), runErr
	}

	if trimmed != "" {
		return false, firstNonEmptyLine(trimmed), nil
	}
	return false, ytDlpAlreadyUpToDate, nil
}

func extractMatchingLine(text, substrLower string) string {
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.Contains(strings.ToLower(trimmed), substrLower) {
			return core.SanitizeText(trimmed)
		}
	}
	return ""
}

func firstNonEmptyLine(text string) string {
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			return core.SanitizeText(trimmed)
		}
	}
	return ""
}

func (r *Runner) clearVersionCache() {
	r.verMu.Lock()
	r.verCache = nil
	r.verMu.Unlock()
}

func (r *Runner) Update(ctx context.Context) (updated bool, message string, err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	binPath, prefixArgs, err := r.resolveYtDlp()
	if err != nil {
		return false, "yt-dlp binary not found", fmt.Errorf("yt-dlp binary not found: %w", err)
	}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, ytDlpUpdateTimeout)
		defer cancel()
	}
	if err := ctx.Err(); err != nil {
		return false, "yt-dlp update canceled", err
	}

	args := slices.Concat(prefixArgs, []string{"-U"})
	stdout := procutil.NewTailBuffer(maxUpdateOutputBytes)
	stderr := procutil.NewTailBuffer(maxUpdateOutputBytes)
	cmd := exec.Command(binPath, args...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	procutil.ConfigureGroup(cmd)
	if err := cmd.Start(); err != nil {
		return false, ytDlpUpdateFailedLabel + ": " + core.SanitizeText(err.Error()), fmt.Errorf("start yt-dlp update: %w", err)
	}
	waitErr := waitWithContextCancel(ctx, cmd)
	r.clearVersionCache()

	if ctxErr := ctx.Err(); ctxErr != nil {
		return false, "yt-dlp update canceled", ctxErr
	}

	combined := strings.TrimSpace(stdout.String() + "\n" + stderr.String())
	return classifyUpdateOutput(combined, waitErr)
}
