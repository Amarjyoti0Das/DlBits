package app_test

import (
	"testing"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestManagerEmitsDomainEventsOnLifecycle(t *testing.T) {
	f := newTestManager(t, testManagerConfig{})
	f.mgr.RefreshHealth()
	_, startSeq, needSnap := f.mgr.EventsSince(0)
	if !needSnap || startSeq == 0 {
		t.Fatalf("expected initial snapshot requirement with non-zero seq, needSnap=%v seq=%d", needSnap, startSeq)
	}

	added, err := f.mgr.Add(core.AddRequest{
		Input:  "https://example.com/archive.tar.gz",
		Engine: core.EngineAria2,
	})
	if err != nil || len(added) != 1 {
		t.Fatalf("Add failed: added=%d err=%v", len(added), err)
	}
	id := added[0].ID

	nextCfg := f.cfg
	nextCfg.MaxConcurrentDownloads = 4
	if err := f.mgr.UpdateConfig(nextCfg); err != nil {
		t.Fatalf("UpdateConfig failed: %v", err)
	}

	if err := f.mgr.Remove(id, false); err != nil {
		t.Fatalf("Remove failed: %v", err)
	}

	evs, latest, needSnap := f.mgr.EventsSince(startSeq)
	if needSnap || latest <= startSeq {
		t.Fatalf("expected deltas after mutations: needSnap=%v start=%d latest=%d", needSnap, startSeq, latest)
	}
	var sawAdd, sawCfg, sawRemove bool
	for _, ev := range evs {
		switch ev.Type {
		case core.SSEEventSpecJobAdded:
			if ev.JobID == id {
				sawAdd = true
			}
		case core.SSEEventSpecConfigUpdated:
			sawCfg = true
		case core.SSEEventSpecJobRemoved:
			if ev.JobID == id {
				sawRemove = true
			}
		}
	}
	if !sawAdd || !sawCfg || !sawRemove {
		t.Fatalf("missing expected events: add=%v cfg=%v remove=%v events=%+v", sawAdd, sawCfg, sawRemove, evs)
	}
}
