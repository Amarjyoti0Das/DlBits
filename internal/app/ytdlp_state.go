package app

import "time"

type activeYtHandle struct {
	id     string
	handle YtDlpHandle
}

type ytdlpState struct {
	pending     []string
	handles     map[string]YtDlpHandle
	running     map[string]uint64
	starting    map[string]chan struct{}
	retries     map[string]int
	retryTimers map[string]*time.Timer
	runSeq      uint64
}

func newYtDlpState() *ytdlpState {
	return &ytdlpState{
		handles:     make(map[string]YtDlpHandle),
		running:     make(map[string]uint64),
		starting:    make(map[string]chan struct{}),
		retries:     make(map[string]int),
		retryTimers: make(map[string]*time.Timer),
	}
}

func (s *ytdlpState) ensureMaps() {
	if s.handles == nil {
		s.handles = make(map[string]YtDlpHandle)
	}
	if s.running == nil {
		s.running = make(map[string]uint64)
	}
	if s.starting == nil {
		s.starting = make(map[string]chan struct{})
	}
	if s.retries == nil {
		s.retries = make(map[string]int)
	}
	if s.retryTimers == nil {
		s.retryTimers = make(map[string]*time.Timer)
	}
}

func (s *ytdlpState) enqueue(id string) {
	for _, qid := range s.pending {
		if qid == id {
			return
		}
	}
	s.pending = append(s.pending, id)
}

func (s *ytdlpState) dequeue() (string, bool) {
	if len(s.pending) == 0 {
		return "", false
	}
	id := s.pending[0]
	s.pending = s.pending[1:]
	return id, true
}

func (s *ytdlpState) removePending(id string) {
	for i, qid := range s.pending {
		if qid == id {
			s.pending = append(s.pending[:i], s.pending[i+1:]...)
			return
		}
	}
}

func (s *ytdlpState) movePending(id string, delta int) (string, bool, bool) {
	idx := -1
	for i, qid := range s.pending {
		if qid == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return "", false, false
	}
	target := idx + delta
	if target < 0 {
		target = 0
	} else if target >= len(s.pending) {
		target = len(s.pending) - 1
	}
	if target == idx {
		return id, true, false
	}
	targetID := s.pending[target]
	s.pending = moveSliceItem(s.pending, idx, target)
	return targetID, true, target < idx
}

func (s *ytdlpState) activeCount() int {
	return len(s.handles) + len(s.starting)
}

func (s *ytdlpState) startRun(id string) (uint64, chan struct{}) {
	s.ensureMaps()
	s.runSeq++
	runID := s.runSeq
	startCh := make(chan struct{})
	s.running[id] = runID
	s.starting[id] = startCh
	return runID, startCh
}

func (s *ytdlpState) isCurrentRun(id string, runID uint64) bool {
	curRunID, ok := s.running[id]
	return ok && curRunID == runID
}

func (s *ytdlpState) finishStarting(id string, startCh chan struct{}) {
	if current, ok := s.starting[id]; ok && current == startCh {
		delete(s.starting, id)
	}
	close(startCh)
}

func (s *ytdlpState) failStart(id string, runID uint64, startCh chan struct{}) bool {
	matched := s.isCurrentRun(id, runID)
	if matched {
		delete(s.running, id)
	}
	s.finishStarting(id, startCh)
	return matched
}

func (s *ytdlpState) finishStart(id string, runID uint64, startCh chan struct{}, stopped bool, handle YtDlpHandle) (bool, bool) {
	s.ensureMaps()
	curRunID, stillRunning := s.running[id]
	sameRun := stillRunning && curRunID == runID
	shouldPause := sameRun && stopped
	shouldCancel := !stillRunning || curRunID != runID
	if sameRun && !shouldPause {
		s.handles[id] = handle
	}
	if shouldPause {
		delete(s.running, id)
	}
	s.finishStarting(id, startCh)
	return shouldPause, shouldCancel
}

func (s *ytdlpState) startingChan(id string) (chan struct{}, bool) {
	ch, ok := s.starting[id]
	return ch, ok
}

func (s *ytdlpState) handleFor(id string) (YtDlpHandle, bool) {
	handle, ok := s.handles[id]
	return handle, ok && handle != nil
}

func (s *ytdlpState) clearRun(id string) {
	delete(s.handles, id)
	delete(s.running, id)
}

func (s *ytdlpState) removeJob(id string) {
	s.removePending(id)
	s.clearRun(id)
	delete(s.retries, id)
	s.cancelRetryTimer(id)
}

func (s *ytdlpState) setRetryTimer(id string, timer *time.Timer) {
	s.ensureMaps()
	s.cancelRetryTimer(id)
	s.retryTimers[id] = timer
}

func (s *ytdlpState) cancelRetryTimer(id string) {
	if timer, ok := s.retryTimers[id]; ok {
		timer.Stop()
		delete(s.retryTimers, id)
	}
}

func (s *ytdlpState) cancelAllRetryTimers() {
	for id, timer := range s.retryTimers {
		timer.Stop()
		delete(s.retryTimers, id)
	}
}

func (s *ytdlpState) retryCount(id string) int {
	return s.retries[id]
}

func (s *ytdlpState) incRetry(id string) int {
	s.ensureMaps()
	s.retries[id]++
	return s.retries[id]
}

func (s *ytdlpState) resetRetry(id string) {
	delete(s.retries, id)
}

func (s *ytdlpState) snapshotHandles() []activeYtHandle {
	handles := make([]activeYtHandle, 0, len(s.handles))
	for id, h := range s.handles {
		handles = append(handles, activeYtHandle{id: id, handle: h})
	}
	return handles
}
