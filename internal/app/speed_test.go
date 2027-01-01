package app

import (
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestSpeedSmootherInitializesAndSmooths(t *testing.T) {
	s := newSpeedSmoother()
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	if got := s.update("dl", 1000, base); got != 1000 {
		t.Fatalf("expected first sample 1000, got %d", got)
	}
	if got := s.update("dl", 2000, base); got != 1000 {
		t.Fatalf("expected same-timestamp burst to hold 1000, got %d", got)
	}
	afterSpike := s.update("dl", 5000, base.Add(500*time.Millisecond))
	if afterSpike <= 1000 || afterSpike >= 5000 {
		t.Fatalf("expected smoothed spike between 1000 and 5000, got %d", afterSpike)
	}
	afterDrop := s.update("dl", 1000, base.Add(1000*time.Millisecond))
	if afterDrop <= 1000 || afterDrop >= afterSpike {
		t.Fatalf("expected smooth decay toward 1000 below %d, got %d", afterSpike, afterDrop)
	}
}

func TestSpeedSmootherResetsOnGapZeroAndDelete(t *testing.T) {
	s := newSpeedSmoother()
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	s.update("dl", 1000, base)
	if got := s.update("dl", 4000, base.Add(6*time.Second)); got != 4000 {
		t.Fatalf("expected gap reset to 4000, got %d", got)
	}

	s.delete("dl")
	if got := s.update("dl", 0, base.Add(7*time.Second)); got != 0 {
		t.Fatalf("expected zero sample 0, got %d", got)
	}
	if got := s.update("dl", 3000, base.Add(7500*time.Millisecond)); got != 3000 {
		t.Fatalf("expected snap from zero to 3000, got %d", got)
	}
}

func TestCalcSmoothedETA(t *testing.T) {
	got := calcSmoothedETA(core.StatusActive, 1000, 200, 400, 99*time.Second)
	if got != 2*time.Second {
		t.Fatalf("expected 2s ETA, got %v", got)
	}
	fallback := calcSmoothedETA(core.StatusPaused, 1000, 200, 400, 99*time.Second)
	if fallback != 99*time.Second {
		t.Fatalf("expected fallback 99s ETA for paused status, got %v", fallback)
	}
}

func TestSpeedSmootherETATauIsSteadier(t *testing.T) {
	s := newSpeedSmoother()
	base := time.Unix(1000, 0)
	_ = s.updateWithTau("fast", 1000, base, speedSmoothTau)
	_ = s.updateWithTau("slow", 1000, base, etaSpeedSmoothTau)

	t1 := base.Add(time.Second)
	fast := s.updateWithTau("fast", 2000, t1, speedSmoothTau)
	slow := s.updateWithTau("slow", 2000, t1, etaSpeedSmoothTau)
	if slow >= fast {
		t.Fatalf("expected ETA smoother (%d) to react more gently than display smoother (%d)", slow, fast)
	}
}

func TestCalcSmoothedETARoundsToSeconds(t *testing.T) {
	if got := calcSmoothedETA(core.StatusActive, 1000, 0, 300, 0); got != 3*time.Second {
		t.Fatalf("got %v, want 3s", got)
	}
	if got := calcSmoothedETA(core.StatusActive, 10, 0, 1000, 0); got != time.Second {
		t.Fatalf("got %v, want 1s minimum", got)
	}
	if got := calcSmoothedETA(core.StatusPaused, 1000, 0, 300, 9*time.Second); got != 9*time.Second {
		t.Fatalf("expected fallback for non-active status, got %v", got)
	}
}

func TestManagerClearsSpeedEntriesOnCleanup(t *testing.T) {
	m := NewManager(core.DefaultConfig(""), nil, nil, nil, "")
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	seed := func(id string, status core.Status) {
		m.mu.Lock()
		m.reg.Upsert(&core.Download{
			ID:     id,
			Engine: core.EngineAria2,
			Status: status,
		})
		m.smoothSpeedLocked(speedDownloadKey(id), 1024, base)
		m.smoothETASpeedLocked(id, 1024, base)
		m.mu.Unlock()
	}

	assertCleared := func(id string) {
		m.mu.Lock()
		defer m.mu.Unlock()
		for _, k := range []string{speedDownloadKey(id), speedUploadKey(id), speedETAKey(id)} {
			if _, ok := m.speeds.entries[k]; ok {
				t.Fatalf("expected speed entry %q to be cleared", k)
			}
		}
	}

	seed("a2-stop", core.StatusActive)
	m.mu.Lock()
	if job, ok := m.reg.Get("a2-stop"); ok {
		m.markJobStoppedLocked(job, core.StatusPaused)
	}
	m.mu.Unlock()
	assertCleared("a2-stop")

	seed("a2-rm", core.StatusCompleted)
	if err := m.Remove("a2-rm", false); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	assertCleared("a2-rm")
}
