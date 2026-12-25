package app

import "testing"

type stubYtHandle struct{}

func (stubYtHandle) Pause() error  { return nil }
func (stubYtHandle) Cancel() error { return nil }
func (stubYtHandle) Wait() error   { return nil }

func TestYtDlpStateQueueOperations(t *testing.T) {
	s := newYtDlpState()
	s.enqueue("a")
	s.enqueue("b")
	s.enqueue("a")
	s.enqueue("c")

	if len(s.pending) != 3 {
		t.Fatalf("expected 3 pending items, got %d (%v)", len(s.pending), s.pending)
	}

	target, found, movedUp := s.movePending("c", -2)
	if !found || !movedUp || target != "a" {
		t.Fatalf("unexpected movePending result: target=%q found=%v movedUp=%v", target, found, movedUp)
	}

	if _, found, _ := s.movePending("missing", 1); found {
		t.Fatal("expected missing item not to be found")
	}

	id, ok := s.dequeue()
	if !ok || id != "c" {
		t.Fatalf("expected c first, got %q (ok=%v)", id, ok)
	}
	s.removePending("b")
	id, ok = s.dequeue()
	if !ok || id != "a" {
		t.Fatalf("expected a after removing b, got %q (ok=%v)", id, ok)
	}
	if _, ok := s.dequeue(); ok {
		t.Fatal("expected empty queue")
	}
}

func TestYtDlpStateRunLifecycleAndRetries(t *testing.T) {
	s := newYtDlpState()
	run1, ch1 := s.startRun("job1")
	if !s.isCurrentRun("job1", run1) {
		t.Fatal("expected run1 to be current")
	}
	if s.activeCount() != 1 {
		t.Fatalf("expected activeCount 1, got %d", s.activeCount())
	}
	if _, ok := s.startingChan("job1"); !ok {
		t.Fatal("expected starting channel for job1")
	}

	run2, ch2 := s.startRun("job1")
	if s.isCurrentRun("job1", run1) {
		t.Fatal("expected stale run1 to be rejected")
	}
	if !s.isCurrentRun("job1", run2) {
		t.Fatal("expected run2 to be current")
	}
	if s.failStart("job1", run1, ch1) {
		t.Fatal("expected failStart for stale run1 to return false")
	}
	select {
	case <-ch1:
	default:
		t.Fatal("expected ch1 to be closed")
	}

	h := &stubYtHandle{}
	run3, ch3 := s.startRun("job1")
	shouldPause, shouldCancel := s.finishStart("job1", run2, ch2, false, h)
	if shouldPause || !shouldCancel {
		t.Fatalf("expected stale finishStart to request cancel only, got pause=%v cancel=%v", shouldPause, shouldCancel)
	}

	shouldPause, shouldCancel = s.finishStart("job1", run3, ch3, false, h)
	if shouldPause || shouldCancel {
		t.Fatalf("expected current finishStart to succeed, got pause=%v cancel=%v", shouldPause, shouldCancel)
	}
	if got, ok := s.handleFor("job1"); !ok || got != h {
		t.Fatal("expected stored handle for job1")
	}
	if got := s.snapshotHandles(); len(got) != 1 || got[0].id != "job1" {
		t.Fatalf("unexpected snapshotHandles: %+v", got)
	}

	if s.incRetry("job1") != 1 || s.incRetry("job1") != 2 || s.retryCount("job1") != 2 {
		t.Fatalf("unexpected retry count: %d", s.retryCount("job1"))
	}
	s.resetRetry("job1")
	if s.retryCount("job1") != 0 {
		t.Fatal("expected retry count reset to 0")
	}

	s.enqueue("job1")
	s.incRetry("job1")
	s.removeJob("job1")
	if s.activeCount() != 0 || s.retryCount("job1") != 0 || len(s.pending) != 0 {
		t.Fatalf("expected full cleanup after removeJob, got active=%d retries=%d pending=%d", s.activeCount(), s.retryCount("job1"), len(s.pending))
	}
}

func TestYtDlpStateFinishStartWhileStopped(t *testing.T) {
	s := newYtDlpState()
	runID, ch := s.startRun("job-stop")
	h := &stubYtHandle{}

	shouldPause, shouldCancel := s.finishStart("job-stop", runID, ch, true, h)
	if !shouldPause || shouldCancel {
		t.Fatalf("expected pause=true cancel=false when stopped, got pause=%v cancel=%v", shouldPause, shouldCancel)
	}
	if s.activeCount() != 0 {
		t.Fatalf("expected activeCount 0, got %d", s.activeCount())
	}
	if s.isCurrentRun("job-stop", runID) {
		t.Fatal("expected run to be cleared when paused on stop")
	}
}

func TestYtDlpStateFinishStartAfterRemoveRequestsCancel(t *testing.T) {
	s := newYtDlpState()
	runID, ch := s.startRun("job-rm")
	s.removeJob("job-rm")

	shouldPause, shouldCancel := s.finishStart("job-rm", runID, ch, false, &stubYtHandle{})
	if shouldPause || !shouldCancel {
		t.Fatalf("expected pause=false cancel=true after removeJob, got pause=%v cancel=%v", shouldPause, shouldCancel)
	}
}
