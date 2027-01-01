package app_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestManagerStartupNormalizesInterruptedYtDlpJobs(t *testing.T) {
	dir := t.TempDir()
	store := &fakeStore{
		history: []core.Download{
			{
				ID:         "ytdlp-active",
				Source:     "https://youtube.com/watch?v=active",
				SourceKind: core.SourceMediaURL,
				Engine:     core.EngineYtDlp,
				Title:      "Was Active",
				Dir:        dir,
				Status:     core.StatusActive,
			},
			{
				ID:         "ytdlp-probing",
				Source:     "https://youtube.com/watch?v=probing",
				SourceKind: core.SourceMediaURL,
				Engine:     core.EngineYtDlp,
				Title:      "Was Probing",
				Dir:        dir,
				Status:     core.StatusProbing,
			},
			{
				ID:         "ytdlp-queued",
				Source:     "https://youtube.com/watch?v=queued",
				SourceKind: core.SourceMediaURL,
				Engine:     core.EngineYtDlp,
				Title:      "Was Queued",
				Dir:        dir,
				Status:     core.StatusQueued,
			},
		},
	}
	f := newTestManager(t, testManagerConfig{store: store}).start(t)
	mgr := f.mgr

	snap := mgr.Snapshot()
	dActive, ok := findDownload(snap, "ytdlp-active")
	if !ok || dActive.Status != core.StatusPaused {
		t.Fatalf("expected ytdlp-active normalized to paused, got %+v (ok=%v)", dActive, ok)
	}
	dProbing, ok := findDownload(snap, "ytdlp-probing")
	if !ok || dProbing.Status != core.StatusPaused {
		t.Fatalf("expected ytdlp-probing normalized to paused, got %+v (ok=%v)", dProbing, ok)
	}

	dQueued, ok := findDownload(snap, "ytdlp-queued")
	if !ok || dQueued.Status != core.StatusPaused {
		t.Fatalf("expected ytdlp-queued normalized to paused, got %+v (ok=%v)", dQueued, ok)
	}

	waitForCondition(t, 2*time.Second, func() bool {
		saved, ok := store.lastSavedHistory()
		if !ok {
			return false
		}
		var activePaused, probingPaused bool
		for _, item := range saved {
			if item.ID == "ytdlp-active" && item.Status == core.StatusPaused {
				activePaused = true
			}
			if item.ID == "ytdlp-probing" && item.Status == core.StatusPaused {
				probingPaused = true
			}
		}
		return activePaused && probingPaused
	}, "normalized interrupted yt-dlp jobs persisted to history")
}

func TestManagerShutdownCancelsAndWaitsForInFlightProbe(t *testing.T) {
	ytBackend := newFakeYtBackend()

	probeStarted := make(chan struct{})
	probeCanceled := make(chan struct{})
	releaseProbe := make(chan struct{})
	var probeCallsMu sync.Mutex
	probeCalls := 0
	ytBackend.probeFn = func(ctx context.Context, rawURL string, cfg core.Config) (core.ProbeResult, error) {
		probeCallsMu.Lock()
		probeCalls++
		probeCallsMu.Unlock()
		close(probeStarted)
		<-ctx.Done()
		close(probeCanceled)
		<-releaseProbe
		return core.ProbeResult{}, ctx.Err()
	}

	f := newTestManager(t, testManagerConfig{ytBackend: ytBackend}).start(t)
	mgr := f.mgr

	probeDone := make(chan error, 1)
	detachedCtx, detachedCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer detachedCancel()
	go func() {
		_, err := mgr.ProbeMedia(detachedCtx, "https://youtube.com/watch?v=inflight")
		probeDone <- err
	}()

	select {
	case <-probeStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for ProbeMedia to enter backend Probe")
	}

	shutdownDone := make(chan error, 1)
	go func() {
		shutdownDone <- mgr.Shutdown(context.Background())
	}()

	select {
	case <-probeCanceled:
	case <-time.After(2 * time.Second):
		t.Fatal("expected Shutdown to cancel in-flight ProbeMedia context")
	}

	select {
	case err := <-shutdownDone:
		t.Fatalf("Shutdown returned before in-flight probe exited (err=%v)", err)
	case <-time.After(50 * time.Millisecond):
	}

	close(releaseProbe)

	select {
	case err := <-shutdownDone:
		if err != nil {
			t.Fatalf("Shutdown failed: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for Shutdown to return after probe exited")
	}

	select {
	case err := <-probeDone:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled from ProbeMedia, got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for ProbeMedia to return")
	}

	_, err := mgr.ProbeMedia(context.Background(), "https://youtube.com/watch?v=afterstop")
	if err == nil || !strings.Contains(err.Error(), "manager is stopped") {
		t.Fatalf("expected stopped error after Shutdown, got %v", err)
	}

	probeCallsMu.Lock()
	calls := probeCalls
	probeCallsMu.Unlock()
	if calls != 1 {
		t.Fatalf("expected Probe backend not to be called after Shutdown, got %d calls", calls)
	}
}

func TestManagerCorruptHistoryPreservedOnCleanShutdown(t *testing.T) {
	store := &fakeStore{
		loadHistoryErr: errors.New("unexpected EOF"),
	}
	opts := testManagerConfig{store: store}

	fClean := newTestManager(t, opts).start(t)
	mgrClean := fClean.mgr

	health := mgrClean.Snapshot().Health
	if !strings.Contains(health.HistoryWarning, "history load failed: unexpected EOF") {
		t.Fatalf("expected HistoryWarning set, got %q", health.HistoryWarning)
	}
	if strings.Contains(strings.ToLower(health.YtDlpMessage), "history") {
		t.Fatalf("expected YtDlpMessage strictly about yt-dlp, got %q", health.YtDlpMessage)
	}

	if err := mgrClean.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown clean failed: %v", err)
	}
	if got := store.saveHistoryCallCount(); got != 0 {
		t.Fatalf("expected SaveHistory NOT called on clean shutdown after corrupt load, got %d", got)
	}

	fMutate := newTestManager(t, opts).start(t)
	mgrMutate := fMutate.mgr
	added, err := mgrMutate.Add(core.AddRequest{Input: "https://example.com/new.iso"})
	if err != nil {
		t.Fatalf("Add failed: %v", err)
	}
	if err := mgrMutate.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown mutate failed: %v", err)
	}
	if got := store.saveHistoryCallCount(); got == 0 {
		t.Fatalf("expected SaveHistory called after real mutation")
	}
	saved, ok := store.lastSavedHistory()
	if !ok || len(saved) != 1 || saved[0].ID != added[0].ID {
		t.Fatalf("expected added job %s persisted, got %+v (ok=%v)", added[0].ID, saved, ok)
	}
}

func TestManagerUnsubscribeStoppedAndDisconnectHealth(t *testing.T) {
	cfg := core.DefaultConfig(t.TempDir())
	cfg.ExternalRPCURL = "http://127.0.0.1/jsonrpc"
	f := newTestManager(t, testManagerConfig{
		cfg:        cfg,
		a2Client:   &fakeAria2Client{tellErr: errors.New("connection refused")},
		a2External: true,
		a2Health:   &core.EngineHealth{Aria2Available: true, Aria2External: true},
	}).start(t)
	mgr := f.mgr

	waitForCondition(t, 2*time.Second, func() bool {
		h := mgr.Snapshot().Health
		return !h.Aria2Available && strings.Contains(h.Aria2Message, "connection refused")
	}, "syncAria2 total failure marks aria2 unavailable")

	sub := mgr.Subscribe()
	mgr.Unsubscribe(sub)
	select {
	case _, ok := <-sub:
		if ok {
			t.Fatalf("expected unsubscribed channel to be closed")
		}
	case <-time.After(time.Second):
		t.Fatalf("timed out waiting for unsubscribed channel close")
	}

	if err := mgr.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
	if _, err := mgr.Add(core.AddRequest{Input: "https://example.com/after.iso"}); err == nil {
		t.Fatalf("expected Add after Shutdown to return error")
	}
	if err := mgr.Pause("aria2:missing"); err == nil {
		t.Fatalf("expected Pause after Shutdown to return error")
	}
	if err := mgr.UpdateConfig(cfg); err == nil {
		t.Fatalf("expected UpdateConfig after Shutdown to return error")
	}
}

func TestManagerNotifyUnsubscribeShutdownRace(t *testing.T) {
	f := newTestManager(t, testManagerConfig{
		a2Health: &core.EngineHealth{
			Aria2Available: true,
			Aria2Message:   "ok",
		},
	}).start(t)
	mgr := f.mgr
	cfg := f.cfg

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				ch := mgr.Subscribe()
				mgr.Unsubscribe(ch)
			}
		}()
	}
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				_ = mgr.UpdateConfig(cfg)
			}
		}()
	}

	time.Sleep(5 * time.Millisecond)
	if err := mgr.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	wg.Wait()
}

func TestManagerPersistLoopRetryAndHealthWarning(t *testing.T) {
	store := &fakeStore{
		saveHistoryErr: errors.New("disk full"),
	}
	f := newTestManager(t, testManagerConfig{
		store: store,
		a2Health: &core.EngineHealth{
			Aria2Available: true,
			Aria2Message:   "ok",
		},
	}).start(t)
	mgr := f.mgr

	if _, err := mgr.Add(core.AddRequest{
		Input:  "https://example.com/archive.zip",
		Engine: core.EngineAria2,
	}); err != nil {
		t.Fatalf("Add: %v", err)
	}

	waitForCondition(t, 2*time.Second, func() bool {
		return strings.Contains(mgr.Snapshot().Health.HistoryWarning, "history save failed")
	}, "expected HistoryWarning after repeated SaveHistory failures")

	store.mu.Lock()
	store.saveHistoryErr = nil
	store.mu.Unlock()

	waitForCondition(t, 3*time.Second, func() bool {
		return mgr.Snapshot().Health.HistoryWarning == ""
	}, "expected HistoryWarning to clear after SaveHistory recovers")
}

func TestManagerShutdownTimeoutStillCleansUp(t *testing.T) {
	ytBackend := newFakeYtBackend()
	probeEntered := make(chan struct{})
	releaseProbe := make(chan struct{})
	ytBackend.probeFn = func(ctx context.Context, rawURL string, cfg core.Config) (core.ProbeResult, error) {
		close(probeEntered)
		<-releaseProbe
		return core.ProbeResult{}, ctx.Err()
	}

	f := newTestManager(t, testManagerConfig{
		ytBackend: ytBackend,
		a2Health: &core.EngineHealth{
			Aria2Available: true,
			Aria2Message:   "ok",
		},
	}).start(t)
	mgr := f.mgr
	store := f.store
	a2Backend := f.a2Backend

	sub := mgr.Subscribe()

	if _, err := mgr.Add(core.AddRequest{Input: "https://example.com/dirty.iso"}); err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	probeDone := make(chan struct{})
	go func() {
		defer close(probeDone)
		_, _ = mgr.ProbeMedia(context.Background(), "https://youtube.com/watch?v=stuck")
	}()
	select {
	case <-probeEntered:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for probe to enter")
	}

	expiredCtx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()

	err := mgr.Shutdown(expiredCtx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got %v", err)
	}

	select {
	case _, ok := <-sub:
		for ok {
			_, ok = <-sub
		}
	case <-time.After(time.Second):
		t.Fatal("expected subscriber channel closed on Shutdown timeout")
	}

	if got := store.saveHistoryCallCount(); got == 0 {
		t.Fatal("expected best-effort history flush on Shutdown timeout")
	}

	a2Backend.mu.Lock()
	shutCalls := a2Backend.shutdownCalls
	detachCalls := a2Backend.detachCalls
	a2Backend.mu.Unlock()
	if shutCalls == 0 && detachCalls == 0 {
		t.Fatal("expected best-effort aria2 shutdown or detach on Shutdown timeout")
	}

	close(releaseProbe)
	select {
	case <-probeDone:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for released probe to finish")
	}
}
