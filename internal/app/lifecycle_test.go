package app_test

import (
	"context"
	"errors"
	"path/filepath"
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

	waitForCondition(t, 2*time.Second, func() bool {
		dQueued, okQ := findDownload(mgr.Snapshot(), "ytdlp-queued")
		return okQ && dQueued.Status == core.StatusActive
	}, "persisted queued yt-dlp job scheduled on Start")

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

func TestManagerExternalDaemonBoundaries(t *testing.T) {
	a2Client := &fakeAria2Client{
		active: []core.Download{
			{
				ID:         "aria2:ext-1",
				ExternalID: "ext-1",
				Source:     "https://example.com/preexisting.iso",
				SourceKind: core.SourceHTTP,
				Engine:     core.EngineAria2,
				Title:      "preexisting.iso",
				Dir:        "/remote/downloads",
				Files:      []string{"/remote/downloads/preexisting.iso"},
				Status:     core.StatusActive,
			},
		},
	}
	cfg := core.DefaultConfig(t.TempDir())
	cfg.ExternalRPCURL = "http://192.168.1.50/jsonrpc"
	f := newTestManager(t, testManagerConfig{
		cfg:        cfg,
		a2Client:   a2Client,
		a2External: true,
		a2Health: &core.EngineHealth{
			Aria2Available: true,
			Aria2External:  true,
			Aria2Message:   "external 1.37.0",
		},
	}).start(t)
	mgr := f.mgr
	store := f.store

	snap := mgr.Snapshot()
	extDL, ok := findDownload(snap, "aria2:ext-1")
	if !ok {
		t.Fatalf("expected pre-existing external GID adopted in snapshot")
	}
	if !extDL.ExternalOnly {
		t.Fatalf("expected pre-existing external GID marked ExternalOnly=true")
	}

	if mgr.HasActiveJobs() {
		t.Fatalf("expected HasActiveJobs()=false for active external aria2 job")
	}

	if mgr.CanDeleteFiles("aria2:ext-1") {
		t.Fatalf("expected CanDeleteFiles=false for non-loopback external aria2 job")
	}

	if err := mgr.Remove("aria2:ext-1", true); err == nil {
		t.Fatalf("expected Remove(extID, true) to fail for non-loopback external aria2 job")
	}
	if store.deleteCallCount() != 0 {
		t.Fatalf("expected zero DeleteJobFiles calls for rejected external delete, got %d", store.deleteCallCount())
	}

	if err := mgr.Pause("aria2:ext-1"); err != nil {
		t.Fatalf("Pause external job failed: %v", err)
	}
	a2Client.mu.Lock()
	if len(a2Client.pausedGIDs) != 1 || a2Client.pausedGIDs[0] != "ext-1" {
		a2Client.mu.Unlock()
		t.Fatalf("expected external Pause call for ext-1, got %v", a2Client.pausedGIDs)
	}
	a2Client.mu.Unlock()

	updatedCfg := cfg
	updatedCfg.MaxConcurrentDownloads = 5
	externalChange := cfg
	externalChange.ExternalRPCURL = "http://127.0.0.1/jsonrpc"
	if err := mgr.UpdateConfig(externalChange); err == nil {
		t.Fatal("expected UpdateConfig to reject external RPC URL change while external daemon is connected")
	}
	if err := mgr.UpdateConfig(updatedCfg); err != nil {
		t.Fatalf("UpdateConfig failed: %v", err)
	}
	if store.savedConfigCount() != 1 {
		t.Fatalf("expected config saved once, got %d", store.savedConfigCount())
	}
	if mgr.CanDeleteFiles("aria2:ext-1") {
		t.Fatalf("expected CanDeleteFiles to stay false while connected to remote external daemon")
	}
	a2Client.mu.Lock()
	if a2Client.changeGlobalCalls != 0 {
		a2Client.mu.Unlock()
		t.Fatalf("expected UpdateConfig to skip ChangeGlobalOption for external daemon, got %d", a2Client.changeGlobalCalls)
	}
	a2Client.mu.Unlock()

	subAdded, err := mgr.Add(core.AddRequest{Input: "https://example.com/local-submitted.iso"})
	if err != nil {
		t.Fatalf("add local-submitted aria2 job: %v", err)
	}
	if subAdded[0].ExternalOnly {
		t.Fatalf("expected DlBits-submitted job to have ExternalOnly=false")
	}

	ytAdded, err := mgr.Add(core.AddRequest{Input: "https://youtube.com/watch?v=exttest"})
	if err != nil {
		t.Fatalf("add yt-dlp job: %v", err)
	}
	waitForCondition(t, 2*time.Second, func() bool {
		d, okY := findDownload(mgr.Snapshot(), ytAdded[0].ID)
		return okY && d.Status == core.StatusActive
	}, "yt-dlp job active")

	if !mgr.HasActiveJobs() {
		t.Fatalf("expected HasActiveJobs()=true when yt-dlp job is active")
	}

	if err := mgr.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}

	saved, ok := store.lastSavedHistory()
	if !ok {
		t.Fatalf("expected history saved on shutdown")
	}
	for _, item := range saved {
		if item.ID == "aria2:ext-1" || item.ExternalOnly {
			t.Fatalf("external-only job must never be persisted to history: %+v", item)
		}
	}
	foundSubmitted := false
	foundYt := false
	for _, item := range saved {
		if item.ID == subAdded[0].ID {
			foundSubmitted = true
		}
		if item.ID == ytAdded[0].ID {
			foundYt = true
		}
	}
	if !foundSubmitted || !foundYt {
		t.Fatalf("expected submitted aria2 and yt-dlp jobs persisted, got %+v", saved)
	}
}

func TestManagerShutdownPausesActiveYtDlpAndSavesHistory(t *testing.T) {
	a2Client := &fakeAria2Client{}
	f := newTestManager(t, testManagerConfig{
		a2Client: a2Client,
		a2Health: &core.EngineHealth{
			Aria2Available: true,
			Aria2External:  false,
		},
	}).start(t)
	mgr := f.mgr
	store := f.store
	ytBackend := f.ytBackend
	a2Backend := f.a2Backend

	added, err := mgr.Add(core.AddRequest{Input: "https://youtube.com/watch?v=shut1"})
	if err != nil {
		t.Fatalf("add yt: %v", err)
	}
	ytID := added[0].ID

	waitForCondition(t, 2*time.Second, func() bool {
		d, ok := findDownload(mgr.Snapshot(), ytID)
		return ok && d.Status == core.StatusActive
	}, "yt job active before shutdown")

	if err := mgr.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
	if err := mgr.Shutdown(context.Background()); err != nil {
		t.Fatalf("second Shutdown failed: %v", err)
	}

	h, ok := ytBackend.handleFor(ytID)
	if !ok {
		t.Fatalf("missing handle for %s", ytID)
	}
	h.mu.Lock()
	pauseCalls := h.pauseCalls
	cancelCalls := h.cancelCalls
	h.mu.Unlock()
	if pauseCalls != 1 || cancelCalls != 0 {
		t.Fatalf("expected Pause called once and Cancel zero times, got pause=%d cancel=%d", pauseCalls, cancelCalls)
	}

	a2Client.mu.Lock()
	if a2Client.saveSessionCalls != 0 {
		a2Client.mu.Unlock()
		t.Fatalf("expected no duplicate SaveSession RPC in Manager.Shutdown, got %d", a2Client.saveSessionCalls)
	}
	a2Client.mu.Unlock()

	a2Backend.mu.Lock()
	shutdownCalls := a2Backend.shutdownCalls
	a2Backend.mu.Unlock()
	if shutdownCalls != 1 {
		t.Fatalf("expected aria2 backend Shutdown called once, got %d", shutdownCalls)
	}

	saved, ok := store.lastSavedHistory()
	if !ok || len(saved) != 1 || saved[0].ID != ytID || saved[0].Status != core.StatusPaused {
		t.Fatalf("expected paused yt-dlp job persisted on shutdown, got %+v (ok=%v)", saved, ok)
	}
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

func TestManagerSyncAria2DirtyNotifyAndSave(t *testing.T) {
	dir := t.TempDir()
	store := &fakeStore{
		history: []core.Download{
			{
				ID:         "aria2:g1",
				ExternalID: "g1",
				Source:     "https://example.com/a.iso",
				Engine:     core.EngineAria2,
				Title:      "a.iso",
				Dir:        dir,
				Status:     core.StatusQueued,
			},
		},
	}
	a2Client := &fakeAria2Client{
		active: []core.Download{
			{
				ID:         "aria2:g1",
				ExternalID: "g1",
				Source:     "https://example.com/a.iso",
				Engine:     core.EngineAria2,
				Title:      "a.iso",
				Dir:        dir,
				Status:     core.StatusActive,
			},
		},
	}
	f := newTestManager(t, testManagerConfig{
		store:    store,
		a2Client: a2Client,
	}).start(t)
	mgr := f.mgr

	sub := mgr.Subscribe()
	waitForCondition(t, 2*time.Second, func() bool {
		return store.saveHistoryCallCount() >= 1
	}, "initial aria2 sync history save")

	select {
	case <-sub:
	default:
	}

	baselineSaves := store.saveHistoryCallCount()
	time.Sleep(1200 * time.Millisecond)

	select {
	case <-sub:
		t.Fatalf("expected no subscriber notification during unchanged aria2 poll ticks")
	default:
	}
	if got := store.saveHistoryCallCount(); got != baselineSaves {
		t.Fatalf("expected no extra history save during unchanged polls, got %d vs %d", got, baselineSaves)
	}

	a2Client.mu.Lock()
	a2Client.active = nil
	a2Client.stopped = []core.Download{
		{
			ID:         "aria2:g1",
			ExternalID: "g1",
			Source:     "https://example.com/a.iso",
			Engine:     core.EngineAria2,
			Title:      "a.iso",
			Dir:        dir,
			Files:      []string{filepath.Join(dir, "a.iso")},
			Status:     core.StatusCompleted,
			Progress:   100,
		},
	}
	a2Client.mu.Unlock()

	select {
	case <-sub:
	case <-time.After(2 * time.Second):
		t.Fatalf("expected subscriber notification on aria2 state transition")
	}

	waitForCondition(t, 2*time.Second, func() bool {
		saved, ok := store.lastSavedHistory()
		return ok && len(saved) == 1 && saved[0].Status == core.StatusCompleted
	}, "debounced history save after aria2 completion")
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

func TestManagerManagedAria2OnDemandLifecycle(t *testing.T) {
	a2Client := &fakeAria2Client{}
	f := newTestManager(t, testManagerConfig{
		a2Client: a2Client,
		a2Health: &core.EngineHealth{
			Aria2Available: true,
			Aria2External:  false,
			Aria2Message:   "1.37.0",
		},
	}).start(t)
	mgr := f.mgr
	a2Backend := f.a2Backend

	a2Backend.mu.Lock()
	startsAfterInit := a2Backend.startCalls
	a2Backend.mu.Unlock()
	if startsAfterInit != 0 {
		t.Fatalf("expected managed aria2 not started when idle, got startCalls=%d", startsAfterInit)
	}
	if h := mgr.Snapshot().Health; !h.Aria2Available || h.Aria2Message != "idle" {
		t.Fatalf("expected idle available aria2 health, got %+v", h)
	}

	added, err := mgr.Add(core.AddRequest{Input: "https://example.com/archive.tar.gz"})
	if err != nil {
		t.Fatalf("add aria2: %v", err)
	}
	gid := added[0].ExternalID

	a2Backend.mu.Lock()
	startsAfterAdd := a2Backend.startCalls
	a2Backend.mu.Unlock()
	if startsAfterAdd != 1 {
		t.Fatalf("expected managed aria2 started on add, got startCalls=%d", startsAfterAdd)
	}

	a2Client.mu.Lock()
	a2Client.active = nil
	a2Client.waiting = nil
	a2Client.stopped = []core.Download{
		{
			ID:         "aria2:" + gid,
			ExternalID: gid,
			Source:     "https://example.com/archive.tar.gz",
			Engine:     core.EngineAria2,
			Title:      "archive.tar.gz",
			Status:     core.StatusCompleted,
			Progress:   100,
		},
	}
	a2Client.mu.Unlock()

	waitForCondition(t, 2*time.Second, func() bool {
		d, ok := findDownload(mgr.Snapshot(), "aria2:"+gid)
		return ok && d.Status == core.StatusCompleted
	}, "aria2 download marked completed while TUI stays open")

	a2Backend.mu.Lock()
	shutWhileOpen := a2Backend.shutdownCalls
	a2Backend.mu.Unlock()
	if shutWhileOpen != 0 {
		t.Fatalf("expected managed aria2 to stay active while TUI is open, got shutdownCalls=%d", shutWhileOpen)
	}

	if err := mgr.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown after completion: %v", err)
	}
	a2Backend.mu.Lock()
	shutAfterClose := a2Backend.shutdownCalls
	detachAfterClose := a2Backend.detachCalls
	a2Backend.mu.Unlock()
	if shutAfterClose != 1 || detachAfterClose != 0 {
		t.Fatalf("expected managed aria2 shut down on close with no downloading tasks, got shutdown=%d detach=%d", shutAfterClose, detachAfterClose)
	}
}

func TestManagerShutdownKeepsManagedAria2WhenOngoing(t *testing.T) {
	a2Client := &fakeAria2Client{}
	f := newTestManager(t, testManagerConfig{
		a2Client: a2Client,
		a2Health: &core.EngineHealth{
			Aria2Available: true,
			Aria2External:  false,
			Aria2Message:   "1.37.0",
		},
	}).start(t)
	mgr := f.mgr
	a2Backend := f.a2Backend

	if _, err := mgr.Add(core.AddRequest{Input: "https://example.com/big.iso"}); err != nil {
		t.Fatalf("add aria2: %v", err)
	}
	if err := mgr.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown with downloading aria2: %v", err)
	}

	a2Backend.mu.Lock()
	shutCalls := a2Backend.shutdownCalls
	detachCalls := a2Backend.detachCalls
	a2Backend.mu.Unlock()
	if shutCalls != 0 || detachCalls != 1 {
		t.Fatalf("expected managed aria2 detached with watcher on Shutdown with downloading task, got shutdown=%d detach=%d", shutCalls, detachCalls)
	}
	a2Client.mu.Lock()
	saveCalls := a2Client.saveSessionCalls
	a2Client.mu.Unlock()
	if saveCalls != 1 {
		t.Fatalf("expected SaveSession called once when detaching managed aria2, got %d", saveCalls)
	}

	tmpDir2 := t.TempDir()
	pausedStore := &fakeStore{
		history: []core.Download{
			{
				ID:         "aria2:p1",
				ExternalID: "p1",
				Source:     "https://example.com/paused.iso",
				Engine:     core.EngineAria2,
				Title:      "paused.iso",
				Dir:        tmpDir2,
				Status:     core.StatusPaused,
			},
		},
	}
	f2 := newTestManager(t, testManagerConfig{
		cfg:   core.DefaultConfig(tmpDir2),
		store: pausedStore,
		a2Health: &core.EngineHealth{
			Aria2Available: true,
			Aria2External:  false,
			Aria2Message:   "1.37.0",
		},
	}).start(t)
	mgr2 := f2.mgr
	a2Backend2 := f2.a2Backend
	if err := mgr2.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown paused mgr2: %v", err)
	}
	a2Backend2.mu.Lock()
	shutCalls2 := a2Backend2.shutdownCalls
	detachCalls2 := a2Backend2.detachCalls
	a2Backend2.mu.Unlock()
	if shutCalls2 != 1 || detachCalls2 != 0 {
		t.Fatalf("expected managed aria2 shut down when only paused tasks exist, got shutdown=%d detach=%d", shutCalls2, detachCalls2)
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

func TestManagerAria2ReconnectAfterTransientDisconnect(t *testing.T) {
	a2Client := &fakeAria2Client{}
	cfg := core.DefaultConfig(t.TempDir())
	cfg.ExternalRPCURL = "http://127.0.0.1/jsonrpc"
	f := newTestManager(t, testManagerConfig{
		cfg:        cfg,
		a2Client:   a2Client,
		a2External: true,
		a2Health: &core.EngineHealth{
			Aria2Available: true,
			Aria2External:  true,
			Aria2Message:   "external",
		},
	}).start(t)
	mgr := f.mgr

	a2Client.mu.Lock()
	a2Client.tellErr = errors.New("connection refused")
	a2Client.mu.Unlock()

	waitForCondition(t, 3*time.Second, func() bool {
		return !mgr.Snapshot().Health.Aria2Available
	}, "expected Aria2Available to drop on disconnect")

	a2Client.mu.Lock()
	a2Client.tellErr = nil
	a2Client.mu.Unlock()

	waitForCondition(t, 3*time.Second, func() bool {
		return mgr.Snapshot().Health.Aria2Available
	}, "expected Aria2Available to recover after transient disconnect")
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
