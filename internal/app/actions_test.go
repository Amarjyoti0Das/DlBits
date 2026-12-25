package app_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

func TestManagerYtDlpConcurrencyAndPriority(t *testing.T) {
	cfg := core.DefaultConfig(t.TempDir())
	cfg.MaxConcurrentDownloads = 1
	f := newTestManager(t, testManagerConfig{cfg: cfg}).start(t)
	mgr := f.mgr
	ytBackend := f.ytBackend

	j1, err := mgr.Add(core.AddRequest{Input: "https://youtube.com/watch?v=1"})
	if err != nil {
		t.Fatalf("add j1: %v", err)
	}
	id1 := j1[0].ID

	waitForCondition(t, 2*time.Second, func() bool {
		d, ok := findDownload(mgr.Snapshot(), id1)
		return ok && d.Status == core.StatusActive
	}, "j1 becomes active")

	j2, err := mgr.Add(core.AddRequest{Input: "https://youtube.com/watch?v=2"})
	if err != nil {
		t.Fatalf("add j2: %v", err)
	}
	id2 := j2[0].ID

	j3, err := mgr.Add(core.AddRequest{Input: "https://youtube.com/watch?v=3"})
	if err != nil {
		t.Fatalf("add j3: %v", err)
	}
	id3 := j3[0].ID

	time.Sleep(50 * time.Millisecond)
	if got := ytBackend.startedOrder(); !reflect.DeepEqual(got, []string{id1}) {
		t.Fatalf("expected only j1 started under limit 1, got %v", got)
	}

	if err := mgr.MovePriority(id3, -1); err != nil {
		t.Fatalf("MovePriority j3 up failed: %v", err)
	}

	if err := mgr.Pause(id1); err != nil {
		t.Fatalf("Pause j1 failed: %v", err)
	}

	waitForCondition(t, 2*time.Second, func() bool {
		d1, ok1 := findDownload(mgr.Snapshot(), id1)
		d3, ok3 := findDownload(mgr.Snapshot(), id3)
		return ok1 && d1.Status == core.StatusPaused && ok3 && d3.Status == core.StatusActive && len(ytBackend.startedOrder()) == 2
	}, "j1 paused and prioritized j3 active")

	if got := ytBackend.startedOrder(); !reflect.DeepEqual(got, []string{id1, id3}) {
		t.Fatalf("expected priority order [%s %s], got %v", id1, id3, got)
	}

	h3, ok := ytBackend.handleFor(id3)
	if !ok {
		t.Fatalf("missing handle for j3")
	}
	h3.cb.OnProgress(core.YtDlpProgress{
		Status:          "downloading",
		DownloadedBytes: 500,
		TotalBytes:      1000,
		Speed:           2048,
		Progress:        50,
		Title:           "Video 3",
	})
	for i := 0; i < 60; i++ {
		h3.cb.OnLog("line \x1b[31m" + string(rune('a'+(i%26))) + "\x1b[0m")
	}

	snap := mgr.Snapshot()
	d3, ok := findDownload(snap, id3)
	if !ok {
		t.Fatalf("missing j3 in snapshot")
	}
	if len(d3.LogTail) != 50 {
		t.Fatalf("expected log tail capped at 50, got %d", len(d3.LogTail))
	}
	if strings.Contains(d3.LogTail[0], "\x1b") {
		t.Fatalf("expected sanitized ASCII log line, got %q", d3.LogTail[0])
	}
	if snap.Stats.DownloadSpeed != 2048 {
		t.Fatalf("expected global download speed 2048, got %d", snap.Stats.DownloadSpeed)
	}

	d3.LogTail[0] = "mutated"
	d3Again, _ := findDownload(mgr.Snapshot(), id3)
	if d3Again.LogTail[0] == "mutated" {
		t.Fatalf("snapshot LogTail was not deep-copied")
	}

	if err := mgr.Resume(id1); err != nil {
		t.Fatalf("Resume j1 failed: %v", err)
	}
	waitForCondition(t, 2*time.Second, func() bool {
		d1, ok1 := findDownload(mgr.Snapshot(), id1)
		return ok1 && d1.Status == core.StatusQueued
	}, "j1 re-enqueued")

	h3.finish(nil, false, false)

	waitForCondition(t, 2*time.Second, func() bool {
		d2, ok2 := findDownload(mgr.Snapshot(), id2)
		d3f, ok3 := findDownload(mgr.Snapshot(), id3)
		return ok3 && d3f.Status == core.StatusCompleted && ok2 && d2.Status == core.StatusActive
	}, "j3 completed and j2 active")
}

func TestManagerRetryAndDeleteFiles(t *testing.T) {
	a2Client := &fakeAria2Client{}
	f := newTestManager(t, testManagerConfig{a2Client: a2Client}).start(t)
	tmpDir := f.dir
	mgr := f.mgr
	store := f.store
	ytBackend := f.ytBackend
	cfg := f.cfg

	ytAdded, err := mgr.Add(core.AddRequest{Input: "https://youtube.com/watch?v=retry1"})
	if err != nil {
		t.Fatalf("add yt: %v", err)
	}
	ytID := ytAdded[0].ID

	waitForCondition(t, 2*time.Second, func() bool {
		_, ok := ytBackend.handleFor(ytID)
		return ok
	}, "yt job started")

	h1, _ := ytBackend.handleFor(ytID)
	h1.cb.OnFile(filepath.Join(tmpDir, "video.mp4"))
	h1.finish(errors.New("network drop"), false, false)

	waitForCondition(t, 2*time.Second, func() bool {
		d, ok := findDownload(mgr.Snapshot(), ytID)
		return ok && d.Status == core.StatusFailed
	}, "yt job failed")

	if err := mgr.Retry(ytID); err != nil {
		t.Fatalf("Retry yt failed: %v", err)
	}

	waitForCondition(t, 2*time.Second, func() bool {
		return len(ytBackend.startedOrder()) == 2
	}, "yt job restarted after retry")

	if err := mgr.Remove(ytID, true); err != nil {
		t.Fatalf("Remove(ytID, true) failed: %v", err)
	}
	if _, ok := findDownload(mgr.Snapshot(), ytID); ok {
		t.Fatalf("expected yt job removed from snapshot")
	}
	if store.deleteCallCount() != 1 {
		t.Fatalf("expected 1 DeleteJobFiles call, got %d", store.deleteCallCount())
	}

	a2Client.mu.Lock()
	a2Client.stopped = append(a2Client.stopped, core.Download{
		ID:           "aria2:old-fail",
		ExternalID:   "old-fail",
		Source:       "https://example.com/retry.bin",
		SourceKind:   core.SourceHTTP,
		Engine:       core.EngineAria2,
		Title:        "retry.bin",
		Dir:          tmpDir,
		Status:       core.StatusFailed,
		ErrorMessage: "boom",
	})
	a2Client.mu.Unlock()

	a2Added, err := mgr.Add(core.AddRequest{Input: "https://example.com/retry2.bin"})
	if err != nil {
		t.Fatalf("add aria2: %v", err)
	}
	if err := mgr.UpdateConfig(cfg); err != nil {
		t.Fatalf("UpdateConfig failed: %v", err)
	}
	a2Client.mu.Lock()
	if a2Client.changeGlobalCalls != 1 {
		a2Client.mu.Unlock()
		t.Fatalf("expected managed ChangeGlobalOption call, got %d", a2Client.changeGlobalCalls)
	}
	a2Client.mu.Unlock()
	a2ID := a2Added[0].ID
	if err := mgr.Cancel(a2ID); err != nil {
		t.Fatalf("Cancel aria2: %v", err)
	}
	a2Client.mu.Lock()
	a2Client.stopped = append(a2Client.stopped, core.Download{
		ID:         a2ID,
		ExternalID: a2Added[0].ExternalID,
		Source:     "https://example.com/retry2.bin",
		SourceKind: core.SourceHTTP,
		Engine:     core.EngineAria2,
		Title:      "retry2.bin",
		Dir:        tmpDir,
		Status:     core.StatusCanceled,
	})
	a2Client.mu.Unlock()

	waitForCondition(t, 2*time.Second, func() bool {
		d, ok := findDownload(mgr.Snapshot(), a2ID)
		return ok && d.Status == core.StatusCanceled
	}, "aria2 job canceled")

	if err := mgr.Retry(a2ID); err != nil {
		t.Fatalf("Retry aria2 failed: %v", err)
	}
	a2Client.mu.Lock()
	if len(a2Client.removedResultGIDs) != 1 || a2Client.removedResultGIDs[0] != a2Added[0].ExternalID {
		a2Client.mu.Unlock()
		t.Fatalf("expected RemoveDownloadResult for %s, got %v", a2Added[0].ExternalID, a2Client.removedResultGIDs)
	}
	a2Client.mu.Unlock()
}

func TestManagerPauseAndCancelIgnoreYtDlpSignalWaitError(t *testing.T) {
	cfg := core.DefaultConfig(t.TempDir())
	cfg.MaxConcurrentDownloads = 2
	f := newTestManager(t, testManagerConfig{cfg: cfg}).start(t)
	mgr := f.mgr
	ytBackend := f.ytBackend

	pauseJob, err := mgr.Add(core.AddRequest{Input: "https://youtube.com/watch?v=sigpause"})
	if err != nil {
		t.Fatalf("add pause job: %v", err)
	}
	cancelJob, err := mgr.Add(core.AddRequest{Input: "https://youtube.com/watch?v=sigcancel"})
	if err != nil {
		t.Fatalf("add cancel job: %v", err)
	}
	pauseID := pauseJob[0].ID
	cancelID := cancelJob[0].ID

	waitForCondition(t, 2*time.Second, func() bool {
		_, okP := ytBackend.handleFor(pauseID)
		_, okC := ytBackend.handleFor(cancelID)
		return okP && okC
	}, "both yt-dlp jobs active")

	if err := mgr.Pause(pauseID); err != nil {
		t.Fatalf("expected Pause to ignore signal wait error, got %v", err)
	}
	dPause, ok := findDownload(mgr.Snapshot(), pauseID)
	if !ok || dPause.Status != core.StatusPaused {
		t.Fatalf("expected paused status after Pause, got %+v (ok=%v)", dPause, ok)
	}

	if err := mgr.Cancel(cancelID); err != nil {
		t.Fatalf("expected Cancel to ignore signal wait error, got %v", err)
	}
	dCancel, ok := findDownload(mgr.Snapshot(), cancelID)
	if !ok || dCancel.Status != core.StatusCanceled {
		t.Fatalf("expected canceled status after Cancel, got %+v (ok=%v)", dCancel, ok)
	}
}

func TestManagerClearByStatusAndRetryAllFailed(t *testing.T) {
	dir := t.TempDir()
	store := &fakeStore{
		history: []core.Download{
			{
				ID:     "aria2:done1",
				Source: "https://example.com/done.iso",
				Engine: core.EngineAria2,
				Title:  "Done",
				Dir:    dir,
				Status: core.StatusCompleted,
			},
			{
				ID:     "aria2:fail1",
				Source: "https://example.com/fail.iso",
				Engine: core.EngineAria2,
				Title:  "Fail",
				Dir:    dir,
				Status: core.StatusFailed,
			},
			{
				ID:     "aria2:cancel1",
				Source: "https://example.com/cancel.iso",
				Engine: core.EngineAria2,
				Title:  "Cancel",
				Dir:    dir,
				Status: core.StatusCanceled,
			},
			{
				ID:     "aria2:active1",
				Source: "https://example.com/active.iso",
				Engine: core.EngineAria2,
				Title:  "Active",
				Dir:    dir,
				Status: core.StatusActive,
			},
		},
	}
	f := newTestManager(t, testManagerConfig{store: store}).start(t)
	mgr := f.mgr

	cleared, err := mgr.ClearByStatus(core.StatusCompleted, core.StatusActive)
	if err != nil {
		t.Fatalf("ClearByStatus returned error: %v", err)
	}
	if cleared != 1 {
		t.Fatalf("expected 1 cleared completed download (active ignored), got %d", cleared)
	}
	if len(store.deletedCalls) != 0 {
		t.Fatalf("expected ClearByStatus not to delete files on disk, got %d deletes", len(store.deletedCalls))
	}

	retried, err := mgr.RetryAllFailed()
	if err != nil {
		t.Fatalf("RetryAllFailed returned error: %v", err)
	}
	if retried != 2 {
		t.Fatalf("expected 2 retried failed/canceled downloads, got %d", retried)
	}
}

func TestManagerPauseCancelRaceWithDispatch(t *testing.T) {
	cfg := core.DefaultConfig(t.TempDir())
	cfg.MaxConcurrentDownloads = 1
	f := newTestManager(t, testManagerConfig{
		cfg: cfg,
		a2Health: &core.EngineHealth{
			Aria2Available: true,
			Aria2Message:   "ok",
		},
	}).start(t)
	mgr := f.mgr
	ytBackend := f.ytBackend

	added, err := mgr.Add(core.AddRequest{
		Input:  "https://www.youtube.com/watch?v=r1\nhttps://www.youtube.com/watch?v=r2\nhttps://www.youtube.com/watch?v=r3",
		Engine: core.EngineYtDlp,
	})
	if err != nil {
		t.Fatalf("Add: %v", err)
	}

	var firstHandle *fakeYtHandle
	waitForCondition(t, 2*time.Second, func() bool {
		h, ok := ytBackend.handleFor(added[0].ID)
		if ok {
			firstHandle = h
		}
		return ok
	}, "first job did not start")

	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		firstHandle.finish(nil, false, false)
	}()
	go func() {
		defer wg.Done()
		_ = mgr.Pause(added[1].ID)
	}()
	go func() {
		defer wg.Done()
		_ = mgr.Cancel(added[2].ID)
	}()
	wg.Wait()

	waitForCondition(t, 2*time.Second, func() bool {
		snap := mgr.Snapshot()
		j1, ok1 := findDownload(snap, added[1].ID)
		j2, ok2 := findDownload(snap, added[2].ID)
		return ok1 && ok2 && j1.Status == core.StatusPaused && j2.Status == core.StatusCanceled
	}, "queued jobs did not transition to paused/canceled")
}

func TestManagerUpdateConfigAndMovePriorityAria2(t *testing.T) {
	a2Client := &fakeAria2Client{}
	f := newTestManager(t, testManagerConfig{
		a2Client: a2Client,
		a2Health: &core.EngineHealth{
			Aria2Available: true,
			Aria2Message:   "ok",
		},
	}).start(t)
	mgr := f.mgr
	cfg := f.cfg

	badCfg := cfg
	badCfg.MaxConcurrentDownloads = 0
	if err := mgr.UpdateConfig(badCfg); err == nil {
		t.Fatalf("expected validation error for MaxConcurrentDownloads=0")
	}

	added, err := mgr.Add(core.AddRequest{
		Input:  "https://example.com/file.iso",
		Engine: core.EngineAria2,
	})
	if err != nil {
		t.Fatalf("Add: %v", err)
	}

	goodCfg := cfg
	goodCfg.MaxConcurrentDownloads = 4
	if err := mgr.UpdateConfig(goodCfg); err != nil {
		t.Fatalf("UpdateConfig: %v", err)
	}

	a2Client.mu.Lock()
	globalCalls := a2Client.changeGlobalCalls
	a2Client.mu.Unlock()
	if globalCalls == 0 {
		t.Fatalf("expected ChangeGlobalOption call in managed mode")
	}

	if err := mgr.MovePriority(added[0].ID, 0); err != nil {
		t.Fatalf("MovePriority delta=0: %v", err)
	}
	if err := mgr.MovePriority(added[0].ID, -1); err != nil {
		t.Fatalf("MovePriority aria2: %v", err)
	}
	a2Client.mu.Lock()
	posCalls := len(a2Client.positionChanges)
	a2Client.mu.Unlock()
	if posCalls != 1 {
		t.Fatalf("expected 1 ChangePosition call, got %d", posCalls)
	}
}

func TestYtDlpUsesSubfolderAndRemoveDeletesPartFiles(t *testing.T) {
	f := newTestManager(t, testManagerConfig{}).start(t)
	added, err := f.mgr.Add(core.AddRequest{Input: "https://youtube.com/watch?v=folder1"})
	if err != nil {
		t.Fatalf("Add yt-dlp: %v", err)
	}
	job := added[0]
	wantDir := filepath.Join(f.cfg.DownloadDir, job.ID)
	if job.Dir != wantDir {
		t.Fatalf("expected yt-dlp job dir %q, got %q", wantDir, job.Dir)
	}

	if err := os.MkdirAll(job.Dir, 0o755); err != nil {
		t.Fatalf("mkdir jobDir: %v", err)
	}
	keepSibling := filepath.Join(f.cfg.DownloadDir, "keep.txt")
	if err := os.WriteFile(keepSibling, []byte("keep"), 0o600); err != nil {
		t.Fatalf("write sibling: %v", err)
	}
	for _, name := range []string{"clip.fvideo.webm.part", "clip.faudio.webm.part.aria2", "clip.fvideo.webm.ytdl"} {
		if err := os.WriteFile(filepath.Join(job.Dir, name), []byte("partial"), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	if err := f.mgr.Remove(job.ID, true); err != nil {
		t.Fatalf("Remove(job.ID, true): %v", err)
	}
	if _, err := os.Stat(job.Dir); !os.IsNotExist(err) {
		t.Fatalf("expected job dir %q removed, stat err = %v", job.Dir, err)
	}
	if _, err := os.Stat(keepSibling); err != nil {
		t.Fatalf("expected sibling %q intact, stat err = %v", keepSibling, err)
	}

	a2Added, err := f.mgr.Add(core.AddRequest{
		Input:  "https://example.com/archive.zip",
		Engine: core.EngineAria2,
	})
	if err != nil {
		t.Fatalf("Add aria2: %v", err)
	}
	a2Job := a2Added[0]
	if a2Job.Dir == f.cfg.DownloadDir || filepath.Dir(a2Job.Dir) != f.cfg.DownloadDir {
		t.Fatalf("expected aria2 job dir to be a subfolder of %q, got %q", f.cfg.DownloadDir, a2Job.Dir)
	}
}
