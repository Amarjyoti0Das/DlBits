package app

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine"
)

type fakeEngine struct {
	name      core.Engine
	events    chan engine.Event
	mu        sync.Mutex
	submitted []core.Job
}

func newFakeEngine(name core.Engine) *fakeEngine {
	return &fakeEngine{name: name, events: make(chan engine.Event, 32)}
}

func (f *fakeEngine) Name() core.Engine                                  { return f.name }
func (f *fakeEngine) Start(_ context.Context, _ core.Config) error       { return nil }
func (f *fakeEngine) Shutdown(_ context.Context) error                   { return nil }
func (f *fakeEngine) ApplyConfig(_ context.Context, _ core.Config) error { return nil }
func (f *fakeEngine) Health(_ context.Context) core.EngineStatus {
	return core.EngineStatus{Available: true}
}
func (f *fakeEngine) Pause(_ context.Context, _ core.Job) error  { return nil }
func (f *fakeEngine) Cancel(_ context.Context, _ core.Job) error { return nil }
func (f *fakeEngine) Events() <-chan engine.Event                { return f.events }
func (f *fakeEngine) Submit(_ context.Context, j core.Job, _ *engine.BandwidthLimiter) (string, error) {
	f.mu.Lock()
	f.submitted = append(f.submitted, j)
	f.mu.Unlock()
	return "ref-" + j.ID, nil
}
func (f *fakeEngine) Resume(ctx context.Context, j core.Job, l *engine.BandwidthLimiter) (string, error) {
	return f.Submit(ctx, j, l)
}

func TestActorGlobalConcurrencyAndImmutableID(t *testing.T) {
	a2 := newFakeEngine(core.EngineAria2)
	yt := newFakeEngine(core.EngineYtDlp)
	cfg := core.DefaultConfig(t.TempDir())
	cfg.General.MaxConcurrentDownloads = 2

	actor := NewActor(Options{
		Config:        cfg,
		Engines:       []engine.Engine{a2, yt},
		DisableNotify: true,
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := actor.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer actor.Shutdown(context.Background())

	jobs, err := actor.Add(core.AddRequest{
		Input: "https://example.com/1.zip\nhttps://youtube.com/watch?v=abc\nhttps://example.com/2.zip",
	})
	if err != nil || len(jobs) != 3 {
		t.Fatalf("Add failed: err=%v len=%d", err, len(jobs))
	}

	snap := actor.Snapshot()
	if snap.Stats.ActiveCount != 2 || snap.Stats.QueuedCount != 1 {
		t.Fatalf("expected global concurrency cap 2 active + 1 queued, got active=%d queued=%d", snap.Stats.ActiveCount, snap.Stats.QueuedCount)
	}

	firstID := jobs[0].ID
	a2.events <- engine.Event{Kind: engine.EventRefChanged, JobID: firstID, NewRef: "followed-gid-2"}
	time.Sleep(50 * time.Millisecond)

	updated, ok := actor.Job(firstID)
	if !ok || updated.ID != firstID || updated.EngineRef != "followed-gid-2" {
		t.Fatalf("expected immutable ID with updated EngineRef, got ok=%v job=%+v", ok, updated)
	}

	a2.events <- engine.Event{Kind: engine.EventStatus, JobID: firstID, Status: core.StatusCompleted}
	time.Sleep(50 * time.Millisecond)
	snap2 := actor.Snapshot()
	if snap2.Stats.CompletedCount != 1 || snap2.Stats.ActiveCount != 2 {
		t.Fatalf("expected queued job promoted after completion, got %+v", snap2.Stats)
	}
}
