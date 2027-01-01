package app

import (
	"testing"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestIsRetryableStreamError(t *testing.T) {
	retryable := []string{
		"HTTP Error 403: Forbidden",
		"response status=503",
		"URL expired",
		"connection reset by peer",
		"HTTP 410 Gone",
		"i/o timeout",
	}
	for _, msg := range retryable {
		if !isRetryableStreamError(msg) {
			t.Fatalf("expected %q to be retryable", msg)
		}
	}
	nonRetryable := []string{
		"",
		"permission denied writing local disk",
		"invalid url format",
	}
	for _, msg := range nonRetryable {
		if isRetryableStreamError(msg) {
			t.Fatalf("expected %q not to be retryable", msg)
		}
	}
}

func TestReconstructPendingMergesUsesPersistedMetadata(t *testing.T) {
	m := NewManager(core.DefaultConfig("/tmp/dl"), nil, nil, nil, "")
	m.reg.Upsert(&core.Download{
		ID:             core.Aria2IDPrefix + "vid1",
		ExternalID:     "vid1",
		Engine:         core.EngineAria2,
		Title:          "Custom Video Name",
		Dir:            "/tmp/dl/job1",
		Files:          []string{"/tmp/dl/job1/v.fvideo.mp4"},
		MergeRole:      "video",
		MergePeerID:    core.Aria2IDPrefix + "aud1",
		MergeOutputExt: "mkv",
		Status:         core.StatusCompleted,
	})
	m.reg.Upsert(&core.Download{
		ID:             core.Aria2IDPrefix + "aud1",
		ExternalID:     "aud1",
		Engine:         core.EngineAria2,
		Title:          "Totally Different Audio Label",
		Dir:            "/tmp/dl/job1",
		Files:          []string{"/tmp/dl/job1/a.faudio.m4a"},
		MergeRole:      "audio",
		MergePeerID:    core.Aria2IDPrefix + "vid1",
		MergeOutputExt: "mkv",
		Status:         core.StatusCompleted,
	})

	m.mu.Lock()
	m.reconstructPendingMergesLocked()
	pm, ok := m.merges["vid1"]
	m.mu.Unlock()

	if !ok {
		t.Fatal("expected pending merge reconstructed from persisted metadata")
	}
	if pm.audioGID != "aud1" || pm.outputExt != "mkv" {
		t.Fatalf("unexpected pending merge: %+v", pm)
	}
	if !m.HasActiveJobs() {
		t.Fatal("expected HasActiveJobs to be true while pending merge exists")
	}
	if m.ActiveMergeCount() != 1 {
		t.Fatalf("expected ActiveMergeCount=1, got %d", m.ActiveMergeCount())
	}
}
