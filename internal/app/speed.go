package app

import (
	"math"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const (
	speedSmoothTau      = 1500 * time.Millisecond
	speedSmoothResetGap = 5 * time.Second
	globalA2DLKey       = "__a2_global_dl"
	globalA2ULKey       = "__a2_global_ul"
)

type speedSample struct {
	value float64
	last  time.Time
}

type speedSmoother struct {
	entries map[string]speedSample
}

func newSpeedSmoother() *speedSmoother {
	return &speedSmoother{entries: make(map[string]speedSample)}
}

func (s *speedSmoother) update(key string, raw int64, now time.Time) int64 {
	if raw < 0 {
		raw = 0
	}
	entry, ok := s.entries[key]
	if !ok || now.Sub(entry.last) > speedSmoothResetGap || (entry.value == 0 && raw > 0) {
		s.entries[key] = speedSample{value: float64(raw), last: now}
		return raw
	}
	dt := now.Sub(entry.last).Seconds()
	if dt <= 0 {
		return int64(math.Round(entry.value))
	}
	alpha := 1 - math.Exp(-dt/speedSmoothTau.Seconds())
	smoothed := alpha*float64(raw) + (1-alpha)*entry.value
	s.entries[key] = speedSample{value: smoothed, last: now}
	return int64(math.Round(smoothed))
}

func (s *speedSmoother) delete(keys ...string) {
	for _, key := range keys {
		delete(s.entries, key)
	}
}

func (m *Manager) smoothSpeedLocked(key string, raw int64, now time.Time) int64 {
	if m.speeds == nil {
		m.speeds = newSpeedSmoother()
	}
	return m.speeds.update(key, raw, now)
}

func speedDLKey(id string) string {
	return id + ":dl"
}

func speedULKey(id string) string {
	return id + ":ul"
}

func (m *Manager) clearSpeedLocked(keys ...string) {
	if m.speeds == nil {
		return
	}
	m.speeds.delete(keys...)
}

func (m *Manager) clearJobSpeedLocked(id string) {
	m.clearSpeedLocked(speedDLKey(id), speedULKey(id))
}

func calcSmoothedETA(status core.Status, totalBytes, completedBytes, downloadSpeed int64, fallback time.Duration) time.Duration {
	if status != core.StatusActive || downloadSpeed <= 0 || totalBytes <= completedBytes {
		return fallback
	}
	secs := float64(totalBytes-completedBytes) / float64(downloadSpeed)
	if math.IsInf(secs, 0) || math.IsNaN(secs) || secs <= 0 {
		return fallback
	}
	if secs > 365*24*3600 {
		secs = 365 * 24 * 3600
	}
	return time.Duration(secs * float64(time.Second))
}
