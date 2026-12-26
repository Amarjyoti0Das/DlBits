// Package engine defines the unified push-based download engine contract
// shared by aria2c, the built-in segmented HTTP engine, and native yt-dlp.
package engine

import (
	"context"
	"sync"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

// EventKind identifies the type of asynchronous update emitted by an engine.
type EventKind string

const (
	EventProgress           EventKind = "progress"
	EventStatus             EventKind = "status"
	EventMetadata           EventKind = "metadata"
	EventFiles              EventKind = "files"
	EventLog                EventKind = "log"
	EventExternalDiscovered EventKind = "external_discovered"
	EventHealthChanged      EventKind = "health_changed"
	EventRefChanged         EventKind = "ref_changed"
)

// Event is a push-based notification emitted by an Engine to the actor orchestrator.
type Event struct {
	Kind       EventKind
	Engine     core.Engine
	JobID      string
	EngineRef  string
	NewRef     string
	Status     core.Status
	Title      string
	Progress   *core.JobProgress
	Files      []string
	ResumeMeta *core.ResumeMeta
	Error      string
	LogLine    string
	Health     *core.EngineStatus
	External   *core.Job
	Time       time.Time
}

// Engine is implemented by every download backend in DlBits.
type Engine interface {
	Name() core.Engine
	Start(ctx context.Context, cfg core.Config) error
	Shutdown(ctx context.Context) error
	ApplyConfig(ctx context.Context, cfg core.Config) error
	Health(ctx context.Context) core.EngineStatus
	Submit(ctx context.Context, job core.Job, limiter *BandwidthLimiter) (string, error)
	Pause(ctx context.Context, job core.Job) error
	Resume(ctx context.Context, job core.Job, limiter *BandwidthLimiter) (string, error)
	Cancel(ctx context.Context, job core.Job) error
	Events() <-chan Event
}

// BandwidthLimiter is a concurrency-safe token-bucket rate limiter shared across
// segmented HTTP workers without double-charging when limits change dynamically.
type BandwidthLimiter struct {
	mu     sync.Mutex
	bps    int64
	tokens float64
	last   time.Time
	wake   chan struct{}
}

// NewBandwidthLimiter creates a limiter capped at bytesPerSec (0 means unlimited).
func NewBandwidthLimiter(bytesPerSec int64) *BandwidthLimiter {
	if bytesPerSec < 0 {
		bytesPerSec = 0
	}
	return &BandwidthLimiter{
		bps:  bytesPerSec,
		last: time.Now(),
		wake: make(chan struct{}),
	}
}

// SetLimit updates the rate cap dynamically and wakes waiting goroutines.
func (l *BandwidthLimiter) SetLimit(bytesPerSec int64) {
	if l == nil {
		return
	}
	if bytesPerSec < 0 {
		bytesPerSec = 0
	}
	l.mu.Lock()
	l.bps = bytesPerSec
	l.last = time.Now()
	if l.bps == 0 {
		l.tokens = 0
	} else if l.tokens > float64(l.bps) {
		l.tokens = float64(l.bps)
	}
	old := l.wake
	l.wake = make(chan struct{})
	close(old)
	l.mu.Unlock()
}

// Limit returns the current bytes-per-second cap (0 means unlimited).
func (l *BandwidthLimiter) Limit() int64 {
	if l == nil {
		return 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.bps
}

// Wait blocks until n bytes may be transferred according to the current rate limit.
// Each call reserves debt at most once, avoiding double-charging on dynamic limit changes.
func (l *BandwidthLimiter) Wait(ctx context.Context, n int) error {
	if l == nil || n <= 0 {
		return nil
	}
	reserved := false
	for {
		l.mu.Lock()
		bps := l.bps
		if bps <= 0 {
			l.mu.Unlock()
			return nil
		}
		now := time.Now()
		elapsed := now.Sub(l.last).Seconds()
		if elapsed > 0 {
			l.tokens += elapsed * float64(bps)
			maxBurst := float64(bps)
			if maxBurst < 65536 {
				maxBurst = 65536
			}
			if l.tokens > maxBurst {
				l.tokens = maxBurst
			}
			l.last = now
		}
		if !reserved {
			l.tokens -= float64(n)
			reserved = true
		}
		if l.tokens >= 0 {
			l.mu.Unlock()
			return nil
		}
		waitDur := time.Duration((-l.tokens / float64(bps)) * float64(time.Second))
		if waitDur < time.Millisecond {
			waitDur = time.Millisecond
		}
		wake := l.wake
		l.mu.Unlock()

		timer := time.NewTimer(waitDur)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-wake:
			timer.Stop()
		case <-timer.C:
		}
	}
}
