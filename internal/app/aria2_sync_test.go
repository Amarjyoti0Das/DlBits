package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

type stubSyncAria2Client struct {
	Aria2Client
	active []core.Download
	stat   core.GlobalStats
	err    error
	calls  int
}

func (c *stubSyncAria2Client) TellActive(context.Context) ([]core.Download, error) {
	c.calls++
	return c.active, c.err
}

func (c *stubSyncAria2Client) TellWaiting(context.Context, int, int) ([]core.Download, error) {
	return nil, c.err
}

func (c *stubSyncAria2Client) TellStopped(context.Context, int, int) ([]core.Download, error) {
	return nil, c.err
}

func (c *stubSyncAria2Client) GetGlobalStat(context.Context) (core.GlobalStats, error) {
	return c.stat, c.err
}

func newSyncManager(client Aria2Client, ext bool) *Manager {
	m := NewManager(core.DefaultConfig(""), nil, nil, nil, "")
	m.a2Client = client
	m.health.Aria2Available = true
	m.health.Aria2External = ext
	return m
}

func TestCurrentPollInterval(t *testing.T) {
	cases := []struct {
		name      string
		available bool
		job       core.Download
		want      time.Duration
	}{
		{"unavailable", false, core.Download{}, pollIntervalIdle},
		{"active aria2", true, core.Download{Engine: core.EngineAria2, Status: core.StatusActive}, pollIntervalActive},
		{"queued aria2", true, core.Download{Engine: core.EngineAria2, Status: core.StatusQueued}, pollIntervalActive},
		{"completed aria2", true, core.Download{Engine: core.EngineAria2, Status: core.StatusCompleted}, pollIntervalIdle},
		{"active ytdlp", true, core.Download{Engine: core.EngineYtDlp, Status: core.StatusActive}, pollIntervalIdle},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := newSyncManager(nil, false)
			m.health.Aria2Available = tc.available
			if tc.job.ID != "" || tc.job.Engine != "" {
				cp := tc.job
				cp.ID = "job-1"
				m.reg.Upsert(&cp)
			}
			if got := m.currentPollInterval(); got != tc.want {
				t.Fatalf("currentPollInterval() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSyncAria2MarksDisconnectedAndNudges(t *testing.T) {
	client := &stubSyncAria2Client{err: errors.New("rpc unavailable")}
	m := newSyncManager(client, false)
	ch := make(chan struct{}, 1)
	m.subscribers = append(m.subscribers, ch)

	m.syncAria2(context.Background())
	if m.health.Aria2Available {
		t.Fatal("expected aria2 health to be marked unavailable")
	}
	if m.health.Aria2Message != "rpc unavailable" {
		t.Fatalf("unexpected aria2 message %q", m.health.Aria2Message)
	}
	if m.a2Stats != (core.GlobalStats{}) {
		t.Fatalf("expected stats reset, got %+v", m.a2Stats)
	}
	select {
	case <-ch:
	default:
		t.Fatal("expected subscriber notification")
	}

	client.err = nil
	client.stat = core.GlobalStats{DownloadSpeed: 42}
	client.active = []core.Download{{ExternalID: "gid-1", Status: core.StatusActive}}
	m.syncAria2(context.Background())
	if !m.health.Aria2Available || m.health.Aria2Message != "running" {
		t.Fatalf("expected running health, got %+v", m.health)
	}
	if m.a2Stats.DownloadSpeed != 42 {
		t.Fatalf("expected stats update, got %+v", m.a2Stats)
	}
	dl, ok := m.reg.Get(core.Aria2IDPrefix + "gid-1")
	if !ok {
		t.Fatal("expected aria2 job to be merged into registry")
	}
	if dl.ID != core.Aria2IDPrefix+"gid-1" || dl.Engine != core.EngineAria2 {
		t.Fatalf("unexpected merged job %+v", dl)
	}
}

func TestApplyAria2SyncExternalOnlyPruning(t *testing.T) {
	m := newSyncManager(nil, true)
	m.health.Aria2Available = false
	combined := []core.Download{
		{ExternalID: "gid-1", Status: core.StatusActive},
		{ExternalID: "gid-2", Status: core.StatusQueued},
	}
	changed, saveNeeded := m.applyAria2Sync(combined, core.GlobalStats{}, true, true, true)
	if !changed || saveNeeded {
		t.Fatalf("expected external-only change without history save, got changed=%v save=%v", changed, saveNeeded)
	}
	if m.health.Aria2Message != "external" {
		t.Fatalf("expected external health message, got %q", m.health.Aria2Message)
	}
	if dl, ok := m.reg.Get(core.Aria2IDPrefix + "gid-1"); !ok || !dl.ExternalOnly {
		t.Fatal("expected external-only job in registry")
	}

	changed, _ = m.applyAria2Sync(combined[:1], core.GlobalStats{}, true, true, true)
	if !changed {
		t.Fatal("expected pruning to report a change")
	}
	if _, ok := m.reg.Get(core.Aria2IDPrefix + "gid-2"); ok {
		t.Fatal("expected pruned external-only job to be removed")
	}
}

func TestPollLoopExitsOnCancel(t *testing.T) {
	m := newSyncManager(nil, false)
	ctx, cancel := context.WithCancel(context.Background())
	m.wg.Add(1)
	go m.pollLoop(ctx)
	nudge(m.pollNudge)
	cancel()
	done := make(chan struct{})
	go func() {
		m.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("pollLoop did not exit on context cancellation")
	}
}

func TestApplyAria2SyncMagnetFollowedByHandoff(t *testing.T) {
	m := newSyncManager(nil, true)
	addedAt := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	m.reg.MarkSubmitted("gid-meta")
	m.reg.Upsert(&core.Download{
		ID:         core.Aria2IDPrefix + "gid-meta",
		ExternalID: "gid-meta",
		Source:     "magnet:?xt=urn:btih:abc",
		SourceKind: core.SourceMagnet,
		Engine:     core.EngineAria2,
		Status:     core.StatusActive,
		AddedAt:    addedAt,
		LogTail:    []string{"fetching metadata"},
	})

	combined := []core.Download{
		{
			ExternalID: "gid-meta",
			Source:     "magnet:?xt=urn:btih:abc",
			SourceKind: core.SourceMagnet,
			Status:     core.StatusCompleted,
			FollowedBy: []string{"gid-payload"},
		},
		{
			ExternalID: "gid-payload",
			Title:      "ubuntu.iso",
			Status:     core.StatusActive,
			TotalBytes: 1000,
		},
	}

	changed, saveNeeded := m.applyAria2Sync(combined, core.GlobalStats{}, true, true, true)
	if !changed || !saveNeeded {
		t.Fatalf("expected change and save on handoff, got changed=%v save=%v", changed, saveNeeded)
	}
	if _, ok := m.reg.Get(core.Aria2IDPrefix + "gid-meta"); ok {
		t.Fatal("expected completed metadata job to be removed")
	}
	payload, ok := m.reg.Get(core.Aria2IDPrefix + "gid-payload")
	if !ok {
		t.Fatal("expected payload job in registry")
	}
	if payload.ExternalOnly {
		t.Fatal("expected payload job to inherit submitted tracking")
	}
	if !payload.AddedAt.Equal(addedAt) {
		t.Fatalf("expected AddedAt %v carried over, got %v", addedAt, payload.AddedAt)
	}
	if payload.Source != "magnet:?xt=urn:btih:abc" {
		t.Fatalf("expected Source carried over, got %q", payload.Source)
	}
	if len(payload.LogTail) != 1 || payload.LogTail[0] != "fetching metadata" {
		t.Fatalf("expected LogTail carried over, got %+v", payload.LogTail)
	}
}

func TestApplyAria2SyncReconcilesMissingManagedJobsOnStartup(t *testing.T) {
	m := newSyncManager(nil, false)
	m.reg.Upsert(&core.Download{
		ID:            core.Aria2IDPrefix + "gid-lost-active",
		ExternalID:    "gid-lost-active",
		Engine:        core.EngineAria2,
		Status:        core.StatusActive,
		DownloadSpeed: 500,
		ETA:           10 * time.Second,
	})
	m.reg.Upsert(&core.Download{
		ID:         core.Aria2IDPrefix + "gid-lost-queued",
		ExternalID: "gid-lost-queued",
		Engine:     core.EngineAria2,
		Status:     core.StatusQueued,
	})
	m.reg.Upsert(&core.Download{
		ID:         core.Aria2IDPrefix + "gid-done",
		ExternalID: "gid-done",
		Engine:     core.EngineAria2,
		Status:     core.StatusCompleted,
	})
	m.reg.Upsert(&core.Download{
		ID:         core.Aria2IDPrefix + "gid-present",
		ExternalID: "gid-present",
		Engine:     core.EngineAria2,
		Status:     core.StatusActive,
	})

	present := []core.Download{
		{ExternalID: "gid-present", Status: core.StatusActive},
	}

	_, saveNeeded := m.applyAria2SyncMode(present, core.GlobalStats{}, true, true, true, true)
	if saveNeeded {
		t.Fatalf("expected external daemon not to save reconciled missing jobs")
	}
	if job, _ := m.reg.Get(core.Aria2IDPrefix + "gid-lost-active"); job.Status != core.StatusActive {
		t.Fatalf("expected external daemon not to reconcile missing active job, got %s", job.Status)
	}
	if job, _ := m.reg.Get(core.Aria2IDPrefix + "gid-lost-queued"); job.Status != core.StatusQueued {
		t.Fatalf("expected external daemon not to reconcile missing queued job, got %s", job.Status)
	}
	_, saveNeeded = m.applyAria2SyncMode(present, core.GlobalStats{}, true, false, false, true)
	if saveNeeded {
		t.Fatalf("expected partial poll not to save reconciled missing jobs")
	}
	if job, _ := m.reg.Get(core.Aria2IDPrefix + "gid-lost-active"); job.Status != core.StatusActive {
		t.Fatalf("expected partial poll not to reconcile missing active job, got %s", job.Status)
	}

	changed, saveNeeded := m.applyAria2SyncMode(present, core.GlobalStats{}, true, true, false, true)
	if !changed || !saveNeeded {
		t.Fatalf("expected reconciliation change and save, got changed=%v save=%v", changed, saveNeeded)
	}
	lostActive, _ := m.reg.Get(core.Aria2IDPrefix + "gid-lost-active")
	if lostActive.Status != core.StatusPaused || lostActive.DownloadSpeed != 0 || lostActive.ETA != 0 {
		t.Fatalf("expected lost active job paused with zero speed/ETA, got status=%s speed=%d eta=%v", lostActive.Status, lostActive.DownloadSpeed, lostActive.ETA)
	}
	lostQueued, _ := m.reg.Get(core.Aria2IDPrefix + "gid-lost-queued")
	if lostQueued.Status != core.StatusPaused {
		t.Fatalf("expected lost queued job paused, got %s", lostQueued.Status)
	}
	done, _ := m.reg.Get(core.Aria2IDPrefix + "gid-done")
	if done.Status != core.StatusCompleted {
		t.Fatalf("expected completed job unchanged, got %s", done.Status)
	}
	stillPresent, _ := m.reg.Get(core.Aria2IDPrefix + "gid-present")
	if stillPresent.Status != core.StatusActive {
		t.Fatalf("expected present job unchanged, got %s", stillPresent.Status)
	}
}
