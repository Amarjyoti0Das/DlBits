package app

import (
	"testing"
	"time"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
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
