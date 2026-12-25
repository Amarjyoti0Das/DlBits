package builtin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func (c *Client) runJob(ctx context.Context, entry *jobEntry, seq uint64) {
	defer c.wg.Done()
	defer func() {
		c.mu.Lock()
		if entry.runSeq == seq {
			entry.cancel = nil
			entry.running = false
		}
		c.scheduleLocked()
		c.mu.Unlock()
	}()

	var lastErr error
	var lastRetryAfter time.Duration
	for attempt := 0; attempt <= defaultMaxRetries; attempt++ {
		if ctx.Err() != nil {
			return
		}
		if attempt > 0 {
			var delay time.Duration
			if lastRetryAfter > 0 {
				delay = lastRetryAfter
			} else {
				backoff := time.Duration(1<<uint(attempt-1)) * time.Second
				if backoff > maxRetryBackoff {
					backoff = maxRetryBackoff
				}
				half := backoff / 2
				delay = half + time.Duration(rand.Int64N(int64(half)+1))
			}
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		}
		done, retryable, retryAfter, err := c.runAttempt(ctx, entry)
		if done {
			return
		}
		lastErr = err
		lastRetryAfter = retryAfter
		if !retryable || ctx.Err() != nil {
			break
		}
	}
	if lastErr != nil {
		c.handleRunError(ctx, entry, lastErr)
	}
}

func (c *Client) throttle(ctx context.Context, bytes int64) error {
	if bytes <= 0 {
		return nil
	}
	for {
		c.mu.Lock()
		bps := c.rateLimitBPS
		if bps <= 0 {
			c.mu.Unlock()
			return nil
		}
		wake := c.limiterWake
		now := time.Now()
		if c.limiterNext.Before(now) {
			c.limiterNext = now
		}
		delay := time.Duration(float64(bytes) / float64(bps) * float64(time.Second))
		target := c.limiterNext
		c.limiterNext = target.Add(delay)
		wait := time.Until(target)
		c.mu.Unlock()
		if wait <= 0 {
			return nil
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-wake:
			timer.Stop()
			continue
		case <-timer.C:
			return nil
		}
	}
}

func (c *Client) runAttempt(ctx context.Context, entry *jobEntry) (done bool, retryable bool, retryAfter time.Duration, err error) {
	c.mu.Lock()
	src := entry.dl.Source
	destPath := entry.destPath
	explicitOut := entry.explicitOut
	dir := entry.dl.Dir
	ua := c.userAgent
	httpClient := c.httpClient
	canResume := entry.started || entry.dl.CompletedBytes > 0
	etag := entry.etag
	lastModified := entry.lastModified
	c.mu.Unlock()

	if dir != "" {
		if mkErr := os.MkdirAll(dir, 0o755); mkErr != nil {
			return false, false, 0, mkErr
		}
	}

	var existing int64
	if canResume {
		if info, statErr := os.Stat(destPath); statErr == nil && !info.IsDir() {
			existing = info.Size()
		}
	}

	req, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, src, nil)
	if reqErr != nil {
		return false, false, 0, reqErr
	}
	if ua != "" {
		req.Header.Set("User-Agent", ua)
	}
	if existing > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", existing))
		if etag != "" {
			req.Header.Set("If-Range", etag)
		} else if lastModified != "" {
			req.Header.Set("If-Range", lastModified)
		}
	}

	resp, doErr := httpClient.Do(req)
	if doErr != nil {
		return false, true, 0, doErr
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusRequestedRangeNotSatisfiable && existing > 0 {
		done, retryable, err := c.handleRangeNotSatisfiable(ctx, entry, resp, existing)
		return done, retryable, 0, err
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		canRetry := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= http.StatusInternalServerError
		var wait time.Duration
		if canRetry {
			wait = parseRetryAfter(resp.Header.Get("Retry-After"), time.Now())
		}
		return false, canRetry, wait, fmt.Errorf("HTTP %d %s", resp.StatusCode, resp.Status)
	}

	flags, startOffset, total, resumeTruncate, negErr := negotiateTransferResponse(resp, existing)
	if negErr != nil {
		return false, false, 0, negErr
	}

	f, openErr := c.resolveDestFile(entry, resp, destPath, dir, explicitOut, startOffset, resumeTruncate, flags)
	if openErr != nil {
		return false, false, 0, openErr
	}
	closed := false
	defer func() {
		if !closed {
			_ = f.Close()
		}
	}()

	respETag := strings.TrimSpace(resp.Header.Get("ETag"))
	respLastMod := strings.TrimSpace(resp.Header.Get("Last-Modified"))

	c.mu.Lock()
	entry.started = true
	entry.dl.CompletedBytes = startOffset
	entry.dl.TotalBytes = total
	entry.lastBytes = startOffset
	entry.lastSample = time.Now()
	if resp.StatusCode == http.StatusOK {
		entry.etag = respETag
		entry.lastModified = respLastMod
	} else {
		if respETag != "" {
			entry.etag = respETag
		}
		if respLastMod != "" {
			entry.lastModified = respLastMod
		}
	}
	c.mu.Unlock()

	downloaded, retryable, copyErr := c.copyAndTrackProgress(ctx, entry, resp.Body, f, startOffset, total)
	if copyErr != nil {
		return false, retryable, 0, copyErr
	}

	closed = true
	if closeErr := f.Close(); closeErr != nil {
		return false, false, 0, closeErr
	}

	c.markTransferCompleted(ctx, entry, downloaded)
	return true, false, 0, nil
}

func (c *Client) handleRangeNotSatisfiable(ctx context.Context, entry *jobEntry, resp *http.Response, existing int64) (bool, bool, error) {
	total, ok := parseContentRangeTotal(resp.Header.Get("Content-Range"))
	if !ok || total != existing {
		return false, false, fmt.Errorf("HTTP %d %s: local file size %d does not match remote size", resp.StatusCode, resp.Status, existing)
	}
	c.mu.Lock()
	if ctx.Err() == nil && entry.dl.Status == core.StatusActive {
		entry.dl.CompletedBytes = existing
		entry.dl.TotalBytes = total
		entry.dl.Progress = 100
		entry.dl.DownloadSpeed = 0
		entry.dl.ETA = 0
		entry.dl.Status = core.StatusCompleted
		entry.dl.UpdatedAt = time.Now().UTC()
	}
	c.mu.Unlock()
	return true, false, nil
}

func negotiateTransferResponse(resp *http.Response, existing int64) (int, int64, int64, bool, error) {
	flags := os.O_CREATE | os.O_WRONLY
	var startOffset int64
	var total int64
	resumeTruncate := false
	if resp.StatusCode == http.StatusPartialContent {
		rangeStart, rangeTotal, ok := parseContentRangeStart(resp.Header.Get("Content-Range"))
		if !ok || rangeStart != existing {
			return 0, 0, 0, false, fmt.Errorf("unexpected Content-Range %q for resume offset %d", resp.Header.Get("Content-Range"), existing)
		}
		flags |= os.O_APPEND
		startOffset = existing
		if rangeTotal > 0 {
			total = rangeTotal
		} else if resp.ContentLength > 0 {
			total = existing + resp.ContentLength
		}
		return flags, startOffset, total, false, nil
	}
	if existing > 0 {
		flags |= os.O_TRUNC
		resumeTruncate = true
	} else {
		flags |= os.O_EXCL
	}
	if resp.ContentLength > 0 {
		total = resp.ContentLength
	}
	return flags, startOffset, total, resumeTruncate, nil
}

func (c *Client) resolveDestFile(entry *jobEntry, resp *http.Response, destPath, dir string, explicitOut bool, startOffset int64, resumeTruncate bool, flags int) (*os.File, error) {
	if !explicitOut && !resumeTruncate {
		if cd := resp.Header.Get("Content-Disposition"); cd != "" {
			if _, params, dispErr := mime.ParseMediaType(cd); dispErr == nil {
				if fn, ok := params["filename"]; ok {
					if clean := core.SanitizeFileName(fn); clean != "" && startOffset == 0 {
						destPath = filepath.Join(dir, clean)
					}
				}
			}
		}
	}
	if startOffset == 0 && !resumeTruncate {
		f, finalPath, openErr := openUniqueDestFile(destPath, flags, 0o644)
		if openErr != nil {
			return nil, openErr
		}
		c.mu.Lock()
		entry.destPath = finalPath
		entry.dl.Title = filepath.Base(finalPath)
		entry.dl.Files = []string{finalPath}
		c.mu.Unlock()
		return f, nil
	}
	return os.OpenFile(destPath, flags, 0o644)
}

func (c *Client) copyAndTrackProgress(ctx context.Context, entry *jobEntry, body io.Reader, f *os.File, startOffset, total int64) (int64, bool, error) {
	bufPtr := readBufferPool.Get().(*[]byte)
	buf := *bufPtr
	defer readBufferPool.Put(bufPtr)
	downloaded := startOffset
	lastUpdate := time.Now()
	for {
		n, readErr := body.Read(buf)
		if n > 0 {
			if _, writeErr := f.Write(buf[:n]); writeErr != nil {
				return downloaded, false, writeErr
			}
			downloaded += int64(n)
			if err := c.throttle(ctx, int64(n)); err != nil {
				return downloaded, false, err
			}
			if now := time.Now(); now.Sub(lastUpdate) >= progressUpdateInterval {
				c.updateProgress(ctx, entry, downloaded, total, now)
				lastUpdate = now
			}
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				break
			}
			return downloaded, true, readErr
		}
	}
	if total > 0 && downloaded < total {
		return downloaded, true, fmt.Errorf("incomplete transfer (%d of %d bytes): %w", downloaded, total, io.ErrUnexpectedEOF)
	}
	return downloaded, false, nil
}

func (c *Client) markTransferCompleted(ctx context.Context, entry *jobEntry, downloaded int64) {
	c.mu.Lock()
	if ctx.Err() == nil && entry.dl.Status == core.StatusActive {
		entry.dl.CompletedBytes = downloaded
		if entry.dl.TotalBytes <= 0 {
			entry.dl.TotalBytes = downloaded
		}
		entry.dl.Progress = 100
		entry.dl.DownloadSpeed = 0
		entry.dl.ETA = 0
		entry.dl.Status = core.StatusCompleted
		entry.dl.UpdatedAt = time.Now().UTC()
	}
	c.mu.Unlock()
}

func (c *Client) updateProgress(ctx context.Context, entry *jobEntry, downloaded, total int64, now time.Time) {
	if ctx.Err() != nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if ctx.Err() != nil || entry.dl.Status != core.StatusActive {
		return
	}
	entry.dl.CompletedBytes = downloaded
	if total > 0 {
		entry.dl.TotalBytes = total
		entry.dl.Progress = core.ClampProgress((float64(downloaded) / float64(total)) * 100.0)
	}
	elapsed := now.Sub(entry.lastSample).Seconds()
	if elapsed >= 0.4 {
		speed := int64(float64(downloaded-entry.lastBytes) / elapsed)
		if speed < 0 {
			speed = 0
		}
		entry.dl.DownloadSpeed = speed
		if speed > 0 && total > downloaded {
			const maxSeconds = int64(math.MaxInt64 / int64(time.Second))
			secs := (total - downloaded) / speed
			if secs > maxSeconds {
				secs = maxSeconds
			}
			entry.dl.ETA = time.Duration(secs) * time.Second
		} else {
			entry.dl.ETA = 0
		}
		entry.lastBytes = downloaded
		entry.lastSample = now
	}
	entry.dl.UpdatedAt = now.UTC()
}

var readBufferPool = sync.Pool{
	New: func() any {
		b := make([]byte, defaultBufferBytes)
		return &b
	},
}

const progressUpdateInterval = 200 * time.Millisecond

func parseContentRangeStart(header string) (int64, int64, bool) {
	trimmed := strings.TrimSpace(header)
	if !strings.HasPrefix(strings.ToLower(trimmed), "bytes ") {
		return 0, 0, false
	}
	spec := strings.TrimSpace(trimmed[len("bytes "):])
	rangePart, totalPart, hasSlash := strings.Cut(spec, "/")
	if !hasSlash || rangePart == "*" {
		return 0, 0, false
	}
	startStr, endStr, hasDash := strings.Cut(rangePart, "-")
	if !hasDash {
		return 0, 0, false
	}
	start, err := strconv.ParseInt(strings.TrimSpace(startStr), 10, 64)
	if err != nil || start < 0 {
		return 0, 0, false
	}
	end, err := strconv.ParseInt(strings.TrimSpace(endStr), 10, 64)
	if err != nil || end < start {
		return 0, 0, false
	}
	var total int64
	if tp := strings.TrimSpace(totalPart); tp != "*" {
		t, err := strconv.ParseInt(tp, 10, 64)
		if err != nil || t <= end {
			return 0, 0, false
		}
		total = t
	}
	return start, total, true
}

func (c *Client) handleRunError(ctx context.Context, entry *jobEntry, err error) {
	if ctx.Err() != nil {
		return
	}
	c.failJob(entry, err)
}

func (c *Client) failJob(entry *jobEntry, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if entry.dl.Status == core.StatusPaused || entry.dl.Status == core.StatusCanceled {
		return
	}
	entry.dl.Status = core.StatusFailed
	entry.dl.ErrorMessage = core.SanitizeText(err.Error())
	entry.dl.DownloadSpeed = 0
	entry.dl.ETA = 0
	entry.dl.UpdatedAt = time.Now().UTC()
}

func parseRetryAfter(header string, now time.Time) time.Duration {
	trimmed := strings.TrimSpace(header)
	if trimmed == "" {
		return 0
	}
	var delay time.Duration
	if secs, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
		if secs <= 0 {
			return 0
		}
		const maxSecs = int64(maxRetryBackoff / time.Second)
		if secs > maxSecs {
			return maxRetryBackoff
		}
		delay = time.Duration(secs) * time.Second
	} else if t, err := http.ParseTime(trimmed); err == nil {
		delay = t.Sub(now)
	} else {
		return 0
	}
	if delay <= 0 {
		return 0
	}
	if delay > maxRetryBackoff {
		return maxRetryBackoff
	}
	return delay
}

func parseContentRangeTotal(header string) (int64, bool) {
	trimmed := strings.TrimSpace(header)
	if !strings.HasPrefix(strings.ToLower(trimmed), "bytes ") {
		return 0, false
	}
	slash := strings.LastIndexByte(trimmed, '/')
	if slash < 0 || slash+1 >= len(trimmed) {
		return 0, false
	}
	rawTotal := strings.TrimSpace(trimmed[slash+1:])
	if rawTotal == "" || rawTotal == "*" {
		return 0, false
	}
	total, err := strconv.ParseInt(rawTotal, 10, 64)
	if err != nil || total < 0 {
		return 0, false
	}
	return total, true
}
