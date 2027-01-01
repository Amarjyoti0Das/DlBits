package app

import (
	"context"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestApplyInitialStateReconstructsPendingMediaMerge(t *testing.T) {
	m := newSyncManager(nil, false)
	parentID := "group-media"
	loaded := []core.Download{
		{
			ID:      parentID,
			IsGroup: true,
			Engine:  core.EngineAria2,
			Title:   "Playlist",
			Status:  core.StatusActive,
		},
		{
			ID:         core.Aria2IDPrefix + "video",
			ParentID:   parentID,
			ExternalID: "video",
			Engine:     core.EngineAria2,
			Title:      "Clip",
			Dir:        "/downloads/media",
			Files:      []string{"/downloads/media/clip.fvideo.mp4"},
			Status:     core.StatusCompleted,
		},
		{
			ID:         core.Aria2IDPrefix + "audio",
			ParentID:   parentID,
			ExternalID: "audio",
			Engine:     core.EngineAria2,
			Title:      "Clip (audio)",
			Dir:        "/downloads/media",
			Files:      []string{"/downloads/media/clip.faudio.m4a"},
			Status:     core.StatusCompleted,
		},
	}

	m.applyInitialState(YtDlpHealth{}, loaded, "", false)

	pm, ok := m.merges["video"]
	if !ok {
		t.Fatal("expected restored pending media merge")
	}
	if pm.videoGID != "video" || pm.audioGID != "audio" {
		t.Fatalf("unexpected restored merge pair: %+v", pm)
	}
	if pm.videoFile != "/downloads/media/clip.fvideo.mp4" || pm.audioFile != "/downloads/media/clip.faudio.m4a" {
		t.Fatalf("unexpected restored merge files: %+v", pm)
	}
}

func TestReconstructPendingMergeSkipsAlreadyMergedJobs(t *testing.T) {
	m := newSyncManager(nil, false)
	parentID := "group-media"
	m.reg.Upsert(&core.Download{
		ID:      parentID,
		IsGroup: true,
		Engine:  core.EngineAria2,
		Status:  core.StatusCompleted,
	})
	m.reg.Upsert(&core.Download{
		ID:         core.Aria2IDPrefix + "video",
		ParentID:   parentID,
		ExternalID: "video",
		Engine:     core.EngineAria2,
		Title:      "Clip",
		Dir:        "/downloads/media",
		Files:      []string{"/downloads/media/Clip.mkv"},
		Status:     core.StatusCompleted,
	})
	m.reg.Upsert(&core.Download{
		ID:         core.Aria2IDPrefix + "audio",
		ParentID:   parentID,
		ExternalID: "audio",
		Engine:     core.EngineAria2,
		Title:      "Clip (audio)",
		Dir:        "/downloads/media",
		Status:     core.StatusCompleted,
	})

	m.mu.Lock()
	m.reconstructPendingMergesLocked()
	m.mu.Unlock()

	if len(m.merges) != 0 {
		t.Fatalf("expected already merged jobs to be excluded, got %+v", m.merges)
	}
}

func TestComputeAria2HandoffsIgnoresSelfAndAbsentTargets(t *testing.T) {
	m := newSyncManager(nil, false)
	m.reg.MarkSubmitted("gid-self")
	m.reg.MarkSubmitted("gid-absent")
	m.reg.Upsert(&core.Download{
		ID:         core.Aria2IDPrefix + "gid-absent",
		ExternalID: "gid-absent",
		Engine:     core.EngineAria2,
		Status:     core.StatusActive,
	})

	combined := []core.Download{
		{ExternalID: "gid-self", FollowedBy: []string{"gid-self"}},
		{ExternalID: "gid-absent", FollowedBy: []string{"gid-missing"}},
	}

	m.mu.Lock()
	superseded, handoffs := m.computeAria2HandoffsLocked(combined)
	m.mu.Unlock()

	if len(superseded) != 0 || len(handoffs) != 0 {
		t.Fatalf("expected no handoffs, got superseded=%v handoffs=%v", superseded, handoffs)
	}
	if !m.reg.HasSubmitted("gid-missing") {
		t.Fatal("expected submitted tracking propagated to FollowedBy target")
	}
}

func TestMergeAria2ItemsSkipsMetaGIDs(t *testing.T) {
	m := newSyncManager(nil, false)
	m.metaGIDs["gid-meta"] = struct{}{}
	seen := make(map[string]struct{})
	combined := []core.Download{
		{ExternalID: "gid-meta", Status: core.StatusActive},
		{ExternalID: "gid-real", Status: core.StatusActive},
	}

	m.mu.Lock()
	changed, saveNeeded := m.mergeAria2ItemsLocked(combined, seen, nil, nil, false, time.Now().UTC())
	m.mu.Unlock()

	if !changed || !saveNeeded {
		t.Fatalf("expected changed and saveNeeded for real item, got changed=%v save=%v", changed, saveNeeded)
	}
	if _, ok := m.reg.Get(core.Aria2IDPrefix + "gid-meta"); ok {
		t.Fatal("expected meta GID to be skipped")
	}
	if _, ok := seen[core.Aria2IDPrefix+"gid-meta"]; ok {
		t.Fatal("expected meta GID omitted from seen set")
	}
	if _, ok := m.reg.Get(core.Aria2IDPrefix + "gid-real"); !ok {
		t.Fatal("expected real GID to be merged")
	}
}

func TestDownloadChangedIgnoresLogsAndUpdatedAt(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	a := &core.Download{ID: "aria2:1", Status: core.StatusActive, UpdatedAt: t0, LogTail: []string{"l1"}}
	b := &core.Download{ID: "aria2:1", Status: core.StatusActive, UpdatedAt: t0.Add(time.Minute), LogTail: []string{"l1", "l2"}}
	if downloadChanged(a, b) {
		t.Fatal("expected downloadChanged=false when only UpdatedAt and LogTail differ")
	}

	c := *a
	c.CompletedBytes = 42
	if !downloadChanged(a, &c) {
		t.Fatal("expected downloadChanged=true when CompletedBytes changes")
	}
}

func TestFinishGroupedMediaMergeRetainsStreamTotalsAndSubtasks(t *testing.T) {
	m := newSyncManager(nil, false)
	parentID := "group-media"
	videoID := core.Aria2IDPrefix + "video"
	audioID := core.Aria2IDPrefix + "audio"
	m.reg.Upsert(&core.Download{
		ID:        parentID,
		IsGroup:   true,
		Engine:    core.EngineAria2,
		Dir:       "/downloads/media",
		Status:    core.StatusActive,
		IsMerging: true,
	})
	m.reg.Upsert(&core.Download{
		ID:             videoID,
		ParentID:       parentID,
		ExternalID:     "video",
		Engine:         core.EngineAria2,
		Title:          "Clip",
		Dir:            "/downloads/media",
		Files:          []string{"/downloads/media/clip.fvideo.mp4"},
		TotalBytes:     80,
		CompletedBytes: 80,
		Progress:       100,
		Status:         core.StatusCompleted,
		IsMerging:      true,
	})
	m.reg.Upsert(&core.Download{
		ID:             audioID,
		ParentID:       parentID,
		ExternalID:     "audio",
		Engine:         core.EngineAria2,
		Title:          "Clip (audio)",
		Dir:            "/downloads/media",
		Files:          []string{"/downloads/media/clip.faudio.m4a"},
		TotalBytes:     20,
		CompletedBytes: 20,
		Progress:       100,
		Status:         core.StatusCompleted,
	})

	m.finishMediaMerge(videoID, audioID, "video", "/downloads/media/clip.mp4", nil)

	parent, ok := m.GetDownload(parentID)
	if !ok {
		t.Fatal("expected grouped parent task")
	}

	if parent.Status != core.StatusCompleted || parent.TotalBytes != 100 || len(parent.Subfiles) != 2 {
		t.Fatalf("unexpected grouped merge result: %+v", parent)
	}
	if _, ok := m.GetDownload(audioID); !ok {
		t.Fatal("expected completed audio stream to remain as a subtask")
	}
	if len(parent.Files) != 1 || parent.Files[0] != "/downloads/media/clip.mp4" {
		t.Fatalf("expected parent files to contain the merged output, got %v", parent.Files)
	}
}

func TestCancelGroupedTaskCancelsPendingMerge(t *testing.T) {
	m := newSyncManager(nil, false)
	parentID := "group-media"
	videoID := core.Aria2IDPrefix + "video"
	audioID := core.Aria2IDPrefix + "audio"
	m.reg.Upsert(&core.Download{ID: parentID, IsGroup: true, Engine: core.EngineAria2, IsMerging: true, Status: core.StatusActive})
	m.reg.Upsert(&core.Download{ID: videoID, ParentID: parentID, ExternalID: "video", Engine: core.EngineAria2, Status: core.StatusCompleted, IsMerging: true})
	m.reg.Upsert(&core.Download{ID: audioID, ParentID: parentID, ExternalID: "audio", Engine: core.EngineAria2, Status: core.StatusCompleted})
	ctx, cancel := context.WithCancel(context.Background())
	m.merges["video"] = &pendingMediaMerge{videoGID: "video", audioGID: "audio", cancel: cancel}

	if err := m.Cancel(parentID); err != nil {
		t.Fatalf("cancel grouped task: %v", err)
	}
	select {
	case <-ctx.Done():
	default:
		t.Fatal("expected parent cancel to cancel the pending media merge")
	}
	m.finishMediaMerge(videoID, audioID, "video", "", context.Canceled)
	parent, ok := m.GetDownload(parentID)
	if !ok || parent.Status != core.StatusCanceled {
		t.Fatalf("expected canceled grouped parent, got %+v", parent)
	}
}
