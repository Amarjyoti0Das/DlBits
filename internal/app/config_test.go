package app_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Amarjyoti0Dev/DlBits/internal/app"
	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

func TestRuntimeExternalActivationPreservesGuards(t *testing.T) {
	cfg := core.DefaultConfig(t.TempDir())
	f := newTestManager(t, testManagerConfig{cfg: cfg})
	f.a2Backend.startFn = func(_ context.Context, startCfg core.Config, _ string) (app.Aria2Client, core.EngineHealth, error) {
		external := strings.TrimSpace(startCfg.ExternalRPCURL) != ""
		f.a2Backend.observedExternal = external
		return f.a2Client, core.EngineHealth{
			Aria2Available: true,
			Aria2External:  external,
			Aria2Message:   "ok",
		}, nil
	}
	f.start(t)

	extCfg := cfg
	extCfg.ExternalRPCURL = "http://192.168.1.50/jsonrpc"
	if err := f.mgr.UpdateConfig(extCfg); err != nil {
		t.Fatalf("UpdateConfig external: %v", err)
	}

	added, err := f.mgr.Add(core.AddRequest{Input: "https://example.com/external.iso", Engine: core.EngineAria2})
	if err != nil || len(added) != 1 {
		t.Fatalf("Add: added=%+v err=%v", added, err)
	}
	if !f.mgr.Snapshot().Health.Aria2External {
		t.Fatal("expected runtime external aria2 health to be preserved")
	}
	if f.mgr.CanDeleteFiles(added[0].ID) {
		t.Fatal("expected file deletion to be forbidden for non-loopback external aria2")
	}
	if err := f.mgr.Remove(added[0].ID, true); err == nil {
		t.Fatal("expected Remove with deleteFiles to be rejected for external aria2")
	}

	changed := extCfg
	changed.ExternalRPCURL = "http://192.168.1.51/jsonrpc"
	if err := f.mgr.UpdateConfig(changed); err == nil {
		t.Fatal("expected UpdateConfig to reject external RPC changes while connected")
	}

	f.a2Client.mu.Lock()
	f.a2Client.waiting = append(f.a2Client.waiting, core.Download{
		ID:         "aria2:unsubmitted",
		ExternalID: "unsubmitted",
		Source:     "https://example.com/unsubmitted.iso",
		Engine:     core.EngineAria2,
		Status:     core.StatusQueued,
	})
	f.a2Client.mu.Unlock()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		var found bool
		for _, snapItem := range f.mgr.Snapshot().Downloads {
			if snapItem.ExternalID == "unsubmitted" {
				found = true
				if !snapItem.ExternalOnly {
					t.Fatal("expected externally discovered unsubmitted GID to be marked ExternalOnly")
				}
			}
		}
		items, saved := f.store.lastSavedHistory()
		if found && saved && len(items) == 1 && items[0].ID == added[0].ID {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("timed out waiting for external-only GID sync")
}

func TestSessionOverridesAreNotPersisted(t *testing.T) {
	cfg := core.DefaultConfig(t.TempDir())
	f := newTestManager(t, testManagerConfig{cfg: cfg})
	f.mgr.SetSessionOverrides(core.Config{
		DownloadDir:       "/cli/downloads",
		ExternalRPCURL:    "http://127.0.0.1:16800/jsonrpc",
		ExternalRPCSecret: "cli-only-secret",
	})
	f.start(t)

	effective := f.mgr.Snapshot().Config
	if effective.DownloadDir != "/cli/downloads" || effective.ExternalRPCSecret != "cli-only-secret" {
		t.Fatalf("session overrides not applied: %+v", effective)
	}

	updated := effective
	updated.MaxConcurrentDownloads = 9
	if err := f.mgr.UpdateConfig(updated); err != nil {
		t.Fatalf("UpdateConfig: %v", err)
	}

	f.store.mu.Lock()
	saved := append([]core.Config(nil), f.store.savedConfigs...)
	f.store.mu.Unlock()
	if len(saved) == 0 {
		t.Fatal("expected config save")
	}
	last := saved[len(saved)-1]
	if last.DownloadDir != cfg.DownloadDir || last.ExternalRPCURL != cfg.ExternalRPCURL || last.ExternalRPCSecret != cfg.ExternalRPCSecret {
		t.Fatalf("CLI overrides were persisted: %+v", last)
	}
	if last.MaxConcurrentDownloads != 9 {
		t.Fatalf("expected user change to be persisted, got %d", last.MaxConcurrentDownloads)
	}
	got := f.mgr.Snapshot().Config
	if got.DownloadDir != "/cli/downloads" || got.ExternalRPCSecret != "cli-only-secret" || got.MaxConcurrentDownloads != 9 {
		t.Fatalf("unexpected effective config after update: %+v", got)
	}
}

func TestPartialMediaOptionsInheritsConfigDefaults(t *testing.T) {
	cfg := core.DefaultConfig(t.TempDir())
	cfg.YtDlpUseAria2 = true
	cfg.YtDlpSubtitles = true
	f := newTestManager(t, testManagerConfig{cfg: cfg}).start(t)

	added, err := f.mgr.Add(core.AddRequest{
		Input: "https://youtu.be/partial",
		Media: core.MediaOptions{Preset: core.PresetBest},
	})
	if err != nil || len(added) != 1 {
		t.Fatalf("Add partial: added=%+v err=%v", added, err)
	}
	if !added[0].Media.UseAria2Downloader || !added[0].Media.Subtitles {
		t.Fatalf("expected configured defaults to apply to partial MediaOptions: %+v", added[0].Media)
	}

	explicit, err := f.mgr.Add(core.AddRequest{
		Input:                 "https://youtu.be/explicit",
		Media:                 core.MediaOptions{Preset: core.PresetBest},
		UseAria2DownloaderSet: true,
		SubtitlesSet:          true,
	})
	if err != nil || len(explicit) != 1 {
		t.Fatalf("Add explicit: added=%+v err=%v", explicit, err)
	}
	if explicit[0].Media.UseAria2Downloader || explicit[0].Media.Subtitles {
		t.Fatalf("expected explicit false flags to override config defaults: %+v", explicit[0].Media)
	}
}

func TestShutdownRespectsContextWithStuckHandle(t *testing.T) {
	stuck := make(chan struct{})
	ytBackend := newFakeYtBackend()
	ytBackend.onStart = func(_ core.Download, h *fakeYtHandle) {
		h.stuckWait = stuck
	}
	f := newTestManager(t, testManagerConfig{cfg: core.DefaultConfig(t.TempDir()), ytBackend: ytBackend})
	if err := f.mgr.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if _, err := f.mgr.Add(core.AddRequest{Input: "https://youtu.be/stuck"}); err != nil {
		t.Fatalf("Add: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		ytBackend.mu.Lock()
		count := len(ytBackend.handles)
		ytBackend.mu.Unlock()
		if count > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()
	defer close(stuck)
	start := time.Now()
	err := f.mgr.Shutdown(ctx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected Shutdown to respect context deadline, got %v", err)
	}
	if time.Since(start) > time.Second {
		t.Fatalf("Shutdown blocked too long: %v", time.Since(start))
	}
}
