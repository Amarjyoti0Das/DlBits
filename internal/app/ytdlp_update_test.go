package app

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/ytdlp"
)

type memYtDlpMarkerStore struct {
	done atomic.Bool
}

func (s *memYtDlpMarkerStore) LoadHistory() ([]core.Download, error) { return nil, nil }
func (s *memYtDlpMarkerStore) SaveHistory([]core.Download) error     { return nil }
func (s *memYtDlpMarkerStore) SaveConfig(core.Config) error          { return nil }
func (s *memYtDlpMarkerStore) EnsureSessionFile() error              { return nil }
func (s *memYtDlpMarkerStore) DeleteJobFiles(string, []string) error { return nil }
func (s *memYtDlpMarkerStore) YtDlpFirstUpdateDone() bool            { return s.done.Load() }
func (s *memYtDlpMarkerStore) MarkYtDlpFirstUpdateDone() error       { s.done.Store(true); return nil }

type fakeYtDlpUpdater struct {
	health      YtDlpHealth
	latestVer   string
	checkCalled atomic.Int32
	updateCalls atomic.Int32
}

func (f *fakeYtDlpUpdater) CheckHealth() YtDlpHealth {
	return f.health
}

func (f *fakeYtDlpUpdater) Probe(context.Context, string, core.Config) (core.ProbeResult, error) {
	return core.ProbeResult{}, nil
}

func (f *fakeYtDlpUpdater) Resolve(context.Context, string, core.MediaOptions, core.Config) (ytdlp.ResolvedMedia, error) {
	return ytdlp.ResolvedMedia{}, nil
}

func (f *fakeYtDlpUpdater) FFmpegPath() (string, error) {
	return "", nil
}

func (f *fakeYtDlpUpdater) CheckLatestVersion(context.Context) (string, error) {
	f.checkCalled.Add(1)
	return f.latestVer, nil
}

func (f *fakeYtDlpUpdater) Update(context.Context) (bool, string, error) {
	f.updateCalls.Add(1)
	return true, "Updated yt-dlp to 2026.01.15", nil
}

func TestRunStartupYtDlpUpdateCheck(t *testing.T) {
	t.Run("first startup auto updates and marks done", func(t *testing.T) {
		store := &memYtDlpMarkerStore{}
		yt := &fakeYtDlpUpdater{
			health: YtDlpHealth{
				Available: true,
				Message:   "2025.12.01",
			},
			latestVer: "2026.01.15",
		}
		mgr := NewManager(core.DefaultConfig(t.TempDir()), store, nil, yt, "")
		mgr.health.YtDlpAvailable = true
		mgr.health.YtDlpMessage = "2025.12.01"

		mgr.runStartupYtDlpUpdateCheck(context.Background())

		if !store.done.Load() {
			t.Fatal("expected first update marker to be set")
		}
		if yt.updateCalls.Load() != 1 {
			t.Fatalf("expected 1 update call, got %d", yt.updateCalls.Load())
		}
		if yt.checkCalled.Load() != 0 {
			t.Fatalf("expected 0 check calls on first startup, got %d", yt.checkCalled.Load())
		}
	})

	t.Run("subsequent startup checks and flags available update", func(t *testing.T) {
		store := &memYtDlpMarkerStore{}
		store.done.Store(true)
		yt := &fakeYtDlpUpdater{
			health: YtDlpHealth{
				Available: true,
				Message:   "2025.12.01",
			},
			latestVer: "2026.01.15",
		}
		mgr := NewManager(core.DefaultConfig(t.TempDir()), store, nil, yt, "")
		mgr.health.YtDlpAvailable = true
		mgr.health.YtDlpMessage = "2025.12.01"

		mgr.runStartupYtDlpUpdateCheck(context.Background())

		if yt.updateCalls.Load() != 0 {
			t.Fatalf("expected 0 update calls on subsequent startup, got %d", yt.updateCalls.Load())
		}
		if yt.checkCalled.Load() != 1 {
			t.Fatalf("expected 1 check call, got %d", yt.checkCalled.Load())
		}
		snap := mgr.Snapshot()
		if !snap.Health.YtDlpUpdateAvailable {
			t.Fatal("expected YtDlpUpdateAvailable to be true")
		}
		if snap.Health.YtDlpLatestVersion != "2026.01.15" {
			t.Fatalf("got latest version %q, want %q", snap.Health.YtDlpLatestVersion, "2026.01.15")
		}
	})
}
