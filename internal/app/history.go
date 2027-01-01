package app

import (
	"context"
	"sync"
	"time"
)

const (
	defaultHistoryDebounce   = 250 * time.Millisecond
	defaultHistoryMaxBackoff = 5 * time.Second
)

type historyCoordinator struct {
	saveMu           sync.Mutex
	loadFailed       bool
	saveWarning      bool
	dirty            bool
	gen              uint64
	lastProgressSave time.Time
}

func (h *historyCoordinator) reset(loadFailed bool) {
	h.loadFailed = loadFailed
	h.saveWarning = false
	h.dirty = false
}

func (h *historyCoordinator) markDirty() {
	h.dirty = true
	h.gen++
}

func (h *historyCoordinator) shouldSaveProgress(now time.Time, interval time.Duration) bool {
	if h.lastProgressSave.IsZero() || now.Sub(h.lastProgressSave) >= interval {
		h.lastProgressSave = now
		return true
	}
	return false
}

func (h *historyCoordinator) markCleanIfGen(gen uint64) {
	if h.gen == gen {
		h.dirty = false
	}
}

type historyLoopConfig struct {
	debounce   time.Duration
	maxBackoff time.Duration
	flush      func() error
	onWarn     func(error)
	onClear    func()
}

type historyLoop struct {
	debounce   time.Duration
	maxBackoff time.Duration
	nudgeCh    chan struct{}
	flush      func() error
	onWarn     func(error)
	onClear    func()
}

func newHistoryLoop(cfg historyLoopConfig) *historyLoop {
	debounce := cfg.debounce
	if debounce <= 0 {
		debounce = defaultHistoryDebounce
	}
	maxBackoff := cfg.maxBackoff
	if maxBackoff <= 0 {
		maxBackoff = defaultHistoryMaxBackoff
	}
	return &historyLoop{
		debounce:   debounce,
		maxBackoff: maxBackoff,
		nudgeCh:    make(chan struct{}, 1),
		flush:      cfg.flush,
		onWarn:     cfg.onWarn,
		onClear:    cfg.onClear,
	}
}

func (l *historyLoop) Nudge() {
	select {
	case l.nudgeCh <- struct{}{}:
	default:
	}
}

func (l *historyLoop) Run(ctx context.Context) {
	var timer *time.Timer
	var timerCh <-chan time.Time
	dirty := false
	backoff := l.debounce
	failCount := 0

	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case <-l.nudgeCh:
			dirty = true
			if failCount == 0 {
				backoff = l.debounce
			}
			delay := l.debounce
			if failCount > 0 {
				delay = backoff
			}
			if timer == nil {
				timer = time.NewTimer(delay)
			} else {
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
				timer.Reset(delay)
			}
			timerCh = timer.C
		case <-timerCh:
			timerCh = nil
			if !dirty || l.flush == nil {
				continue
			}
			if err := l.flush(); err == nil {
				dirty = false
				backoff = l.debounce
				if failCount > 0 {
					failCount = 0
					if l.onClear != nil {
						l.onClear()
					}
				}
			} else {
				failCount++
				if failCount >= 2 && l.onWarn != nil {
					l.onWarn(err)
				}
				if timer == nil {
					timer = time.NewTimer(backoff)
				} else {
					timer.Reset(backoff)
				}
				timerCh = timer.C
				backoff *= 2
				if backoff > l.maxBackoff {
					backoff = l.maxBackoff
				}
			}
		}
	}
}
