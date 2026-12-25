package ytdlp

import (
	"context"
	"slices"
	"sync"
	"syscall"

	"github.com/Amarjyoti0Das/DlBits/internal/engine/procutil"
)

type Handle struct {
	pgid        int
	children    []*Handle
	mergeCancel context.CancelFunc
	mu          sync.Mutex
	termMu      sync.Mutex
	paused      bool
	canceled    bool
	finished    bool
	waitErr     error
	exited      chan struct{}
	done        chan struct{}
}

func (h *Handle) Pause() error {
	return h.stop(false)
}

func (h *Handle) Cancel() error {
	return h.stop(true)
}

func (h *Handle) stop(cancel bool) error {
	h.mu.Lock()
	if h.finished || (cancel && h.canceled) || (!cancel && h.canceled) {
		h.mu.Unlock()
		return nil
	}
	wasPausing := h.paused
	alreadyStopping := h.paused || h.canceled
	if cancel {
		h.canceled = true
		h.paused = false
	} else {
		h.paused = true
	}
	children := slices.Clone(h.children)
	mergeCancel := h.mergeCancel
	pgid := h.pgid
	h.mu.Unlock()

	if len(children) > 0 || mergeCancel != nil {
		if mergeCancel != nil {
			mergeCancel()
		}
		var wg sync.WaitGroup
		for _, ch := range children {
			wg.Add(1)
			go func(c *Handle) {
				defer wg.Done()
				if cancel {
					_ = c.Cancel()
				} else {
					_ = c.Pause()
				}
			}(ch)
		}
		wg.Wait()
		procutil.WaitDone(h.exited, signalGracePeriod)
		return nil
	}

	if !alreadyStopping {
		h.termMu.Lock()
		if cancel {
			procutil.TerminateGroup(pgid, h.exited, signalGracePeriod, syscall.SIGTERM, syscall.SIGKILL)
		} else {
			procutil.TerminateGroup(pgid, h.exited, signalGracePeriod, syscall.SIGINT, syscall.SIGTERM, syscall.SIGKILL)
		}
		h.termMu.Unlock()
		return nil
	}

	if cancel && wasPausing {
		_ = procutil.SignalGroup(pgid, syscall.SIGTERM)
	}
	procutil.WaitDone(h.exited, signalGracePeriod)
	procutil.WaitGroupGone(pgid, signalGracePeriod)
	return nil
}

func (h *Handle) Wait() error {
	<-h.done
	h.mu.Lock()
	err := h.waitErr
	h.mu.Unlock()
	return err
}
