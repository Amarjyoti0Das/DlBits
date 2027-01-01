package app_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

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
	if ytAdded[0].Engine != core.EngineAria2 || ytAdded[0].ExternalOnly {
		t.Fatalf("expected resolved media job routed to aria2 with ExternalOnly=false, got %+v", ytAdded[0])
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
	a2Client.mu.Lock()
	baselinePolls := a2Client.tellActiveCalls
	a2Client.mu.Unlock()
	waitForCondition(t, 3*time.Second, func() bool {
		a2Client.mu.Lock()
		defer a2Client.mu.Unlock()
		return a2Client.tellActiveCalls >= baselinePolls+2
	}, "unchanged aria2 poll ticks")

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
