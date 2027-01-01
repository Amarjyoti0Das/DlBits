package app

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestHistoryLoopWarningAndRecovery(t *testing.T) {
	var mu sync.Mutex
	fail := true
	var lastWarn error
	cleared := false

	loop := newHistoryLoop(historyLoopConfig{
		debounce:   15 * time.Millisecond,
		maxBackoff: 60 * time.Millisecond,
		flush: func() error {
			mu.Lock()
			defer mu.Unlock()
			if fail {
				return errors.New("disk full")
			}
			return nil
		},
		onWarn: func(err error) {
			mu.Lock()
			lastWarn = err
			mu.Unlock()
		},
		onClear: func() {
			mu.Lock()
			cleared = true
			mu.Unlock()
		},
	})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		loop.Run(ctx)
	}()

	loop.Nudge()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		got := lastWarn
		mu.Unlock()
		if got != nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.Lock()
	if lastWarn == nil || lastWarn.Error() != "disk full" {
		mu.Unlock()
		t.Fatalf("expected disk full warning, got %v", lastWarn)
	}
	fail = false
	mu.Unlock()

	loop.Nudge()
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		ok := cleared
		mu.Unlock()
		if ok {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.Lock()
	ok := cleared
	mu.Unlock()
	if !ok {
		t.Fatal("expected warning to clear after successful flush")
	}

	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("loop did not exit on context cancellation")
	}
}
