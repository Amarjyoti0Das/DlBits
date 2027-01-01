package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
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

func (c *stubSyncAria2Client) Pause(context.Context, string) error {
	return c.err
}

func (c *stubSyncAria2Client) ForceRemove(context.Context, string) error {
	return c.err
}

func newSyncManager(client Aria2Client, ext bool) *Manager {
	m := NewManager(core.DefaultConfig(""), nil, nil, nil, "")
	m.aria2Client = client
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
	ch := m.Subscribe()

	m.syncAria2(context.Background())
	if m.health.Aria2Available {
		t.Fatal("expected aria2 health to be marked unavailable")
	}
	if m.health.Aria2Message != "rpc unavailable" {
		t.Fatalf("unexpected aria2 message %q", m.health.Aria2Message)
	}
	if m.aria2Stats != (core.GlobalStats{}) {
		t.Fatalf("expected stats reset, got %+v", m.aria2Stats)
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
	if m.aria2Stats.DownloadSpeed != 42 {
		t.Fatalf("expected stats update, got %+v", m.aria2Stats)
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
	if len(payload.LogTail) != 2 || payload.LogTail[0] != "fetching metadata" || payload.LogTail[1] != "Status: active" {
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

func TestMergeAria2ItemSmoothsBeforeChangeCheck(t *testing.T) {
	m := newSyncManager(nil, false)
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	gid := "gid-smooth"
	id := core.Aria2IDPrefix + gid
	item := core.Download{
		ExternalID:     gid,
		Engine:         core.EngineAria2,
		Status:         core.StatusActive,
		Title:          "file.bin",
		TotalBytes:     1000,
		CompletedBytes: 100,
		Progress:       10,
		DownloadSpeed:  100,
	}
	m.mergeAria2ItemLocked(id, gid, &item, false, t0)
	t1 := t0.Add(500 * time.Millisecond)
	item2 := item
	item2.DownloadSpeed = 101
	smoothed := m.smoothSpeedLocked(speedDownloadKey(id), 101, t1)
	m.clearJobSpeedLocked(id)
	m.smoothSpeedLocked(speedDownloadKey(id), 100, t0)
	existing, _ := m.reg.Get(id)
	existing.DownloadSpeed = smoothed
	existing.ETA = calcSmoothedETA(existing.Status, existing.TotalBytes, existing.CompletedBytes, smoothed, existing.ETA)
	m.reg.Upsert(existing)

	changed, _ := m.mergeAria2ItemLocked(id, gid, &item2, false, t1)
	if changed {
		t.Fatal("expected changed=false when smoothed speed and ETA match existing")
	}
}

func TestAria2SyncRecordsStatusChangesInLogTail(t *testing.T) {
	m := newSyncManager(nil, false)
	m.emitEvent(core.SSEEventSpecStatsUpdated, "", nil)
	id := core.Aria2IDPrefix + "gid-log"
	m.reg.Upsert(&core.Download{
		ID:         id,
		ExternalID: "gid-log",
		Engine:     core.EngineAria2,
		Status:     core.StatusQueued,
	})

	m.applyAria2Sync([]core.Download{
		{ExternalID: "gid-log", Status: core.StatusActive},
	}, core.GlobalStats{}, false, true, false)

	job, ok := m.reg.Get(id)
	if !ok {
		t.Fatal("expected job in registry")
	}
	if len(job.LogTail) != 1 || job.LogTail[0] != "Status: active" {
		t.Fatalf("expected active status in LogTail, got %v", job.LogTail)
	}
	events, _, needSnapshot := m.EventsSince(1)
	if needSnapshot || len(events) == 0 || events[0].Type != core.SSEEventSpecJobLog {
		t.Fatalf("expected a job.log event after the baseline event, got %+v", events)
	}
	payload, ok := events[0].Payload.(core.LogEventPayload)
	if !ok || payload.ID != id || len(payload.Lines) != 1 || payload.Lines[0] != "Status: active" {
		t.Fatalf("unexpected job.log payload: %+v", events[0].Payload)
	}
}

func TestAria2SyncEmitsAddedBeforeInitialLog(t *testing.T) {
	m := newSyncManager(nil, false)
	m.emitEvent(core.SSEEventSpecStatsUpdated, "", nil)

	m.applyAria2Sync([]core.Download{
		{ExternalID: "gid-new-log", Status: core.StatusActive},
	}, core.GlobalStats{}, false, true, false)

	events, _, needSnapshot := m.EventsSince(1)
	if needSnapshot || len(events) != 2 {
		t.Fatalf("expected job.added and job.log events, got %+v", events)
	}
	if events[0].Type != core.SSEEventSpecJobAdded || events[1].Type != core.SSEEventSpecJobLog {
		t.Fatalf("expected job.added before job.log, got %q then %q", events[0].Type, events[1].Type)
	}
}

func TestPauseCancelPreserveTerminalAria2StatusOnNotFound(t *testing.T) {
	client := &stubSyncAria2Client{err: errors.New("GID deadbeef is not found")}
	m := newSyncManager(client, false)
	now := time.Now().UTC()
	doneID := core.Aria2IDPrefix + "done1"
	failID := core.Aria2IDPrefix + "fail1"
	m.reg.Upsert(&core.Download{
		ID: doneID, ExternalID: "done1", Engine: core.EngineAria2, Status: core.StatusCompleted, AddedAt: now, UpdatedAt: now,
	})
	m.reg.Upsert(&core.Download{
		ID: failID, ExternalID: "fail1", Engine: core.EngineAria2, Status: core.StatusFailed, AddedAt: now, UpdatedAt: now,
	})

	if err := m.Pause(doneID); err != nil {
		t.Fatalf("Pause done: %v", err)
	}
	if err := m.Cancel(failID); err != nil {
		t.Fatalf("Cancel fail: %v", err)
	}
	if done, _ := m.reg.Get(doneID); done.Status != core.StatusCompleted {
		t.Fatalf("expected completed status preserved, got %s", done.Status)
	}
	if fail, _ := m.reg.Get(failID); fail.Status != core.StatusFailed {
		t.Fatalf("expected failed status preserved, got %s", fail.Status)
	}
}

func TestSyncAria2PreservesPreProbedTotalBytes(t *testing.T) {
	m := newSyncManager(nil, false)
	id := core.Aria2IDPrefix + "gid-pre"
	m.reg.Upsert(&core.Download{
		ID:         id,
		ExternalID: "gid-pre",
		Engine:     core.EngineAria2,
		Status:     core.StatusQueued,
		TotalBytes: 987654,
	})
	m.applyAria2Sync([]core.Download{
		{ExternalID: "gid-pre", Status: core.StatusActive, TotalBytes: 0},
	}, core.GlobalStats{}, false, true, false)

	got, ok := m.reg.Get(id)
	if !ok {
		t.Fatal("expected job in registry")
	}
	if got.TotalBytes != 987654 {
		t.Fatalf("expected pre-probed TotalBytes 987654 preserved, got %d", got.TotalBytes)
	}
}
