package tui

import (
	"context"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/tui/components"
	"github.com/Amarjyoti0Das/DlBits/internal/tui/layout"
	"github.com/Amarjyoti0Das/DlBits/internal/tui/modals"
)

func TestHitMapAndMemoizedCache(t *testing.T) {
	var hm layout.HitMap
	hm.Register("tab:0", layout.Rect{X: 1, Y: 2, W: 8, H: 1})
	hm.Register("row:0", layout.Rect{X: 0, Y: 4, W: 80, H: 1})
	if id, ok := hm.HitTest(3, 2); !ok || id != "tab:0" {
		t.Fatalf("expected tab:0, got %q %v", id, ok)
	}
	if _, ok := hm.HitTest(50, 10); ok {
		t.Fatal("expected miss")
	}

	var cache components.JobCache
	jobs := []core.Job{
		{ID: "1", Title: "zeta.iso", Status: core.StatusPaused, AddedAt: time.Now()},
		{ID: "2", Title: "alpha.mp4", Status: core.StatusActive, AddedAt: time.Now()},
	}
	pending := cache.Filter(jobs, 1, components.TabPending, "", components.SortTitle, false)
	if len(pending) != 1 || pending[0].ID != "1" {
		t.Fatalf("expected paused job in pending tab, got %+v", pending)
	}
	// Cached call should return identical slice without re-sorting.
	cached := cache.Filter(jobs, 1, components.TabPending, "", components.SortTitle, false)
	if len(cached) != 1 || cached[0].ID != "1" {
		t.Fatal("cache mismatch")
	}
}

func TestAppModelDeltaAndModalStack(t *testing.T) {
	m := NewModel(context.Background(), nil)
	m.applyDelta(app.DeltaEvent{
		Seq:  1,
		Kind: app.DeltaJobAdded,
		Job: &core.Job{
			ID:     "job1",
			Title:  "test.zip",
			Status: core.StatusActive,
		},
	})
	if len(m.snap.Jobs) != 1 || m.snap.Jobs[0].Title != "test.zip" {
		t.Fatalf("expected delta job added, got %+v", m.snap.Jobs)
	}
	m.modals.Push(&modals.HelpModal{})
	if m.modals.Empty() {
		t.Fatal("expected non-empty modal stack")
	}
	_ = m.View()
	m.modals.Pop()
	if !m.modals.Empty() {
		t.Fatal("expected empty modal stack")
	}
}
