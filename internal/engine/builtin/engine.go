package builtin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine"
)

const (
	minSegmentSize    int64 = 1 << 20
	progressEmitEvery       = 250 * time.Millisecond
)

type activeTransfer struct {
	cancel context.CancelFunc
	paused bool
}

// Engine is DlBits's first-class built-in HTTP/HTTPS downloader.
// It supports segmented parallel byte-range transfers, atomic .part staging,
// persisted ResumeMeta, and shared token-bucket rate limiting.
type Engine struct {
	events    chan engine.Event
	mu        sync.Mutex
	cfg       core.Config
	client    *http.Client
	transfers map[string]*activeTransfer
	wg        sync.WaitGroup
}

// NewEngine creates a new built-in segmented HTTP engine.
func NewEngine() *Engine {
	return &Engine{
		events:    make(chan engine.Event, 256),
		client:    &http.Client{},
		transfers: make(map[string]*activeTransfer),
	}
}

func (e *Engine) Name() core.Engine           { return core.EngineBuiltin }
func (e *Engine) Events() <-chan engine.Event { return e.events }

func (e *Engine) Start(_ context.Context, cfg core.Config) error {
	e.mu.Lock()
	e.cfg = cfg
	e.mu.Unlock()
	st := core.EngineStatus{Available: true, Message: "built-in segmented HTTP ready"}
	e.emit(engine.Event{Kind: engine.EventHealthChanged, Health: &st})
	return nil
}

func (e *Engine) Shutdown(_ context.Context) error {
	e.mu.Lock()
	for _, t := range e.transfers {
		t.paused = true
		t.cancel()
	}
	e.mu.Unlock()
	e.wg.Wait()
	return nil
}

func (e *Engine) ApplyConfig(_ context.Context, cfg core.Config) error {
	e.mu.Lock()
	e.cfg = cfg
	e.mu.Unlock()
	return nil
}

func (e *Engine) Health(_ context.Context) core.EngineStatus {
	return core.EngineStatus{Available: true, Message: "built-in segmented HTTP ready"}
}

func (e *Engine) emit(ev engine.Event) {
	ev.Engine = core.EngineBuiltin
	if ev.Time.IsZero() {
		ev.Time = time.Now().UTC()
	}
	select {
	case e.events <- ev:
	default:
	}
}

// Submit begins or resumes an HTTP/HTTPS download using .part staging.
func (e *Engine) Submit(ctx context.Context, job core.Job, limiter *engine.BandwidthLimiter) (string, error) {
	tCtx, cancel := context.WithCancel(ctx)
	t := &activeTransfer{cancel: cancel}
	e.mu.Lock()
	if prev, ok := e.transfers[job.ID]; ok {
		prev.cancel()
	}
	e.transfers[job.ID] = t
	cfg := e.cfg
	e.mu.Unlock()

	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		defer func() {
			e.mu.Lock()
			if cur, ok := e.transfers[job.ID]; ok && cur == t {
				delete(e.transfers, job.ID)
			}
			e.mu.Unlock()
		}()
		e.runTransfer(tCtx, t, job, cfg, limiter)
	}()
	return job.ID, nil
}

// Pause stops the active transfer while preserving the .part file and ResumeMeta.
func (e *Engine) Pause(_ context.Context, job core.Job) error {
	e.mu.Lock()
	if t, ok := e.transfers[job.ID]; ok {
		t.paused = true
		t.cancel()
	}
	e.mu.Unlock()
	return nil
}

// Resume restarts a paused built-in job from its persisted .part file and segment offsets.
func (e *Engine) Resume(ctx context.Context, job core.Job, limiter *engine.BandwidthLimiter) (string, error) {
	return e.Submit(ctx, job, limiter)
}

// Cancel stops the active transfer and marks it canceled.
func (e *Engine) Cancel(_ context.Context, job core.Job) error {
	e.mu.Lock()
	if t, ok := e.transfers[job.ID]; ok {
		t.paused = false
		t.cancel()
	}
	e.mu.Unlock()
	return nil
}

func (e *Engine) runTransfer(ctx context.Context, t *activeTransfer, job core.Job, cfg core.Config, limiter *engine.BandwidthLimiter) {
	e.emit(engine.Event{Kind: engine.EventStatus, JobID: job.ID, EngineRef: job.ID, Status: core.StatusActive})

	if err := os.MkdirAll(job.Spec.Dir, 0o755); err != nil {
		e.emit(engine.Event{Kind: engine.EventStatus, JobID: job.ID, Status: core.StatusFailed, Error: err.Error()})
		return
	}

	meta, err := e.probe(ctx, job.Spec.Source, cfg.General.UserAgent)
	if err != nil {
		e.handleStoppedOrErr(t, job.ID, err)
		return
	}

	finalPath := job.ResumeMeta.FinalPath
	if finalPath == "" {
		name := strings.TrimSpace(job.Spec.OutputName)
		if name == "" {
			name = core.FileNameFromURL(job.Spec.Source)
		}
		if name == "" {
			name = "download.bin"
		}
		finalPath = uniqueDestPath(filepath.Join(job.Spec.Dir, name))
	}
	partPath := finalPath + ".part"
	meta.FinalPath = finalPath
	meta.TempPath = partPath

	segments := cfg.Aria2.Split
	if segments < 1 {
		segments = 1
	}
	if cfg.Aria2.MaxConnPerServer > 0 && segments > cfg.Aria2.MaxConnPerServer {
		segments = cfg.Aria2.MaxConnPerServer
	}

	if meta.AcceptRanges && meta.TotalBytes >= minSegmentSize*2 && segments > 1 {
		err = e.downloadSegmented(ctx, job, &meta, segments, cfg.General.UserAgent, limiter)
	} else {
		err = e.downloadSingle(ctx, job, &meta, cfg.General.UserAgent, limiter)
	}
	if err != nil {
		e.handleStoppedOrErr(t, job.ID, err)
		return
	}

	if err := os.Rename(partPath, finalPath); err != nil {
		e.emit(engine.Event{Kind: engine.EventStatus, JobID: job.ID, Status: core.StatusFailed, Error: err.Error()})
		return
	}

	e.emit(engine.Event{
		Kind:      engine.EventProgress,
		JobID:     job.ID,
		EngineRef: job.ID,
		Status:    core.StatusCompleted,
		Title:     filepath.Base(finalPath),
		Files:     []string{finalPath},
		Progress: &core.JobProgress{
			TotalBytes:     meta.TotalBytes,
			CompletedBytes: meta.TotalBytes,
			Progress:       100,
			Connections:    0,
		},
		ResumeMeta: &meta,
	})
}

func (e *Engine) handleStoppedOrErr(t *activeTransfer, jobID string, err error) {
	if errors.Is(err, context.Canceled) {
		if t.paused {
			e.emit(engine.Event{Kind: engine.EventStatus, JobID: jobID, Status: core.StatusPaused})
		} else {
			e.emit(engine.Event{Kind: engine.EventStatus, JobID: jobID, Status: core.StatusCanceled})
		}
		return
	}
	e.emit(engine.Event{Kind: engine.EventStatus, JobID: jobID, Status: core.StatusFailed, Error: core.SanitizeText(err.Error())})
}

func (e *Engine) probe(ctx context.Context, rawURL, userAgent string) (core.ResumeMeta, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, rawURL, nil)
	if err != nil {
		return core.ResumeMeta{}, err
	}
	if userAgent != "" {
		req.Header.Set("User-Agent", userAgent)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return core.ResumeMeta{}, err
	}
	_ = resp.Body.Close()
	if resp.StatusCode >= 400 && resp.StatusCode != http.StatusMethodNotAllowed {
		return core.ResumeMeta{}, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	meta := core.ResumeMeta{
		ETag:         resp.Header.Get("ETag"),
		LastModified: resp.Header.Get("Last-Modified"),
		AcceptRanges: strings.Contains(strings.ToLower(resp.Header.Get("Accept-Ranges")), "bytes"),
	}
	if cl := resp.Header.Get("Content-Length"); cl != "" {
		if n, parseErr := strconv.ParseInt(cl, 10, 64); parseErr == nil && n > 0 {
			meta.TotalBytes = n
		}
	}
	return meta, nil
}

func (e *Engine) downloadSingle(ctx context.Context, job core.Job, meta *core.ResumeMeta, userAgent string, limiter *engine.BandwidthLimiter) error {
	var offset int64
	if info, err := os.Stat(meta.TempPath); err == nil && meta.AcceptRanges {
		if job.ResumeMeta.ETag == "" || job.ResumeMeta.ETag == meta.ETag {
			offset = info.Size()
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, job.Spec.Source, nil)
	if err != nil {
		return err
	}
	if userAgent != "" {
		req.Header.Set("User-Agent", userAgent)
	}
	if offset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusRequestedRangeNotSatisfiable && meta.TotalBytes > 0 && offset == meta.TotalBytes {
		return nil
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	flags := os.O_CREATE | os.O_WRONLY
	if resp.StatusCode == http.StatusPartialContent && offset > 0 {
		flags |= os.O_APPEND
	} else {
		offset = 0
		flags |= os.O_TRUNC
	}
	if meta.TotalBytes <= 0 && resp.ContentLength > 0 {
		meta.TotalBytes = offset + resp.ContentLength
	}
	f, err := os.OpenFile(meta.TempPath, flags, 0o644)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	buf := make([]byte, 32<<10)
	completed := offset
	lastEmit := time.Now()
	lastBytes := completed
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if err := limiter.Wait(ctx, n); err != nil {
				return err
			}
			if _, wErr := f.Write(buf[:n]); wErr != nil {
				return wErr
			}
			completed += int64(n)
			if time.Since(lastEmit) >= progressEmitEvery {
				elapsed := time.Since(lastEmit).Seconds()
				speed := int64(float64(completed-lastBytes) / elapsed)
				lastEmit = time.Now()
				lastBytes = completed
				e.emitProgress(job.ID, meta, completed, speed, 1)
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return readErr
		}
	}
	if meta.TotalBytes <= 0 {
		meta.TotalBytes = completed
	}
	return nil
}

func (e *Engine) downloadSegmented(ctx context.Context, job core.Job, meta *core.ResumeMeta, count int, userAgent string, limiter *engine.BandwidthLimiter) error {
	f, err := os.OpenFile(meta.TempPath, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	var segs []core.SegmentState
	if len(job.ResumeMeta.Segments) > 0 && job.ResumeMeta.TotalBytes == meta.TotalBytes &&
		(job.ResumeMeta.ETag == "" || job.ResumeMeta.ETag == meta.ETag) {
		segs = append([]core.SegmentState(nil), job.ResumeMeta.Segments...)
	} else {
		if err := f.Truncate(meta.TotalBytes); err != nil {
			return err
		}
		segs = buildSegments(meta.TotalBytes, count)
	}
	meta.Segments = segs

	var completed atomic.Int64
	for _, s := range segs {
		completed.Add(s.Downloaded)
	}

	sCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(progressEmitEvery)
		defer ticker.Stop()
		lastBytes := completed.Load()
		lastAt := time.Now()
		for {
			select {
			case <-sCtx.Done():
				return
			case <-ticker.C:
				cur := completed.Load()
				elapsed := time.Since(lastAt).Seconds()
				speed := int64(0)
				if elapsed > 0 {
					speed = int64(float64(cur-lastBytes) / elapsed)
				}
				lastBytes = cur
				lastAt = time.Now()
				e.emitProgress(job.ID, meta, cur, speed, len(segs))
			}
		}
	}()

	errCh := make(chan error, len(segs))
	var wg sync.WaitGroup
	for i := range segs {
		seg := &segs[i]
		if seg.Start+seg.Downloaded > seg.End {
			continue
		}
		wg.Add(1)
		go func(s *core.SegmentState) {
			defer wg.Done()
			req, rErr := http.NewRequestWithContext(sCtx, http.MethodGet, job.Spec.Source, nil)
			if rErr != nil {
				errCh <- rErr
				cancel()
				return
			}
			if userAgent != "" {
				req.Header.Set("User-Agent", userAgent)
			}
			start := s.Start + s.Downloaded
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, s.End))
			resp, dErr := e.client.Do(req)
			if dErr != nil {
				errCh <- dErr
				cancel()
				return
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode != http.StatusPartialContent {
				errCh <- fmt.Errorf("expected HTTP 206 for segment, got %d", resp.StatusCode)
				cancel()
				return
			}
			buf := make([]byte, 32<<10)
			pos := start
			for {
				n, readErr := resp.Body.Read(buf)
				if n > 0 {
					if wErr := limiter.Wait(sCtx, n); wErr != nil {
						errCh <- wErr
						cancel()
						return
					}
					if _, wErr := f.WriteAt(buf[:n], pos); wErr != nil {
						errCh <- wErr
						cancel()
						return
					}
					pos += int64(n)
					s.Downloaded += int64(n)
					completed.Add(int64(n))
				}
				if readErr == io.EOF {
					return
				}
				if readErr != nil {
					errCh <- readErr
					cancel()
					return
				}
			}
		}(seg)
	}
	wg.Wait()
	cancel()
	<-done
	select {
	case err := <-errCh:
		return err
	default:
		return nil
	}
}

func (e *Engine) emitProgress(jobID string, meta *core.ResumeMeta, completed, speed int64, conns int) {
	var pct float64
	var eta int64
	if meta.TotalBytes > 0 {
		pct = core.ClampProgress((float64(completed) / float64(meta.TotalBytes)) * 100.0)
		if speed > 0 && meta.TotalBytes > completed {
			eta = (meta.TotalBytes - completed) / speed
		}
	}
	metaCopy := *meta
	if len(meta.Segments) > 0 {
		metaCopy.Segments = append([]core.SegmentState(nil), meta.Segments...)
	}
	e.emit(engine.Event{
		Kind:      engine.EventProgress,
		JobID:     jobID,
		EngineRef: jobID,
		Status:    core.StatusActive,
		Title:     filepath.Base(meta.FinalPath),
		Progress: &core.JobProgress{
			TotalBytes:     meta.TotalBytes,
			CompletedBytes: completed,
			DownloadSpeed:  speed,
			ETASeconds:     eta,
			Progress:       pct,
			Connections:    conns,
		},
		ResumeMeta: &metaCopy,
	})
}

func buildSegments(total int64, count int) []core.SegmentState {
	chunk := total / int64(count)
	out := make([]core.SegmentState, count)
	for i := 0; i < count; i++ {
		start := int64(i) * chunk
		end := start + chunk - 1
		if i == count-1 {
			end = total - 1
		}
		out[i] = core.SegmentState{Start: start, End: end}
	}
	return out
}

func uniqueDestPath(path string) string {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return path
	}
	ext := filepath.Ext(path)
	stem := strings.TrimSuffix(path, ext)
	for i := 1; i < 1000; i++ {
		candidate := fmt.Sprintf("%s (%d)%s", stem, i, ext)
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
	return path
}
