package app

import (
	"testing"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

func TestYtDlpProgressRemainsMonotonicWithinItem(t *testing.T) {
	m := newSyncManager(nil, false)
	id := "yt-mono"
	runID := uint64(1)
	job := &core.Download{
		ID:            id,
		Engine:        core.EngineYtDlp,
		Status:        core.StatusActive,
		PlaylistIndex: 1,
		PlaylistCount: 2,
	}
	m.reg.Upsert(job)
	m.ytState.ensureMaps()
	m.ytState.running[id] = runID

	m.onYtDlpProgress(id, runID, core.YtDlpProgress{
		Status:          "downloading",
		DownloadedBytes: 500,
		TotalBytes:      1000,
		Progress:        50,
		PlaylistIndex:   1,
		PlaylistCount:   2,
	})
	m.onYtDlpProgress(id, runID, core.YtDlpProgress{
		Status:          "downloading",
		DownloadedBytes: 0,
		TotalBytes:      800,
		Progress:        12,
		PlaylistIndex:   1,
		PlaylistCount:   2,
	})

	got, ok := m.reg.Get(id)
	if !ok {
		t.Fatal("missing job")
	}
	if got.CompletedBytes != 500 || got.TotalBytes != 1000 || got.Progress != 50 {
		t.Fatalf("expected monotonic progress (500/1000, 50%%), got (%d/%d, %.1f%%)", got.CompletedBytes, got.TotalBytes, got.Progress)
	}

	m.onYtDlpProgress(id, runID, core.YtDlpProgress{
		Status:          "downloading",
		DownloadedBytes: 100,
		TotalBytes:      1200,
		Progress:        8.3,
		PlaylistIndex:   2,
		PlaylistCount:   2,
	})
	got, _ = m.reg.Get(id)
	if got.CompletedBytes != 100 || got.TotalBytes != 1200 || got.Progress != 8.3 {
		t.Fatalf("expected playlist advance reset (100/1200, 8.3%%), got (%d/%d, %.1f%%)", got.CompletedBytes, got.TotalBytes, got.Progress)
	}
}
