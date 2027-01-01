package app_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/ytdlp"
)

func TestManagerMediaResolvesSingleAndDualStreamsToAria2(t *testing.T) {
	a2Client := &fakeAria2Client{}
	ytBackend := newFakeYtBackend()
	ytBackend.resolveRes = ytdlp.ResolvedMedia{
		Title: "HD Clip",
		Video: &ytdlp.ResolvedStream{
			URL:      "https://cdn.example.com/v.mp4",
			Filename: "hd.fvideo.mp4",
			Ext:      "mp4",
			FormatID: "137",
			Filesize: 1000,
			Protocol: "https",
		},
		Audio: &ytdlp.ResolvedStream{
			URL:      "https://cdn.example.com/a.m4a",
			Filename: "hd.faudio.m4a",
			Ext:      "m4a",
			FormatID: "140",
			Filesize: 200,
			Protocol: "https",
		},
		NeedsMerge: true,
		OutputExt:  "mkv",
	}
	f := newTestManager(t, testManagerConfig{
		a2Client:  a2Client,
		ytBackend: ytBackend,
	}).start(t)

	added, err := f.mgr.Add(core.AddRequest{Input: "https://youtube.com/watch?v=dual1"})
	if err != nil {
		t.Fatalf("Add media: %v", err)
	}
	if len(added) != 1 || added[0].Engine != core.EngineAria2 {
		t.Fatalf("expected resolved media job routed to aria2, got %+v", added)
	}
	if added[0].Title != "HD Clip" || added[0].TotalBytes != 1200 {
		t.Fatalf("unexpected resolved metadata: %+v", added[0])
	}
	a2Client.mu.Lock()
	uriCount := len(a2Client.addedURIs)
	a2Client.mu.Unlock()
	if uriCount != 2 {
		t.Fatalf("expected 2 aria2 URIs for dual stream, got %d", uriCount)
	}

	if err := f.mgr.Remove(added[0].ID, true); err != nil {
		t.Fatalf("Remove media job: %v", err)
	}
	if f.store.deleteCallCount() != 1 {
		t.Fatalf("expected 1 DeleteJobFiles call, got %d", f.store.deleteCallCount())
	}
}

func TestManagerMediaUsesSubfolderAndAria2Retry(t *testing.T) {
	a2Client := &fakeAria2Client{}
	f := newTestManager(t, testManagerConfig{a2Client: a2Client}).start(t)
	tmpDir := f.dir

	added, err := f.mgr.Add(core.AddRequest{Input: "https://youtube.com/watch?v=folder1"})
	if err != nil {
		t.Fatalf("Add media: %v", err)
	}
	job := added[0]
	if job.Dir == tmpDir || filepath.Dir(job.Dir) != tmpDir {
		t.Fatalf("expected media job dir to be a subfolder of %q, got %q", tmpDir, job.Dir)
	}
	if err := os.MkdirAll(job.Dir, 0o755); err != nil {
		t.Fatalf("mkdir jobDir: %v", err)
	}

	if err := f.mgr.Cancel(job.ID); err != nil {
		t.Fatalf("Cancel: %v", err)
	}
	a2Client.mu.Lock()
	a2Client.stopped = append(a2Client.stopped, core.Download{
		ID:         job.ID,
		ExternalID: job.ExternalID,
		Source:     job.Source,
		SourceKind: core.SourceHTTP,
		Engine:     core.EngineAria2,
		Title:      job.Title,
		Dir:        job.Dir,
		Status:     core.StatusCanceled,
	})
	a2Client.mu.Unlock()

	waitForCondition(t, 2*time.Second, func() bool {
		d, ok := findDownload(f.mgr.Snapshot(), job.ID)
		return ok && d.Status == core.StatusCanceled
	}, "media job canceled")

	if err := f.mgr.Retry(job.ID); err != nil {
		t.Fatalf("Retry: %v", err)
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
